// Package builtin은 llmw에 들어 있는 기본 검색 엔진이다. 문서 파일을 그때그때 읽어 낱말을 찾는다 (색인 없음).
// 가져다 쓰기만 하면(import _) engine에 "builtin"으로 등록된다.
package builtin

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() { engine.Register(Engine{}) }

// Engine은 내장 검색 엔진.
type Engine struct{}

// Name은 "builtin".
func (Engine) Name() string { return engine.DefaultName }

// Meta는 ID·제목·요약에 낱말이 모두 든 문서.
func (Engine) Meta(w *wiki.Wiki, q engine.Query) []*wiki.Doc {
	var out []*wiki.Doc
	for _, s := range q.Scopes {
		for _, d := range s.Docs {
			if matchAll(d.ID+" "+d.Title+" "+d.Summary, docRef(d), q.Terms, q.Synonyms) {
				out = append(out, d)
			}
		}
	}
	return out
}

func matchAll(text, ref string, terms []string, syn map[string][]string) bool {
	low := strings.ToLower(text)
	for _, t := range terms {
		if !strings.Contains(low, t) && !synIn(low, syn[t]) && !synDoc(ref, syn[t]) {
			return false
		}
	}
	return true
}

// docRef는 사전이 문서 하나를 가리킬 때 쓰는 표기 (소문자 "범위:ID").
func docRef(d *wiki.Doc) string { return strings.ToLower(d.Scope + ":" + d.ID) }

// synDoc은 같은 말 중 하나가 이 문서 자체를 가리키는지.
func synDoc(ref string, syn []string) bool {
	for _, x := range syn {
		if x == ref {
			return true
		}
	}
	return false
}

// synIn은 같은 말 중 하나가 s에 있는지 본다. `*`로 끝나면 항목 ID 앞부분 맞추기.
func synIn(s string, syn []string) bool {
	for _, x := range syn {
		if p, ok := strings.CutSuffix(x, "*"); ok {
			if p != "" && strings.Contains(s, p) {
				return true
			}
			continue
		}
		if isID(x) {
			if containsID(s, x) {
				return true
			}
			continue
		}
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

// isID는 fruit.apple처럼 점 있는 소문자 ID 모양인지.
func isID(x string) bool {
	if !strings.Contains(x, ".") {
		return false
	}
	for i := 0; i < len(x); i++ {
		if !isIDByte(x[i]) {
			return false
		}
	}
	return true
}

// Lines는 본문에서 검색어가 모두 든 줄을 문서별로 묶어 찾는다.
// 문서는 가장 잘 맞은 줄의 점수 순 (같으면 범위·문서 순서).
func (Engine) Lines(w *wiki.Wiki, q engine.Query) (map[string][]string, []engine.DocLines) {
	type doc struct {
		d     *wiki.Doc
		lines []string
	}
	var docs []doc
	for _, s := range q.Scopes {
		for _, d := range s.Docs {
			b, err := os.ReadFile(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
			if err != nil {
				continue
			}
			docs = append(docs, doc{d, strings.Split(wiki.NormalizeNewlines(string(b)), "\n")})
		}
	}
	texts := make([][]string, len(docs))
	for i, dc := range docs {
		texts[i] = dc.lines
	}
	alias := itemAliases(texts, q.Terms)
	if q.Rank != "" {
		var rd []rDoc
		var rl []rLine
		for i, dc := range docs {
			rd = append(rd, newRDoc(dc.d))
			rl = append(rl, bodyLines(i, dc.lines)...)
		}
		return alias, rankedLines(rd, rl, q, alias)
	}
	var groups []engine.DocLines
	for _, dc := range docs {
		d, all := dc.d, dc.lines
		i := 0
		if len(all) > 0 && strings.TrimSpace(all[0]) == "---" {
			for i = 1; i < len(all) && strings.TrimSpace(all[i]) != "---"; i++ {
			}
			i++
		}
		heading := ""
		docText := strings.ToLower(d.ID + " " + d.Title)
		g := engine.DocLines{Doc: d}
		for ; i < len(all); i++ {
			line := strings.TrimSpace(all[i])
			if h := strings.TrimLeft(line, "#"); h != line && strings.HasPrefix(h, " ") {
				heading = strings.TrimSpace(h)
			}
			if line == "" {
				continue
			}
			score := matchTerms(line, docText, docRef(d), q.Terms, alias, q.Synonyms)
			if score == 0 {
				continue
			}
			l := engine.Line{N: i + 1, Score: score, Text: line}
			if !strings.HasPrefix(line, "#") {
				l.Heading = heading
			}
			g.Lines = append(g.Lines, l)
			if score > g.Best {
				g.Best = score
			}
		}
		if len(g.Lines) > 0 {
			sort.SliceStable(g.Lines, func(a, b int) bool { return g.Lines[a].Score > g.Lines[b].Score })
			groups = append(groups, g)
		}
	}
	sort.SliceStable(groups, func(a, b int) bool { return groups[a].Best > groups[b].Best })
	return alias, groups
}

// itemIDRE는 본문의 항목 정의 "fruit.apple 사과" · "veg.kale: 케일" 꼴을 찾는다 (점 있는 소문자 ID 뒤의 이름).
var itemIDRE = regexp.MustCompile(`([a-z][a-z0-9_]*(?:\.[a-z0-9_]+)+)\*{0,2}:?\s+\*{0,2}([^\s|,;:()*]+)`)

// itemAliases는 검색어마다, 그 말을 이름으로 쓰는 항목 ID를 모은다.
// 예: "사과" → fruit.apple. 그러면 이름 없이 ID만 쓴 줄 ("fruit.apple: color.red")도 찾는다.
func itemAliases(lines [][]string, terms []string) map[string][]string {
	alias := map[string][]string{}
	seen := map[string]bool{}
	for _, ls := range lines {
		for _, l := range ls {
			for _, m := range itemIDRE.FindAllStringSubmatch(l, -1) {
				name := strings.ToLower(m[2])
				for _, t := range terms {
					// 한 글자 말("한", "a")은 이름으로 쓰인 항목이 너무 많아 별칭을 찾지 않는다
					if name == t && len([]rune(t)) >= 2 {
						k := t + "\x00" + m[1]
						if !seen[k] && !strings.Contains(m[1], t) {
							seen[k] = true
							alias[t] = append(alias[t], m[1])
						}
					}
				}
			}
		}
	}
	return alias
}

// matchTerms는 줄에 검색어가 모두 있는지 본다. 검색어 대신 그 항목 ID가 있어도 되고,
// 문서 ID·제목에 든 검색어는 줄에 없어도 된다 (예: "날씨 시간" → 제목이 날씨인 문서의 "시간" 줄). 단 줄 자체에 하나는 있어야 한다.
// 돌려주는 값은 줄 안에서 맞은 검색어 수 (0 = 안 맞음).
func matchTerms(line, docText, ref string, terms []string, alias, syn map[string][]string) int {
	low := strings.ToLower(line)
	inLine := 0
	for _, t := range terms {
		if strings.Contains(low, t) || synIn(low, syn[t]) {
			inLine++
			continue
		}
		ok := false
		for _, id := range alias[t] {
			if containsID(low, id) {
				ok = true
				break
			}
		}
		if ok {
			inLine++
			continue
		}
		if !strings.Contains(docText, t) && !synIn(docText, syn[t]) && !synDoc(ref, syn[t]) {
			return 0
		}
	}
	return inLine
}

// containsID는 id가 더 긴 ID의 일부가 아닌 자리에 있는지 본다 (fruit.apple ≠ fruit.apple_green).
func containsID(s, id string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], id)
		if j < 0 {
			return false
		}
		a, b := i+j, i+j+len(id)
		if (a == 0 || !isIDByte(s[a-1])) && (b == len(s) || !isIDByte(s[b])) {
			return true
		}
		i = a + 1
	}
}

