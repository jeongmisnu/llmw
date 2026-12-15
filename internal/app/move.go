package app

// move: 문서를 다른 범위(프로젝트 또는 common)로 옮긴다.
//   llmw move <ID> --to <key|common> --approved "user's words" [--id NEWID] [--note reason] [--dry-run]
// 파일을 손으로 옮기면 [[ID]]·키:ID 참조가 깨지거나 엉뚱한 문서를 가리킨다. move는
//   - 대상 범위에 같은 ID가 있으면 다음 번호를 주고 (SPEC·PLAN은 --id로 새 이름),
//   - 위키 전체에서 그 문서를 가리키던 참조와 옮긴 문서 안의 참조를 새 범위 기준으로 고치고,
//   - 수정 이력 파일을 함께 옮겨 이어 쓰고, INDEX를 다시 만든다.
// 옮기기는 기존 문서를 바꾸는 일이라 사용자 허락(--approved)이 있어야 한다.

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "move", usage: "move <ID> --to <key|common> --approved \"user's words\" [--id new ID] [--note reason] [--dry-run]",
		summary: "move a document to another project or common (fixes references and history)", v1: true, run: cmdMove})
}

var (
	anyLinkRE  = regexp.MustCompile(`\[\[([^\[\]\n]+)\]\]`)
	refTokenRE = regexp.MustCompile(`[\p{L}\p{N}_.:-]+`)
)

// remapRefs는 본문 [[링크]]와 머리말 관계 필드에서 m의 키를 값으로 한 번에 바꾼다 (연쇄 치환 없음).
func remapRefs(text string, m map[string]string) string {
	if len(m) == 0 {
		return text
	}
	head, rest := "", text
	if strings.HasPrefix(text, "---") {
		if end := strings.Index(text[3:], "\n---"); end >= 0 {
			head, rest = text[:end+3], text[end+3:]
		}
	}
	if head != "" {
		lines := strings.Split(head, "\n")
		for i, line := range lines {
			k, v, ok := strings.Cut(line, ":")
			if !ok || !isRelation(strings.TrimSpace(k)) {
				continue
			}
			lines[i] = k + ":" + refTokenRE.ReplaceAllStringFunc(v, func(tok string) string {
				if n, ok := m[tok]; ok {
					return n
				}
				return tok
			})
		}
		head = strings.Join(lines, "\n")
	}
	rest = anyLinkRE.ReplaceAllStringFunc(rest, func(s string) string {
		if n, ok := m[s[2:len(s)-2]]; ok {
			return "[[" + n + "]]"
		}
		return s
	})
	return head + rest
}

// refFrom은 here 범위의 문서가 scope:id를 가리킬 때 쓰는 표기.
func refFrom(here, scope, id string) string {
	if here == scope {
		return id
	}
	return scope + ":" + id
}

// moveTargetID는 대상 범위에서 쓸 ID. 비어 있으면 그대로, 차 있으면 다음 번호.
func moveTargetID(w *wiki.Wiki, root, to, old, folder, want string) (string, error) {
	prefix, _, _ := strings.Cut(old, "-")
	k, numbered := kindByPrefix(old)
	toDir := wiki.ScopeDir(root, to)
	taken := func(id string) bool {
		if w.Scope(to).Doc(id) != nil {
			return true
		}
		files, _ := sameIDFiles(root, toDir, folder, id)
		return len(files) > 0
	}
	if want != "" {
		if !strings.HasPrefix(want, prefix+"-") {
			return "", fmt.Errorf(T("--id %s: must keep the kind prefix %s-"), want, prefix)
		}
		if taken(want) {
			return "", fmt.Errorf(T("%s already exists in %s"), want, to)
		}
		return want, nil
	}
	if !taken(old) {
		return old, nil
	}
	if !numbered {
		return "", fmt.Errorf(T("%s already exists in %s. Choose a new ID with --id (e.g. --id %s-2)"), old, to, old)
	}
	if k.Mode == "date" {
		stem := old[:len(old)-3]
		for n := 1; ; n++ {
			if id := fmt.Sprintf("%s-%02d", stem, n); !taken(id) {
				return id, nil
			}
		}
	}
	id, err := wiki.NextID(toDir, k, "")
	if err != nil {
		return "", err
	}
	for taken(id) { // 보관(archive) 폴더 등 다른 폴더에 같은 번호가 있을 때
		n, _ := strconv.Atoi(strings.TrimPrefix(id, prefix+"-"))
		id = fmt.Sprintf("%s-%04d", prefix, n+1)
	}
	return id, nil
}

