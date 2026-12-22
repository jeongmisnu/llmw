package builtin

import (
	"math"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 순위 방식 시험 (engine.Query.Rank). 쉼표로 여러 개를 함께 켠다. 비면 기본 방식(낱말이 모두 든 줄, 줄 안 낱말 수 순)이다.
//
//	mix     — BM25 점수 × 덮은 비율². 낱말이 하나만 든 줄도 후보지만, 낱말을 모두 덮은 줄이 하나라도 있으면 그것만 보이고
//	          없을 때만 일부만 맞은 줄을 rankPartialMax줄 보인다 (빗나간 검색만 살리고 출력은 키우지 않는다)
//	heading — 줄 위 절 제목(상위 제목 포함)에 든 낱말도 덮은 것으로 친다 (절 제목 색인)
//	near    — 줄 안에서 낱말이 가까이 붙어 있을수록 점수를 올린다 (최대 2배)
//	title   — 문서 ID·제목·요약에 든 낱말 비율만큼 그 문서 줄의 점수를 올린다 (최대 2배)
//	state   — 대체·폐기 문서와 "(대체됨)"·"(폐기)" 절의 줄 점수를 낮춘다
const (
	RankMix     = "mix"
	RankHeading = "heading"
	RankNear    = "near"
	RankTitle   = "title"
	RankState   = "state"
)

// rankPartialMax: mix에서 낱말을 모두 덮은 줄이 없을 때 보이는 일부만 맞은 줄 수.
const rankPartialMax = 8

// RankNames는 시험할 수 있는 순위 방식 이름.
var RankNames = []string{RankMix, RankHeading, RankNear, RankTitle, RankState}

type rankOpts map[string]bool

func parseRank(s string) rankOpts {
	o := rankOpts{}
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			o[f] = true
		}
	}
	return o
}

type rLine struct {
	doc     int
	n       int
	text    string
	low     string
	heading string // 바로 위 제목 (보여 주기용)
	chain   string // 상위 제목까지 이은 소문자 (heading 방식용)
}

type rDoc struct {
	d     *wiki.Doc
	text  string // ID·제목 (기본 방식과 같다)
	meta  string // ID·제목·요약 (title 방식)
	stale bool   // 대체·폐기 문서
}

