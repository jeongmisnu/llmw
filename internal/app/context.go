package app

// context: 세션 시작 맥락 (SPEC-llmw "context 출력"). status: 지금 손볼 것.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "context", usage: "context [--budget N] [--full] [--json] [--hook | --hook-json]",
		summary: "session start context (confirmed decisions, rejected alternatives, open questions)", v1: true, run: cmdContext})
	register(command{name: "status", usage: "status [--fetch]", summary: "drafts, open questions, warnings, pending acks, uncommitted and unpushed changes", v1: true, run: cmdStatus})
}

// Principles는 context 둘째 부분: 목적과 원칙 3줄 (ADR-0005, ADR-0006).
var Principles = []string{
	"- 위키 = 사람의 기획을 AI가 이어받는 기억. 확정 결정은 다시 설계하지 않고, 바꿀 근거가 생기면 ID를 들어 사람에게 묻는다",
	"- 끝맺은 문서(confirmed·done·answered·superseded)의 내용·상태 변경은 사람 허락 먼저 (`--approved \"원문\"`), 표기 수정은 `llmw fix` 후 알린다",
	"- 더 보기: `llmw show <ID>` (TL;DR만) · `llmw find <말>`. 쓰기·규칙: `llmw guide`",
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
	titleOnly bool
}

type ctxAlt struct {
	ref  string
	alts []string
}

type ctxData struct {
	Wiki, Scope, Commit string
	Intro               []string // TL;DR 또는 프로젝트 목록
	confirmed           []*ctxDoc
	notChosen           []*ctxAlt
	progress, questions []*ctxDoc
	progressCount       bool
	questionCount       bool
	logRef, logNext     string
	omitted             map[string]int
}

func gitOut(root string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// notChosen은 ADR의 "검토한 대안" 표, SPEC·PLAN의 "하지 않기로 한 것" 목록을 한 줄씩 뽑는다.
func notChosen(w *wiki.Wiki, d *wiki.Doc) []string {
	body, err := w.Body(d)
	if err != nil {
		return nil
	}
	var out []string
	if sec := wiki.Section(body, "검토한 대안"); sec != "" {
		for _, l := range strings.Split(sec, "\n") {
			l = strings.TrimSpace(l)
			if !strings.HasPrefix(l, "|") {
				continue
			}
			cells := strings.Split(strings.Trim(l, "|"), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			if len(cells) < 2 || cells[0] == "" || cells[0] == "대안" || strings.HasPrefix(cells[0], "---") {
				continue
			}
			out = append(out, cells[0]+" — "+cells[1])
		}
	}
	if sec := wiki.Section(body, "하지 않기로 한 것"); sec != "" {
		for _, l := range strings.Split(sec, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "- ") && !strings.Contains(l, "검토 후 버린 대안과 이유") {
				out = append(out, strings.TrimPrefix(l, "- "))
			}
		}
	}
	return out
}

func buildContext(r *locate.Result, w *wiki.Wiki) *ctxData {
	c := &ctxData{Wiki: filepath.Base(r.Root), Scope: r.Key, omitted: map[string]int{}}
	c.Commit, _ = gitOut(r.Root, "rev-parse", "--short", "HEAD")
	scope := w.Scope(r.Key)
	if r.Key == wiki.Common {
		for _, s := range w.Scopes[1:] {
			c.Intro = append(c.Intro, fmt.Sprintf("- 프로젝트 %s: %s — %s", s.Key, s.Meta.Get("title"), s.Meta.Get("summary")))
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
			c.confirmed = append(c.confirmed, &ctxDoc{d: d, ref: wiki.Ref(d, r.Key)})
		}
		for _, d := range append(append([]*wiki.Doc{}, g.Confirmed...), g.InProgress...) {
			if alts := notChosen(w, d); len(alts) > 0 {
				c.notChosen = append(c.notChosen, &ctxAlt{ref: wiki.Ref(d, r.Key), alts: alts})
			}
		}
		if s.Key == r.Key {
			for _, d := range g.InProgress {
				c.progress = append(c.progress, &ctxDoc{d: d, ref: wiki.Ref(d, r.Key)})
			}
			for _, d := range g.OpenQuestions {
				c.questions = append(c.questions, &ctxDoc{d: d, ref: wiki.Ref(d, r.Key)})
			}
			if len(g.RecentLogs) > 0 {
				l := g.RecentLogs[0]
				if body, err := w.Body(l); err == nil {
					for _, line := range strings.Split(body, "\n") {
						if v, ok := strings.CutPrefix(strings.TrimSpace(line), "- 다음 할 일:"); ok && strings.TrimSpace(v) != "" {
							c.logRef, c.logNext = l.ID, strings.TrimSpace(v)
						}
					}
				}
			}
		}
	}
	return c
}

func wikiReadProject(root, key string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "projects", key, "PROJECT.md"))
	return wiki.NormalizeNewlines(string(b)), err
}