// imageMove는 옮긴 문서가 쓰는 이미지 하나: 대상 범위 assets/로 옮기거나(이 문서만 쓰면) 복사한다.
type imageMove struct {
	from, to string // 위키 루트 기준
	copy     bool
}

type movePlan struct {
	d                *wiki.Doc
	from, to         string
	newID            string
	oldRel, newRel   string
	text             string               // 옮긴 문서의 새 내용
	refs             map[*wiki.Doc]string // 참조를 고친 다른 문서 → 새 내용
	histFrom, histTo string               // 이력 파일 (위키 루트 기준), 없으면 ""
	images           []imageMove          // 함께 옮기거나 복사할 이미지
}

func planMove(w *wiki.Wiki, root string, d *wiki.Doc, to, want string) (*movePlan, error) {
	p := &movePlan{d: d, from: d.Scope, to: to, oldRel: d.Path, refs: map[*wiki.Doc]string{}}
	var err error
	if p.newID, err = moveTargetID(w, root, to, d.ID, d.Folder, want); err != nil {
		return nil, err
	}
	// 새 파일 이름: ID로 시작하면 ID 부분만, 이름형(SPEC·PLAN)은 이름 부분을 바꾼다
	base := filepath.Base(d.Path)
	newBase := base
	if p.newID != d.ID {
		prefix, oldName, _ := strings.Cut(d.ID, "-")
		_, newName, _ := strings.Cut(p.newID, "-")
		switch {
		case strings.HasPrefix(base, d.ID):
			newBase = p.newID + base[len(d.ID):]
		case base == oldName+".md":
			newBase = newName + ".md"
		default:
			newBase = strings.ToLower(prefix) + "-" + newName + ".md"
		}
	}
	p.newRel = relTo(root, filepath.Join(wiki.ScopeDir(root, to), d.Folder, newBase))
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p.newRel))); err == nil {
		return nil, fmt.Errorf(T("%s already exists"), p.newRel)
	}

	// 다른 문서의 참조: 그 문서 범위에서 풀면 옮길 문서가 되는 표기를 새 표기로
	for _, s := range w.Scopes {
		for _, x := range s.Docs {
			if x == d {
				continue
			}
			m := map[string]string{}
			for _, l := range x.Links {
				if w.Resolve(l, x.Scope) == d {
					if n := refFrom(x.Scope, to, p.newID); n != l {
						m[l] = n
					}
				} else if x.Scope == to && to != wiki.Common && l == p.newID {
					// 대상 범위에서 공용 문서를 맨 ID로 가리키던 곳: 옮긴 문서에 가려지지 않게 common:을 붙인다
					if hit := w.Resolve(l, x.Scope); hit != nil && hit.Scope == wiki.Common {
						m[l] = wiki.Common + ":" + l
					}
				}
			}
			if len(m) == 0 {
				continue
			}
			text, err := w.ReadDoc(x)
			if err != nil {
				return nil, err
			}
			if nt := remapRefs(text, m); nt != text {
				p.refs[x] = nt
			}
		}
	}

	// 옮긴 문서 안의 참조: 옛 범위에서 풀던 대상을 새 범위에서도 같은 대상으로
	text, err := w.ReadDoc(d)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, l := range d.Links {
		hit := w.Resolve(l, d.Scope)
		if hit == nil {
			continue
		}
		var n string
		switch {
		case hit == d:
			n = p.newID
		case !strings.Contains(l, ":") && l != p.newID && w.Resolve(l, to) == hit:
			n = l
		default:
			n = refFrom(to, hit.Scope, hit.ID)
		}
		if n != l {
			m[l] = n
		}
	}
	text = remapRefs(text, m)
	if text, err = p.planImages(w, root, text); err != nil {
		return nil, err
	}
	if p.newID != d.ID {
		if text, err = wiki.SetFields(text, []wiki.Update{{Key: "id", Value: p.newID}}); err != nil {
			return nil, fmt.Errorf("%s: %v", d.Path, err)
		}
	}
	p.text = text

	hf := w.HistoryPath(d)
	if _, err := os.Stat(hf); err == nil {
		p.histFrom = relTo(root, hf)
	}
	ht := w.HistoryPath(&wiki.Doc{ID: p.newID, Scope: to})
	if _, err := os.Stat(ht); err == nil {
		return nil, fmt.Errorf(T("%s already exists"), relTo(root, ht))
	}
	if p.histFrom != "" || wiki.Finished[d.Status] {
		p.histTo = relTo(root, ht)
	}
	return p, nil
}

