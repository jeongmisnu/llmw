package app

// 쓰기 명령: new set supersede answer fix history revert ack project.
// 출력은 AI가 읽는 비용을 줄이려고 바뀐 것만 한 줄씩 쓴다. 성공하면 INDEX를 다시 만들고, 경고가 있을 때만 개수를 알린다.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// ExitNeedsApproval은 끝맺은 문서를 허락 없이 바꾸려 할 때 (ADR-0006).
const ExitNeedsApproval = 4

func init() {
	register(command{name: "new", usage: "new adr|q|log \"title\" | new spec|plan <name> \"title\"  [--summary line] [--body -|text] [--meta k=v]... [--slug s]",
		summary: "create a document (numbered automatically, --body - reads stdin)", v1: true, run: cmdNew})
	register(command{name: "set", usage: "set <ID> [status] [key=value | key+=value,value]... | set <ID>#<item> <item status> [--approved \"user's words\"] [--note reason]",
		summary: "change status and front matter (--approved for finished documents)", v1: true, run: cmdSet})
	register(command{name: "supersede", usage: "supersede <old ADR> <new ADR> | supersede <ID>#<item> <new ID>[#<item>] [--approved \"user's words\"]",
		summary: "replace an old decision with a new one", v1: true, run: cmdSupersede})
	register(command{name: "answer", usage: "answer <Q-ID> <ADR-ID>", summary: "link the ADR that answers a question", v1: true, run: cmdAnswer})
	register(command{name: "fix", usage: "fix <ID> \"old\" \"new\" --note reason [--approved \"user's words\"]",
		summary: "change body text + history (a wording fix without approval)", v1: true, run: cmdFix})
	register(command{name: "history", usage: "history <ID> [--full] [--record reason [--approved \"user's words\"]]",
		summary: "show the change history, or record a change made by hand", v1: true, run: cmdHistory})
	register(command{name: "revert", usage: "revert <ID> <number> [--approved \"user's words\"]", summary: "undo a change history entry", v1: true, run: cmdRevert})
	register(command{name: "ack", usage: "ack <ID> <number|all>", summary: "the user has seen a wording fix", v1: true, run: cmdAck})
	register(command{name: "project", usage: "project add <key> \"name\" | project list", summary: "manage projects", v1: true, run: cmdProject})
}

// multi는 여러 번 쓸 수 있는 플래그.
type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// changeOpts는 끝맺은 문서 변경에 붙는 공통 플래그.
type changeOpts struct {
	approved, note, by *string
}

func addChangeFlags(fs interface {
	String(string, string, string) *string
}) changeOpts {
	return changeOpts{
		approved: fs.String("approved", "", "the user's approval, word for word (needed to change content or status of a finished document)"),
		note:     fs.String("note", "", "one-line reason for the change"),
		by:       fs.String("by", "AI", "who made the change (AI | user)"),
	}
}

// reindex는 위키를 다시 읽어 INDEX를 쓰고, 경고가 있으면 한 줄로 알린다.
func (e *Env) reindex(root string) int {
	w, err := wiki.Load(root)
	if err != nil {
		return e.fail(err)
	}
	if err := w.WriteIndexes(); err != nil {
		return e.fail(err)
	}
	if n := len(w.Warnings); n > 0 {
		fmt.Fprintf(e.Out, T("%d warning(s) — llmw check\n"), n)
	}
	return ExitOK
}

// ---------- new ----------

