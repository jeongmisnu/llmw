package app

// find의 줄 점수 매기기. 시험용으로 방식을 고를 수 있다 (LLMW_FIND_MODE):
//   base   — 줄 안에 든 검색어 수, 검색어가 모두 있어야 맞음 (항목 ID 별칭 포함)
//   bm25   — 검색 엔진식 BM25 순위. 검색어가 하나만 있어도 후보, 드문 말이 많이 든 줄이 위로
//   bigram — base + 한국어 2글자 조각 맞춤과 조사 떼기 ("드워프는" → "드워프")
//   syn    — base + 용어 사전(glossary)의 동의어와 용어→ID
//   mix    — syn + bigram + bm25, 검색어를 많이 덮은 줄일수록 크게 올림

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

const (
	modeBase   = "base"
	modeBM25   = "bm25"
	modeBigram = "bigram"
	modeSyn    = "syn"
	modeMix    = "mix"
	modeMix2   = "mix2" // mix + 작은 출력: 다 맞는 줄이 있으면 그것만, 없을 때만 일부만 맞은 줄을 mix2PartialMax줄
)

// mix2PartialMax: mix2에서 낱말이 모두 든 줄이 하나도 없을 때 보여 주는 일부만 맞은 줄 수.
const mix2PartialMax = 8

func isMixMode(m string) bool { return m == modeMix || m == modeMix2 }

func findModeFromEnv() string {
	switch m := os.Getenv("LLMW_FIND_MODE"); m {
	case modeBM25, modeBigram, modeSyn, modeMix, modeMix2:
		return m
	}
	return modeBase
}

// pattern은 검색어 하나를 대신하는 말: 그대로, 항목 ID(경계 있음), 동의어, ID 앞부분(awaken.*).
type pattern struct {
	text   string
	id     bool // 항목 ID: 더 긴 ID의 일부면 안 맞음
	prefix bool // "awaken." 처럼 앞부분
	fuzzy  bool // 2글자 조각 맞춤 허용
}

type matcher struct {
	mode     string
	terms    []string
	pats     [][]pattern
	synNotes []string
	idf      []float64
	avgLen   float64
}

func newMatcher(mode string, w *wiki.Wiki, scopes []*wiki.Scope, terms []string, alias map[string][]string) *matcher {
	m := &matcher{mode: mode, terms: terms}
	useSyn := mode == modeSyn || isMixMode(mode)
	useBigram := mode == modeBigram || isMixMode(mode)
	var syn map[string][]string
	if useSyn {
		syn = glossarySynonyms(w, scopes)
		terms = mergePhrases(terms, syn)
		m.terms = terms
	}
	for _, t := range terms {
		base := t
		if useBigram {
			base = stripParticle(t)
		}
		ps := []pattern{{text: base, fuzzy: useBigram}}
		for _, id := range alias[t] {
			ps = append(ps, pattern{text: id, id: true})
		}
		if useSyn {
			var added []string
			for _, s := range syn[base] {
				if s == base {
					continue
				}
				if strings.HasSuffix(s, ".") {
					ps = append(ps, pattern{text: s, prefix: true})
				} else {
					ps = append(ps, pattern{text: s, id: isItemID(s), fuzzy: useBigram && !isItemID(s)})
				}
				added = append(added, s)
			}
			if len(added) > 0 {
				m.synNotes = append(m.synNotes, "(synonym: "+base+" = "+strings.Join(added, ", ")+")")
			}
		}
		m.pats = append(m.pats, ps)
	}
	return m
}

func (m *matcher) definesTerm(low string) bool {
	for _, mm := range itemIDRE.FindAllStringSubmatch(low, -1) {
		name := mm[2]
		for i, t := range m.terms {
			if name == t || name == m.pats[i][0].text {
				return true
			}
		}
	}
	return false
}

// missing는 어느 줄에도, 어느 문서 제목에도 없는 검색어.
func (m *matcher) missing(lows, docTexts []string) []string {
	var out []string
	for i, t := range m.terms {
		found := false
		for j, l := range lows {
			if m.tf(i, l) > 0 || m.inDoc(i, docTexts[j]) {
				found = true
				break
			}
		}
		if !found {
			out = append(out, t)
		}
	}
	return out
}

func (m *matcher) notes() []string { return m.synNotes }

// prepare는 BM25용 통계(줄마다 검색어가 든 비율, 평균 길이)를 모은다.
func (m *matcher) prepare(lines []string) {
	if m.mode != modeBM25 && !isMixMode(m.mode) {
		return
	}
	df := make([]int, len(m.terms))
	total := 0
	for _, l := range lines {
		total += len([]rune(l))
		for i := range m.terms {
			if m.tf(i, l) > 0 {
				df[i]++
			}
		}
	}
	n := float64(len(lines))
	if n == 0 {
		return
	}
	m.avgLen = float64(total) / n
	m.idf = make([]float64, len(m.terms))
	for i := range m.terms {
		m.idf[i] = math.Log(1 + (n-float64(df[i])+0.5)/(float64(df[i])+0.5))
	}
}