// rankedLines는 Rank가 켜졌을 때의 Lines.
func rankedLines(docs []rDoc, lines []rLine, q engine.Query, alias map[string][]string) []engine.DocLines {
	o := parseRank(q.Rank)
	n := len(q.Terms)
	// BM25용 줄 통계
	var idf []float64
	avg := 1.0
	if o[RankMix] {
		df := make([]int, n)
		total := 0
		for _, l := range lines {
			total += len([]rune(l.low))
			for i, t := range q.Terms {
				if termCount(l.low, t, alias, q.Synonyms) > 0 {
					df[i]++
				}
			}
		}
		if len(lines) > 0 {
			avg = float64(total) / float64(len(lines))
		}
		idf = make([]float64, n)
		N := float64(len(lines))
		for i := range q.Terms {
			idf[i] = math.Log(1 + (N-float64(df[i])+0.5)/(float64(df[i])+0.5))
		}
	}
	type cand struct {
		l     rLine
		score float64
		full  bool
	}
	var cands []cand
	anyFull := false
	for _, l := range lines {
		dc := docs[l.doc]
		tf := make([]int, n)
		inLine, covered, fromHead := 0, 0, 0
		for i, t := range q.Terms {
			tf[i] = termCount(l.low, t, alias, q.Synonyms)
			switch {
			case tf[i] > 0:
				inLine++
				covered++
			case strings.Contains(dc.text, t) || synIn(dc.text, q.Synonyms[t]):
				covered++
			case o[RankHeading] && (strings.Contains(l.chain, t) || synIn(l.chain, q.Synonyms[t])):
				covered++
				fromHead++
			}
		}
		full := covered == n
		// 줄에 낱말이 하나도 없어도 절 제목(과 문서 제목)이 낱말을 모두 덮으면 그 절의 줄은 가장 낮은 점수로 후보
		headOnly := inLine == 0 && full && fromHead > 0
		if inLine == 0 && !headOnly {
			continue
		}
		if !full && (!o[RankMix] || !partialEnough(covered, n)) {
			continue
		}
		var s float64
		if headOnly {
			s = 0.01
		} else if o[RankMix] {
			const k1, b = 1.2, 0.3 // 표 한 줄에 정보가 몰리는 위키라 길이 벌점(b)을 약하게
			ln := float64(len([]rune(l.low)))
			for i := range q.Terms {
				if tf[i] == 0 {
					continue
				}
				f := float64(tf[i])
				s += idf[i] * f * (k1 + 1) / (f + k1*(1-b+b*ln/avg))
			}
			c := float64(covered) / float64(n)
			s *= c * c
		} else {
			s = float64(inLine)
		}
		if o[RankNear] && inLine >= 2 {
			s *= 1 + nearness(l.low, q.Terms, alias, q.Synonyms)
		}
		if o[RankTitle] {
			in := 0
			for _, t := range q.Terms {
				if strings.Contains(dc.meta, t) || synIn(dc.meta, q.Synonyms[t]) {
					in++
				}
			}
			s *= 1 + float64(in)/float64(n)
		}
		if o[RankState] && (dc.stale || staleHeading(l.chain)) {
			s *= 0.3
		}
		if full {
			anyFull = true
		}
		cands = append(cands, cand{l, s, full})
	}
	if o[RankMix] {
		keep := cands[:0]
		for _, c := range cands {
			if c.full == anyFull {
				keep = append(keep, c)
			}
		}
		cands = keep
		if !anyFull {
			sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
			if len(cands) > rankPartialMax {
				cands = cands[:rankPartialMax]
			}
		}
	}
	byDoc := map[int]*engine.DocLines{}
	var order []int
	for _, c := range cands {
		g := byDoc[c.l.doc]
		if g == nil {
			g = &engine.DocLines{Doc: docs[c.l.doc].d}
			byDoc[c.l.doc] = g
			order = append(order, c.l.doc)
		}
		sc := int(c.score*1000) + 1
		el := engine.Line{N: c.l.n, Score: sc, Text: c.l.text}
		if !strings.HasPrefix(c.l.text, "#") {
			el.Heading = c.l.heading
		}
		g.Lines = append(g.Lines, el)
		if sc > g.Best {
			g.Best = sc
		}
	}
	sort.Ints(order)
	groups := make([]engine.DocLines, 0, len(order))
	for _, i := range order {
		g := *byDoc[i]
		sort.SliceStable(g.Lines, func(a, b int) bool { return g.Lines[a].Score > g.Lines[b].Score })
		groups = append(groups, g)
	}
	sort.SliceStable(groups, func(a, b int) bool { return groups[a].Best > groups[b].Best })
	return groups
}

// partialEnough는 mix에서 낱말 일부만 덮은 줄을 후보로 둘지: 둘 이상, 그리고 60% 이상 덮어야 한다.
// 낱말 하나만 맞은 줄까지 내놓으면 위키에 답이 없는 말에도 늘 무언가를 건넨다 (SPEC-prompt-hook의 잘못 건넴).
func partialEnough(covered, n int) bool {
	return covered >= 2 && float64(covered) >= 0.6*float64(n)
}

// termCount는 낱말(또는 같은 말, 항목 ID)이 줄에 몇 번 있는지. 낱말 자체가 있으면 그 수, 없으면 대신하는 말의 수.
func termCount(low, t string, alias, syn map[string][]string) int {
	if c := strings.Count(low, t); c > 0 {
		return c
	}
	for _, x := range syn[t] {
		if p, ok := strings.CutSuffix(x, "*"); ok {
			if p != "" && strings.Contains(low, p) {
				return 1
			}
		} else if isID(x) {
			if containsID(low, x) {
				return 1
			}
		} else if c := strings.Count(low, x); c > 0 {
			return c
		}
	}
	for _, id := range alias[t] {
		if containsID(low, id) {
			return 1
		}
	}
	return 0
}

