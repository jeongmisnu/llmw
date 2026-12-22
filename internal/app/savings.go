package app

// savings: llmw를 쓰면 AI가 읽는 토큰이 얼마나 줄어드는지 사용자 자기 위키로 재 본다 (위키 SPEC-llmw-savings).
//
// LLM을 부르지 않는다. 위키 본문에서 질문(낱말 두 개와 그 답 줄)을 뽑고, 같은 질문을 두 방식으로 재현해
// AI가 읽게 되는 글자 수를 비교한다.
//   - llmw 없이: grep으로 두 낱말이 든 줄 → 가장 잘 맞는 파일을 40줄 읽기 (답이 없으면 다음 파일, 3개까지)
//   - llmw로:    llmw find <낱말 둘> → 답 줄이 없으면 llmw show <ID> → 그래도 없으면 llmw 없이 쪽과 같은 grep·읽기
//   - llmw 쪽에는 세션 시작 때 읽는 llmw context를 질문 5개마다 한 번 더한다
// 질문은 위키 내용으로 정해지므로 같은 위키면 늘 같은 결과가 나온다.

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "savings", usage: "savings [-n N] [--docs <folder>] [--verbose]",
		summary: "estimate how many tokens llmw saves on your own wiki (no LLM, nothing sent)", v1: true, run: cmdSavings})
}

const (
	savingsDefaultN   = 20  // 기본 질문 수
	savingsGrepMax    = 100 // grep 출력은 100줄에서 자른다 (AI 도구가 보통 자르는 정도)
	savingsWindow     = 40  // 파일을 열 때 읽는 줄 수 (sed -n a,b)
	savingsReadFiles  = 3   // llmw 없이 답을 찾으려 여는 파일 수 상한
	savingsPerSession = 5   // llmw context를 한 번 읽는 질문 수
	savingsMinLines   = 5   // 질문을 이만큼 못 뽑으면 재지 않는다
)

type savingsQ struct {
	doc   *wiki.Doc
	file  []string // 파일 전체 줄 (머리말 포함)
	line  int      // 답 줄 (0부터)
	words []string // 검색어 둘 (소문자). words[0]이 더 드문 말
}

type savingsFile struct {
	path  string // 출력에 쓰는 경로 (위키 또는 --docs 기준)
	lines []string
}

type savingsSide struct {
	bytes, tokens, found, calls int
}

