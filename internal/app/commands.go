package app

import (
	"fmt"
	"github.com/jeongmisnu/llmw/internal/dict"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/engine"
	_ "github.com/jeongmisnu/llmw/internal/engine/builtin" // 기본 검색 엔진 등록
	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// ContextBudget은 llmw context의 기본 토큰 예산 (SPEC-llmw).
const ContextBudget = 1500

var stubs = map[string]bool{}

// stub은 아직 구현 전인 명령 자리를 만든다. 실행하면 종료 코드 3.
func stub(name, usage, summary string, v1 bool) {
	stubs[name] = true
	register(command{name: name, usage: usage, summary: summary, v1: v1, run: func(e *Env) int {
		fmt.Fprintf(e.Err, T("llmw %s: not implemented yet."), name)
		if legacy[name] {
			fmt.Fprintf(e.Err, T(" Use `./wiki %s` for now."), name)
		}
		fmt.Fprintln(e.Err)
		return ExitNotImplemented
	}})
}

// legacy는 scripts/wiki.py에 같은 이름이 있는 명령.
var legacy = map[string]bool{"new": true, "set": true, "supersede": true, "answer": true,
	"ls": true, "find": true, "show": true, "path": true, "index": true, "check": true, "project": true}

func init() {
	register(command{name: "where", usage: "where", summary: "the wiki root and key found, and why", v1: true, run: cmdWhere})
	register(command{name: "index", usage: "index", summary: "rebuild every INDEX.md", v1: true, run: cmdIndex})
	register(command{name: "check", usage: "check [--strict]", summary: "check links, IDs, required fields and writing rules (changes no files)", v1: true, run: cmdCheck})
	register(command{name: "ls", usage: "ls [--all]", summary: "show the INDEX of the current scope", v1: true, run: cmdLs})
	register(command{name: "find", usage: "find <word>... [--limit N] [--meta] [--all] [--state <item status>]", summary: "search IDs, titles, summaries and body lines of the current project and common", v1: true, run: cmdFind})
	register(command{name: "show", usage: "show <ID>[#<item>] [--full | --images | --parts]", summary: "front matter + first section", v1: true, run: cmdShow})
	register(command{name: "path", usage: "path <ID>", summary: "document file path", v1: true, run: cmdPath})

	register(command{name: "log", usage: "log [<ID>] [-n 30] [--all] [--sessions] [--saves]", summary: "decision history (by date). With an ID: lineage, history, related sessions. --saves: save history", v1: true, run: cmdLog})
	register(command{name: "renumber", usage: "renumber <ID> [--path file] [--refs ID,ID] [--dry-run]", summary: "resolve a number clash (the newer document gets the next number)", v1: true, run: cmdRenumber})
}

func cmdWhere(e *Env) int {
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("wiki: %s (%s)\n"), r.Root, r.RootFrom)
	fmt.Fprintf(e.Out, T("scope: %s (%s)\n"), r.Key, r.KeyFrom)
	if r.Link != nil {
		fmt.Fprintf(e.Out, T("link file: %s\n"), r.Link.File)
	}
	fmt.Fprintf(e.Out, T("language: %s (%s)\n"), langSource.Lang, langSource.From)
	if cfg, from := wiki.Language(r.Root), filepath.Join(r.Root, locate.MarkerDir, "config"); i18n.ConfigLang(from) != "" {
		fmt.Fprintf(e.Out, T("wiki language: %s (%s)\n"), cfg, from)
	} else {
		fmt.Fprintf(e.Out, T("wiki language: %s (no lang: in %s, so the default for older wikis)\n"), cfg, from)
	}
	if !locate.KeyExists(r.Root, r.Key) {
		fmt.Fprintf(e.Out, T("warning: no projects/%s/PROJECT.md\n"), r.Key)
		return ExitFail
	}
	return ExitOK
}

