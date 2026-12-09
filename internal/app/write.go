package app

// 쓰기 명령: new set supersede answer fix history revert ack project.
// 출력은 AI가 읽는 비용을 줄이려고 바뀐 것만 한 줄씩 쓴다. 성공하면 INDEX를 다시 만들고, 경고가 있을 때만 개수를 알린다.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// ExitNeedsApproval은 끝맺은 문서를 허락 없이 바꾸려 할 때 (ADR-0006).
const ExitNeedsApproval = 4

func init() {
	register(command{name: "new", usage: "new adr|q|log \"제목\" | new spec|plan <이름> \"제목\"  [--summary 한줄] [--body -|텍스트] [--meta k=v]... [--slug s]",
		summary: "문서 만들기 (번호 자동, --body -는 표준 입력)", v1: true, run: cmdNew})
	register(command{name: "set", usage: "set <ID> [status] [키=값 | 키+=값,값]... [--approved \"사람 말\"] [--note 이유]",
		summary: "status·머리말 바꾸기 (끝맺은 문서는 --approved)", v1: true, run: cmdSet})
	register(command{name: "supersede", usage: "supersede <옛ADR> <새ADR> --approved \"사람 말\"",
		summary: "옛 결정을 새 결정으로 대체", v1: true, run: cmdSupersede})
	register(command{name: "answer", usage: "answer <Q-ID> <ADR-ID>", summary: "질문에 답한 ADR 연결", v1: true, run: cmdAnswer})
	register(command{name: "fix", usage: "fix <ID> \"옛\" \"새\" --note 이유 [--approved \"사람 말\"]",
		summary: "본문 바꾸기 + 이력 (허락 없으면 표기 수정)", v1: true, run: cmdFix})
	register(command{name: "history", usage: "history <ID> [--full] [--record 이유 [--approved \"사람 말\"]]",
		summary: "수정 이력 보기·손으로 바꾼 것 기록", v1: true, run: cmdHistory})
	register(command{name: "revert", usage: "revert <ID> <번호> [--approved \"사람 말\"]", summary: "수정 이력 항목 되돌리기", v1: true, run: cmdRevert})
	register(command{name: "ack", usage: "ack <ID> <번호|all>", summary: "표기 수정을 사람이 확인함", v1: true, run: cmdAck})
	register(command{name: "project", usage: "project add <키> \"이름\" | project list", summary: "프로젝트 관리", v1: true, run: cmdProject})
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
		approved: fs.String("approved", "", "사람의 허락 원문 (끝맺은 문서의 내용·상태 변경에 필요)"),
		note:     fs.String("note", "", "바꾼 이유 한 줄"),
		by:       fs.String("by", "AI", "바꾼 주체 (AI | 사람)"),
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
		fmt.Fprintf(e.Out, "경고 %d개 — llmw check\n", n)
	}
	return ExitOK
}

func needApproval(e *Env, d *wiki.Doc, what string) int {
	fmt.Fprintf(e.Err, "거부: %s은(는) %s(끝맺은 문서). %s은 사람 허락이 먼저다.\n"+
		"사람에게 묻고, 허락한 말 원문을 --approved \"...\"로 넣어 다시 실행. 뜻이 안 바뀌는 표기 수정이면 llmw fix.\n",
		d.ID, d.Status, what)
	return ExitNeedsApproval
}

// ---------- new ----------

