package learn

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// 후보로 고를 문서 낱말. 형태소 분석기나 모델 없이, 빗나간 낱말과 글자가 겹치는 순으로, 같으면 자주 나온 순으로 고른다.

var (
	// skipRE는 낱말로 보지 않는 곳: 코드, 위키 연결, 주소.
	skipRE = regexp.MustCompile("`[^`]*`|\\[\\[[^\\]]*\\]\\]|https?://\\S+")
	metaRE = regexp.MustCompile(`(?s)\A([^\n]*) ---\r?\n.*?\n---\r?\n`) // docText가 앞에 붙인 ID·제목은 남긴다
)

// 조사로만 보이는 끝은 늘 떼고, 낱말의 끝 글자일 수도 있는 것(조직도, 회의)은 뗀 말이 문서에 따로 나올 때만 뗀다.
var (
	sureEndings  = []string{"에서는", "에서도", "에서", "에게", "에는", "에도", "으로", "까지", "부터", "을", "를", "은"}
	maybeEndings = []string{"이", "가", "의", "에", "로", "와", "과", "도", "만", "는"}
)

// docWords는 문서 글에서 word와 같은 말로 고를 만한 낱말과 두 낱말 이름을 좋은 것부터 돌려준다. text는 docText가 준 소문자 글.
func docWords(word, text string) []string {
	text = metaRE.ReplaceAllString(text, "$1\n") // 머리말의 상태·날짜는 낱말이 아니다
	type token struct {
		s    string
		join bool // 다음 낱말과 한 칸 띄어 이어진다
	}
	var lines [][]token
	bare := map[string]bool{}
	for _, l := range strings.Split(skipRE.ReplaceAllString(text, "|"), "\n") {
		var ts []token
		start := -1
		for i, r := range l + "\n" {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
				if start < 0 {
					start = i
				}
				continue
			}
			if start >= 0 {
				t := strings.Trim(l[start:i], "-_")
				ts = append(ts, token{t, r == ' '})
				bare[t] = true
				start = -1
			} else if len(ts) > 0 {
				ts[len(ts)-1].join = false // 낱말 사이에 부호가 있다
			}
		}
		lines = append(lines, ts)
	}
	count := map[string]int{}
	for _, ts := range lines {
		prev := ""
		for _, t := range ts {
			s, cut := stem(t.s, bare)
			if !usable(s) || strings.HasSuffix(s, "다") || talkWords[s] {
				prev = ""
				continue
			}
			count[s]++
			if prev != "" {
				count[prev+" "+s]++
			}
			prev = ""
			if t.join && !cut {
				prev = s
			}
		}
	}
	type scored struct {
		s    string
		like float64
	}
	var ws []scored
	for s := range count {
		ws = append(ws, scored{s, overlap(word, s)})
	}
	sort.Slice(ws, func(i, j int) bool {
		a, b := ws[i], ws[j]
		switch {
		case a.like != b.like:
			return a.like > b.like
		case count[a.s] != count[b.s]:
			return count[a.s] > count[b.s]
		}
		return a.s < b.s
	})
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = w.s
	}
	return out
}

// stem은 조사를 뗀 말과, 뗐는지. "바뀌는"처럼 꾸미는 말이면 빈 말.
func stem(t string, bare map[string]bool) (string, bool) {
	for _, p := range sureEndings {
		if s, ok := strings.CutSuffix(t, p); ok && len([]rune(s)) >= 2 {
			return s, true
		}
	}
	for _, p := range maybeEndings {
		if s, ok := strings.CutSuffix(t, p); ok && len([]rune(s)) >= 2 && bare[s] {
			return s, true
		}
	}
	if strings.HasSuffix(t, "는") {
		return "", false
	}
	return t, false
}

// overlap은 두 말의 글자가 겹치는 정도 (0~1): 이어진 두 글자와 첫·끝 글자를 견준다. 띄어쓰기는 보지 않는다.
func overlap(a, b string) float64 {
	x, y := pieces(a), pieces(b)
	n := 0
	for p := range x {
		if y[p] {
			n++
		}
	}
	return 2 * float64(n) / float64(len(x)+len(y))
}

func pieces(s string) map[string]bool {
	rs := []rune("^" + strings.ToLower(strings.ReplaceAll(s, " ", "")) + "$")
	out := map[string]bool{}
	for i := 1; i < len(rs); i++ {
		out[string(rs[i-1:i+1])] = true
	}
	return out
}
