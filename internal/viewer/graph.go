package viewer

import (
	"fmt"
	"html"
	"html/template"
	"math"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 문서 연결 그래프. 배치는 서버에서 힘 기반(Fruchterman-Reingold)으로 계산하고 SVG로 그린다.
// 같은 위키면 항상 같은 그림이 나오도록 난수를 쓰지 않는다.

type gnode struct {
	doc    *wiki.Doc
	key    string // 범위:ID
	x, y   float64
	dx, dy float64
	deg    int
	focus  bool
}

type gedge struct{ from, to int }

type graph struct {
	nodes []*gnode
	edges []gedge
	index map[string]int
}

// GraphOptions는 그래프에 넣을 문서를 고른다.
type GraphOptions struct {
	Scope  string // 비면 모든 범위. 있으면 그 범위 문서 + 그 문서가 가리키는 다른 범위 문서
	Focus  string // 범위:ID. 있으면 그 문서에서 Depth 단계 안의 이웃만
	Depth  int
	Logs   bool // 세션 기록(LOG) 포함
	Hidden bool // 대체·폐기·답변 완료·보관 포함
}

func nodeKey(d *wiki.Doc) string { return d.Scope + ":" + d.ID }

func buildGraph(wk *wiki.Wiki, o GraphOptions) *graph {
	keep := func(d *wiki.Doc) bool {
		if d.Folder == "sessions" && !o.Logs {
			return false
		}
		if (wiki.HiddenStatus[d.Status] || d.Folder == "archive") && !o.Hidden {
			return false
		}
		return true
	}
	// 모든 문서와 연결을 먼저 만든다.
	all := map[string]*wiki.Doc{}
	adj := map[string]map[string]bool{}
	var order []string
	for _, s := range wk.Scopes {
		for _, d := range s.Docs {
			k := nodeKey(d)
			all[k] = d
			order = append(order, k)
		}
	}
	link := func(a, b string) {
		if adj[a] == nil {
			adj[a] = map[string]bool{}
		}
		adj[a][b] = true
	}
	type pair struct{ a, b string }
	var directed []pair
	for _, k := range order {
		d := all[k]
		for _, t := range d.Links {
			if hit := wk.Resolve(t, d.Scope); hit != nil && nodeKey(hit) != k {
				hk := nodeKey(hit)
				directed = append(directed, pair{k, hk})
				link(k, hk)
				link(hk, k)
			}
		}
	}
	// 넣을 문서를 고른다.
	chosen := map[string]bool{}
	switch {
	case o.Focus != "" && all[o.Focus] != nil:
		depth := o.Depth
		if depth < 1 {
			depth = 1
		}
		chosen[o.Focus] = true
		frontier := []string{o.Focus}
		for step := 0; step < depth; step++ {
			var next []string
			for _, k := range frontier {
				for n := range adj[k] {
					if !chosen[n] && keep(all[n]) {
						chosen[n] = true
						next = append(next, n)
					}
				}
			}
			frontier = next
		}
	case o.Scope != "":
		for _, k := range order {
			if d := all[k]; d.Scope == o.Scope && keep(d) {
				chosen[k] = true
			}
		}
		for _, p := range directed {
			if chosen[p.a] && all[p.a].Scope == o.Scope && keep(all[p.b]) {
				chosen[p.b] = true
			}
		}
	default:
		for _, k := range order {
			if keep(all[k]) {
				chosen[k] = true
			}
		}
	}
	g := &graph{index: map[string]int{}}
	for _, k := range order {
		if chosen[k] {
			g.index[k] = len(g.nodes)
			g.nodes = append(g.nodes, &gnode{doc: all[k], key: k, focus: k == o.Focus})
		}
	}
	seen := map[[2]int]bool{}
	for _, p := range directed {
		a, ok1 := g.index[p.a]
		b, ok2 := g.index[p.b]
		if !ok1 || !ok2 || seen[[2]int{a, b}] {
			continue
		}
		seen[[2]int{a, b}] = true
		g.edges = append(g.edges, gedge{a, b})
		g.nodes[a].deg++
		g.nodes[b].deg++
	}
	return g
}

// layout은 너비 w, 높이 h 안에 노드를 놓는다.
func (g *graph) layout(w, h float64) {
	n := len(g.nodes)
	if n == 0 {
		return
	}
	// 범위별로 원 위의 다른 자리에서 출발해 같은 범위끼리 모이게 한다.
	scopes := []string{}
	at := map[string]int{}
	for _, nd := range g.nodes {
		if _, ok := at[nd.doc.Scope]; !ok {
			at[nd.doc.Scope] = len(scopes)
			scopes = append(scopes, nd.doc.Scope)
		}
	}
	center := func(s string) (float64, float64) {
		if len(scopes) == 1 {
			return w / 2, h / 2
		}
		a := 2 * math.Pi * float64(at[s]) / float64(len(scopes))
		return w/2 + math.Cos(a)*w*0.25, h/2 + math.Sin(a)*h*0.25
	}
	for i, nd := range g.nodes {
		cx, cy := center(nd.doc.Scope)
		a := float64(i) * 2.399963 // 황금각: 겹치지 않게 펼친다
		r := 20 + 8*math.Sqrt(float64(i))
		nd.x, nd.y = cx+math.Cos(a)*r, cy+math.Sin(a)*r
		if nd.focus {
			nd.x, nd.y = w/2, h/2
		}
	}
	k := math.Sqrt(w*h/float64(n)) * 0.75
	temp := w / 8
	for it := 0; it < 400; it++ {
		for _, a := range g.nodes {
			a.dx, a.dy = 0, 0
		}
		for i, a := range g.nodes {
			for _, b := range g.nodes[i+1:] {
				dx, dy := a.x-b.x, a.y-b.y
				d := math.Max(math.Hypot(dx, dy), 0.01)
				if d > 3*k {
					continue // 먼 문서끼리는 밀지 않는다 (떨어진 묶음이 화면 끝으로 흩어지지 않게)
				}
				f := k * k / d
				a.dx += dx / d * f
				a.dy += dy / d * f
				b.dx -= dx / d * f
				b.dy -= dy / d * f
			}
		}
		for _, e := range g.edges {
			a, b := g.nodes[e.from], g.nodes[e.to]
			dx, dy := a.x-b.x, a.y-b.y
			d := math.Max(math.Hypot(dx, dy), 0.01)
			f := d * d / k
			a.dx -= dx / d * f
			a.dy -= dy / d * f
			b.dx += dx / d * f
			b.dy += dy / d * f
		}
		for _, a := range g.nodes {
			// 자기 범위 자리로 끈다 (범위끼리 모이고, 연결 없는 문서가 멀리 가지 않게).
			cx, cy := center(a.doc.Scope)
			a.dx += (cx - a.x) * 0.08
			a.dy += (cy - a.y) * 0.08
			d := math.Max(math.Hypot(a.dx, a.dy), 0.01)
			step := math.Min(d, temp)
			if a.focus {
				continue
			}
			a.x += a.dx / d * step
			a.y += a.dy / d * step
		}
		temp = math.Max(temp*0.985, 0.5)
	}
	// 화면에 맞춘다.
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, a := range g.nodes {
		minX, minY = math.Min(minX, a.x), math.Min(minY, a.y)
		maxX, maxY = math.Max(maxX, a.x), math.Max(maxY, a.y)
	}
	pad := 60.0
	sx := (w - 2*pad) / math.Max(maxX-minX, 1)
	sy := (h - 2*pad) / math.Max(maxY-minY, 1)
	s := math.Min(sx, sy)
	if n == 1 {
		s = 0
	}
	ox := (w - (maxX-minX)*s) / 2
	oy := (h - (maxY-minY)*s) / 2
	for _, a := range g.nodes {
		a.x = ox + (a.x-minX)*s
		a.y = oy + (a.y-minY)*s
	}
}

// scopeColors는 범위 색 개수 (style.css의 .sc0~.sc6).
const scopeColors = 7

// svg는 그래프를 SVG로 그린다. small이면 라벨과 범례를 줄인다.
func (g *graph) svg(w, h float64, here string, small bool) template.HTML {
	g.layout(w, h)
	scopeClass := map[string]string{}
	for _, l := range g.legend() {
		scopeClass[l.Name] = l.Class
	}
	esc := template.HTMLEscapeString
	var b strings.Builder
	cls := "graph"
	if small {
		cls += " small"
	}
	fmt.Fprintf(&b, `<svg class="%s" viewBox="0 0 %.0f %.0f" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="%s">`, cls, w, h, html.EscapeString(T("document link graph")))
	b.WriteString(`<defs><marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="arrowhead"/></marker></defs>`)
	b.WriteString(`<g class="viewport">`)
	b.WriteString(`<g class="edges">`)
	for _, e := range g.edges {
		a, c := g.nodes[e.from], g.nodes[e.to]
		r := radius(c, small) + 2
		dx, dy := c.x-a.x, c.y-a.y
		d := math.Max(math.Hypot(dx, dy), 0.01)
		x2, y2 := c.x-dx/d*r, c.y-dy/d*r
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" data-a="%d" data-b="%d" marker-end="url(#arrow)"/>`,
			a.x, a.y, x2, y2, e.from, e.to)
	}
	b.WriteString(`</g><g class="nodes">`)
	for i, nd := range g.nodes {
		d := nd.doc
		st := "st-" + d.Status
		if d.Folder == "archive" {
			st += " archived"
		}
		focus := ""
		if nd.focus {
			focus = " focus"
		}
		label := wiki.Ref(d, here)
		fmt.Fprintf(&b, `<a href="%s" class="node %s%s" data-i="%d"><title>%s %s — %s</title>`,
			esc(docHref(d)), esc(st), focus, i, esc(nodeKey(d)), esc(d.Title), esc(d.Summary))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" class="%s"/>`, nd.x, nd.y, radius(nd, small), scopeClass[d.Scope])
		if !small || nd.focus || len(g.nodes) <= 12 {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f">%s</text>`, nd.x, nd.y+radius(nd, small)+12, esc(label))
		}
		b.WriteString(`</a>`)
	}
	b.WriteString(`</g></g></svg>`)
	return template.HTML(b.String())
}

func radius(nd *gnode, small bool) float64 {
	r := 6 + 2*math.Sqrt(float64(nd.deg))
	if nd.focus {
		r += 3
	}
	if small {
		r *= 0.8
	}
	return r
}

// legend는 범위 색 범례.
func (g *graph) legend() []legendItem {
	var scopes []string
	seen := map[string]bool{}
	for _, nd := range g.nodes {
		if !seen[nd.doc.Scope] {
			seen[nd.doc.Scope] = true
			scopes = append(scopes, nd.doc.Scope)
		}
	}
	sort.Strings(scopes)
	out := make([]legendItem, 0, len(scopes))
	for i, s := range scopes {
		out = append(out, legendItem{Name: s, Class: fmt.Sprintf("sc%d", i%scopeColors)})
	}
	return out
}

type legendItem struct{ Name, Class string }