func cmdNew(e *Env) int {
	fs := newFlags(e, "new")
	summary := fs.String("summary", "", "한 줄 요약")
	slug := fs.String("slug", "", "파일 이름 꼬리 (영문)")
	body := fs.String("body", "", "본문 (- 이면 표준 입력)")
	var metas multi
	fs.Var(&metas, "meta", "머리말 키=값 (여러 번)")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) < 2 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("new").usage)
		return ExitUsage
	}
	k, ok := wiki.Kinds[args[0]]
	if !ok {
		fmt.Fprintf(e.Err, "종류는 adr q spec plan log 중 하나\n")
		return ExitUsage
	}
	var name, title string
	if k.Mode == "name" {
		if len(args) != 3 {
			fmt.Fprintf(e.Err, "사용법: llmw new %s <이름> \"제목\"\n", k.Name)
			return ExitUsage
		}
		name, title = args[1], args[2]
	} else {
		if len(args) != 2 {
			fmt.Fprintf(e.Err, "사용법: llmw new %s \"제목\"\n", k.Name)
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
		return e.fail(fmt.Errorf("템플릿 없음: %v", err))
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
		return e.fail(fmt.Errorf("이미 있음: %s", target))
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
			fmt.Fprintf(e.Err, "--meta는 키=값 (id 제외): %q\n", m)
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
	if err := os.WriteFile(target, []byte(text), 0o644); err != nil {
		return e.fail(err)
	}
	rel, _ := filepath.Rel(r.Root, target)
	ref := id
	if r.Key != wiki.Common {
		ref = r.Key + ":" + id
	}
	fmt.Fprintf(e.Out, "+ %s %s\n", ref, filepath.ToSlash(rel))
	if *summary == "" {
		fmt.Fprintf(e.Out, "  summary 비어 있음 → llmw set %s summary=\"한 줄\"\n", id)
	}
	if *body == "" {
		fmt.Fprintf(e.Out, "  본문은 템플릿 그대로 → 파일을 채우거나 --body로 다시 만들기 (섹션: llmw guide %s)\n", k.Name)
	} else if len(missing) > 0 {
		fmt.Fprintf(e.Out, "  템플릿 섹션 없음: %s\n", strings.Join(missing, ", "))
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
	typoLike  bool // 허락 없이 해도 되는 변경 (표기 수정 되돌림)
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
			return " (바뀐 것 없음)", ExitOK
		}
	}
	finished := wiki.Finished[d.Status]
	kind, state := "", wiki.StateNone
	switch {
	case c.kind != "":
		kind = c.kind
	case finished && c.hasText:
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
	if finished && kind == wiki.KindEdit && c.hasText && *o.approved == "" {
		kind = wiki.KindTypo // fix를 허락 없이 쓰면 표기 수정
	}
	if finished && kind != wiki.KindTypo && !c.typoLike && *o.approved == "" {
		what := map[string]string{wiki.KindStatus: "상태 변경", wiki.KindEdit: "내용 변경", wiki.KindRevert: "되돌림"}[kind]
		if what == "" {
			what = "변경"
		}
		return "", needApproval(e, d, what)
	}
	if (kind == wiki.KindTypo || c.typoLike) && *o.approved == "" {
		state = wiki.StatePending
	}

	if c.hasText {
		body := text
		if n := strings.Count(body, c.old); n != 1 {
			return "", e.fail(fmt.Errorf("%s: 바꿀 글이 %d번 나옴 (정확히 1번이어야 함). 앞뒤 글을 더 넣어 구별할 것", d.ID, n))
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
	if err := h.Append(ent); err != nil {
		return "", e.fail(err)
	}
	tag := fmt.Sprintf(" · 이력 %d(%s)", ent.N, kind)
	if state == wiki.StatePending {
		tag += " · 사람에게 알릴 것"
	}
	return tag, ExitOK
}

func fieldChange(text, key, val string) wiki.FieldChange {
	old, had := wiki.RawField(text, key)
	return wiki.FieldChange{Key: key, Old: old, New: val, HadOld: had}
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
		return nil, nil, nil, e.fail(fmt.Errorf("%s 을(를) 찾지 못함 (범위: %s). llmw find로 찾기", id, r.Key))
	}
	return r, w, d, ExitOK
}

// ---------- set ----------

func cmdSet(e *Env) int {
	fs := newFlags(e, "set")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) < 2 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("set").usage)
		return ExitUsage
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
				return e.fail(fmt.Errorf("+=는 목록 필드만 (%s)", strings.Join(wiki.SortedKeys(wiki.ListFields), ", ")))
			}
			raw, _ := wiki.RawField(text, key)
			c.fields = append(c.fields, fieldChange(text, key, wiki.AddToList(raw, splitList(val)...)))
			continue
		}
		key, val, ok := strings.Cut(a, "=")
		if !ok {
			key, val = "status", a
		}
		switch {
		case key == "id":
			return e.fail(fmt.Errorf("id는 바꾸지 않는다"))
		case key == "status" && !wiki.Statuses[val]:
			return e.fail(fmt.Errorf("status는 %s 중 하나", strings.Join(wiki.SortedKeys(wiki.Statuses), " ")))
		case wiki.ListFields[key]:
			val = wiki.AddToList("[]", splitList(val)...)
		}
		c.relAdd = false
		c.fields = append(c.fields, fieldChange(text, key, val))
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
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("supersede").usage)
		return ExitUsage
	}
	r, w, old, code := e.docArg(args[0])
	if old == nil {
		return code
	}
	nw := w.Resolve(args[1], r.Key)
	if nw == nil {
		return e.fail(fmt.Errorf("%s 을(를) 찾지 못함", args[1]))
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
	fmt.Fprintf(e.Out, "%s → superseded%s, %s가 대체%s\n", wiki.Ref(old, r.Key), tag1, wiki.Ref(nw, r.Key), tag2)
	if nw.Status != "confirmed" {
		fmt.Fprintf(e.Out, "  참고: %s의 status는 아직 %s\n", wiki.Ref(nw, r.Key), nw.Status)
	}
	return e.reindex(r.Root)
}

