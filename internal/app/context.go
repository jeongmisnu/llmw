package app

// context: 세션 시작 맥락 (SPEC-llmw "context 출력"). status: 지금 손볼 것.

import (
	"encoding/json"
	"fmt"
	"github.com/jeongmisnu/llmw/internal/store"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "context", usage: "context [--budget N] [--full] [--json] [--hook | --hook-json]",
		summary: "session start context (confirmed decisions, rejected alternatives, open questions)", v1: true, run: cmdContext})
	register(command{name: "status", usage: "status", summary: "drafts, open questions, warnings, pending acks, unsaved changes", v1: true, run: cmdStatus})
}

// principles는 context 둘째 부분: 목적과 원칙 3줄 (ADR-0005, ADR-0006). 위키 언어로 낸다.
var principles = []string{
	"- Wiki = memory through which AI carries on the user's plans. Do not redesign confirmed decisions; when there is a reason to change one, cite the ID and ask the user",
	"- Changes to content or status of finished documents (confirmed·done·answered·superseded) need the user's approval first (`--approved \"exact words\"`); fix wording with `llmw fix`, then tell the user",
	"- More: `llmw show <ID>` (TL;DR only) · `llmw find <words>`. Writing and rules: `llmw guide`",
}

// skillPrinciple은 스킬을 지정한 문서가 context에 있을 때만 붙는 원칙 한 줄.
const skillPrinciple = "- `(skill: X)` after a document: load skill X before reading it in depth or changing it"

// context에서 줄인 것의 이름 (위키 언어로 낸다).
const (
	omitSummary   = "confirmed summaries"
	omitAlts      = "rejected alternatives"
	omitProgress  = "in progress"
	omitQuestions = "open questions"
	omitNext      = "next"
)

func translatedPrinciples() []string {
	out := make([]string, len(principles))
	for i, p := range principles {
		out[i] = C(p)
	}
	return out
}

// EstTokens는 SPEC-llmw의 추정: 한글·한자 1자 ≈ 1토큰, 그 밖의 글자 4자 ≈ 1토큰.
func EstTokens(s string) int {
	k, o := 0, 0
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) || unicode.Is(unicode.Han, r) {
			k++
		} else {
			o++
		}
	}
	return k + (o+3)/4
}

type ctxDoc struct {
	d         *wiki.Doc
	ref       string
	skill     string // " (skill: X)" 또는 ""
	titleOnly bool
}

type ctxAlt struct {
	ref  string
	alts []string
}

type ctxData struct {
	Wiki, Scope, Save   string
	Intro               []string // TL;DR 또는 프로젝트 목록
	confirmed           []*ctxDoc
	notChosen           []*ctxAlt
	progress, questions []*ctxDoc
	progressCount       bool
	recent              []*ctxDoc // progressCount일 때 제목만 보여 줄 최근에 고친 진행 중 문서
	questionCount       bool
	logRef, logNext     string
	omitted             map[string]int
	commonFolded        int // 프로젝트 세션에서 한 줄로 접은 공용 확정 결정 수
}

// notChosen은 ADR의 "검토한 대안" 표, SPEC·PLAN의 "하지 않기로 한 것" 목록을 한 줄씩 뽑는다.
func notChosen(w *wiki.Wiki, d *wiki.Doc) []string {
	body, err := w.Body(d)
	if err != nil {
		return nil
	}
	var out []string
	if sec := wiki.Section(body, C("Alternatives considered")); sec != "" {
		for _, l := range strings.Split(sec, "\n") {
			l = strings.TrimSpace(l)
			if !strings.HasPrefix(l, "|") {
				continue
			}
			cells := strings.Split(strings.Trim(l, "|"), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			if len(cells) < 2 || cells[0] == "" || cells[0] == C("Alternative") || strings.HasPrefix(cells[0], "---") {
				continue
			}
			out = append(out, cells[0]+" — "+cells[1])
		}
	}
	if sec := wiki.Section(body, C("Not doing")); sec != "" {
		for _, l := range strings.Split(sec, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "- ") && !strings.Contains(l, C("rejected alternative, with its reason")) {
				out = append(out, strings.TrimPrefix(l, "- "))
			}
		}
	}
	return out
}