// tf는 검색어 i(또는 대신하는 말)가 줄에 몇 번 있는지.
func (m *matcher) tf(i int, low string) int {
	best := 0
	for _, p := range m.pats[i] {
		c := countPattern(low, p)
		if c > best {
			best = c
		}
	}
	return best
}

func countPattern(low string, p pattern) int {
	switch {
	case p.id:
		n := 0
		for i := 0; ; {
			j := strings.Index(low[i:], p.text)
			if j < 0 {
				return n
			}
			a, b := i+j, i+j+len(p.text)
			if (a == 0 || !isIDByte(low[a-1])) && (b == len(low) || !isIDByte(low[b])) {
				n++
			}
			i = a + 1
		}
	case p.prefix:
		n := 0
		for i := 0; ; {
			j := strings.Index(low[i:], p.text)
			if j < 0 {
				return n
			}
			a := i + j
			if a == 0 || !isIDByte(low[a-1]) {
				n++
			}
			i = a + 1
		}
	}
	if n := strings.Count(low, p.text); n > 0 {
		return n
	}
	if p.fuzzy && bigramHit(low, p.text) {
		return 1
	}
	return 0
}

// mixFullMin: mix에서 검색어를 모두 덮은 줄이 이만큼 있으면 일부만 덮은 줄은 버린다.
// 모두 덮은 줄이 모자랄 때만 일부만 맞은 줄로 넓혀 찾는다 (출력을 키우지 않고 빗나간 검색만 살림).
const mixFullMin = 5

// full은 줄(과 문서 제목)이 검색어를 모두 덮는지.
func (m *matcher) full(low, docText string) bool {
	for i, t := range m.terms {
		_ = t
		if m.tf(i, low) == 0 && !m.inDoc(i, docText) {
			return false
		}
	}
	return true
}

// score는 줄 점수. 0 이하면 안 맞음. docText(문서 ID·제목)에 든 검색어는 줄에 없어도 덮은 것으로 친다.
func (m *matcher) score(low, docText string) float64 {
	inLine, covered := 0, 0
	tfs := make([]int, len(m.terms))
	for i, t := range m.terms {
		tfs[i] = m.tf(i, low)
		if tfs[i] > 0 {
			inLine++
			covered++
		} else if m.inDoc(i, docText) {
			_ = t
			covered++
		}
	}
	if inLine == 0 {
		// mix2: 줄에는 없어도 문서 제목·절 제목이 검색어를 모두 덮으면 아주 낮은 점수로 후보 (그 절의 줄들)
		if m.mode == modeMix2 && covered == len(m.terms) && strings.Contains(docText, "\x00h") {
			return 0.01
		}
		return 0
	}
	switch m.mode {
	case modeBM25, modeMix, modeMix2:
		// 표 한 줄에 정보가 몰린 위키라 길이 벌점(b)을 보통(0.75)보다 약하게
		const k1, b = 1.2, 0.3
		l := float64(len([]rune(low)))
		s := 0.0
		for i := range m.terms {
			if tfs[i] == 0 {
				continue
			}
			f := float64(tfs[i])
			s += m.idf[i] * f * (k1 + 1) / (f + k1*(1-b+b*l/m.avgLen))
		}
		if isMixMode(m.mode) {
			c := float64(covered) / float64(len(m.terms))
			s *= c * c
			// 항목을 정의하는 줄("aq.kelp: 다시마")은 그 항목의 본 줄이라 두 배 (검색 엔진의 제목 가중치처럼)
			if m.definesTerm(low) {
				s *= 2
			}
		}
		return s
	}
	if covered < len(m.terms) {
		return 0
	}
	return float64(inLine)
}

// inDoc은 검색어 i(또는 같은 말)가 문서 ID·제목(·절 제목)에 있는지.
func (m *matcher) inDoc(i int, docText string) bool {
	if strings.Contains(docText, m.terms[i]) {
		return true
	}
	for _, p := range m.pats[i] {
		if !p.id && !p.prefix && strings.Contains(docText, p.text) {
			return true
		}
	}
	return false
}

// mergePhrases는 사전에 있는 두세 낱말 말("각성 계통")을 한 검색어로 묶는다.
func mergePhrases(terms []string, syn map[string][]string) []string {
	var out []string
	for i := 0; i < len(terms); {
		merged := false
		for n := 3; n >= 2; n-- {
			if i+n <= len(terms) {
				p := strings.Join(terms[i:i+n], " ")
				if _, ok := syn[p]; ok {
					out = append(out, p)
					i += n
					merged = true
					break
				}
			}
		}
		if !merged {
			out = append(out, terms[i])
			i++
		}
	}
	return out
}