func cmdNew(e *Env) int {
	fs := newFlags(e, "new")
	summary := fs.String("summary", "", "one-line summary")
	slug := fs.String("slug", "", "file name suffix (ASCII)")
	body := fs.String("body", "", "body (- reads stdin)")
	var metas multi
	fs.Var(&metas, "meta", "front matter key=value (repeatable)")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) < 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("new").usage))
		return ExitUsage
	}
	k, ok := wiki.Kinds[args[0]]
	if !ok {
		fmt.Fprintf(e.Err, T("kind must be one of adr q spec plan log\n"))
		return ExitUsage
	}
	var name, title string
	if k.Mode == "name" {
		if len(args) != 3 {
			fmt.Fprintf(e.Err, T("usage: llmw new %s <name> \"title\"\n"), k.Name)
			return ExitUsage
		}
		name, title = args[1], args[2]
	} else {
		if len(args) != 2 {
			fmt.Fprintf(e.Err, T("usage: llmw new %s \"title\"\n"), k.Name)
			return ExitUsage
		}
		title = args[1]
	}
	r, _, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	dir := wiki.ScopeDir(r.Root, r.Key)
	id, err := wiki.NextID(dir, k, name)
	if err != nil {
		return e.fail(err)
	}
	tmpl, err := wiki.Template(r.Root, k.Name)
	if err != nil {
		return e.fail(fmt.Errorf(T("no template: %v"), err))
	}
	file := id + ".md"
	switch {
	case k.Mode == "name":
		file = name + ".md"
	case *slug != "":
		file = id + "-" + *slug + ".md"
	}
	target := filepath.Join(dir, k.Folder, file)
	if _, err := os.Stat(target); err == nil {
		return e.fail(fmt.Errorf(T("already exists: %s"), target))
	}
	ups := []wiki.Update{{Key: "id", Value: id}, {Key: "title", Value: title}}
	tm, _ := wiki.ParseFrontMatter(tmpl)
	for _, key := range []string{"date", "updated"} {
		if tm.Has(key) {
			ups = append(ups, wiki.Update{Key: key, Value: wiki.Today()})
		}
	}
	if *summary != "" {
		ups = append(ups, wiki.Update{Key: "summary", Value: *summary})
	}
	for _, m := range metas {
		key, val, ok := strings.Cut(m, "=")
		if !ok || key == "id" {
			fmt.Fprintf(e.Err, T("--meta takes key=value (not id): %q\n"), m)
			return ExitUsage
		}
		if wiki.ListFields[key] {
			val = wiki.AddToList("[]", splitList(val)...)
		}
		ups = append(ups, wiki.Update{Key: key, Value: val})
	}
	text, err := wiki.SetFields(tmpl, ups)
	if err != nil {
		return e.fail(err)
	}
	var missing []string
	if *body != "" {
		b := *body
		if b == "-" {
			raw, err := io.ReadAll(os.Stdin)
			if err != nil {
				return e.fail(err)
			}
			b = string(raw)
		}
		b = wiki.NormalizeNewlines(b)
		if text, err = wiki.ReplaceBody(text, b); err != nil {
			return e.fail(err)
		}
		have := map[string]bool{}
		for _, h := range wiki.Headings(b) {
			have[h] = true
		}
		for _, h := range wiki.TemplateSections(tmpl) {
			if !have[h] {
				missing = append(missing, h)
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return e.fail(err)
	}
	if err := store.Inside(r.Root, target); err != nil {
		return e.fail(err)
	}
	if err := store.CreateFile(target, []byte(text), 0o644); err != nil {
		if errors.Is(err, os.ErrExist) { // 잠금 없는 옛 llmw가 같은 번호를 먼저 만들었다
			return e.fail(fmt.Errorf(T("already exists: %s"), target))
		}
		return e.fail(err)
	}
	rel, _ := filepath.Rel(r.Root, target)
	ref := id
	if r.Key != wiki.Common {
		ref = r.Key + ":" + id
	}
	fmt.Fprintf(e.Out, "+ %s %s\n", ref, filepath.ToSlash(rel))
	if *summary == "" {
		fmt.Fprintf(e.Out, T("  summary is empty → llmw set %s summary=\"one line\"\n"), id)
	}
	if *body == "" {
		fmt.Fprintf(e.Out, T("  body is still the template → fill the file or create it again with --body (sections: llmw guide %s)\n"), k.Name)
	} else if len(missing) > 0 {
		fmt.Fprintf(e.Out, T("  missing template sections: %s\n"), strings.Join(missing, ", "))
	}
	return e.reindex(r.Root)
}

func splitList(v string) []string {
	var out []string
	for _, s := range strings.Split(strings.Trim(v, "[]"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ---------- 공통 변경 ----------

// change는 문서 하나에 대한 머리말·본문 변경 요청.
type change struct {
	fields    []wiki.FieldChange
	relAdd    bool // 모든 필드 변경이 관계 필드에 ID를 더하는 것뿐 (뜻이 안 바뀜)
	old, new_ string
	hasText   bool
	target    int // revert 대상
	kind      string
	typoLike  bool   // 허락 없이 해도 되는 변경 (표기 수정 되돌림)
	before    string // 있으면 이 해시를 바꾸기 전 스냅샷으로 쓴다 (손으로 고친 뒤 --record: 마지막 저장 판)
	noBefore  bool   // 바꾸기 전 판을 알 수 없다 (저장된 적 없는 문서를 손으로 고침)
}

// apply는 ADR-0006 규칙대로 변경을 적용하고 필요하면 이력을 남긴다. 돌려주는 문자열은 이력 꼬리표.
func apply(e *Env, w *wiki.Wiki, d *wiki.Doc, c change, o changeOpts) (string, int) {
	text, err := w.ReadDoc(d)
	if err != nil {
		return "", e.fail(err)
	}
	newStatus := d.Status
	for _, f := range c.fields {
		if f.Key == "status" {
			newStatus = f.New
		}
	}
	if !c.hasText && c.kind == "" {
		same := true
		for _, f := range c.fields {
			same = same && f.HadOld && f.Old == f.New
		}
		if same {
			return T(" (nothing changed)"), ExitOK
		}
	}
	finished := wiki.Finished[d.Status]
	// 본문 변경은 문서가 아니라 고치는 글이 속한 항목의 상태로 허락을 따진다 (SPEC-item-status, ADR-0031).
	// 사전에 이 문서의 항목 상태가 없으면 지금처럼 문서 status로 따진다.
	guarded := finished // 사용자 허락이 있어야 하는지
	if c.hasText && c.kind == "" && !c.typoLike {
		if f, ok := textFinished(w, d, text, c.old); ok {
			guarded = f
		}
	}
	logged := finished || guarded // 이력에 남기는지 (끝맺은 문서는 이력 해시를 맞춰야 한다)
	kind, state := "", wiki.StateNone
	switch {
	case c.kind != "":
		kind = c.kind
	case logged && c.hasText:
		kind = wiki.KindEdit
	case finished && c.relAdd:
		kind = wiki.KindTypo
	case finished && newStatus != d.Status:
		kind = wiki.KindStatus
	case finished:
		kind = wiki.KindEdit
	case wiki.Finished[newStatus]:
		kind = wiki.KindFinish
	}
	if guarded && kind == wiki.KindEdit && c.hasText && smallEdit(c.old, c.new_) && !hasGrant(w.Root, d) {
		kind = wiki.KindTypo // 허락 없는 아주 작은 본문 변경만 표기 수정(보류)으로 받는다 (SPEC-approval-grants)
	}
	// 끝맺은 문서의 뜻이 바뀌는 변경은 사용자가 직접 준 허락이 있어야 한다. --approved 글은 허락이 아니다.
	var grant *grantUse
	needs := finished
	if c.hasText && c.kind == "" && !c.typoLike {
		needs = guarded // 끝맺은 문서 안 제안 항목은 허락 없이, 제안 문서 안 확정 항목은 허락을 받아 고친다
	}
	if needs && kind != wiki.KindTypo && !c.typoLike {
		what := map[string]string{wiki.KindStatus: T("status change"), wiki.KindEdit: T("content change"), wiki.KindRevert: T("revert")}[kind]
		if what == "" {
			what = T("change")
		}
		var code int
		if grant, code = needGrant(e, w.Root, d, what); grant == nil {
			return "", code
		}
	}
	if (kind == wiki.KindTypo || c.typoLike) && grant == nil {
		state = wiki.StatePending
	}
	origText := text

	if c.hasText {
		body := text
		if n := strings.Count(body, c.old); n != 1 {
			return "", e.fail(fmt.Errorf(T("%s: the text to replace appears %d times (it must appear exactly once). Add surrounding text to tell them apart"), d.ID, n))
		}
		text = strings.Replace(text, c.old, c.new_, 1)
	}
	var ups []wiki.Update
	explicitUpdated := false
	for _, f := range c.fields {
		ups = append(ups, wiki.Update{Key: f.Key, Value: f.New})
		explicitUpdated = explicitUpdated || f.Key == "updated"
	}
	if _, ok := wiki.RawField(text, "updated"); ok && !explicitUpdated {
		ups = append(ups, wiki.Update{Key: "updated", Value: wiki.Today()})
	}
	var h *wiki.History
	if kind != "" {
		if h, err = w.LoadHistory(d); err != nil {
			return "", e.fail(err)
		}
		n := 1
		if last := h.Last(); last != nil {
			n = last.N + 1
		}
		ups = append(ups, wiki.Update{Key: "revision", Value: strconv.Itoa(n)})
	}
	if len(ups) > 0 {
		if text, err = wiki.SetFields(text, ups); err != nil {
			return "", e.fail(fmt.Errorf("%s: %v", d.Path, err))
		}
	}
	if err := w.WriteDoc(d, text); err != nil {
		return "", e.fail(err)
	}
	if h == nil {
		return "", ExitOK
	}
	ent := &wiki.Entry{Date: wiki.Today(), Kind: kind, Actor: *o.by, State: state, Note: *o.note,
		Approved: *o.approved, Fields: c.fields, Old: c.old, New: c.new_, HasText: c.hasText,
		Target: c.target, Hash: wiki.Hash(text)}
	if finished || grant != nil {
		switch {
		case c.before != "":
			ent.Before = c.before
		case !c.noBefore:
			ent.Before = snapshotDoc(w.Root, origText) // 되돌림용: 바꾸기 전 문서 전체
		}
		if grant != nil {
			ent.Grant = grant.desc
		}
	}
	if err := h.Append(ent); err != nil {
		return "", e.fail(err)
	}
	if (finished && needs) || grant != nil {
		if err := grant.done(); err != nil {
			fmt.Fprintf(e.Err, T("warning: could not update permissions: %v\n"), err)
		}
		g := ""
		if grant != nil {
			g = grant.desc
		}
		recordFinished(e, w.Root, d, kind, g, *o.by, ent.Before, fmt.Sprintf("history %d", ent.N))
	}
	tag := fmt.Sprintf(T(" · history %d(%s)"), ent.N, T(kind))
	if state == wiki.StatePending {
		tag += T(" · tell the user")
	}
	return tag, ExitOK
}

func fieldChange(text, key, val string) wiki.FieldChange {
	old, had := wiki.RawField(text, key)
	return wiki.FieldChange{Key: key, Old: old, New: val, HadOld: had}
}

// fieldIndex는 fs에서 key를 바꾸는 항목의 자리. 없으면 -1.
func fieldIndex(fs []wiki.FieldChange, key string) int {
	for i, f := range fs {
		if f.Key == key {
			return i
		}
	}
	return -1
}

// putField는 같은 키를 바꾸는 항목이 이미 있으면 새 값만 바꾸고 (옛 값은 처음 것), 없으면 더한다.
func putField(fs []wiki.FieldChange, f wiki.FieldChange) []wiki.FieldChange {
	if i := fieldIndex(fs, f.Key); i >= 0 {
		fs[i].New = f.New
		return fs
	}
	return append(fs, f)
}

func describe(fs []wiki.FieldChange) string {
	var parts []string
	for _, f := range fs {
		old := f.Old
		if !f.HadOld {
			old = "-"
		}
		parts = append(parts, fmt.Sprintf("%s %s→%s", f.Key, old, f.New))
	}
	return strings.Join(parts, ", ")
}

// docArg는 위키를 열고 ID 하나를 찾는다.
func (e *Env) docArg(id string) (*locate.Result, *wiki.Wiki, *wiki.Doc, int) {
	r, w, err := e.open()
	if err != nil {
		return nil, nil, nil, e.fail(err)
	}
	d := w.Resolve(id, r.Key)
	if d == nil {
		return nil, nil, nil, e.fail(fmt.Errorf(T("%s not found (scope: %s). Search with llmw find"), id, r.Key))
	}
	return r, w, d, ExitOK
}

// ---------- set ----------

func cmdSet(e *Env) int {
	fs := newFlags(e, "set")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) < 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("set").usage))
		return ExitUsage
	}
	if docID, ref := splitAddr(args[0]); ref != "" {
		// 항목 하나의 상태 (SPEC-item-status): llmw set SPEC-x#i3 confirmed
		if len(args) != 2 {
			fmt.Fprintln(e.Err, T("usage: llmw set <ID>#<heading or item ID> <proposed|confirmed|superseded|deprecated>"))
			return ExitUsage
		}
		_, w, d, code := e.docArg(docID)
		if d == nil {
			return code
		}
		if args[1] == "superseded" {
			return e.fail(errors.New(T("use llmw supersede <ID>#<item> <new ID>[#<item>] to say what replaces it")))
		}
		out, code := setItem(e, w, d, ref, itemChange{state: args[1]}, o)
		if code != ExitOK {
			return code
		}
		fmt.Fprintln(e.Out, out)
		return ExitOK
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	text, err := w.ReadDoc(d)
	if err != nil {
		return e.fail(err)
	}
	var c change
	c.relAdd = true
	for _, a := range args[1:] {
		if key, val, ok := strings.Cut(a, "+="); ok && !strings.Contains(key, "=") {
			if !wiki.ListFields[key] {
				return e.fail(fmt.Errorf(T("+= works only on list fields (%s)"), strings.Join(wiki.SortedKeys(wiki.ListFields), ", ")))
			}
			raw, _ := wiki.RawField(text, key)
			if i := fieldIndex(c.fields, key); i >= 0 {
				raw = c.fields[i].New // 같은 키를 앞에서 이미 바꿨으면 그 값에 더한다 (related+=a related+=b)
			}
			c.fields = putField(c.fields, fieldChange(text, key, wiki.AddToList(raw, splitList(val)...)))
			continue
		}
		key, val, ok := strings.Cut(a, "=")
		if !ok {
			key, val = "status", a
		}
		switch {
		case key == "id":
			return e.fail(errors.New(T("id cannot be changed")))
		case key == "status" && !wiki.Statuses[val]:
			return e.fail(fmt.Errorf(T("status must be one of %s"), strings.Join(wiki.SortedKeys(wiki.Statuses), " ")))
		case wiki.ListFields[key]:
			val = wiki.AddToList("[]", splitList(val)...)
		}
		if key != wiki.SkillField { // 스킬 지정은 뜻을 바꾸지 않는다 (끝맺은 문서도 표기 수정처럼)
			c.relAdd = false
		}
		c.fields = putField(c.fields, fieldChange(text, key, val))
	}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, "%s: %s%s\n", wiki.Ref(d, r.Key), describe(c.fields), tag)
	return e.reindex(r.Root)
}