func buildContext(r *locate.Result, w *wiki.Wiki) *ctxData {
	c := &ctxData{Wiki: filepath.Base(r.Root), Scope: r.Key, omitted: map[string]int{}}
	doc := func(d *wiki.Doc) *ctxDoc { return &ctxDoc{d: d, ref: wiki.Ref(d, r.Key), skill: w.SkillNote(d)} }
	st, err := store.Open(r.Root)
	if err != nil {
		st = nil
	} else if st.Last() != nil {
		c.Save = strconv.Itoa(st.Last().N)
	}
	scope := w.Scope(r.Key)
	if r.Key == wiki.Common {
		for _, s := range w.Scopes[1:] {
			c.Intro = append(c.Intro, fmt.Sprintf(C("- project %s: %s — %s"), s.Key, s.Meta.Get("title"), s.Meta.Get("summary")))
		}
	} else {
		if text, err := wikiReadProject(r.Root, r.Key); err == nil {
			_, body := wiki.ParseFrontMatter(text)
			if tl := wiki.Section(body, "TL;DR"); tl != "" {
				c.Intro = strings.Split(tl, "\n")
			}
		}
	}
	scopes := []*wiki.Scope{scope}
	if r.Key != wiki.Common {
		scopes = append(scopes, w.Scope(wiki.Common))
	}
	for _, s := range scopes {
		g := s.Group()
		for _, d := range g.Confirmed {
			c.confirmed = append(c.confirmed, doc(d))
		}
		for _, d := range append(append([]*wiki.Doc{}, g.Confirmed...), g.InProgress...) {
			if alts := notChosen(w, d); len(alts) > 0 {
				c.notChosen = append(c.notChosen, &ctxAlt{ref: wiki.Ref(d, r.Key), alts: alts})
			}
		}
		if s.Key == r.Key {
			for _, d := range g.InProgress {
				c.progress = append(c.progress, doc(d))
			}
			c.recent = recentDocs(r.Root, st, c.progress)
			for _, d := range g.OpenQuestions {
				c.questions = append(c.questions, doc(d))
			}
			if len(g.RecentLogs) > 0 {
				l := g.RecentLogs[0]
				if body, err := w.Body(l); err == nil {
					for _, line := range strings.Split(body, "\n") {
						if v, ok := strings.CutPrefix(strings.TrimSpace(line), C("- Next:")); ok && strings.TrimSpace(v) != "" {
							c.logRef, c.logNext = l.ID, strings.TrimSpace(v)
						}
					}
				}
			}
		}
	}
	c.notChosen = dropBoilerplateAlts(c.notChosen)
	return c
}

// 진행 중 목록을 개수로 접을 때 제목을 남기는 문서 수. 예산이 끝내 모자라면 recentMin개까지 줄인다.
const (
	recentMax = 5
	recentMin = 3
)

// recentDocs는 최근에 고친 순서로 recentMax개를 고른다. 날짜(updated, 없으면 date)는 하루 단위라
// 같은 날이면 아직 저장 안 한 문서, 그다음 마지막으로 바뀐 저장 번호가 큰 문서가 먼저다.
func recentDocs(root string, st *store.Store, ds []*ctxDoc) []*ctxDoc {
	if len(ds) == 0 {
		return nil
	}
	type saved struct {
		n    int
		hash string
	}
	last := map[string]saved{}
	unsaved := 1 // 어느 저장 번호보다도 크다
	if st != nil {
		for _, sv := range st.Saves {
			for _, f := range sv.Files {
				last[f.Path] = saved{sv.N, f.Hash}
			}
			unsaved = max(unsaved, sv.N+1)
		}
	}
	order := map[*ctxDoc]int{}
	for _, d := range ds {
		s := last[d.d.Path]
		order[d] = s.n
		if b, err := store.ReadFile(filepath.Join(root, filepath.FromSlash(d.d.Path))); err == nil && store.HashBytes(b) != s.hash {
			order[d] = unsaved
		}
	}
	out := append([]*ctxDoc{}, ds...)
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := out[i].d.LastDate(), out[j].d.LastDate(); a != b {
			return a > b
		}
		return order[out[i]] > order[out[j]]
	})
	return out[:min(len(out), recentMax)]
}

