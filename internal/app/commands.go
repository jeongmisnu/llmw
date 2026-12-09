package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// ContextBudget은 llmw context의 기본 토큰 예산 (SPEC-llmw).
const ContextBudget = 1500

var stubs = map[string]bool{}

// stub은 아직 구현 전인 명령 자리를 만든다. 실행하면 종료 코드 3.
func stub(name, usage, summary string, v1 bool) {
	stubs[name] = true
	register(command{name: name, usage: usage, summary: summary, v1: v1, run: func(e *Env) int {
		fmt.Fprintf(e.Err, "llmw %s: 아직 구현 전.", name)
		if legacy[name] {
			fmt.Fprintf(e.Err, " 지금은 `./wiki %s`를 쓴다.", name)
		}
		fmt.Fprintln(e.Err)
		return ExitNotImplemented
	}})
}

func isStub(name string) bool { return stubs[name] }

// legacy는 scripts/wiki.py에 같은 이름이 있는 명령.
var legacy = map[string]bool{"new": true, "set": true, "supersede": true, "answer": true,
	"ls": true, "find": true, "show": true, "path": true, "index": true, "check": true, "project": true}

func init() {
	register(command{name: "where", usage: "where", summary: "찾은 위키 루트, 키, 근거", v1: true, run: cmdWhere})
	register(command{name: "index", usage: "index", summary: "모든 INDEX.md 다시 만들기", v1: true, run: cmdIndex})
	register(command{name: "check", usage: "check [--strict]", summary: "링크·ID·필수 필드·작성 규칙 검사 (파일 안 바꿈)", v1: true, run: cmdCheck})
	register(command{name: "ls", usage: "ls [--all]", summary: "현재 범위의 INDEX 보기", v1: true, run: cmdLs})
	register(command{name: "find", usage: "find <검색어>", summary: "모든 범위의 ID·제목·요약 검색", v1: true, run: cmdFind})
	register(command{name: "show", usage: "show <ID> [--full]", summary: "머리말 + 첫 섹션", v1: true, run: cmdShow})
	register(command{name: "path", usage: "path <ID>", summary: "문서 파일 경로", v1: true, run: cmdPath})

	register(command{name: "log", usage: "log [<ID>] [-n 30] [--all] [--sessions]", summary: "결정 이력 (날짜순). ID를 주면 계보·이력·관련 세션", v1: true, run: cmdLog})
	register(command{name: "renumber", usage: "renumber <ID> [--path 파일] [--refs ID,ID] [--dry-run]", summary: "번호 충돌 해결 (나중에 생긴 쪽에 다음 번호)", v1: true, run: cmdRenumber})
}

func cmdWhere(e *Env) int {
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, "위키: %s (%s)\n", r.Root, r.RootFrom)
	fmt.Fprintf(e.Out, "범위: %s (%s)\n", r.Key, r.KeyFrom)
	if r.Link != nil {
		fmt.Fprintf(e.Out, "연결 파일: %s\n", r.Link.File)
	}
	if !locate.KeyExists(r.Root, r.Key) {
		fmt.Fprintf(e.Out, "경고: projects/%s/PROJECT.md 없음\n", r.Key)
		return ExitFail
	}
	return ExitOK
}

func report(e *Env, w *wiki.Wiki, verb string, extra ...string) int {
	warns := append(append(append([]string{}, w.Warnings...), w.HistoryWarnings()...), extra...)
	fmt.Fprintf(e.Out, "%s: 프로젝트 %d개, 문서 %d개, 경고 %d개\n", verb, len(w.Scopes)-1, w.DocCount(), len(warns))
	for _, warn := range warns {
		fmt.Fprintf(e.Out, "  경고: %s\n", warn)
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
	return report(e, w, "INDEX 갱신")
}

func cmdCheck(e *Env) int {
	fs := newFlags(e, "check")
	strict := fs.Bool("strict", false, "끝맺은 문서도 작성 규칙 검사")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	_, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	return report(e, w, "검사", w.RuleWarnings(*strict)...)
}

func cmdLs(e *Env) int {
	fs := newFlags(e, "ls")
	all := fs.Bool("all", false, "모든 범위")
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
	if len(e.Args) != 1 {
		fmt.Fprintln(e.Err, "사용법: llmw find <검색어>")
		return ExitUsage
	}
	_, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	term := strings.ToLower(e.Args[0])
	hits := 0
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			if strings.Contains(strings.ToLower(d.ID+" "+d.Title+" "+d.Summary), term) {
				fmt.Fprintf(e.Out, "%s [%s] %s — %s\n", wiki.Ref(d, wiki.Common), d.Status, d.Title, d.Summary)
				hits++
			}
		}
	}
	if hits == 0 {
		fmt.Fprintln(e.Out, "머리말에는 없음. 본문까지 찾으려면: grep -rn '<검색어>' --include='*.md' .")
	}
	return ExitOK
}

func (e *Env) doc(name string) (*wiki.Wiki, *wiki.Doc, int) {
	if len(e.Args) != 1 {
		fmt.Fprintf(e.Err, "사용법: llmw %s <ID>\n", name)
		return nil, nil, ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return nil, nil, e.fail(err)
	}
	d := w.Resolve(e.Args[0], r.Key)
	if d == nil {
		return nil, nil, e.fail(fmt.Errorf("%s 을(를) 찾지 못함 (범위: %s)", e.Args[0], r.Key))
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
	full := fs.Bool("full", false, "전체 보기")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	e.Args = args
	w, d, code := e.doc("show")
	if d == nil {
		return code
	}
	b, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
	if err != nil {
		return e.fail(err)
	}
	text := wiki.NormalizeNewlines(string(b))
	fmt.Fprintf(e.Out, "# %s\n", d.Path)
	if *full {
		fmt.Fprintln(e.Out, text)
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
	fmt.Fprintln(e.Out)
	fmt.Fprintln(e.Out, strings.TrimSpace(first))
	var rest []string
	for i, s := range secs {
		if i != firstAt && strings.HasPrefix(s, "## ") {
			rest = append(rest, strings.SplitN(s, "\n", 2)[0][3:])
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(e.Out, "\n(생략된 섹션: %s — --full로 전체)\n", strings.Join(rest, ", "))
	}
	return ExitOK
}