// ---------- supersede / answer ----------

func cmdSupersede(e *Env) int {
	fs := newFlags(e, "supersede")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("supersede").usage))
		return ExitUsage
	}
	if docID, ref := splitAddr(args[0]); ref != "" {
		// 항목 하나를 대체 (SPEC-item-status): llmw supersede SPEC-x#i3 SPEC-y#i2
		_, w, d, code := e.docArg(docID)
		if d == nil {
			return code
		}
		by, err := itemAddr(w, d.Scope, args[1])
		if err != nil {
			return e.fail(err)
		}
		out, code := setItem(e, w, d, ref, itemChange{state: "superseded", by: by}, o)
		if code != ExitOK {
			return code
		}
		fmt.Fprintln(e.Out, out)
		return ExitOK
	}
	r, w, old, code := e.docArg(args[0])
	if old == nil {
		return code
	}
	nw := w.Resolve(args[1], r.Key)
	if nw == nil {
		return e.fail(fmt.Errorf(T("%s not found"), args[1]))
	}
	oldText, _ := w.ReadDoc(old)
	newText, _ := w.ReadDoc(nw)
	c1 := change{fields: []wiki.FieldChange{
		fieldChange(oldText, "status", "superseded"),
		fieldChange(oldText, "superseded_by", wiki.Ref(nw, old.Scope)),
	}}
	raw, _ := wiki.RawField(newText, "supersedes")
	c2 := change{relAdd: true, fields: []wiki.FieldChange{
		fieldChange(newText, "supersedes", wiki.AddToList(raw, wiki.Ref(old, nw.Scope)))}}
	tag1, code := apply(e, w, old, c1, o)
	if code != ExitOK {
		return code
	}
	tag2, code := apply(e, w, nw, c2, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, T("%s → superseded%s, replaced by %s%s\n"), wiki.Ref(old, r.Key), tag1, wiki.Ref(nw, r.Key), tag2)
	if nw.Status != "confirmed" {
		fmt.Fprintf(e.Out, T("  note: the status of %s is still %s\n"), wiki.Ref(nw, r.Key), nw.Status)
	}
	return e.reindex(r.Root)
}

