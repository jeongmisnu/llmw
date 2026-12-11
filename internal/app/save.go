package app

// save: check → index → 저장 기록 (git 없이, 어떤 원격에도 보내지 않는다).
// 저장 형식은 internal/store. sync는 옛 이름.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "save", usage: "save [-m message]",
		summary: "save the wiki: check → index → record the changed documents in llmw's own save history (no git, nothing leaves this computer)", v1: true, run: cmdSave})
	register(command{name: "sync", usage: "sync [-m message]",
		summary: "old name of save", v1: true, run: cmdSave})
	register(command{name: "diff", usage: "diff [<ID|path>] [--save N]",
		summary: "what changed since the last save (or in save N)", v1: true, run: cmdDiff})
	register(command{name: "restore", usage: "restore <ID|path> [--save N] [--approved \"user's words\"] [--note reason]",
		summary: "bring a document back as it was in a save (default: the last save)", v1: true, run: cmdRestore})
}

// blockingWarnings are phrases from wiki warnings (translated like the warnings themselves).
var blockingWarnings = []string{"points to a missing ID", "missing required fields", "duplicate ID", "change without history", "cannot read the history file"}

// blocking은 save를 멈추는 경고: 기억 자체가 망가지는 것 (ADR-0005 원칙 3의 예외).
func blocking(warn string) bool {
	for _, k := range blockingWarnings {
		if strings.Contains(warn, T(k)) {
			return true
		}
	}
	return false
}

// openStore는 위키의 저장 기록을 연다. 위키가 llmw 소스 안에 있으면 거부한다.
func openStore(root string) (*store.Store, error) {
	if dir := store.SourceGuard(root); dir != nil {
		return nil, fmt.Errorf(T("refused: the wiki is inside the llmw source folder (%s). Keep your wiki in its own folder so your records never end up in the llmw repository"), dir.Error())
	}
	return store.Open(root)
}

// saveMessage는 바뀐 파일에서 문서 ID와 상태를 모아 만든다.
func saveMessage(w *wiki.Wiki, files []store.File) string {
	added, changed := map[string]bool{}, map[string]bool{}
	other := 0
	for _, f := range files {
		if strings.HasSuffix(f.Path, "INDEX.md") || strings.Contains("/"+f.Path, "/history/") {
			continue // 인덱스와 이력은 본문 변경과 같이 간다
		}
		d := w.DocByPath(f.Path)
		if d == nil {
			other++
			continue
		}
		ref := wiki.Ref(d, wiki.Common)
		if f.Op == store.Added {
			added[ref] = true
		} else {
			changed[ref+"("+d.Status+")"] = true
		}
	}
	var parts []string
	if len(added) > 0 {
		parts = append(parts, T("new ")+strings.Join(wiki.SortedKeys(added), ", "))
	}
	if len(changed) > 0 {
		parts = append(parts, T("changed ")+strings.Join(wiki.SortedKeys(changed), ", "))
	}
	if other > 0 {
		parts = append(parts, fmt.Sprintf(T("other files %d"), other))
	}
	if len(parts) == 0 {
		return "INDEX"
	}
	return strings.Join(parts, "; ")
}

func cmdSave(e *Env) int {
	fs := newFlags(e, "save")
	msg := fs.String("m", "", "save message (automatic when empty)")
	by := fs.String("by", "AI", "who saves (AI | user)")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := openStore(r.Root)
	if err != nil {
		return e.fail(err)
	}
	warns := append(append([]string{}, w.Warnings...), w.HistoryWarnings()...)
	var stop []string
	for _, x := range warns {
		if blocking(x) {
			stop = append(stop, x)
		}
	}
	if len(stop) > 0 {
		fmt.Fprintf(e.Err, T("stopped: %d error(s) (fix them, then save again)\n"), len(stop))
		for _, x := range stop {
			fmt.Fprintln(e.Err, "  "+x)
		}
		return ExitFail
	}
	if n := len(warns); n > 0 {
		fmt.Fprintf(e.Out, T("%d warning(s) (continuing) — llmw check\n"), n)
	}
	if err := w.WriteIndexes(); err != nil {
		return e.fail(err)
	}
	files, err := st.Changes()
	if err != nil {
		return e.fail(err)
	}
	if len(files) == 0 {
		fmt.Fprintln(e.Out, T("save: nothing changed"))
		return ExitOK
	}
	w2, err := wiki.Load(r.Root) // INDEX를 다시 쓴 뒤의 문서 경로
	if err != nil {
		return e.fail(err)
	}
	m := *msg
	if m == "" {
		m = saveMessage(w2, files)
	}
	sv, err := st.Commit(files, store.Save{By: *by, Message: m}, nil)
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("save %d: %s (%d file(s))\n"), sv.N, sv.Message, len(sv.Files))
	return ExitOK
}