func cmdAnswer(e *Env) int {
	fs := newFlags(e, "answer")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("answer").usage)
		return ExitUsage
	}
	r, w, q, code := e.docArg(args[0])
	if q == nil {
		return code
	}
	adr := w.Resolve(args[1], r.Key)
	if adr == nil {
		return e.fail(fmt.Errorf("%s 을(를) 찾지 못함", args[1]))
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
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("fix").usage)
		return ExitUsage
	}
	if *o.note == "" {
		fmt.Fprintln(e.Err, "--note 이유가 필요함")
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	if args[1] == "" || args[1] == args[2] {
		return e.fail(fmt.Errorf("옛 글이 비었거나 새 글과 같음"))
	}
	c := change{old: args[1], new_: args[2], hasText: true}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	if tag == "" {
		tag = " (끝맺은 문서가 아니라 이력 없이 고침)"
	}
	fmt.Fprintf(e.Out, "%s: 고침%s\n", wiki.Ref(d, r.Key), tag)
	return e.reindex(r.Root)
}

// ---------- history / revert / ack ----------

func cmdHistory(e *Env) int {
	fs := newFlags(e, "history")
	full := fs.Bool("full", false, "이력 파일 전체")
	record := fs.String("record", "", "llmw 밖에서 바꾼 내용을 이유와 함께 기록")
	approved := fs.String("approved", "", "사람의 허락 원문")
	by := fs.String("by", "AI", "바꾼 주체")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("history").usage)
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	if *record != "" {
		if !wiki.Finished[d.Status] {
			return e.fail(fmt.Errorf("%s은(는) 끝맺은 문서가 아니라 이력을 남기지 않는다", d.ID))
		}
		c := change{kind: wiki.KindEdit}
		if *approved == "" {
			c.kind = wiki.KindTypo
		}
		tag, code := apply(e, w, d, c, changeOpts{approved: approved, note: record, by: by})
		if code != ExitOK {
			return code
		}
		fmt.Fprintf(e.Out, "%s: 기록%s\n", wiki.Ref(d, r.Key), tag)
		return ExitOK
	}
	h, err := w.LoadHistory(d)
	if err != nil {
		return e.fail(err)
	}
	if len(h.Entries) == 0 {
		fmt.Fprintf(e.Out, "%s: 이력 없음\n", wiki.Ref(d, r.Key))
		return ExitOK
	}
	if *full {
		b, _ := os.ReadFile(h.Path)
		fmt.Fprint(e.Out, string(b))
		return ExitOK
	}
	for _, en := range h.Entries {
		line := fmt.Sprintf("%d %s %s %s", en.N, en.Date, en.Kind, en.Actor)
		if en.State != wiki.StateNone {
			line += " [" + en.State + "]"
		}
		if en.Note != "" {
			line += " — " + en.Note
		}
		if len(en.Fields) > 0 {
			line += " (" + describe(en.Fields) + ")"
		}
		if en.Approved != "" {
			line += " 허락: " + strconv.Quote(en.Approved)
		}
		fmt.Fprintln(e.Out, line)
	}
	rel, _ := filepath.Rel(w.Root, h.Path)
	fmt.Fprintf(e.Out, "(diff: %s 또는 --full)\n", filepath.ToSlash(rel))
	return ExitOK
}