func cmdAnswer(e *Env) int {
	fs := newFlags(e, "answer")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("answer").usage))
		return ExitUsage
	}
	r, w, q, code := e.docArg(args[0])
	if q == nil {
		return code
	}
	adr := w.Resolve(args[1], r.Key)
	if adr == nil {
		return e.fail(fmt.Errorf(T("%s not found"), args[1]))
	}
	text, _ := w.ReadDoc(q)
	c := change{fields: []wiki.FieldChange{
		fieldChange(text, "status", "answered"),
		fieldChange(text, "answered_by", wiki.Ref(adr, q.Scope)),
	}}
	tag, code := apply(e, w, q, c, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, "%s → answered by %s%s\n", wiki.Ref(q, r.Key), wiki.Ref(adr, r.Key), tag)
	return e.reindex(r.Root)
}

// ---------- fix ----------

func cmdFix(e *Env) int {
	fs := newFlags(e, "fix")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 3 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("fix").usage))
		return ExitUsage
	}
	if *o.note == "" {
		fmt.Fprintln(e.Err, T("--note reason is required"))
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	if args[1] == "" || args[1] == args[2] {
		return e.fail(errors.New(T("the old text is empty or the same as the new text")))
	}
	c := change{old: args[1], new_: args[2], hasText: true}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	if tag == "" {
		tag = T(" (not a finished document, so fixed without history)")
	}
	fmt.Fprintf(e.Out, T("%s: fixed%s\n"), wiki.Ref(d, r.Key), tag)
	return e.reindex(r.Root)
}