// termSpans는 낱말(또는 대신하는 말)이 줄에서 나온 자리 [시작, 끝) 들.
func termSpans(low, t string, alias, syn map[string][]string) [][2]int {
	words := []string{t}
	for _, x := range syn[t] {
		words = append(words, strings.TrimSuffix(x, "*"))
	}
	words = append(words, alias[t]...)
	var out [][2]int
	for _, w := range words {
		if w == "" {
			continue
		}
		for i := 0; ; {
			j := strings.Index(low[i:], w)
			if j < 0 {
				break
			}
			out = append(out, [2]int{i + j, i + j + len(w)})
			i += j + 1
		}
		if len(out) > 0 {
			break // 낱말 자체가 있으면 같은 말은 보지 않는다
		}
	}
	return out
}

// nearness는 줄에 든 낱말들이 얼마나 붙어 있는지 0~1. 1이면 낱말이 바로 이어져 있다.
func nearness(low string, terms []string, alias, syn map[string][]string) float64 {
	var sets [][][2]int
	need := 0
	for _, t := range terms {
		sp := termSpans(low, t, alias, syn)
		if len(sp) == 0 {
			continue
		}
		sets = append(sets, sp)
		need += sp[0][1] - sp[0][0]
	}
	if len(sets) < 2 {
		return 0
	}
	best := math.MaxInt
	// 첫 낱말의 자리마다, 다른 낱말의 가장 가까운 자리로 창을 만든다 (줄이 짧아 이걸로 충분하다)
	for _, a := range sets[0] {
		lo, hi := a[0], a[1]
		for _, s := range sets[1:] {
			bd, bs := math.MaxInt, s[0]
			for _, x := range s {
				d := abs(x[0] - a[0])
				if d < bd {
					bd, bs = d, x
				}
			}
			lo, hi = min(lo, bs[0]), max(hi, bs[1])
		}
		if hi-lo < best {
			best = hi - lo
		}
	}
	if best <= 0 {
		return 0
	}
	// 낱말 사이 빈칸·조사 정도의 틈은 붙은 것으로 본다
	return math.Min(1, float64(need+4*len(sets))/float64(best))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// staleHeading은 절 제목에 대체·폐기 표시가 있는지.
func staleHeading(chain string) bool {
	for _, m := range []string{"(대체됨", "(폐기", "(superseded", "(deprecated"} {
		if strings.Contains(chain, m) {
			return true
		}
	}
	return false
}

func newRDoc(d *wiki.Doc) rDoc {
	return rDoc{
		d:     d,
		text:  strings.ToLower(d.ID + " " + d.Title),
		meta:  strings.ToLower(d.ID + " " + d.Title + " " + d.Summary),
		stale: d.Status == "superseded" || d.Status == "deprecated",
	}
}

// bodyLines는 머리말 뒤 빈 줄이 아닌 줄과, 줄마다 위 제목들을 모은다.
func bodyLines(doc int, all []string) []rLine {
	i := 0
	if len(all) > 0 && strings.TrimSpace(all[0]) == "---" {
		for i = 1; i < len(all) && strings.TrimSpace(all[i]) != "---"; i++ {
		}
		i++
	}
	var heads [7]string
	heading := ""
	var out []rLine
	for ; i < len(all); i++ {
		line := strings.TrimSpace(all[i])
		if h := strings.TrimLeft(line, "#"); h != line && strings.HasPrefix(h, " ") {
			lv := len(line) - len(h)
			if lv < len(heads) {
				heads[lv] = strings.TrimSpace(h)
				for k := lv + 1; k < len(heads); k++ {
					heads[k] = ""
				}
			}
			heading = strings.TrimSpace(h)
		}
		if line == "" {
			continue
		}
		out = append(out, rLine{doc: doc, n: i + 1, text: line, low: strings.ToLower(line), heading: heading,
			chain: strings.ToLower(strings.Join(heads[:], " "))})
	}
	return out
}