func report(e *Env, w *wiki.Wiki, verb string, extra ...string) int {
	warns := append(append(append([]string{}, w.Warnings...), w.HistoryWarnings()...), extra...)
	fmt.Fprintf(e.Out, T("%s: %d project(s), %d document(s), %d warning(s)\n"), verb, len(w.Scopes)-1, w.DocCount(), len(warns))
	for _, warn := range warns {
		fmt.Fprintf(e.Out, T("  warning: %s\n"), warn)
	}
	if len(warns) > 0 {
		return ExitFail
	}
	return ExitOK
}

func cmdIndex(e *Env) int {
	_, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	if err := w.WriteIndexes(); err != nil {
		return e.fail(err)
	}
	return report(e, w, T("INDEX updated"))
}

func cmdCheck(e *Env) int {
	fs := newFlags(e, "check")
	strict := fs.Bool("strict", false, "also check finished documents and unused images")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	_, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	warns := append(append(append(w.SkillWarnings(), w.RuleWarnings(*strict)...), dictWarnings(w)...), itemWarnings(w)...)
	if *strict {
		warns = append(warns, w.UnusedImages()...)
	}
	return report(e, w, T("check"), warns...)
}

func cmdLs(e *Env) int {
	fs := newFlags(e, "ls")
	all := fs.Bool("all", false, "every scope")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	if *all {
		for _, s := range w.Scopes {
			fmt.Fprintln(e.Out, strings.Join(w.Render(s), "\n"))
			fmt.Fprintln(e.Out)
		}
		return ExitOK
	}
	fmt.Fprintln(e.Out, strings.Join(w.Render(w.Scope(r.Key)), "\n"))
	return ExitOK
}

