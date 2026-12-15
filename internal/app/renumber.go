package app

// renumber: 번호 충돌 해결 (SPEC-llmw). 두 브랜치가 같은 번호(예: ADR-0011)를 따로 만든 뒤 합쳐지면
// 같은 범위에 ID가 둘이 된다. 나중에 생긴 쪽에 다음 번호를 주고 파일 이름·id를 바꾼다.
//   llmw renumber <ID> [--path <파일>] [--refs ID,ID]
// --refs: 새 번호를 뜻하던 문서들. 그 문서 안의 옛 ID 참조를 새 ID로 바꾼다.

import (
	"fmt"
	"github.com/jeongmisnu/llmw/internal/store"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

type dupFile struct {
	rel   string // 위키 루트 기준
	added int64  // 처음 저장된 저장 번호 (저장 전이면 가장 큼)
}

// addedAt은 파일이 처음 저장된 저장 번호 (llmw save). 저장 전이면 가장 큰 값.
func addedAt(root, rel string) int64 {
	st, err := store.Open(root)
	if err != nil {
		return 1<<62 - 1
	}
	if n := st.FirstSeen(filepath.ToSlash(rel)); n > 0 {
		return int64(n)
	}
	return 1<<62 - 1
}

// sameIDFiles는 범위의 종류 폴더에서 id가 같은 파일들이다.
func sameIDFiles(root, scopeDir, folder, id string) ([]string, error) {
	var out []string
	files, err := filepath.Glob(filepath.Join(scopeDir, folder, "*.md"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		base := filepath.Base(f)
		if strings.HasPrefix(base, "_") || strings.HasPrefix(base, ".") {
			continue
		}
		b, err := store.ReadFile(f)
		if err != nil {
			return nil, err
		}
		m, _ := wiki.ParseFrontMatter(wiki.NormalizeNewlines(string(b)))
		if m.Get("id") == id {
			rel, _ := filepath.Rel(root, f)
			out = append(out, filepath.ToSlash(rel))
		}
	}
	return out, nil
}

func kindByPrefix(id string) (wiki.Kind, bool) {
	for _, k := range wiki.Kinds {
		if strings.HasPrefix(id, k.Prefix+"-") && k.Mode != "name" {
			return k, true
		}
	}
	return wiki.Kind{}, false
}

// rewriteRefs는 본문 링크와 관계 필드에서 old를 new로 바꾼다. scope는 문서 범위, target은 바뀐 문서 범위.
func rewriteRefs(text, docScope, targetScope, old, new string) string {
	var forms [][2]string
	forms = append(forms, [2]string{targetScope + ":" + old, targetScope + ":" + new})
	if docScope == targetScope || targetScope == wiki.Common {
		forms = append(forms, [2]string{old, new})
	}
	for _, f := range forms {
		text = strings.ReplaceAll(text, "[["+f[0]+"]]", "[["+f[1]+"]]")
	}
	// 머리말 관계 필드 값: 단어 경계로만 바꾼다
	head := text
	end := -1
	if strings.HasPrefix(text, "---") {
		end = strings.Index(text[3:], "\n---")
	}
	if end < 0 {
		return text
	}
	end += 3
	head = text[:end]
	for _, f := range forms {
		re := regexp.MustCompile(`(^|[\s\[,:])` + regexp.QuoteMeta(f[0]) + `($|[\s\],#])`)
		var lines []string
		for _, line := range strings.Split(head, "\n") {
			key, _, ok := strings.Cut(line, ":")
			if ok && isRelation(strings.TrimSpace(key)) {
				k, v, _ := strings.Cut(line, ":")
				v = re.ReplaceAllString(v, "${1}"+f[1]+"${2}")
				line = k + ":" + v
			}
			lines = append(lines, line)
		}
		head = strings.Join(lines, "\n")
	}
	return head + text[end:]
}

func isRelation(key string) bool {
	for _, f := range wiki.RelationFields {
		if f == key {
			return true
		}
	}
	return false
}

func cmdRenumber(e *Env) int {
	fs := newFlags(e, "renumber")
	pathOpt := fs.String("path", "", "file to renumber (relative to the wiki root). Default: the newer file")
	refsOpt := fs.String("refs", "", "documents that used the old ID to mean the new one (comma-separated)")
	dry := fs.Bool("dry-run", false, "show without changing")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("renumber").usage))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	old := args[0]
	scopeKey := r.Key
	if s, id, ok := strings.Cut(old, ":"); ok {
		scopeKey, old = s, id
	}
	if w.Scope(scopeKey) == nil {
		return e.fail(fmt.Errorf(T("no scope '%s'"), scopeKey))
	}
	k, ok := kindByPrefix(old)
	if !ok {
		return e.fail(fmt.Errorf(T("%s: only numbered documents (ADR, Q, LOG) can be renumbered"), old))
	}
	scopeDir := wiki.ScopeDir(r.Root, scopeKey)
	files, err := sameIDFiles(r.Root, scopeDir, k.Folder, old)
	if err != nil {
		return e.fail(err)
	}
	var target string
	switch {
	case *pathOpt != "":
		p := filepath.ToSlash(filepath.Clean(*pathOpt))
		for _, f := range files {
			if f == p || strings.HasSuffix(f, "/"+p) {
				target = f
			}
		}
		if target == "" {
			return e.fail(fmt.Errorf(T("%s: not a file with id %s (candidates: %s)"), *pathOpt, old, strings.Join(files, ", ")))
		}
	case len(files) < 2:
		return e.fail(fmt.Errorf(T("%s: no number clash (%d file(s) with this id). Use --path to renumber anyway"), old, len(files)))
	default:
		best := dupFile{}
		for _, f := range files {
			if t := addedAt(r.Root, f); best.rel == "" || t > best.added || (t == best.added && f > best.rel) {
				best = dupFile{f, t}
			}
		}
		target = best.rel
	}
	newID, err := wiki.NextID(scopeDir, k, "")
	if err != nil {
		return e.fail(err)
	}
	if k.Mode == "date" {
		// LOG는 같은 날짜 안에서 다음 번호
		stem := old[:len(old)-3]
		n := 1
		taken := map[string]bool{}
		for _, s := range w.Scope(scopeKey).Docs {
			taken[s.ID] = true
		}
		for taken[fmt.Sprintf("%s-%02d", stem, n)] || fmt.Sprintf("%s-%02d", stem, n) == old {
			n++
		}
		newID = fmt.Sprintf("%s-%02d", stem, n)
	}

	abs := filepath.Join(r.Root, filepath.FromSlash(target))
	base := filepath.Base(target)
	newBase := base
	if strings.HasPrefix(base, old) {
		newBase = newID + base[len(old):]
	}
	newRel := filepath.ToSlash(filepath.Join(filepath.Dir(target), newBase))
	fmt.Fprintf(e.Out, "%s → %s: %s → %s\n", old, newID, target, newRel)

	// 고칠 참조 문서
	type refDoc struct {
		d    *wiki.Doc
		text string
	}
	var refDocs []refDoc
	var blocked []string
	for _, id := range splitList(*refsOpt) {
		d := w.Resolve(id, r.Key)
		if d == nil {
			return e.fail(fmt.Errorf(T("--refs %s not found"), id))
		}
		text, err := w.ReadDoc(d)
		if err != nil {
			return e.fail(err)
		}
		nt := rewriteRefs(text, d.Scope, scopeKey, old, newID)
		if nt == text {
			fmt.Fprintf(e.Out, T("  %s: no reference to %s\n"), wiki.Ref(d, r.Key), old)
			continue
		}
		if wiki.Finished[d.Status] {
			blocked = append(blocked, wiki.Ref(d, r.Key))
			continue
		}
		refDocs = append(refDocs, refDoc{d, nt})
	}
	if *dry {
		for _, rd := range refDocs {
			fmt.Fprintf(e.Out, T("  fixed references: %s\n"), wiki.Ref(rd.d, r.Key))
		}
		return ExitOK
	}

	b, err := store.ReadFile(abs)
	if err != nil {
		return e.fail(err)
	}
	text := wiki.NormalizeNewlines(string(b))
	meta, _ := wiki.ParseFrontMatter(text)
	status := meta.Get("status")
	ups := []wiki.Update{{Key: "id", Value: newID}}
	idChange := wiki.FieldChange{Key: "id", Old: old, New: newID, HadOld: true}
	var hist *wiki.History
	if wiki.Finished[status] {
		// 번호만 바뀌고 뜻은 같다: 표기 수정으로 새 ID 이력에 남기고 사용자에게 알린다 (ADR-0006)
		hist, err = w.LoadHistory(&wiki.Doc{ID: newID, Scope: scopeKey})
		if err != nil {
			return e.fail(err)
		}
		n := 1
		if last := hist.Last(); last != nil {
			n = last.N + 1
		}
		ups = append(ups, wiki.Update{Key: "revision", Value: strconv.Itoa(n)})
	}
	text, err = wiki.SetFields(text, ups)
	if err != nil {
		return e.fail(fmt.Errorf("%s: %v", target, err))
	}
	// 이 문서만 쓰는 `<옛ID>-*` 이미지는 새 ID로 이름을 바꾸고 참조를 고친다 (SPEC-doc-images).
	var moves [][2]string
	{
		// 번호가 겹친 문서는 위키가 하나만 읽으므로 파일 내용에서 직접 찾는다.
		_, body := wiki.ParseFrontMatter(text)
		users := w.ImageUsers()
		seen := map[string]bool{}
		for _, im := range wiki.ImageRefs(body, target, 0) {
			base := path.Base(im.Path)
			if im.Path == "" || seen[im.Path] || !strings.HasPrefix(base, old+"-") {
				continue
			}
			shared := false
			for _, u := range users[im.Path] {
				shared = shared || u.Path != target
			}
			if shared {
				continue
			}
			seen[im.Path] = true
			to := path.Join(path.Dir(im.Path), newID+base[len(old):])
			if _, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(to))); err == nil {
				fmt.Fprintf(e.Out, T("  image %s kept its name: %s already exists\n"), im.Path, to)
				continue
			}
			nt := path.Join(path.Dir(im.Target), newID+path.Base(im.Target)[len(old):])
			text = strings.ReplaceAll(text, "]("+im.Target+")", "]("+nt+")")
			text = strings.ReplaceAll(text, "]("+im.Target+" ", "]("+nt+" ")
			moves = append(moves, [2]string{im.Path, to})
		}
	}
	newAbs := filepath.Join(r.Root, filepath.FromSlash(newRel))
	if newAbs != abs {
		if _, err := os.Stat(newAbs); err == nil {
			return e.fail(fmt.Errorf(T("%s already exists"), newRel))
		}
	}
	// 한 묶음으로 바꾼다: 중간에 실패하면 앞서 바꾼 것을 되돌린다.
	tx := newFileTxn(r.Root)
	if err := tx.write(abs, []byte(text)); err != nil {
		return tx.fail(e, err)
	}
	if newAbs != abs {
		if err := tx.rename(abs, newAbs); err != nil {
			return tx.fail(e, err)
		}
	}
	for _, m := range moves {
		if err := tx.rename(filepath.Join(r.Root, filepath.FromSlash(m[0])), filepath.Join(r.Root, filepath.FromSlash(m[1]))); err != nil {
			return tx.fail(e, err)
		}
	}
	var histN int
	if hist != nil {
		ent := &wiki.Entry{Date: wiki.Today(), Kind: wiki.KindTypo, Actor: "AI", State: wiki.StatePending,
			Note:   fmt.Sprintf(C("number clash: two %s, renumbered to %s"), old, newID),
			Fields: []wiki.FieldChange{idChange}, Hash: wiki.Hash(text)}
		if err := tx.touch(hist.Path); err != nil {
			return tx.fail(e, err)
		}
		if err := hist.Append(ent); err != nil {
			return tx.fail(e, err)
		}
		histN = ent.N
	}
	for _, rd := range refDocs {
		if err := tx.write(filepath.Join(r.Root, filepath.FromSlash(rd.d.Path)), []byte(rd.text)); err != nil {
			return tx.fail(e, err)
		}
	}
	// 다 바꾼 뒤에 알린다: 되돌린 일을 바뀌었다고 말하지 않게
	for _, m := range moves {
		fmt.Fprintf(e.Out, T("  image renamed: %s → %s\n"), m[0], m[1])
	}
	if hist != nil {
		fmt.Fprintf(e.Out, T("  finished document, so recorded as history %d (wording) · tell the user\n"), histN)
	}
	for _, rd := range refDocs {
		fmt.Fprintf(e.Out, T("  fixed references: %s\n"), wiki.Ref(rd.d, r.Key))
	}
	for _, id := range blocked {
		fmt.Fprintf(e.Out, T("  %s is a finished document: llmw fix %s \"[[%s]]\" \"[[%s]]\" --note \"resolve number clash\"\n"), id, id, old, newID)
	}
	if *refsOpt == "" {
		// 어느 쪽을 뜻했는지 llmw가 알 수 없으므로 후보만 보여준다
		w2, err := wiki.Load(r.Root)
		if err == nil {
			if d := w2.Resolve(old, scopeKey); d != nil {
				var refs []string
				for _, b := range w2.Backlinks(d) {
					refs = append(refs, wiki.Ref(b, r.Key))
				}
				if len(refs) > 0 {
					fmt.Fprintf(e.Out, T("  documents that point to %s: %s\n  if any of them meant %s, fix the reference in that document\n"),
						old, strings.Join(refs, ", "), newID)
				}
			}
		}
	}
	return e.reindex(r.Root)
}