// ---------- history / revert / ack ----------

func cmdHistory(e *Env) int {
	fs := newFlags(e, "history")
	full := fs.Bool("full", false, "the whole history file")
	record := fs.String("record", "", "record a change made outside llmw, with its reason")
	approved := fs.String("approved", "", "the user's approval, word for word")
	by := fs.String("by", "AI", "who made the change")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("history").usage))
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	if *record != "" {
		if !wiki.Finished[d.Status] {
			return e.fail(fmt.Errorf(T("%s is not a finished document, so it keeps no history"), d.ID))
		}
		c := change{kind: wiki.KindEdit} // 손으로 고친 끝맺은 문서: 크기를 알 수 없으니 허락이 있어야 기록한다
		// 이미 바뀐 뒤라 지금 내용은 스냅샷이 못 된다: 마지막 저장 판을 바꾸기 전 판으로 남긴다
		c.noBefore = true
		if st, err := store.Open(w.Root); err == nil {
			if h, ok := st.Tree(0)[d.Path]; ok {
				c.before, c.noBefore = h, false
			}
		}
		tag, code := apply(e, w, d, c, changeOpts{approved: approved, note: record, by: by})
		if code != ExitOK {
			return code
		}
		fmt.Fprintf(e.Out, T("%s: recorded%s\n"), wiki.Ref(d, r.Key), tag)
		return ExitOK
	}
	h, err := w.LoadHistory(d)
	if err != nil {
		return e.fail(err)
	}
	if len(h.Entries) == 0 {
		fmt.Fprintf(e.Out, T("%s: no history\n"), wiki.Ref(d, r.Key))
		return ExitOK
	}
	if *full {
		b, _ := store.ReadFile(h.Path)
		fmt.Fprint(e.Out, string(b))
		return ExitOK
	}
	for _, en := range h.Entries {
		line := fmt.Sprintf("%d %s %s %s", en.N, en.Date, T(en.Kind), en.Actor)
		if en.State != wiki.StateNone {
			line += " [" + T(en.State) + "]"
		}
		if en.Note != "" {
			line += " — " + en.Note
		}
		if len(en.Fields) > 0 {
			line += " (" + describe(en.Fields) + ")"
		}
		if en.Approved != "" {
			line += T(" approved: ") + strconv.Quote(en.Approved)
		}
		fmt.Fprintln(e.Out, line)
	}
	rel, _ := filepath.Rel(w.Root, h.Path)
	fmt.Fprintf(e.Out, T("(diff: %s or --full)\n"), filepath.ToSlash(rel))
	return ExitOK
}