func (c *ctxData) render() string {
	var b []string
	b = append(b, Principles...)
	if len(c.Intro) > 0 {
		b = append(b, "", "## 프로젝트")
		b = append(b, c.Intro...)
	}
	b = append(b, "", "## 확정 결정 (다시 설계하지 않음)")
	if len(c.confirmed) == 0 {
		b = append(b, "- (없음)")
	}
	for _, d := range c.confirmed {
		if d.titleOnly {
			b = append(b, fmt.Sprintf("- %s %s", d.ref, d.d.Title))
		} else {
			b = append(b, fmt.Sprintf("- %s %s — %s", d.ref, d.d.Title, d.d.Summary))
		}
	}
	if len(c.notChosen) > 0 {
		b = append(b, "", "## 하지 않기로 한 것 (다시 제안하지 않음)")
		for _, a := range c.notChosen {
			b = append(b, fmt.Sprintf("- %s: %s", a.ref, strings.Join(a.alts, " / ")))
		}
	}
	list := func(title string, ds []*ctxDoc, count bool) {
		if len(ds) == 0 {
			return
		}
		if count {
			b = append(b, "", fmt.Sprintf("## %s: %d개 (llmw ls)", title, len(ds)))
			return
		}
		b = append(b, "", "## "+title)
		for _, d := range ds {
			b = append(b, fmt.Sprintf("- %s [%s] %s — %s", d.ref, d.d.Status, d.d.Title, d.d.Summary))
		}
	}
	list("진행 중", c.progress, c.progressCount)
	list("열린 질문", c.questions, c.questionCount)
	if c.logNext != "" {
		b = append(b, "", fmt.Sprintf("## 다음 할 일 (%s)", c.logRef), "- "+c.logNext)
	}
	if len(c.omitted) > 0 {
		var parts []string
		for _, k := range []string{"확정 요약", "버린 대안", "진행 중", "열린 질문", "다음 할 일"} {
			if n := c.omitted[k]; n > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", k, n))
			}
		}
		b = append(b, "", "생략: "+strings.Join(parts, ", ")+" — llmw find·show로 찾기")
	}
	body := strings.Join(b, "\n")
	commit := c.Commit
	if commit == "" {
		commit = "-"
	}
	head := fmt.Sprintf("# llmw context · 위키 %s · 범위 %s · 커밋 %s", c.Wiki, c.Scope, commit)
	n := EstTokens(head + body + " · 약 0000토큰")
	return fmt.Sprintf("%s · 약 %d토큰\n%s\n", head, n, body)
}

// shrink는 예산을 넘을 때 한 단계 줄인다. 줄일 것이 없으면 false.
// 순서: 다음 할 일 → 공용의 버린 대안 → 공용 확정은 제목만 → 진행 중·열린 질문은 개수만
// → 이 범위의 버린 대안 → 이 범위의 확정은 제목만. 같은 단계 안에서는 오래된(ID가 작은) 것부터.
// 프로젝트 세션에서는 그 프로젝트의 기억이 공용(위키 자체의 결정)보다 중요하다.
func (c *ctxData) shrink() bool {
	if c.logNext != "" {
		c.logNext = ""
		c.omitted["다음 할 일"]++
		return true
	}
	if c.Scope != wiki.Common && (c.dropAlt(true) || c.titleOnly(true)) {
		return true
	}
	if len(c.questions) > 0 && !c.questionCount {
		c.questionCount = true
		c.omitted["열린 질문"] = len(c.questions)
		return true
	}
	if len(c.progress) > 0 && !c.progressCount {
		c.progressCount = true
		c.omitted["진행 중"] = len(c.progress)
		return true
	}
	return c.dropAlt(false) || c.titleOnly(false)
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
	c.omitted["버린 대안"] += len(c.notChosen[best].alts)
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
	c.omitted["확정 요약"]++
	return true
}

func cmdContext(e *Env) int {
	fs := newFlags(e, "context")
	budget := fs.Int("budget", ContextBudget, "토큰 예산")
	full := fs.Bool("full", false, "예산 무시")
	asJSON := fs.Bool("json", false, "JSON")
	hook := fs.Bool("hook", false, "세션 시작 훅용: 실패해도 빈 출력, 종료 0")
	hookJSON := fs.Bool("hook-json", false, "--hook과 같되 Gemini CLI용 JSON (hookSpecificOutput.additionalContext)")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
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
	if *hook && r.Link == nil && r.RootFrom != T("above the current folder: ")+locate.MarkerDir+"/" && e.Global.Wiki == "" {
		return empty() // 연결 안 된 저장소에서는 아무것도 넣지 않는다
	}
	c := buildContext(r, w)
	out := c.render()
	for !*full && EstTokens(out) > *budget && c.shrink() {
		out = c.render()
	}
	if *asJSON {
		j := map[string]any{"wiki": c.Wiki, "scope": c.Scope, "commit": c.Commit, "tokens": EstTokens(out),
			"principles": Principles, "intro": c.Intro, "omitted": c.omitted}
		var conf, prog, qs []map[string]string
		for _, d := range c.confirmed {
			m := map[string]string{"id": d.ref, "title": d.d.Title}
			if !d.titleOnly {
				m["summary"] = d.d.Summary
			}
			conf = append(conf, m)
		}
		for _, d := range c.progress {
			prog = append(prog, map[string]string{"id": d.ref, "status": d.d.Status, "title": d.d.Title, "summary": d.d.Summary})
		}
		for _, d := range c.questions {
			qs = append(qs, map[string]string{"id": d.ref, "title": d.d.Title, "summary": d.d.Summary})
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

// ---------- status ----------

func cmdStatus(e *Env) int {
	fs := newFlags(e, "status")
	fetch := fs.Bool("fetch", false, "git fetch 먼저")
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
	if *fetch {
		_, _ = gitOut(r.Root, "fetch", "--quiet")
	}
	if porcelain, err := gitOut(r.Root, "status", "--porcelain"); err == nil {
		if porcelain != "" {
			n := len(strings.Split(porcelain, "\n"))
			lines = append(lines, fmt.Sprintf(T("%d uncommitted file(s) — llmw sync"), n))
		}
		if ahead, err := gitOut(r.Root, "rev-list", "--count", "@{u}..HEAD"); err == nil && ahead != "0" {
			lines = append(lines, T("unpushed commits: ")+ahead+" — llmw sync")
		}
		if behind, err := gitOut(r.Root, "rev-list", "--count", "HEAD..@{u}"); err == nil && behind != "0" {
			lines = append(lines, T("new commits on the remote: ")+behind+" — llmw sync")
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
