package builtin

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// Related는 사용자 말과 관련이 강한 문서 (위키 SPEC-prompt-hook). 낱말은 OR로 보고,
// 문서마다 낱말이 든 자리(ID·제목·요약 > 절 제목 > 본문)와 낱말의 드묾(idf)으로 점수를 매긴 뒤
// relatedEnough를 넘는 문서만 돌려준다. 잘못 건네는 것이 안 건네는 것보다 나쁘므로 문턱은 높게 둔다.
func (Engine) Related(w *wiki.Wiki, q engine.Query) []engine.RelatedHit {
	if len(q.Terms) == 0 {
		return nil
	}
	type rdoc struct {
		d                    *wiki.Doc
		id, meta, head, body string
	}
	var docs []rdoc
	for _, s := range q.Scopes {
		for _, d := range s.Docs {
			b, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
			if err != nil {
				continue
			}
			head, body := splitHeadings(strings.Split(wiki.NormalizeNewlines(string(b)), "\n"))
			docs = append(docs, rdoc{d: d, id: strings.ToLower(d.ID),
				meta: strings.ToLower(d.ID + " " + d.Title + " " + d.Summary), head: head, body: body})
		}
	}
	if len(docs) == 0 {
		return nil
	}
	has := func(text, t string) bool { return containsWordStart(text, t) || synIn(text, q.Synonyms[t]) }
	// 낱말마다 든 문서 수. 절반 넘는 문서에 든 흔한 낱말은 본문에만 있으면 관련을 말해 주지 못해,
	// 제목·요약·절 제목에 있을 때만 맞은 것으로 친다.
	n := float64(len(docs))
	idf := make([]float64, len(q.Terms))
	common := make([]bool, len(q.Terms))
	for i, t := range q.Terms {
		df := 0
		for _, d := range docs {
			if has(d.meta, t) || has(d.head, t) || has(d.body, t) {
				df++
			}
		}
		if df > 0 {
			idf[i] = math.Log(1 + n/float64(df))
			common[i] = float64(df) > n/2
		}
	}
	var hits []engine.RelatedHit
	for _, d := range docs {
		h := engine.RelatedHit{Doc: d.d}
		strong := 0
		idHit := false
		for i, t := range q.Terms {
			if d.id == t { // 말에 문서 ID가 그대로 나왔다
				idHit = true
				h.Score += 100
				h.Terms = append(h.Terms, t)
				strong++
				continue
			}
			if idf[i] == 0 {
				continue
			}
			wt := 0.0
			switch {
			case has(d.meta, t):
				wt = 3
			case has(d.head, t):
				wt = 2
			case has(d.body, t):
				wt = 1
			}
			if wt == 0 || (wt == 1 && common[i]) {
				continue
			}
			if wt >= 2 {
				strong++
			}
			h.Score += idf[i] * wt
			h.Terms = append(h.Terms, t)
		}
		if !idHit && !relatedEnough(len(h.Terms), strong, len(q.Terms)) {
			continue
		}
		// 세션 기록과 대체·폐기된 문서는 지금 기획이 아니므로 뒤로 민다
		if d.d.Folder == "sessions" || d.d.Status == "superseded" || d.d.Status == "deprecated" {
			h.Score *= 0.5
		}
		hits = append(hits, h)
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	// 1위보다 한참 약한 문서는 덧붙이지 않는다
	keep := hits[:0]
	for _, h := range hits {
		if h.Score >= hits[0].Score*relatedRatio {
			keep = append(keep, h)
		}
	}
	return keep
}

// relatedRatio: 1위 점수에 견줘 이만큼은 돼야 함께 건넨다.
const relatedRatio = 0.5

// relatedEnough는 문서가 말과 충분히 관련 있는지. matched = 문서에서 맞은 낱말 수,
// strong = 그중 ID·제목·요약·절 제목에 든 수, total = 말에서 뽑은 낱말 수.
//   - 낱말 둘 이상이 맞고, 하나는 제목이나 절 제목에 있어야 한다 (본문에 흩어진 흔한 말끼리 맞은 건 우연이 많다)
//   - 말의 낱말 중 60% 이상이 맞아야 한다 ("결재 문서 PDF 내보내기"에서 결재·문서만 맞은 건 아니다)
//   - 낱말이 하나뿐인 말은 그 낱말이 제목·요약에 있을 때만
func relatedEnough(matched, strong, total int) bool {
	if matched == 0 || strong == 0 {
		return false
	}
	if total == 1 {
		return matched == 1 && strong == 1
	}
	return matched >= 2 && float64(matched) >= 0.6*float64(total)
}

// containsWordStart는 t가 낱말 첫머리에서 시작하는 자리에 있는지 본다 ("머지"는 "머지했다"에는 맞고 "나머지"에는 안 맞는다).
// 한국어는 낱말 뒤에 조사·어미가 붙으므로 끝은 보지 않는다.
func containsWordStart(s, t string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], t)
		if j < 0 {
			return false
		}
		a := i + j
		if a == 0 {
			return true
		}
		r, _ := utf8.DecodeLastRuneInString(s[:a])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return true
		}
		i = a + 1
	}
}

// splitHeadings는 머리말 뒤 본문을 절 제목들과 나머지 줄로 나눈다 (소문자).
func splitHeadings(all []string) (string, string) {
	i := 0
	if len(all) > 0 && strings.TrimSpace(all[0]) == "---" {
		for i = 1; i < len(all) && strings.TrimSpace(all[i]) != "---"; i++ {
		}
		i++
	}
	var head, body strings.Builder
	for ; i < len(all); i++ {
		line := strings.TrimSpace(all[i])
		if line == "" {
			continue
		}
		if h := strings.TrimLeft(line, "#"); h != line && strings.HasPrefix(h, " ") {
			head.WriteString(strings.ToLower(h))
			head.WriteByte('\n')
			continue
		}
		body.WriteString(strings.ToLower(line))
		body.WriteByte('\n')
	}
	return head.String(), body.String()
}