// planImages는 옮긴 문서의 이미지를 정한다 (SPEC-doc-images). 옛 범위 assets/의 이미지는 대상 범위
// assets/로 가져가고(다른 문서도 쓰면 복사, ID가 바뀌면 `<새ID>-*`로), 다른 곳의 이미지는 그대로 두고
// 새 위치에서 풀리도록 상대 경로만 고친다.
func (p *movePlan) planImages(w *wiki.Wiki, root, text string) (string, error) {
	_, body := wiki.ParseFrontMatter(text)
	users := w.ImageUsers()
	srcAssets := relTo(root, filepath.Join(wiki.ScopeDir(root, p.from), wiki.AssetsDir))
	dstAssets := relTo(root, filepath.Join(wiki.ScopeDir(root, p.to), wiki.AssetsDir))
	newDir := path.Dir(p.newRel)
	done := map[string]string{} // 문서에 쓴 대상 → 새 대상
	planned := map[string]bool{}
	for _, im := range wiki.ImageRefs(body, p.oldRel, 0) {
		if im.Path == "" || done[im.Target] != "" {
			continue
		}
		dest := im.Path
		if path.Dir(im.Path) == srcAssets {
			base := path.Base(im.Path)
			if p.newID != p.d.ID && strings.HasPrefix(base, p.d.ID+"-") {
				base = p.newID + base[len(p.d.ID):]
			}
			dest = path.Join(dstAssets, base)
			if !planned[im.Path] {
				planned[im.Path] = true
				shared := false
				for _, u := range users[im.Path] {
					shared = shared || u != p.d
				}
				if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(dest))); err == nil {
					return "", fmt.Errorf(T("image %s already exists in %s. Rename one of them first"), dest, p.to)
				}
				if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(im.Path))); err == nil {
					p.images = append(p.images, imageMove{from: im.Path, to: dest, copy: shared})
				}
			}
		}
		rel, err := filepath.Rel(filepath.FromSlash(newDir), filepath.FromSlash(dest))
		if err != nil {
			return "", err
		}
		if nt := filepath.ToSlash(rel); nt != im.Target {
			done[im.Target] = nt
		}
	}
	for old, nt := range done {
		text = strings.ReplaceAll(text, "]("+old+")", "]("+nt+")")
		text = strings.ReplaceAll(text, "]("+old+" ", "]("+nt+" ")
	}
	return text, nil
}

func relTo(root, abs string) string {
	rel, _ := filepath.Rel(root, abs)
	return filepath.ToSlash(rel)
}