func cmdSavings(e *Env) int {
	fs := newFlags(e, "savings")
	n := fs.Int("n", savingsDefaultN, "number of questions")
	docs := fs.String("docs", "", "compare with these files instead of the wiki's own files (e.g. docs/)")
	verbose := fs.Bool("verbose", false, "print every question and what each side read")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) > 0 || *n < 1 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("savings").usage))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	scopes := findScopes(w, r.Key, false)
	var corpus []savingsFile
	for _, s := range scopes {
		for _, d := range s.Docs {
			if t, err := w.ReadDoc(d); err == nil {
				corpus = append(corpus, savingsFile{d.Path, strings.Split(wiki.NormalizeNewlines(t), "\n")})
			}
		}
	}
	qs := savingsQuestions(w, scopes, corpus, *n)
	if len(qs) < savingsMinLines {
		fmt.Fprintf(e.Out, T("Not enough text to measure yet (%d questions found, need %d). Try again when the wiki has more documents.\n"), len(qs), savingsMinLines)
		return ExitOK
	}
	base := corpus
	if *docs != "" {
		base, err = savingsReadDir(*docs)
		if err != nil {
			return e.fail(err)
		}
		if len(base) == 0 {
			return e.fail(fmt.Errorf(T("no .md or .txt files in %s"), *docs))
		}
	}

	run := func(args ...string) string {
		var out bytes.Buffer
		c := lookup(args[0])
		g := e.Global
		g.NoColor = true
		c.run(&Env{Args: args[1:], Out: &out, Err: io.Discard, Global: g, replay: true})
		return out.String()
	}
	p := e.paint(e.Out)
	var without, with savingsSide
	for i, q := range qs {
		answer := strings.TrimSpace(q.file[q.line])
		// llmw 없이
		callsBefore := without.calls
		var wo strings.Builder
		wo.WriteString(savingsGrep(base, q.words))
		without.calls++
		woFound := false
		for _, f := range savingsPick(base, q.words) {
			at := savingsBest(f.lines, q.words)
			win := savingsWin(f.lines, at)
			wo.WriteString(win)
			without.calls++
			if strings.Contains(win, answer) {
				woFound = true
				break
			}
		}
		// llmw로
		var wi strings.Builder
		ref := wiki.Ref(q.doc, r.Key)
		out := run("find", q.words[0], q.words[1])
		wi.WriteString(out)
		with.calls++
		wiFound := strings.Contains(out, fmt.Sprintf("%s:%d ", ref, q.line+1))
		if !wiFound {
			out = run("show", ref)
			wi.WriteString(out)
			with.calls++
			wiFound = strings.Contains(out, answer)
		}
		if !wiFound {
			// find·show로 못 찾으면 llmw 없이 쪽과 똑같이 grep하고 파일을 연다.
			wi.WriteString(wo.String())
			with.calls += without.calls - callsBefore
			wiFound = woFound
		}
		without.add(wo.String(), woFound)
		with.add(wi.String(), wiFound)
		if *verbose {
			fmt.Fprintf(e.Out, "%2d. %s %s  (%s:%d)  %s %s → %s %s\n", i+1, q.words[0], q.words[1], ref, q.line+1,
				T("without"), kb(wo.Len()), T("with llmw"), kb(wi.Len()))
		}
	}
	ctx := run("context")
	sessions := (len(qs) + savingsPerSession - 1) / savingsPerSession
	for i := 0; i < sessions; i++ {
		with.bytes += len(ctx)
		with.tokens += EstTokens(ctx)
	}
	with.calls += sessions
	if *verbose {
		fmt.Fprintln(e.Out)
	}

	nq := len(qs)
	label := T("this wiki's own files")
	if *docs != "" {
		label = *docs
	}
	scopeName := r.Key
	if r.Key != wiki.Common {
		scopeName = r.Key + " + " + wiki.Common
	}
	fmt.Fprintf(e.Out, T("%d questions from %s (%d documents), replayed without an LLM\n\n"), nq, scopeName, len(corpus))
	row := func(name, a, b string) {
		fmt.Fprintf(e.Out, "%s %s %s\n", term.Pad(name, 24), savingsRight(a, 14), savingsRight(b, 14))
	}
	row("", T("without llmw"), T("with llmw"))
	row(T("read per question"), kb(without.bytes/nq), kb(with.bytes/nq))
	row(T("tokens, all questions"), ktok(without.tokens), ktok(with.tokens))
	row(T("tool calls"), fmt.Sprint(without.calls), fmt.Sprint(with.calls))
	row(T("answer line reached"), fmt.Sprintf("%d/%d", without.found, nq), fmt.Sprintf("%d/%d", with.found, nq))
	fmt.Fprintln(e.Out)
	if without.tokens > 0 {
		pct := 100 * (without.tokens - with.tokens) / without.tokens
		if pct >= 0 {
			fmt.Fprintln(e.Out, p.Bold(fmt.Sprintf(T("Tokens read: %d%% fewer with llmw (estimate)"), pct)))
		} else {
			fmt.Fprintln(e.Out, p.Bold(fmt.Sprintf(T("Tokens read: %d%% more with llmw (estimate)"), -pct)))
		}
	}
	fmt.Fprintf(e.Out, T("Compared with: %s. llmw side includes llmw context once per %d questions.\n"), label, savingsPerSession)
	fmt.Fprintln(e.Out, T("Only what the AI reads to find answers is counted, not the fixed part of each session. How it works: llmw savings --help"))
	return ExitOK
}

func (s *savingsSide) add(text string, found bool) {
	s.bytes += len(text)
	s.tokens += EstTokens(text)
	if found {
		s.found++
	}
}