func cmdFind(e *Env) int {
	fs := newFlags(e, "find")
	limit := fs.Int("limit", findLimit, "most body lines to print (0 = all)")
	metaOnly := fs.Bool("meta", false, "search IDs, titles and summaries only (no body lines)")
	all := fs.Bool("all", false, "search every project, not only the current one and common")
	stateF := fs.String("state", "", "only lines in items with this status (proposed, confirmed, superseded, deprecated)")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	// "날씨 시뮬레이션"처럼 따옴표로 묶어 준 말도 낱말로 나눈다 (낱말은 모두 들어 있어야 맞음).
	var terms []string
	for _, a := range args {
		for _, f := range strings.Fields(a) {
			terms = append(terms, strings.ToLower(f))
		}
	}
	if len(terms) == 0 {
		fmt.Fprintln(e.Err, T("usage: llmw find <query>"))
		return ExitUsage
	}
	if *stateF != "" && !wiki.ItemStates[*stateF] {
		return e.fail(fmt.Errorf(T("item status must be one of %s"), strings.Join(wiki.SortedKeys(wiki.ItemStates), " ")))
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	eng := searchEngine()
	q := engine.Query{Terms: terms, Scopes: findScopes(w, r.Key, *all), Rank: os.Getenv("LLMW_FIND_RANK")}
	if !dictOff() {
		q.Synonyms = dict.Synonyms(scopeDicts(w, q.Scopes, r.Key)...)
		q.Terms = dict.MergePhrases(q.Terms, q.Synonyms)
	}
	hits := 0
	for _, d := range eng.Meta(w, q) {
		if *stateF != "" && !docHasState(w, d, *stateF) {
			continue
		}
		fmt.Fprintf(e.Out, "%s [%s] %s — %s%s\n", wiki.Ref(d, r.Key), d.Status, d.Title, d.Summary, w.SkillNote(d))
		hits++
	}
	if *metaOnly {
		if hits == 0 {
			fmt.Fprintln(e.Out, T("not in any front matter. To search bodies too: grep -rn '<query>' --include='*.md' ."))
		}
		return ExitOK
	}
	notes, groups := findBodyLines(eng, w, q, r.Key, *stateF)
	total := 0
	for _, g := range groups {
		total += len(g.lines)
	}
	if (len(notes) > 0 || total > 0) && hits > 0 {
		fmt.Fprintln(e.Out)
	}
	for _, n := range notes {
		fmt.Fprintln(e.Out, n)
	}
	shown := printGroups(e, groups, *limit)
	if more := total - shown; more > 0 {
		fmt.Fprintf(e.Out, T("… %d more body lines (--limit 0 for all, or add a word)\n"), more)
	}
	if hits == 0 && total == 0 {
		fmt.Fprintln(e.Out, T("no matches in front matter or bodies"))
	}
	return ExitOK
}

// findScopes는 find가 찾는 범위: 현재 프로젝트 → 공용. 공용 세션이거나 --all이면 모든 범위.
func findScopes(w *wiki.Wiki, here string, all bool) []*wiki.Scope {
	if here == wiki.Common || all {
		return w.Scopes
	}
	var out []*wiki.Scope
	for _, k := range []string{here, wiki.Common} {
		if s := w.Scope(k); s != nil {
			out = append(out, s)
		}
	}
	return out
}

// findLimit은 find가 기본으로 보여주는 본문 줄 수.
const findLimit = 20

// findPerDoc은 한 문서에서 먼저 보여주는 줄 수. 나머지는 "이 문서에 N줄 더"로 센다.
// 한 문서가 줄을 다 차지해 다른 문서의 답이 밀려나지 않게 한다.
const findPerDoc = 3

// findHeadingMax는 줄 앞에 붙이는 제목을 자를 글자 수.
const findHeadingMax = 40

// findLineMax는 본문 한 줄을 자를 글자 수 (룬).
const findLineMax = 240

type findLine struct {
	n, score int
	text     string
}

type findGroup struct {
	ref   string
	best  int
	lines []findLine // 점수 높은 순 (같으면 줄 순서)
}

// printGroups는 문서별로 묶어 찍는다. 먼저 문서마다 앞 findPerDoc줄, 줄이 남으면 둘째 바퀴에서 나머지.
// 문서 안에서는 줄 번호 순서로 보인다. 찍은 줄 수를 돌려준다.
func printGroups(e *Env, groups []findGroup, limit int) int {
	if limit <= 0 {
		limit = int(^uint(0) >> 1)
	}
	take := make([]int, len(groups))
	left := limit
	for pass := 0; pass < 2 && left > 0; pass++ {
		for i, g := range groups {
			want := len(g.lines)
			if pass == 0 && want > findPerDoc {
				want = findPerDoc
			}
			add := want - take[i]
			if add > left {
				add = left
			}
			if add > 0 {
				take[i] += add
				left -= add
			}
			if left == 0 {
				break
			}
		}
	}
	shown := 0
	for i, g := range groups {
		if take[i] == 0 {
			continue
		}
		ls := append([]findLine{}, g.lines[:take[i]]...)
		sort.Slice(ls, func(a, b int) bool { return ls[a].n < ls[b].n })
		for _, l := range ls {
			fmt.Fprintf(e.Out, "%s:%d %s\n", g.ref, l.n, l.text)
		}
		if rest := len(g.lines) - take[i]; rest > 0 {
			fmt.Fprintf(e.Out, T("  … %d more lines in %s\n"), rest, g.ref)
		}
		shown += take[i]
	}
	return shown
}

// findBodyLines는 엔진이 찾은 본문 줄을 find 출력 모양으로 바꾼다.
// 한 줄: <줄 번호> [<가장 가까운 제목>] <줄>. 줄 번호는 머리말을 포함한 파일 기준이라 sed -n으로 바로 열 수 있다.
// notes는 넓혀 찾은 항목 별칭 안내 ("(item: 사과 = fruit.apple)").
// state가 있으면 그 상태인 항목 안의 줄만. 사전에 항목 상태가 있는 문서는 제목 꼬리표에 상태를 붙인다 ([비밀번호 · 확정]).
func findBodyLines(eng engine.Searcher, w *wiki.Wiki, q engine.Query, here, state string) ([]string, []findGroup) {
	alias, docs := eng.Lines(w, q)
	var notes []string
	for _, t := range q.Terms {
		if ids := alias[t]; len(ids) > 0 {
			notes = append(notes, fmt.Sprintf(T("(item: %s = %s)"), t, strings.Join(ids, ", ")))
		}
		if syn := q.Synonyms[t]; len(syn) > 0 {
			notes = append(notes, fmt.Sprintf(T("(dictionary: %s = %s)"), t, strings.Join(syn, ", ")))
		}
	}
	groups := make([]findGroup, 0, len(docs))
	for _, dl := range docs {
		g := findGroup{ref: wiki.Ref(dl.Doc, here), best: dl.Best}
		di, _ := loadItems(w, dl.Doc)
		showState := di != nil && di.hasItems()
		for _, l := range dl.Lines {
			st, by := wiki.DocDefaultState(dl.Doc.Status), ""
			if di != nil {
				st, by, _ = di.stateAt(l.N)
			}
			if state != "" && st != state {
				continue
			}
			tag := ""
			if l.Heading != "" {
				tag = clipRunes(l.Heading, findHeadingMax)
			}
			if showState {
				if tag != "" {
					tag += " · "
				}
				tag += stateLabel(st, by)
			}
			if tag != "" {
				tag = "[" + tag + "] "
			}
			g.lines = append(g.lines, findLine{l.N, l.Score, tag + clipRunes(l.Text, findLineMax)})
		}
		if len(g.lines) > 0 {
			groups = append(groups, g)
		}
	}
	return notes, groups
}

// searchEngine은 find가 쓰는 검색 엔진. 지금은 늘 기본 엔진 (고르기는 SPEC-llmw-engines 2단계).
func searchEngine() engine.Searcher { return engine.Default() }

func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func (e *Env) doc(name string) (*wiki.Wiki, *wiki.Doc, int) {
	if len(e.Args) != 1 {
		fmt.Fprintf(e.Err, T("usage: llmw %s <ID>\n"), name)
		return nil, nil, ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return nil, nil, e.fail(err)
	}
	d := w.Resolve(e.Args[0], r.Key)
	if d == nil {
		return nil, nil, e.fail(fmt.Errorf(T("%s not found (scope: %s)"), e.Args[0], r.Key))
	}
	return w, d, ExitOK
}

func cmdPath(e *Env) int {
	_, d, code := e.doc("path")
	if d == nil {
		return code
	}
	fmt.Fprintln(e.Out, d.Path)
	return ExitOK
}

var sectionRE = regexp.MustCompile(`(?m)^## `)

func cmdShow(e *Env) int {
	fs := newFlags(e, "show")
	full := fs.Bool("full", false, "show everything")
	images := fs.Bool("images", false, "print only the full paths of the document's image files (for agents that can read images)")
	parts := fs.Bool("parts", false, "print only the item status of each heading")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	ref := ""
	if len(args) == 1 {
		args[0], ref = splitAddr(args[0])
	}
	e.Args = args
	w, d, code := e.doc("show")
	if d == nil {
		return code
	}
	if ref != "" {
		return showItem(e, w, d, ref) // 항목 하나만: llmw show SPEC-x#i3
	}
	if *parts {
		return showParts(e, w, d)
	}
	di, _ := loadItems(w, d)
	if *images {
		seen := map[string]bool{}
		for _, im := range d.Images {
			if im.Path != "" && !seen[im.Path] {
				seen[im.Path] = true
				fmt.Fprintln(e.Out, filepath.Join(w.Root, filepath.FromSlash(im.Path)))
			}
		}
		return ExitOK
	}
	b, err := store.ReadFile(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
	if err != nil {
		return e.fail(err)
	}
	text := wiki.NormalizeNewlines(string(b))
	fmt.Fprintf(e.Out, "# %s\n", d.Path)
	if *full {
		if di != nil {
			text = di.annotate(text, 1) // 숨김 ID가 있는 제목 끝에 [상태] (출력에만)
		}
		fmt.Fprintln(e.Out, text)
		if note := skillLine(w, d); note != "" {
			fmt.Fprintln(e.Out, note)
		}
		return ExitOK
	}
	end := 3 // wiki.py: text.find("\n---", 3) + 4, 못 찾으면 -1 + 4
	if len(text) < 3 {
		end = len(text)
	} else if i := strings.Index(text[3:], "\n---"); i >= 0 {
		end = i + 3 + 4
	}
	head, body := text[:end], strings.TrimSpace(text[end:])
	// 본문을 "## " 제목마다 나눈다.
	var secs []string
	idx := sectionRE.FindAllStringIndex(body, -1)
	prev := 0
	for _, m := range idx {
		if m[0] > prev {
			secs = append(secs, body[prev:m[0]])
		}
		prev = m[0]
	}
	secs = append(secs, body[prev:])
	first, firstAt := body, -1
	for i, s := range secs {
		if strings.HasPrefix(s, "## ") {
			first, firstAt = s, i
			break
		}
	}
	fmt.Fprintln(e.Out, head)
	if di != nil && di.hasItems() {
		fmt.Fprintf(e.Out, T("items: %s — llmw show %s --parts\n"), di.counts(), d.ID)
	}
	if note := skillLine(w, d); note != "" {
		fmt.Fprintln(e.Out, note)
	}
	for _, l := range imageLines(w, d) {
		fmt.Fprintln(e.Out, l)
	}
	fmt.Fprintln(e.Out)
	fmt.Fprintln(e.Out, strings.TrimSpace(first))
	var rest []string
	for i, s := range secs {
		if i != firstAt && strings.HasPrefix(s, "## ") {
			rest = append(rest, strings.SplitN(s, "\n", 2)[0][3:])
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(e.Out, T("\n(sections left out: %s — --full shows all)\n"), strings.Join(rest, ", "))
	}
	return ExitOK
}

// imageLines는 show가 머리말 아래에 붙이는 이미지 목록: 경로, 크기, 대체 글 한 줄씩. 이미지 내용은 넣지 않는다.
func imageLines(w *wiki.Wiki, d *wiki.Doc) []string {
	var out []string
	seen := map[string]bool{}
	for _, im := range d.Images {
		if seen[im.Target] {
			continue
		}
		seen[im.Target] = true
		size := C("missing")
		switch {
		case im.Remote:
			size = C("outside, not loaded")
		case im.Path == "":
			size = C("bad path")
		default:
			if st, err := os.Stat(filepath.Join(w.Root, filepath.FromSlash(im.Path))); err == nil {
				size = sizeText(st.Size())
			}
		}
		target := im.Path
		if target == "" {
			target = im.Target
		}
		out = append(out, fmt.Sprintf(C("→ image: %s (%s) — %s"), target, size, im.Alt))
	}
	if len(out) > 0 {
		out = append(out, fmt.Sprintf(C("→ llmw show --images %s gives the file paths, if you can read images"), d.ID))
	}
	return out
}

// skillLine은 show가 머리말 아래에 붙이는 스킬 안내. 머리말에는 ID만 있으므로 이름으로 풀어 준다.
func skillLine(w *wiki.Wiki, d *wiki.Doc) string {
	names, unknown := w.DocSkills(d)
	switch {
	case len(names) > 0:
		return fmt.Sprintf(C("→ skill: %s (load it before working on this document)"), strings.Join(names, ", "))
	case len(unknown) > 0:
		return fmt.Sprintf(C("→ skill: unknown ID %s (llmw skill)"), strings.Join(unknown, ", "))
	}
	return ""
}