func cmdRevert(e *Env) int {
	fs := newFlags(e, "revert")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("revert").usage))
		return ExitUsage
	}
	n, err := strconv.Atoi(args[1])
	if err != nil {
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	h, err := w.LoadHistory(d)
	if err != nil {
		return e.fail(err)
	}
	en := h.Get(n)
	if en == nil {
		return e.fail(fmt.Errorf(T("%s has no history entry %d"), d.ID, n))
	}
	text, _ := w.ReadDoc(d)
	c := change{kind: wiki.KindRevert, target: n, typoLike: en.Kind == wiki.KindTypo}
	switch {
	case en.HasText:
		c.old, c.new_, c.hasText = en.New, en.Old, true
	case len(en.Fields) > 0:
	case en.Before != "" && en == h.Last():
		// 글이 기록되지 않은 변경(손으로 고친 뒤 --record 등): 바꾸기 전 스냅샷으로 문서 전체를 되돌린다
		b, err := (&store.Store{Root: w.Root}).Read(en.Before)
		if err != nil {
			return e.fail(fmt.Errorf(T("%s history entry %d: snapshot unreadable: %v"), d.ID, n, err))
		}
		if string(b) == text {
			return e.fail(fmt.Errorf(T("%s is already the same as before history entry %d"), d.ID, n))
		}
		c.old, c.new_, c.hasText = text, string(b), true
	default:
		return e.fail(fmt.Errorf(T("%s history entry %d has no recorded text and cannot be undone (use llmw restore with a save number)"), d.ID, n))
	}
	for _, f := range en.Fields {
		if f.Key == "revision" {
			continue
		}
		c.fields = append(c.fields, fieldChange(text, f.Key, f.Old))
	}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, T("%s: history %d reverted%s\n"), wiki.Ref(d, r.Key), n, tag)
	return e.reindex(r.Root)
}

