package app

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// 검색 비교 시험 (위키 SPEC-search-bench). testdata/bench/wiki는 가상의 회사 세 도구
// (사내 메신저 talk, 스케줄 관리 도구 cal, 사내 결재 도구 sign)와 공용 범위로 만든 예시 위키이고,
// testdata/bench/queries.tsv는 정답 줄을 정해 둔 질문이다. 실제 프로젝트 데이터는 쓰지 않는다.
//
// 보통 go test에서는 질문 파일이 맞는지와 기본 방식의 최저선만 본다. 표를 보려면:
//
//	LLMW_BENCH=1 go test ./internal/app -run TestSearchBench -v

type benchQuery struct {
	n, kind, project string
	words            []string
	gold             []benchGold
}

type benchGold struct{ ref, text string }

func loadBench(t *testing.T) (string, []benchQuery) {
	t.Helper()
	dir := filepath.Join("testdata", "bench")
	f, err := os.Open(filepath.Join(dir, "queries.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var qs []benchQuery
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 5 {
			t.Fatalf("queries.tsv: 칸이 5개가 아님: %q", line)
		}
		q := benchQuery{n: c[0], kind: c[1], project: c[2], words: strings.Fields(c[3])}
		if c[4] == "-" { // 정답 없는 말 (none)
			qs = append(qs, q)
			continue
		}
		for _, g := range strings.Split(c[4], " || ") {
			ref, text, ok := strings.Cut(g, "~")
			if !ok {
				t.Fatalf("queries.tsv %s: 정답에 ~ 없음", c[0])
			}
			q.gold = append(q.gold, benchGold{ref, text})
		}
		qs = append(qs, q)
	}
	return filepath.Join(dir, "wiki"), qs
}

type benchResult struct {
	found, top1, top3, zero int
	wrong                   int // 정답 없는 말에 무엇이든 내놓은 횟수
	bytes, lines            int
	byKind                  map[string]int
}

// goldAt은 출력에서 정답 줄이 처음 나온 결과 순번 (1부터). 없으면 0.
// 같은 범위 문서는 ID만, 머리말 줄은 범위:ID로 찍힐 수 있어 둘 다 받는다.
func goldAt(out, project string, gold []benchGold) int {
	k := 0
	for _, l := range strings.Split(out, "\n") {
		if l == "" || strings.HasPrefix(l, "(") || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "…") {
			continue
		}
		k++
		for _, g := range gold {
			for _, ref := range []string{g.ref, project + ":" + g.ref} {
				if (strings.HasPrefix(l, ref+":") || strings.HasPrefix(l, ref+" ")) && strings.Contains(l, g.text) {
					return k
				}
			}
		}
	}
	return 0
}

func runBench(t *testing.T, wikiDir string, qs []benchQuery, dictOn bool, rank string) benchResult {
	t.Helper()
	t.Setenv("LLMW_DICT_OFF", map[bool]string{true: "", false: "1"}[dictOn])
	t.Setenv("LLMW_FIND_RANK", rank)
	r := benchResult{byKind: map[string]int{}}
	for _, q := range qs {
		args := []string{"--wiki", wikiDir}
		if q.project != "common" {
			args = append(args, "-p", q.project)
		}
		args = append(append(args, "find"), q.words...)
		code, out, errw := run(args...)
		if code != ExitOK {
			t.Fatalf("%s: find 실패 %d %s", q.n, code, errw)
		}
		empty := strings.Contains(out, "no matches") || strings.Contains(out, "머리말에도 본문에도 없음")
		if len(q.gold) == 0 {
			if !empty {
				r.wrong++
			}
			continue
		}
		r.bytes += len(out)
		r.lines += strings.Count(out, "\n")
		if empty {
			r.zero++
		}
		if at := goldAt(out, q.project, q.gold); at > 0 {
			r.found++
			r.byKind[q.kind]++
			if at == 1 {
				r.top1++
			}
			if at <= 3 {
				r.top3++
			}
		}
	}
	return r
}