// savingsRight는 화면 너비 n에 맞춰 오른쪽 정렬한다 (한글은 두 칸).
func savingsRight(s string, n int) string {
	if w := term.Width(s); w < n {
		return strings.Repeat(" ", n-w) + s
	}
	return s
}

func kb(n int) string { return fmt.Sprintf("%.1f KB", float64(n)/1024) }

func ktok(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%.1fk", float64(n)/1000)
}

// savingsWords는 한 줄의 낱말 (소문자, 글자·숫자만, 두 글자 이상, 숫자만인 말 제외).
func savingsWords(line string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(strings.ToLower(line), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(f)) < 2 || strings.IndexFunc(f, unicode.IsLetter) < 0 {
			continue
		}
		out = append(out, f)
	}
	return out
}

// savingsQuestions는 범위 문서 본문에서 질문을 뽑는다.
// 답 줄: 제목·표 구분선·코드 블록이 아닌, 낱말 여섯 개 이상인 줄.
// 검색어: 그 줄에서 사용자가 물을 법한 낱말 둘 (아래 설명). 그런 말이 둘 없으면 그 줄은 쓰지 않는다.
// 순서는 문서 ID와 줄로 만든 해시라 같은 위키면 늘 같은 질문이 나온다. 한 문서에서 둘까지.
func savingsQuestions(w *wiki.Wiki, scopes []*wiki.Scope, corpus []savingsFile, n int) []savingsQ {
	df := map[string]int{}
	for _, f := range corpus {
		seen := map[string]bool{}
		for _, l := range f.lines {
			for _, wd := range savingsWords(l) {
				if !seen[wd] {
					seen[wd] = true
					df[wd]++
				}
			}
		}
	}
	common := len(corpus) / 10
	if common < 3 {
		common = 3
	}
	type cand struct {
		q   savingsQ
		key uint64
	}
	var cands []cand
	for _, s := range scopes {
		for _, d := range s.Docs {
			t, err := w.ReadDoc(d)
			if err != nil {
				continue
			}
			lines := strings.Split(wiki.NormalizeNewlines(t), "\n")
			start, inCode := 0, false
			if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
				for start = 1; start < len(lines) && strings.TrimSpace(lines[start]) != "---"; start++ {
				}
				start++
			}
			for i := start; i < len(lines); i++ {
				l := strings.TrimSpace(lines[i])
				if strings.HasPrefix(l, "```") {
					inCode = !inCode
					continue
				}
				if inCode || l == "" || strings.HasPrefix(l, "#") || strings.Trim(l, "|-: ") == "" {
					continue
				}
				ws := savingsWords(l)
				if len(ws) < 6 {
					continue
				}
				uniq := map[string]bool{}
				var pick []string
				for _, wd := range ws {
					if !uniq[wd] {
						uniq[wd] = true
						pick = append(pick, wd)
					}
				}
				// 질문에 쓰는 말은 사용자가 물을 법한 말: 여러 문서에 나오지만 흔한 말(문서의 10% 넘게)은 아닌 말 중
				// 가장 널리 쓰인 둘. 한 문서에만 나오는 말은 오타·활용형이 많아 쓰지 않는다.
				var ok []string
				for _, wd := range pick {
					if df[wd] >= 2 && df[wd] <= common {
						ok = append(ok, wd)
					}
				}
				if len(ok) < 2 {
					continue
				}
				sort.SliceStable(ok, func(a, b int) bool { return df[ok[a]] > df[ok[b]] })
				ok = []string{ok[1], ok[0]} // 더 드문 말이 앞 (llmw 없이 쪽은 이 말로 grep)
				h := fnv.New64a()
				fmt.Fprintf(h, "%s:%d", d.Path, i)
				cands = append(cands, cand{savingsQ{d, lines, i, ok}, mix64(h.Sum64())})
			}
		}
	}
	sort.Slice(cands, func(a, b int) bool { return cands[a].key < cands[b].key })
	perDoc := map[*wiki.Doc]int{}
	var out []savingsQ
	for _, c := range cands {
		if len(out) == n {
			break
		}
		if perDoc[c.q.doc] >= 2 {
			continue
		}
		perDoc[c.q.doc]++
		out = append(out, c.q)
	}
	return out
}