// pathArg는 ID나 경로를 위키 기준 경로로 바꾼다. 문서가 지금 없어도 경로면 받는다.
func pathArg(e *Env, w *wiki.Wiki, key, arg string) (string, *wiki.Doc) {
	if d := w.Resolve(arg, key); d != nil {
		return d.Path, d
	}
	p := filepath.ToSlash(filepath.Clean(arg))
	if filepath.IsAbs(arg) {
		if rel, err := filepath.Rel(w.Root, arg); err == nil {
			p = filepath.ToSlash(rel)
		}
	}
	return p, w.DocByPath(p)
}

func cmdDiff(e *Env) int {
	fs := newFlags(e, "diff")
	saveN := fs.Int("save", 0, "show what save N changed")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) > 1 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("diff").usage))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := openStore(r.Root)
	if err != nil {
		return e.fail(err)
	}
	var files []store.File
	var before map[string]string
	read := func(f store.File) (string, error) { // 바뀐 뒤 내용
		if f.Op == store.Deleted {
			return "", nil
		}
		if *saveN > 0 {
			b, err := st.Read(f.Hash)
			return string(b), err
		}
		b, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(f.Path)))
		return string(b), err
	}
	if *saveN > 0 {
		sv := st.Get(*saveN)
		if sv == nil {
			return e.fail(fmt.Errorf(T("no save %d"), *saveN))
		}
		files, before = sv.Files, st.Before(*saveN)
		fmt.Fprintf(e.Out, T("save %d · %s · %s · %s\n"), sv.N, sv.Date, sv.By, sv.Message)
	} else {
		if files, err = st.Changes(); err != nil {
			return e.fail(err)
		}
		before = st.Tree(0)
	}
	only := ""
	if len(args) == 1 {
		only, _ = pathArg(e, w, r.Key, args[0])
	}
	shown := 0
	for _, f := range files {
		if only != "" && f.Path != only {
			continue
		}
		if only == "" && strings.HasSuffix(f.Path, "INDEX.md") {
			continue
		}
		old := ""
		if h, ok := before[f.Path]; ok {
			b, err := st.Read(h)
			if err != nil {
				return e.fail(err)
			}
			old = string(b)
		}
		cur, err := read(f)
		if err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, "%s %s\n", f.Op, f.Path)
		fmt.Fprint(e.Out, store.LineDiff(old, cur, 2))
		shown++
	}
	if shown == 0 {
		fmt.Fprintln(e.Out, T("no changes"))
	}
	return ExitOK
}

func cmdRestore(e *Env) int {
	fs := newFlags(e, "restore")
	saveN := fs.Int("save", 0, "save number (default: the last save)")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("restore").usage))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := openStore(r.Root)
	if err != nil {
		return e.fail(err)
	}
	if st.Last() == nil {
		return e.fail(errors.New(T("nothing saved yet (llmw save)")))
	}
	n := *saveN
	if n <= 0 {
		n = st.Last().N
	}
	if st.Get(n) == nil {
		return e.fail(fmt.Errorf(T("no save %d"), n))
	}
	p, d := pathArg(e, w, r.Key, args[0])
	h, ok := st.Tree(n)[p]
	if !ok {
		return e.fail(fmt.Errorf(T("%s is not in save %d"), args[0], n))
	}
	b, err := st.Read(h)
	if err != nil {
		return e.fail(err)
	}
	want := wiki.NormalizeNewlines(string(b))
	if d == nil { // 지금 없는 파일: 그대로 되살린다
		full := filepath.Join(r.Root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return e.fail(err)
		}
		if err := os.WriteFile(full, []byte(want), 0o644); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, T("%s: restored from save %d\n"), p, n)
		return e.reindex(r.Root)
	}
	cur, err := w.ReadDoc(d)
	if err != nil {
		return e.fail(err)
	}
	if cur == want {
		fmt.Fprintf(e.Out, T("%s: already as in save %d\n"), wiki.Ref(d, r.Key), n)
		return ExitOK
	}
	if *o.note == "" {
		*o.note = T("restored from save ") + strconv.Itoa(n)
	}
	// 끝맺은 문서는 ADR-0006대로 허락과 이력이 필요하다 (apply가 맡는다).
	c := change{old: cur, new_: want, hasText: true}
	if wiki.Finished[d.Status] {
		c.kind = wiki.KindRevert
	}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, T("%s: restored from save %d%s\n"), wiki.Ref(d, r.Key), n, tag)
	return e.reindex(r.Root)
}
