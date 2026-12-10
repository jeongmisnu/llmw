package viewer

import (
	"html/template"
	"sort"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 키워드 검색: 낱말을 모두 포함하는 문서(AND)를 점수순으로. "따옴표"는 한 낱말로 본다.
// 점수: ID 일치 > 제목 > 요약·머리말 > 본문 (본문은 나온 횟수, 상한 있음).

// SearchOptions는 검색 조건.
type SearchOptions struct {
	Query  string
	Scope  string // 비면 모두
	Kind   string // 폴더 이름 (decisions, specs, ...). 비면 모두
	Status string // 비면 모두
}

type searchHit struct {
	docRow
	Score    int
	TitleHL  template.HTML
	SumHL    template.HTML
	Snippets []template.HTML
	Fields   []string // 맞은 곳 (ID, 제목, 요약, 머리말, 본문)
}

// terms는 검색어를 낱말로 나눈다. 소문자, 중복 없음.
func terms(q string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(t string) {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	for i, part := range strings.Split(q, `"`) {
		if i%2 == 1 {
			add(part)
			continue
		}
		for _, f := range strings.FieldsFunc(part, unicode.IsSpace) {
			add(f)
		}
	}
	return out
}

func search(wk *wiki.Wiki, o SearchOptions) []searchHit {
	ts := terms(o.Query)
	browse := len(ts) == 0 // 검색어 없이 필터만: 맞는 문서를 모두 보여준다
	if browse && o.Scope == "" && o.Kind == "" && o.Status == "" {
		return nil
	}
	var hits []searchHit
	for _, sc := range wk.Scopes {
		if o.Scope != "" && sc.Key != o.Scope {
			continue
		}
		for _, d := range sc.Docs {
			if (o.Kind != "" && d.Folder != o.Kind) || (o.Status != "" && d.Status != o.Status) {
				continue
			}
			if browse {
				r := rowOf(d, wiki.Common)
				hits = append(hits, searchHit{docRow: r, TitleHL: template.HTML(template.HTMLEscapeString(d.Title)),
					SumHL: template.HTML(template.HTMLEscapeString(d.Summary))})
				continue
			}
			body, _ := wk.Body(d)
			if h, ok := score(d, body, ts); ok {
				h.docRow = rowOf(d, wiki.Common)
				h.TitleHL, h.SumHL = mark(d.Title, ts), mark(d.Summary, ts)
				hits = append(hits, h)
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Ref < hits[j].Ref
	})
	return hits
}

func score(d *wiki.Doc, body string, ts []string) (searchHit, bool) {
	var h searchHit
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
	for _, f := range []string{"ID", "title", "summary", "front matter", "body"} {
		if fields[f] {
			h.Fields = append(h.Fields, T(f))
		}
	}
	if fields["body"] {
		h.Snippets = snippets(body, ts, 2)
	}
	return h, true
}

// snippets는 낱말이 나온 본문 줄을 limit개까지, 낱말을 <mark>로 강조해 돌려준다.
func snippets(body string, ts []string, limit int) []template.HTML {
	var out []template.HTML
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		rs := []rune(line)
		low := []rune(strings.ToLower(line))
		if len(low) != len(rs) {
			low = rs // 소문자로 바꾸면 길이가 달라지는 글자는 대소문자 그대로 찾는다
		}
		first := -1
		for _, t := range ts {
			if i := runeIndex(low, []rune(t)); i >= 0 && (first < 0 || i < first) {
				first = i
			}
		}
		if first < 0 {
			continue
		}
		from, to := max0(first-40), min(len(rs), first+100)
		out = append(out, highlight(rs, low, ts, from, to))
		if len(out) == limit {
			break
		}
	}
	return out
}

func max0(i int) int {
	if i < 0 {
		return 0
	}
	return i
}

func runeIndex(s, sub []rune) int {
	if len(sub) == 0 {
		return -1
	}
outer:
	for i := 0; i+len(sub) <= len(s); i++ {
		for j := range sub {
			if s[i+j] != sub[j] {
				continue outer
			}
		}
		return i
	}
	return -1
}

// highlight는 rs[from:to]를 이스케이프하고 낱말을 <mark>로 감싼다.
func highlight(rs, low []rune, ts []string, from, to int) template.HTML {
	mark := make([]bool, len(rs))
	for _, t := range ts {
		tr := []rune(t)
		for i := from; i+len(tr) <= to; i++ {
			if runeIndex(low[i:i+len(tr)], tr) == 0 {
				for j := range tr {
					mark[i+j] = true
				}
			}
		}
	}
	var b strings.Builder
	if from > 0 {
		b.WriteString("…")
	}
	in := false
	for i := from; i < to; i++ {
		if mark[i] != in {
			if mark[i] {
				b.WriteString("<mark>")
			} else {
				b.WriteString("</mark>")
			}
			in = mark[i]
		}
		b.WriteString(template.HTMLEscapeString(string(rs[i])))
	}
	if in {
		b.WriteString("</mark>")
	}
	if to < len(rs) {
		b.WriteString("…")
	}
	return template.HTML(b.String())
}

// mark는 글 전체를 이스케이프하고 낱말을 강조한다.
func mark(text string, ts []string) template.HTML {
	rs := []rune(text)
	low := []rune(strings.ToLower(text))
	if len(low) != len(rs) {
		low = rs
	}
	h := highlight(rs, low, ts, 0, len(rs))
	return h
}