func isIDByte(c byte) bool {
	return c == '_' || c == '.' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
}

// Docs는 낱말을 모두 포함하는 문서(AND)를 범위·문서 순서로 돌려준다. 순위대로 늘어놓는 건 앞단(뷰어) 몫.
// 점수: ID 일치 > 제목 > 요약·머리말 > 본문 (본문은 나온 횟수, 상한 있음).
// 낱말이 없으면 Kind·Status에 맞는 문서를 모두, 점수 0으로 돌려준다.
func (Engine) Docs(w *wiki.Wiki, q engine.Query) []engine.DocHit {
	var hits []engine.DocHit
	for _, sc := range q.Scopes {
		for _, d := range sc.Docs {
			if (q.Kind != "" && d.Folder != q.Kind) || (q.Status != "" && d.Status != q.Status) {
				continue
			}
			if len(q.Terms) == 0 {
				hits = append(hits, engine.DocHit{Doc: d})
				continue
			}
			body, _ := w.Body(d)
			if h, ok := score(d, body, q.Terms); ok {
				hits = append(hits, h)
			}
		}
	}
	return hits
}

// docFields는 DocHit.Fields 순서.
var docFields = []string{"ID", "title", "summary", "front matter", "body"}

func score(d *wiki.Doc, body string, ts []string) (engine.DocHit, bool) {
	h := engine.DocHit{Doc: d}
	id, title, summary := strings.ToLower(d.ID), strings.ToLower(d.Title), strings.ToLower(d.Summary)
	var meta []string
	for k, v := range d.Meta {
		if k != "id" && k != "title" && k != "summary" {
			meta = append(meta, strings.ToLower(v.String()))
		}
	}
	metaText := strings.Join(meta, " ")
	lowBody := strings.ToLower(body)
	fields := map[string]bool{}
	for _, t := range ts {
		s := 0
		switch {
		case id == t:
			s += 100
			fields["ID"] = true
		case strings.Contains(id, t):
			s += 40
			fields["ID"] = true
		}
		if strings.Contains(title, t) {
			s += 20
			fields["title"] = true
		}
		if strings.Contains(summary, t) {
			s += 10
			fields["summary"] = true
		}
		if strings.Contains(metaText, t) {
			s += 5
			fields["front matter"] = true
		}
		if n := strings.Count(lowBody, t); n > 0 {
			s += min(n, 10)
			fields["body"] = true
		}
		if s == 0 {
			return h, false // 모든 낱말이 있어야 한다
		}
		h.Score += s
	}
	for _, f := range docFields {
		if fields[f] {
			h.Fields = append(h.Fields, f)
		}
	}
	return h, true
}