func TestSearchBench(t *testing.T) {
	wikiDir, qs := loadBench(t)
	nAns, nNone := benchCounts(qs)
	if nAns < 50 || nNone < 10 {
		t.Fatalf("정답 있는 질문 %d개, 없는 말 %d개: 50개·10개 이상이어야 함", nAns, nNone)
	}
	// 정답 줄이 실제 문서에 있는지
	for _, q := range qs {
		if len(q.gold) == 0 && q.kind != "none" {
			t.Fatalf("%s: 정답 없음(-)은 none 갈래만", q.n)
		}
		for _, g := range q.gold {
			scope, id, ok := strings.Cut(g.ref, ":")
			if !ok {
				scope, id = q.project, g.ref
			}
			base := wikiDir
			if scope != "common" {
				base = filepath.Join(wikiDir, "projects", scope)
			}
			ms, _ := filepath.Glob(filepath.Join(base, "*", id+".md"))
			if len(ms) != 1 {
				t.Fatalf("%s: 정답 문서 %s 없음", q.n, g.ref)
			}
			b, _ := os.ReadFile(ms[0])
			if !strings.Contains(string(b), g.text) {
				t.Fatalf("%s: %s에 %q 없음", q.n, g.ref, g.text)
			}
		}
	}
	base := runBench(t, wikiDir, qs, false, "plain")
	if base.found < 20 {
		t.Fatalf("옛 기본 방식이 %d/%d만 찾음", base.found, nAns)
	}
	// 지금 기본(mix,heading, 사전 켬): 많이 찾고, 답이 없는 말에는 조용해야 한다
	if d := runBench(t, wikiDir, qs, true, ""); d.found < 50 || d.wrong > 1 {
		t.Fatalf("기본 방식: %d/%d 찾음, 정답 없는 말 %d/%d에 건넴", d.found, nAns, d.wrong, nNone)
	}
	if os.Getenv("LLMW_BENCH") == "" {
		return
	}
	type cfg struct {
		name string
		dict bool
		rank string
	}
	cfgs := []cfg{
		{"옛 기본(plain), 사전 끔", false, "plain"},
		{"옛 기본(plain), 사전 켬", true, "plain"},
		{"mix", true, "mix"},
		{"heading", true, "heading"},
		{"near", true, "near"},
		{"title", true, "title"},
		{"state", true, "state"},
		{"mix+heading", true, "mix,heading"},
		{"mix+heading+state", true, "mix,heading,state"},
		{"모두", true, "mix,heading,near,title,state"},
		{"모두, 사전 끔", false, "mix,heading,near,title,state"},
	}
	kinds := map[string]int{}
	for _, q := range qs {
		if len(q.gold) > 0 {
			kinds[q.kind]++
		}
	}
	var ks []string
	for k := range kinds {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	head := fmt.Sprintf("| 방식 | 찾음 | 1위 | 3위 안 | 결과 없음 | 잘못 건넴(%d) | 평균 출력(바이트) | 평균 줄 |", nNone)
	sep := "| --- | --- | --- | --- | --- | --- | --- | --- |"
	for _, k := range ks {
		head += fmt.Sprintf(" %s(%d) |", k, kinds[k])
		sep += " --- |"
	}
	fmt.Printf("정답 있는 질문 %d개, 정답 없는 말 %d개\n\n%s\n%s\n", nAns, nNone, head, sep)
	for _, c := range cfgs {
		r := runBench(t, wikiDir, qs, c.dict, c.rank)
		row := fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %.1f |", c.name, r.found, r.top1, r.top3, r.zero, r.wrong, r.bytes/nAns, float64(r.lines)/float64(nAns))
		for _, k := range ks {
			row += fmt.Sprintf(" %d |", r.byKind[k])
		}
		fmt.Println(row)
	}
}

func benchCounts(qs []benchQuery) (answer, none int) {
	for _, q := range qs {
		if len(q.gold) == 0 {
			none++
		} else {
			answer++
		}
	}
	return
}

// promptBench는 입력 훅(llmw prompt)이 건넨 문서를 잰다. 정답 문서가 건넨 목록에 있으면 맞음,
// 정답 없는 말에 무엇이든 건네면 잘못 건넴. 정답 있는 질문에 잘못된 문서만 건넨 것도 따로 센다.
type promptResult struct {
	hit, silent, miss, wrong int
	byKind                   map[string]int
	docs, bytes              int
}

func runPromptBench(t *testing.T, wikiDir string, qs []benchQuery) promptResult {
	t.Helper()
	r := promptResult{byKind: map[string]int{}}
	for _, q := range qs {
		args := []string{"--wiki", wikiDir}
		if q.project != "common" {
			args = append(args, "-p", q.project)
		}
		args = append(append(args, "prompt"), strings.Join(q.words, " "))
		code, out, errw := run(args...)
		if code != ExitOK {
			t.Fatalf("%s: prompt 실패 %d %s", q.n, code, errw)
		}
		var given []string
		for _, l := range strings.Split(out, "\n") {
			if rest, ok := strings.CutPrefix(l, "- "); ok {
				id, _, _ := strings.Cut(rest, " ")
				given = append(given, id)
			}
		}
		if len(q.gold) == 0 {
			if len(given) > 0 {
				r.wrong++
				if testing.Verbose() {
					fmt.Printf("  잘못 건넴 %s %q → %v\n", q.n, strings.Join(q.words, " "), given)
				}
			}
			continue
		}
		r.docs += len(given)
		r.bytes += len(out)
		if len(given) == 0 {
			r.silent++
			continue
		}
		ok := false
		for _, id := range given {
			for _, g := range q.gold {
				if id == g.ref || id == q.project+":"+g.ref || (q.project == "common" && "common:"+id == g.ref) {
					ok = true
				}
			}
		}
		if ok {
			r.hit++
			r.byKind[q.kind]++
		} else {
			r.miss++
		}
	}
	return r
}

func TestPromptBench(t *testing.T) {
	wikiDir, qs := loadBench(t)
	nAns, nNone := benchCounts(qs)
	r := runPromptBench(t, wikiDir, qs)
	// 최저선: 정답 없는 말에 건넨 것이 20%를 넘지 않고, 정답 있는 질문의 절반 넘게 정답 문서를 건넨다
	if r.wrong*5 > nNone {
		t.Fatalf("정답 없는 말 %d개 중 %d개에 문서를 건넴", nNone, r.wrong)
	}
	if r.hit*2 < nAns {
		t.Fatalf("정답 있는 질문 %d개 중 %d개만 정답 문서를 건넴", nAns, r.hit)
	}
	if os.Getenv("LLMW_BENCH") == "" {
		return
	}
	fmt.Printf("입력 훅: 정답 있는 질문 %d개, 정답 없는 말 %d개\n\n", nAns, nNone)
	fmt.Println("| 정답 문서 건넴 | 조용함 | 다른 문서만 건넴 | 잘못 건넴(정답 없는 말) | 평균 건넨 문서 수 | 평균 출력(바이트) |")
	fmt.Println("| --- | --- | --- | --- | --- | --- |")
	fmt.Printf("| %d | %d | %d | %d | %.1f | %d |\n\n", r.hit, r.silent, r.miss, r.wrong,
		float64(r.docs)/float64(nAns), r.bytes/nAns)
	var ks []string
	for k := range r.byKind {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("%s %d  ", k, r.byKind[k])
	}
	fmt.Println()
}