func cmdMove(e *Env) int {
	fs := newFlags(e, "move")
	to := fs.String("to", "", "the project key to move to, or common")
	want := fs.String("id", "", "new ID in the target (default: the same ID, or the next number if it is taken)")
	approved := fs.String("approved", "", "the user's approval, word for word (moving changes an existing document)")
	note := fs.String("note", "", "one-line reason for the move")
	dry := fs.Bool("dry-run", false, "show without changing")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 || *to == "" {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("move").usage))
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	if w.Scope(*to) == nil {
		return e.fail(fmt.Errorf(T("no scope '%s'"), *to))
	}
	if *to == d.Scope {
		return e.fail(fmt.Errorf(T("%s is already in %s"), d.ID, *to))
	}
	p, err := planMove(w, r.Root, d, *to, *want)
	if err != nil {
		return e.fail(err)
	}
	from := d.Scope + ":" + d.ID
	dest := *to + ":" + p.newID
	if p.newID != d.ID && *want == "" {
		fmt.Fprintf(e.Out, T("%s → %s (%s is taken in %s, so the next number)\n"), from, dest, d.ID, *to)
	} else {
		fmt.Fprintf(e.Out, "%s → %s\n", from, dest)
	}
	fmt.Fprintf(e.Out, "  %s → %s\n", p.oldRel, p.newRel)
	if p.histFrom != "" {
		fmt.Fprintf(e.Out, "  %s → %s\n", p.histFrom, p.histTo)
	}
	var refIDs []string
	for x := range p.refs {
		refIDs = append(refIDs, x.Scope+":"+x.ID)
	}
	sort.Strings(refIDs)
	if len(refIDs) > 0 {
		fmt.Fprintf(e.Out, T("  fixed references: %s\n"), strings.Join(refIDs, ", "))
	}
	for _, im := range p.images {
		if im.copy {
			fmt.Fprintf(e.Out, T("  image copied (other documents still use it): %s → %s\n"), im.from, im.to)
		} else {
			fmt.Fprintf(e.Out, T("  image moved: %s → %s\n"), im.from, im.to)
		}
	}
	if *dry {
		return ExitOK
	}
	var grant *grantUse
	if wiki.Finished[d.Status] {
		// 끝맺은 문서 옮기기는 사용자가 직접 준 허락이 있어야 한다 (SPEC-approval-grants)
		if grant, code = needGrant(e, r.Root, d, T("move")); grant == nil {
			return code
		}
		if *approved == "" {
			*approved = "-"
		}
	}
	if *approved == "" {
		fmt.Fprintf(e.Err, T("refused: moving %s changes existing documents and needs the user's approval first.\n")+
			T("Show the user the plan above (llmw move ... --dry-run), then run again with their words in --approved \"...\".\n"), from)
		return ExitNeedsApproval
	}

	reason := fmt.Sprintf(C("moved from %s to %s"), from, dest)
	if *note != "" {
		reason += " — " + *note
	}
	histReason := reason
	if len(p.images) > 0 {
		var ims []string
		for _, im := range p.images {
			ims = append(ims, im.from+" → "+im.to)
		}
		histReason += fmt.Sprintf(C(" (images: %s)"), strings.Join(ims, ", "))
	}
	// 한 묶음으로 바꾼다: 중간에 실패하면(Windows 파일 잠금 등) 앞서 바꾼 것을 되돌려 문서가 두 벌 남지 않게.
	tx := newFileTxn(r.Root)
	for _, im := range p.images {
		src := filepath.Join(r.Root, filepath.FromSlash(im.from))
		dst := filepath.Join(r.Root, filepath.FromSlash(im.to))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return tx.fail(e, err)
		}
		if im.copy {
			b, err := store.ReadFile(src)
			if err == nil {
				err = tx.write(dst, b)
			}
			if err != nil {
				return tx.fail(e, err)
			}
		} else if err := tx.rename(src, dst); err != nil {
			return tx.fail(e, err)
		}
	}
	// 옮긴 문서: 새 자리에 쓰고, 이력이 있거나 끝맺은 문서면 이력을 옮겨 이어 쓴다
	text := p.text
	var hist *wiki.History
	if p.histTo != "" {
		if hist, err = w.LoadHistory(d); err != nil {
			return tx.fail(e, err)
		}
		hist.ID = p.newID
		hist.Path = filepath.Join(r.Root, filepath.FromSlash(p.histTo))
		n := 1
		if last := hist.Last(); last != nil {
			n = last.N + 1
		}
		if text, err = wiki.SetFields(text, []wiki.Update{{Key: "revision", Value: strconv.Itoa(n)}}); err != nil {
			return tx.fail(e, err)
		}
	}
	newAbs := filepath.Join(r.Root, filepath.FromSlash(p.newRel))
	if err := os.MkdirAll(filepath.Dir(newAbs), 0o755); err != nil {
		return tx.fail(e, err)
	}
	if err := tx.write(newAbs, []byte(text)); err != nil {
		return tx.fail(e, err)
	}
	if err := tx.remove(filepath.Join(r.Root, filepath.FromSlash(p.oldRel))); err != nil {
		return tx.fail(e, err)
	}
	if hist != nil {
		ent := &wiki.Entry{Date: wiki.Today(), Kind: wiki.KindMove, Actor: "AI", State: wiki.StateNone,
			Note: histReason, Approved: *approved, Hash: wiki.Hash(text)}
		if grant != nil {
			ent.Grant, ent.Approved = grant.desc, strings.TrimPrefix(*approved, "-")
		}
		if err := tx.touch(hist.Path); err != nil {
			return tx.fail(e, err)
		}
		if err := hist.Append(ent); err != nil {
			return tx.fail(e, err)
		}
		if p.histFrom != "" {
			if err := tx.remove(filepath.Join(r.Root, filepath.FromSlash(p.histFrom))); err != nil {
				return tx.fail(e, err)
			}
		}
	}
	// 참조를 고친 문서: 끝맺은 문서면 뜻은 그대로인 표기 수정으로 이력에 남긴다
	for x, nt := range p.refs {
		docAbs := filepath.Join(r.Root, filepath.FromSlash(x.Path))
		if wiki.Finished[x.Status] {
			h, err := w.LoadHistory(x)
			if err != nil {
				return tx.fail(e, err)
			}
			n := 1
			if last := h.Last(); last != nil {
				n = last.N + 1
			}
			if nt, err = wiki.SetFields(nt, []wiki.Update{{Key: "revision", Value: strconv.Itoa(n)}}); err != nil {
				return tx.fail(e, err)
			}
			if err := tx.write(docAbs, []byte(nt)); err != nil {
				return tx.fail(e, err)
			}
			ent := &wiki.Entry{Date: wiki.Today(), Kind: wiki.KindTypo, Actor: "AI", State: wiki.StateNone,
				Note: fmt.Sprintf(C("reference updated: %s"), reason), Approved: *approved, Hash: wiki.Hash(nt)}
			if err := tx.touch(h.Path); err != nil {
				return tx.fail(e, err)
			}
			if err := h.Append(ent); err != nil {
				return tx.fail(e, err)
			}
			continue
		}
		if err := tx.write(docAbs, []byte(nt)); err != nil {
			return tx.fail(e, err)
		}
	}
	if grant != nil {
		if err := grant.done(); err != nil {
			fmt.Fprintf(e.Err, T("warning: could not update permissions: %v\n"), err)
		}
		recordFinished(e, r.Root, d, wiki.KindMove, grant.desc, "AI", "", reason)
	}
	moved := false
	for _, im := range p.images {
		moved = moved || !im.copy
	}
	if moved {
		// 저장된 이미지를 옮기면 save도 허락을 요구한다 (SPEC-doc-images): 같은 허락을 넘긴다
		fmt.Fprintf(e.Out, T("  moved. Record it with llmw save --approved %s\n"), strconv.Quote(*approved))
	} else {
		fmt.Fprintln(e.Out, T("  moved. Record it with llmw save"))
	}
	return e.reindex(r.Root)
}