// boilerplateMin: 같은 대안 글이 이만큼 많은 문서에 똑같이 있으면 자리 채움 글로 보고 context에서 뺀다
// (예: 옮겨 온 문서마다 붙은 "따로 적지 않음"). 정보가 없는 줄이 예산을 먹지 않게 한다.
const boilerplateMin = 3

func dropBoilerplateAlts(in []*ctxAlt) []*ctxAlt {
	count := map[string]int{}
	for _, a := range in {
		seen := map[string]bool{}
		for _, alt := range a.alts {
			if !seen[alt] {
				seen[alt] = true
				count[alt]++
			}
		}
	}
	var out []*ctxAlt
	for _, a := range in {
		var keep []string
		for _, alt := range a.alts {
			if count[alt] < boilerplateMin {
				keep = append(keep, alt)
			}
		}
		if len(keep) > 0 {
			out = append(out, &ctxAlt{ref: a.ref, alts: keep})
		}
	}
	return out
}

func wikiReadProject(root, key string) (string, error) {
	b, err := store.ReadFile(filepath.Join(root, "projects", key, "PROJECT.md"))
	return wiki.NormalizeNewlines(string(b)), err
}

func (c *ctxData) render() string {
	var b []string
	b = append(b, translatedPrinciples()...)
	if c.hasSkills() {
		b = append(b, C(skillPrinciple))
	}
	if len(c.Intro) > 0 {
		b = append(b, "", C("## project"))
		b = append(b, c.Intro...)
	}
	b = append(b, "", C("## confirmed decisions (do not redesign)"))
	if len(c.confirmed) == 0 && c.commonFolded == 0 {
		b = append(b, C("- (none)"))
	}
	if c.commonFolded > 0 {
		b = append(b, fmt.Sprintf(C("- common: %d more confirmed decisions (llmw ls -p common)"), c.commonFolded))
	}
	for _, d := range c.confirmed {
		if d.titleOnly {
			b = append(b, fmt.Sprintf("- %s %s%s", d.ref, d.d.Title, d.skill))
		} else {
			b = append(b, fmt.Sprintf("- %s %s — %s%s", d.ref, d.d.Title, d.d.Summary, d.skill))
		}
	}
	if len(c.notChosen) > 0 {
		b = append(b, "", C("## not doing (do not propose again)"))
		for _, a := range c.notChosen {
			b = append(b, fmt.Sprintf("- %s: %s", a.ref, strings.Join(a.alts, " / ")))
		}
	}
	// count면 개수만 쓰고, 그 아래에 recent의 제목을 붙인다.
	list := func(title string, ds []*ctxDoc, count bool, recent []*ctxDoc) {
		if len(ds) == 0 {
			return
		}
		if count {
			if n := len(recent); n > 0 && n < len(ds) {
				b = append(b, "", fmt.Sprintf(C("## %s: %d, showing the %d changed last (llmw ls)"), C(title), len(ds), n))
			} else {
				b = append(b, "", fmt.Sprintf(C("## %s: %d (llmw ls)"), C(title), len(ds)))
			}
			for _, d := range recent {
				b = append(b, fmt.Sprintf("- %s [%s] %s%s", d.ref, d.d.Status, d.d.Title, d.skill))
			}
			return
		}
		b = append(b, "", "## "+C(title))
		for _, d := range ds {
			b = append(b, fmt.Sprintf("- %s [%s] %s — %s%s", d.ref, d.d.Status, d.d.Title, d.d.Summary, d.skill))
		}
	}
	list(omitProgress, c.progress, c.progressCount, c.recent)
	list(omitQuestions, c.questions, c.questionCount, nil)
	if c.logNext != "" {
		b = append(b, "", fmt.Sprintf(C("## next (%s)"), c.logRef), "- "+c.logNext)
	}
	if len(c.omitted) > 0 {
		var parts []string
		for _, k := range []string{omitSummary, omitAlts, omitProgress, omitQuestions, omitNext} {
			if n := c.omitted[k]; n > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", C(k), n))
			}
		}
		b = append(b, "", C("omitted: ")+strings.Join(parts, ", ")+C(" — find them with llmw find·show"))
	}
	body := strings.Join(b, "\n")
	save := c.Save
	if save == "" {
		save = "-"
	}
	head := fmt.Sprintf(C("# llmw context · wiki %s · scope %s · save %s"), c.Wiki, c.Scope, save)
	n := EstTokens(head + body + fmt.Sprintf(C(" · about %d tokens"), 1000))
	return fmt.Sprintf("%s"+C(" · about %d tokens")+"\n%s\n", head, n, body)
}