// mix64는 해시 비트를 고루 섞는다 (splitmix64 마무리). FNV만으로는 이웃한 줄끼리 순서가 붙어 나온다.
func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

// savingsGrep은 grep -rn -i <드문 말> | grep -i <다른 말> 출력 (100줄까지).
// 두 말이 함께 든 줄이 없으면 드문 말만으로 찾은 출력 (AI가 말을 하나 빼고 다시 찾는 것).
func savingsGrep(files []savingsFile, words []string) string {
	if out := savingsGrepAll(files, words); out != "" {
		return out
	}
	return savingsGrepAll(files, words[:1])
}

func savingsGrepAll(files []savingsFile, words []string) string {
	var b strings.Builder
	n := 0
	for _, f := range files {
		for i, l := range f.lines {
			low := strings.ToLower(l)
			all := true
			for _, wd := range words {
				if !strings.Contains(low, wd) {
					all = false
					break
				}
			}
			if all {
				fmt.Fprintf(&b, "%s:%d:%s\n", f.path, i+1, l)
				if n++; n == savingsGrepMax {
					return b.String()
				}
			}
		}
	}
	return b.String()
}

// savingsPick은 grep 뒤에 AI가 열어 볼 파일: 두 낱말이 함께 든 줄이 많은 파일, 그다음 드문 낱말이 많이 나온 파일.
func savingsPick(files []savingsFile, words []string) []savingsFile {
	type sc struct {
		f        savingsFile
		both, rw int
	}
	var ss []sc
	for _, f := range files {
		s := sc{f: f}
		for _, l := range f.lines {
			low := strings.ToLower(l)
			if strings.Contains(low, words[0]) {
				s.rw++
				if strings.Contains(low, words[1]) {
					s.both++
				}
			}
		}
		if s.rw > 0 {
			ss = append(ss, s)
		}
	}
	sort.SliceStable(ss, func(a, b int) bool {
		if ss[a].both != ss[b].both {
			return ss[a].both > ss[b].both
		}
		return ss[a].rw > ss[b].rw
	})
	var out []savingsFile
	for i := 0; i < len(ss) && i < savingsReadFiles; i++ {
		out = append(out, ss[i].f)
	}
	return out
}

// savingsBest는 두 낱말이 함께 든 첫 줄, 없으면 드문 낱말이 든 첫 줄.
func savingsBest(lines []string, words []string) int {
	first := -1
	for i, l := range lines {
		low := strings.ToLower(l)
		if strings.Contains(low, words[0]) {
			if strings.Contains(low, words[1]) {
				return i
			}
			if first < 0 {
				first = i
			}
		}
	}
	if first < 0 {
		return 0
	}
	return first
}

// savingsWin은 at 줄 둘레 40줄 (앞 15줄, 뒤 25줄). sed -n a,b로 여는 것과 같다.
func savingsWin(lines []string, at int) string {
	a := at - 15
	if a < 0 {
		a = 0
	}
	b := a + savingsWindow
	if b > len(lines) {
		b = len(lines)
	}
	return strings.Join(lines[a:b], "\n") + "\n"
}

// savingsReadDir은 --docs 폴더의 .md·.txt 파일. 점·밑줄로 시작하는 파일과 폴더, node_modules는 건너뛴다.
func savingsReadDir(dir string) ([]savingsFile, error) {
	var out []savingsFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if path != dir && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "node_modules") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if ext := strings.ToLower(filepath.Ext(name)); ext != ".md" && ext != ".txt" {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out = append(out, savingsFile{filepath.ToSlash(rel), strings.Split(wiki.NormalizeNewlines(string(b)), "\n")})
		return nil
	})
	return out, err
}