func cmdRevert(e *Env) int {
	fs := newFlags(e, "revert")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("revert").usage)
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
		return e.fail(fmt.Errorf("%s 이력 %d번 없음", d.ID, n))
	}
	if !en.HasText && len(en.Fields) == 0 {
		return e.fail(fmt.Errorf("%s 이력 %d번은 내용이 기록되지 않아 되돌릴 수 없음 (git으로 되돌릴 것)", d.ID, n))
	}
	c := change{kind: wiki.KindRevert, target: n, typoLike: en.Kind == wiki.KindTypo}
	if en.HasText {
		c.old, c.new_, c.hasText = en.New, en.Old, true
	}
	text, _ := w.ReadDoc(d)
	for _, f := range en.Fields {
		if f.Key == "revision" {
			continue
		}
		c.fields = append(c.fields, fieldChange(text, f.Key, f.Old))
	}
	if *o.approved == "" && wiki.Finished[d.Status] && en.Kind != wiki.KindTypo {
		return needApproval(e, d, "되돌림")
	}
	tag, code := apply(e, w, d, c, o)
	if code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, "%s: 이력 %d 되돌림%s\n", wiki.Ref(d, r.Key), n, tag)
	return e.reindex(r.Root)
}

func cmdAck(e *Env) int {
	if len(e.Args) != 2 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("ack").usage)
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
		return e.fail(fmt.Errorf("%s: 확인 대기 항목 %s 없음", d.ID, e.Args[1]))
	}
	if err := h.Save(); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, "%s: 확인 %d개\n", wiki.Ref(d, r.Key), done)
	return ExitOK
}

// ---------- project ----------

func cmdProject(e *Env) int {
	if len(e.Args) == 0 {
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("project").usage)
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
		lines := w.ProjectLines()
		if len(lines) == 0 {
			lines = []string{"(프로젝트 없음)"}
		}
		fmt.Fprintln(e.Out, strings.Join(lines, "\n"))
		return ExitOK
	case "add":
	default:
		fmt.Fprintln(e.Err, "사용법: llmw "+lookup("project").usage)
		return ExitUsage
	}
	if len(e.Args) != 3 {
		fmt.Fprintln(e.Err, "사용법: llmw project add <키> \"이름\"")
		return ExitUsage
	}
	key, title := e.Args[1], e.Args[2]
	if !wiki.ValidName(key) || key == wiki.Common {
		return e.fail(fmt.Errorf("키 형식 오류: %q (영문 소문자·숫자·하이픈, 'common' 불가)", key))
	}
	target := filepath.Join(r.Root, "projects", key)
	if _, err := os.Stat(target); err == nil {
		return e.fail(fmt.Errorf("이미 있음: projects/%s", key))
	}
	for _, f := range wiki.Folders {
		if err := os.MkdirAll(filepath.Join(target, f), 0o755); err != nil {
			return e.fail(err)
		}
	}
	tmpl, err := wiki.Template(r.Root, "project")
	if err != nil {
		return e.fail(err)
	}
	text, err := wiki.SetFields(tmpl, []wiki.Update{{Key: "title", Value: title}, {Key: "updated", Value: wiki.Today()}})
	if err != nil {
		return e.fail(err)
	}
	if err := os.WriteFile(filepath.Join(target, "PROJECT.md"), []byte(text), 0o644); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, "+ projects/%s/ → PROJECT.md의 summary와 TL;DR을 채울 것\n", key)
	return e.reindex(r.Root)
}