// hasSkills는 보여 줄 문서 중 스킬을 지정한 것이 있는지. 개수로 접힌 목록은 제목이 보이는 것만 센다.
func (c *ctxData) hasSkills() bool {
	for _, d := range c.confirmed {
		if d.skill != "" {
			return true
		}
	}
	for _, l := range []struct {
		ds     []*ctxDoc
		count  bool
		recent []*ctxDoc
	}{{c.progress, c.progressCount, c.recent}, {c.questions, c.questionCount, nil}} {
		shown := l.ds
		if l.count {
			shown = l.recent
		}
		for _, d := range shown {
			if d.skill != "" {
				return true
			}
		}
	}
	return false
}

// shrink는 예산을 넘을 때 한 단계 줄인다. 줄일 것이 없으면 false.
// 순서: 다음 할 일 → 공용의 버린 대안 → 공용 확정은 제목만 → 열린 질문은 개수만,
// 진행 중은 개수와 최근 제목만 → 이 범위의 버린 대안 → 이 범위의 확정은 제목만 → 최근 제목을 recentMin개까지. 같은 단계 안에서는 오래된(ID가 작은) 것부터.
// 프로젝트 세션에서는 그 프로젝트의 기억이 공용(위키 자체의 결정)보다 중요하다.
func (c *ctxData) shrink() bool {
	if c.logNext != "" {
		c.logNext = ""
		c.omitted[omitNext]++
		return true
	}
	if c.Scope != wiki.Common && (c.dropAlt(true) || c.titleOnly(true) || c.foldCommon()) {
		return true
	}
	if len(c.questions) > 0 && !c.questionCount {
		c.questionCount = true
		c.omitted[omitQuestions] = len(c.questions)
		return true
	}
	if len(c.progress) > 0 && !c.progressCount {
		c.progressCount = true
		c.omitted[omitProgress] = len(c.progress) - len(c.recent)
		return true
	}
	if c.dropAlt(false) || c.titleOnly(false) {
		return true
	}
	if c.progressCount && len(c.recent) > recentMin {
		c.recent = c.recent[:len(c.recent)-1]
		c.omitted[omitProgress]++
		return true
	}
	return false
}

// foldCommon은 프로젝트 세션에서 공용 확정 결정(제목만 남은 것)을 개수 한 줄로 접는다.
// 공용 결정의 핵심(허락·재설계 금지)은 원칙 줄에 이미 있다.
func (c *ctxData) foldCommon() bool {
	var keep []*ctxDoc
	n := 0
	for _, d := range c.confirmed {
		if isCommonRef(d.ref) {
			n++
			continue
		}
		keep = append(keep, d)
	}
	if n == 0 {
		return false
	}
	c.confirmed = keep
	c.commonFolded += n
	return true
}