func cmdAck(e *Env) int {
	if len(e.Args) != 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("ack").usage))
		return ExitUsage
	}
	r, w, d, code := e.docArg(e.Args[0])
	if d == nil {
		return code
	}
	h, err := w.LoadHistory(d)
	if err != nil {
		return e.fail(err)
	}
	done := 0
	for _, en := range h.Entries {
		if en.State == wiki.StatePending && (e.Args[1] == "all" || e.Args[1] == strconv.Itoa(en.N)) {
			en.State = wiki.StateAcked
			done++
		}
	}
	if done == 0 {
		return e.fail(fmt.Errorf(T("%s: no pending entry %s"), d.ID, e.Args[1]))
	}
	if err := h.Save(); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("%s: %d acknowledged\n"), wiki.Ref(d, r.Key), done)
	return ExitOK
}

// ---------- project ----------

func cmdProject(e *Env) int {
	if len(e.Args) == 0 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("project").usage))
		return ExitUsage
	}
	g := e.Global
	g.Project = "" // project 명령은 범위와 상관없다
	e2 := *e
	e2.Global = g
	r, w, err := e2.open()
	if err != nil {
		return e.fail(err)
	}
	switch e.Args[0] {
	case "list":
		if p := e.paint(e.Out); p.Rich() {
			printProjects(e.Out, p, w.Projects(), false)
			return ExitOK
		}
		lines := w.ProjectLines()
		if len(lines) == 0 {
			lines = []string{T("(no projects)")}
		}
		fmt.Fprintln(e.Out, strings.Join(lines, "\n"))
		return ExitOK
	case "add":
	default:
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("project").usage))
		return ExitUsage
	}
	if len(e.Args) != 3 {
		fmt.Fprintln(e.Err, T("usage: llmw project add <key> \"name\""))
		return ExitUsage
	}
	if err := addProject(e, r.Root, e.Args[1], e.Args[2]); err != nil {
		return e.fail(err)
	}
	return e.reindex(r.Root)
}

// addProject는 projects/<key>/ 폴더와 PROJECT.md를 만든다 (project add, init).
func addProject(e *Env, root, key, title string) error {
	if !wiki.ValidName(key) || key == wiki.Common {
		return fmt.Errorf(T("bad key %q (lowercase letters, digits and hyphens; not 'common')"), key)
	}
	target := filepath.Join(root, "projects", key)
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf(T("already exists: projects/%s"), key)
	}
	for _, f := range wiki.Folders {
		if err := os.MkdirAll(filepath.Join(target, f), 0o755); err != nil {
			return err
		}
	}
	tmpl, err := wiki.Template(root, "project")
	if err != nil {
		return err
	}
	text, err := wiki.SetFields(tmpl, []wiki.Update{{Key: "title", Value: title}, {Key: "updated", Value: wiki.Today()}})
	if err != nil {
		return err
	}
	if err := store.WriteFileIn(root, filepath.Join(target, "PROJECT.md"), []byte(text), 0o644); err != nil {
		return err
	}
	p := e.paint(e.Out)
	fmt.Fprintf(e.Out, T("+ projects/%s/ → fill in the summary and TL;DR in PROJECT.md\n"), p.Key(key))
	return nil
}