// 한국어 조사 떼기: 3글자 이상 한글 낱말 끝의 흔한 조사 하나.
var particles = []string{"에서", "으로", "에게", "까지", "부터", "은", "는", "이", "가", "을", "를", "의", "에", "로", "와", "과", "도", "만"}

func stripParticle(t string) string {
	r := []rune(t)
	if len(r) < 3 || !isHangul(r[len(r)-1]) {
		return t
	}
	for _, p := range particles {
		pr := []rune(p)
		if len(r)-len(pr) >= 2 && string(r[len(r)-len(pr):]) == p {
			return string(r[:len(r)-len(pr)])
		}
	}
	return t
}

func isHangul(r rune) bool { return unicode.Is(unicode.Hangul, r) }

// bigramHit: 3글자 이상 한글 검색어의 2글자 조각 중 2/3 이상이 줄에 있으면 맞음
// ("각성계통" ↔ "각성 계통", "주계통" 같은 붙여 쓰기·띄어 쓰기 차이).
func bigramHit(low, term string) bool {
	r := []rune(strings.ReplaceAll(term, " ", ""))
	if len(r) < 3 || !isHangul(r[0]) {
		return false
	}
	flat := strings.ReplaceAll(low, " ", "")
	hit := 0
	for i := 0; i+1 < len(r); i++ {
		if strings.Contains(flat, string(r[i:i+2])) {
			hit++
		}
	}
	return float64(hit) >= float64(len(r)-1)*2/3
}

func isItemID(s string) bool { return itemIDOnlyRE.MatchString(s) }

// glossarySynonyms는 용어 사전에서 같은 말 묶음을 만든다.
//   - 위키 루트 glossary.md와 각 범위의 glossary 문서(파일 이름 glossary.md)의 표
//   - 첫 칸의 용어 ("감응력 / 각성" 은 둘 다), "쓰지 않는 말" 칸의 말, "ID" 칸의 ID(awaken.* → awaken. 앞부분)
//   - 괄호 안 영어 ("확정 (confirmed)") 도 같은 말
func glossarySynonyms(w *wiki.Wiki, scopes []*wiki.Scope) map[string][]string {
	var files []string
	files = append(files, filepath.Join(w.Root, "glossary.md"))
	// 시험용: 위키 밖 사전 파일 (같은 표 형식)
	if extra := os.Getenv("LLMW_DICT"); extra != "" {
		files = append(files, extra)
	}
	for _, s := range scopes {
		for _, d := range s.Docs {
			if b := filepath.Base(d.Path); b == "glossary.md" || (b == "dictionary.md" && os.Getenv("LLMW_FIND_NODICT") != "1") {
				files = append(files, filepath.Join(w.Root, filepath.FromSlash(d.Path)))
			}
		}
	}
	out := map[string][]string{}
	add := func(group []string) {
		for _, a := range group {
			for _, b := range group {
				if a != b && !contains(out[a], b) {
					out[a] = append(out[a], b)
				}
			}
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var header []string
		for _, line := range strings.Split(wiki.NormalizeNewlines(string(b)), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "|") {
				header = nil
				continue
			}
			cells := strings.Split(strings.Trim(line, "|"), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			if header == nil {
				header = cells
				continue
			}
			if len(cells) > 0 && strings.HasPrefix(cells[0], "---") {
				continue
			}
			var group []string
			for _, t := range splitTerms(cells[0]) {
				group = append(group, t)
			}
			for i, h := range header {
				if i >= len(cells) || i == 0 {
					continue
				}
				hl := strings.ToLower(h)
				switch {
				case strings.Contains(h, "쓰지 않는") || strings.Contains(h, "같은 말") || strings.Contains(hl, "not used") || strings.Contains(hl, "avoid") || strings.Contains(hl, "synonym") || strings.Contains(hl, "alias"):
					group = append(group, splitTerms(cells[i])...)
				case hl == "id" || strings.HasSuffix(hl, " id"):
					for _, id := range strings.Fields(strings.NewReplacer(",", " ", "/", " ").Replace(cells[i])) {
						id = strings.ToLower(strings.Trim(id, "`"))
						if strings.HasSuffix(id, ".*") {
							group = append(group, strings.TrimSuffix(id, "*"))
						} else if isItemID(id) {
							group = append(group, id)
						}
					}
				}
			}
			if len(group) > 1 {
				add(group)
			}
		}
	}
	return out
}

// splitTerms: "감응력 / 각성", "결정문, 회의록", "확정 (confirmed)" → 낱말들
func splitTerms(cell string) []string {
	var out []string
	cell = strings.NewReplacer("(", "/", ")", "/", ",", "/", "·", "/").Replace(cell)
	for _, p := range strings.Split(cell, "/") {
		p = strings.ToLower(strings.TrimSpace(strings.Trim(p, "*`")))
		if p != "" && p != "-" && len([]rune(p)) >= 2 {
			out = append(out, p)
		}
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