func isCommonRef(ref string) bool { return strings.HasPrefix(ref, wiki.Common+":") }

// dropAlt는 버린 대안 묶음 하나를 지운다. commonOnly면 공용 것만.
func (c *ctxData) dropAlt(commonOnly bool) bool {
	best := -1
	for i, a := range c.notChosen {
		if commonOnly && !isCommonRef(a.ref) {
			continue
		}
		if best < 0 || a.ref < c.notChosen[best].ref {
			best = i
		}
	}
	if best < 0 {
		return false
	}
	c.omitted[omitAlts] += len(c.notChosen[best].alts)
	c.notChosen = append(c.notChosen[:best], c.notChosen[best+1:]...)
	return true
}

// titleOnly는 확정 결정 하나의 요약을 뺀다.
func (c *ctxData) titleOnly(commonOnly bool) bool {
	var best *ctxDoc
	for _, d := range c.confirmed {
		if d.titleOnly || (commonOnly && !isCommonRef(d.ref)) {
			continue
		}
		if best == nil || d.ref < best.ref {
			best = d
		}
	}
	if best == nil {
		return false
	}
	best.titleOnly = true
	c.omitted[omitSummary]++
	return true
}

func cmdContext(e *Env) int {
	fs := newFlags(e, "context")
	budget := fs.Int("budget", ContextBudget, "토큰 예산")
	full := fs.Bool("full", false, "예산 무시")
	asJSON := fs.Bool("json", false, "JSON")
	hook := fs.Bool("hook", false, "세션 시작 훅용: 실패해도 빈 출력, 종료 0")
	hookJSON := fs.Bool("hook-json", false, "--hook과 같되 Gemini CLI용 JSON (hookSpecificOutput.additionalContext)")
	plugin := fs.Bool("plugin", false, "hook of the llmw plugin: stay quiet when the repository has its own llmw hooks")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	if *plugin && pluginHookSkip(e) {
		return ExitOK
	}
	if *hookJSON {
		*hook = true
	}
	empty := func() int {
		if *hookJSON {
			fmt.Fprintln(e.Out, "{}")
		}
		return ExitOK
	}
	r, w, err := e.open()
	if err != nil {
		if *hook {
			return empty()
		}
		return e.fail(err)
	}
	if *hook && !hookConnected(e, r) {
		return empty() // 연결 안 된 저장소에서는 아무것도 넣지 않는다
	}
	c := buildContext(r, w)
	out := c.render()
	for !*full && EstTokens(out) > *budget && c.shrink() {
		out = c.render()
	}
	stale := staleAgentsNote(r)
	out += stale
	if n := keepPendingNote(r); n != "" {
		out += n + "\n"
	}
	unseen := unseenNote(r.Root)
	if unseen != "" {
		out = "! " + unseen + "\n\n" + out // 세션 맨 위: AI가 사용자에게 먼저 알리게 (SPEC-approval-grants)
	}
	if *asJSON {
		j := map[string]any{"wiki": c.Wiki, "scope": c.Scope, "save": c.Save, "tokens": EstTokens(out),
			"principles": translatedPrinciples(), "intro": c.Intro, "omitted": c.omitted}
		if stale != "" {
			j["agents_outdated"] = true
		}
		if unseen != "" {
			j["unreviewed_changes"] = unseen
		}
		var conf, prog, qs []map[string]string
		for _, d := range c.confirmed {
			m := map[string]string{"id": d.ref, "title": d.d.Title}
			if !d.titleOnly {
				m["summary"] = d.d.Summary
			}
			conf = append(conf, withSkill(w, d, m))
		}
		for _, d := range c.progress {
			prog = append(prog, withSkill(w, d, map[string]string{"id": d.ref, "status": d.d.Status, "title": d.d.Title, "summary": d.d.Summary}))
		}
		for _, d := range c.questions {
			qs = append(qs, withSkill(w, d, map[string]string{"id": d.ref, "title": d.d.Title, "summary": d.d.Summary}))
		}
		nc := map[string][]string{}
		for _, a := range c.notChosen {
			nc[a.ref] = a.alts
		}
		j["confirmed"], j["in_progress"], j["open_questions"], j["not_chosen"] = conf, prog, qs, nc
		if c.logNext != "" {
			j["next"] = map[string]string{"log": c.logRef, "todo": c.logNext}
		}
		enc := json.NewEncoder(e.Out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", " ")
		if err := enc.Encode(j); err != nil {
			return e.fail(err)
		}
		return ExitOK
	}
	if *hookJSON {
		b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
			"hookEventName": "SessionStart", "additionalContext": out}})
		fmt.Fprintln(e.Out, string(b))
		return ExitOK
	}
	fmt.Fprint(e.Out, out)
	return ExitOK
}

// withSkill은 JSON 항목에 문서의 스킬 이름을 더한다.
func withSkill(w *wiki.Wiki, d *ctxDoc, m map[string]string) map[string]string {
	if names, _ := w.DocSkills(d.d); len(names) > 0 {
		m["skill"] = strings.Join(names, ", ")
	}
	return m
}

// ---------- status ----------

func cmdStatus(e *Env) int {
	fs := newFlags(e, "status")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	s := w.Scope(r.Key)
	g := s.Group()
	var lines []string
	add := func(label string, ds []*wiki.Doc) {
		if len(ds) == 0 {
			return
		}
		var ids []string
		for _, d := range ds {
			ids = append(ids, d.ID)
		}
		lines = append(lines, fmt.Sprintf("%s %d: %s", label, len(ds), strings.Join(ids, ", ")))
	}
	add(T("in progress"), g.InProgress)
	add(T("open questions"), g.OpenQuestions)
	warns := append(append([]string{}, w.Warnings...), w.HistoryWarnings()...)
	if len(warns) > 0 {
		lines = append(lines, fmt.Sprintf(T("%d warning(s):"), len(warns)))
		for _, x := range warns {
			lines = append(lines, "  "+x)
		}
	}
	if sk := w.SkillWarnings(); len(sk) > 0 {
		lines = append(lines, fmt.Sprintf(T("%d unknown skill ID(s) — llmw check"), len(sk)))
	}
	if rules := w.RuleWarnings(false); len(rules) > 0 {
		lines = append(lines, fmt.Sprintf(T("%d writing rule warning(s) — llmw check"), len(rules)))
	}
	if acks := w.PendingAcks(s); len(acks) > 0 {
		var parts []string
		for _, id := range wiki.SortedKeys(acks) {
			parts = append(parts, fmt.Sprintf("%s(%d)", id, acks[id]))
		}
		lines = append(lines, T("wording fixes waiting for the user: ")+strings.Join(parts, ", ")+T(" — tell the user, then llmw ack <ID> all"))
	}
	if items, err := readKeep(r.Root, r.Key); err == nil {
		if n := len(pendingKeep(items)); n > 0 {
			lines = append(lines, fmt.Sprintf(T("%d candidate(s) waiting for the user to pick — llmw keep"), n))
		}
	}
	if note := unseenNote(r.Root); note != "" {
		lines = append([]string{note}, lines...)
	}
	if st, err := store.Open(r.Root); err == nil {
		if files, err := st.Changes(); err == nil && len(files) > 0 {
			lines = append(lines, fmt.Sprintf(T("%d unsaved file(s) — llmw save"), len(files)))
		}
	}
	fmt.Fprintf(e.Out, T("scope %s\n"), r.Key)
	if len(lines) == 0 {
		fmt.Fprintln(e.Out, T("nothing to do"))
		return ExitOK
	}
	fmt.Fprintln(e.Out, strings.Join(lines, "\n"))
	return ExitOK
}
