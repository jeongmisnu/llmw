package viewer

import (
	"fmt"
	"html"
	"html/template"
	"math"
	"net/url"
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

// 배치 단위. 노드 반지름이 6~14쯤이고, 라벨은 화면에서 확대 배율과 관계없이 같은 크기로 보인다(graph.js).
const (
	linkLen    = 64.0  // 연결된 문서 사이의 기본 거리
	nodeGap    = 18.0  // 원 사이 최소 여백
	clusterGap = 90.0  // 범위 묶음 사이 여백
	titleSpace = 34.0  // 묶음 위 범위 이름 자리
	loneStep   = 110.0 // 연결 없는 문서 사이 가로 간격 (라벨 자리)
	loneRow    = 48.0  // 연결 없는 문서 줄 간격
)

// cluster는 한 범위(프로젝트)의 문서 묶음. 범위마다 따로 배치한 뒤 겹치지 않게 늘어놓는다.
type cluster struct {
	scope                  string
	nodes                  []int
	minX, minY, maxX, maxY float64
	dx, dy                 float64 // 묶음을 옮긴 양
}

// layout은 범위별 묶음으로 문서를 놓는다. w:h는 전체 묶음 배열의 가로세로 비율로만 쓴다.
// 같은 위키면 항상 같은 그림이 나오도록 난수를 쓰지 않는다.
func (g *graph) layout(w, h float64) []*cluster {
	if len(g.nodes) == 0 {
		return nil
	}
	var cs []*cluster
	at := map[string]*cluster{}
	for i, nd := range g.nodes {
		c := at[nd.doc.Scope]
		if c == nil {
			c = &cluster{scope: nd.doc.Scope}
			at[nd.doc.Scope] = c
			cs = append(cs, c)
		}
		c.nodes = append(c.nodes, i)
	}
	for _, c := range cs {
		g.layoutCluster(c)
	}
	packClusters(cs, w/h)
	return cs
}

// layoutCluster는 한 묶음 안을 힘 기반(Fruchterman-Reingold)으로 놓고, 원이 겹치지 않게 밀어낸다.
func (g *graph) layoutCluster(c *cluster) {
	in := map[int]bool{}
	for _, i := range c.nodes {
		in[i] = true
	}
	var edges []gedge
	for _, e := range g.edges {
		if in[e.from] && in[e.to] {
			edges = append(edges, e)
		}
	}
	// 묶음 안에서 연결이 없는 문서는 힘 배치에서 빼고 아래 줄에 늘어놓는다 (멀리 흩어지지 않게).
	linked := map[int]bool{}
	for _, e := range edges {
		linked[e.from], linked[e.to] = true, true
	}
	var ns, lone []*gnode
	for _, i := range c.nodes {
		if linked[i] {
			ns = append(ns, g.nodes[i])
		} else {
			lone = append(lone, g.nodes[i])
		}
	}
	// 연결 많은 문서가 가운데에서 출발하게 한다.
	order := make([]int, len(ns))
	for j := range order {
		order[j] = j
	}
	sort.SliceStable(order, func(a, b int) bool { return ns[order[a]].deg > ns[order[b]].deg })
	for r, j := range order {
		a := float64(r) * 2.399963 // 황금각
		rad := linkLen * 0.7 * math.Sqrt(float64(r))
		ns[j].x, ns[j].y = math.Cos(a)*rad, math.Sin(a)*rad
	}
	k := linkLen
	temp := k * 2
	for it := 0; it < 300; it++ {
		for _, a := range ns {
			a.dx, a.dy = 0, 0
		}
		for i, a := range ns {
			for _, b := range ns[i+1:] {
				dx, dy := a.x-b.x, a.y-b.y
				d := math.Max(math.Hypot(dx, dy), 0.01)
				f := k * k / d
				a.dx += dx / d * f
				a.dy += dy / d * f
				b.dx -= dx / d * f
				b.dy -= dy / d * f
			}
		}
		for _, e := range edges {
			a, b := g.nodes[e.from], g.nodes[e.to]
			dx, dy := a.x-b.x, a.y-b.y
			d := math.Max(math.Hypot(dx, dy), 0.01)
			f := d * d / k
			a.dx -= dx / d * f
			a.dy -= dy / d * f
			b.dx += dx / d * f
			b.dy += dy / d * f
		}
		for _, a := range ns {
			// 가운데로 약하게 끈다 (연결 없는 문서가 멀리 가지 않게).
			a.dx -= a.x * 0.6
			a.dy -= a.y * 0.6
			d := math.Max(math.Hypot(a.dx, a.dy), 0.01)
			step := math.Min(d, temp)
			a.x += a.dx / d * step
			a.y += a.dy / d * step
		}
		temp = math.Max(temp*0.98, 0.5)
	}
	// 원끼리 겹치지 않게 민다.
	for it := 0; it < 60; it++ {
		moved := false
		for i, a := range ns {
			for _, b := range ns[i+1:] {
				dx, dy := b.x-a.x, b.y-a.y
				d := math.Hypot(dx, dy)
				need := radius(a, false) + radius(b, false) + nodeGap
				if d >= need {
					continue
				}
				if d < 0.01 {
					dx, dy, d = 1, 0, 1
				}
				push := (need - d) / 2
				a.x -= dx / d * push
				a.y -= dy / d * push
				b.x += dx / d * push
				b.y += dy / d * push
				moved = true
			}
		}
		if !moved {
			break
		}
	}
	c.minX, c.minY, c.maxX, c.maxY = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, a := range ns {
		r := radius(a, false)
		c.minX, c.minY = math.Min(c.minX, a.x-r), math.Min(c.minY, a.y-r)
		c.maxX, c.maxY = math.Max(c.maxX, a.x+r), math.Max(c.maxY, a.y+r)
	}
	if len(ns) == 0 {
		c.minX, c.minY, c.maxX, c.maxY = 0, 0, 0, -loneRow
	}
	if len(lone) > 0 {
		per := int(math.Max(1, math.Floor((c.maxX-c.minX)/loneStep)+1))
		if len(ns) == 0 {
			per = int(math.Ceil(math.Sqrt(float64(len(lone)) * 2)))
		}
		top := c.maxY + loneRow
		for j, a := range lone {
			a.x = c.minX + float64(j%per)*loneStep + loneStep/2
			a.y = top + float64(j/per)*loneRow
		}
	}
	for _, a := range lone {
		r := radius(a, false)
		c.minX, c.minY = math.Min(c.minX, a.x-r), math.Min(c.minY, a.y-r)
		c.maxX, c.maxY = math.Max(c.maxX, a.x+r), math.Max(c.maxY, a.y+r)
	}
}

// packClusters는 묶음을 큰 것부터 줄 단위로 늘어놓는다. aspect는 바라는 가로/세로 비율.
func packClusters(cs []*cluster, aspect float64) {
	area := 0.0
	maxW := 0.0
	for _, c := range cs {
		cw, ch := c.maxX-c.minX+clusterGap, c.maxY-c.minY+titleSpace+clusterGap
		area += cw * ch
		maxW = math.Max(maxW, cw)
	}
	rowW := math.Max(math.Sqrt(area*aspect), maxW)
	sorted := append([]*cluster(nil), cs...)
	sort.SliceStable(sorted, func(a, b int) bool {
		return sorted[a].maxY-sorted[a].minY > sorted[b].maxY-sorted[b].minY
	})
	x, y, rowH := 0.0, 0.0, 0.0
	for _, c := range sorted {
		cw, ch := c.maxX-c.minX, c.maxY-c.minY+titleSpace
		if x > 0 && x+cw > rowW {
			x, y, rowH = 0, y+rowH+clusterGap, 0
		}
		c.shift(x-c.minX, y+titleSpace-c.minY)
		x += cw + clusterGap
		rowH = math.Max(rowH, ch)
	}
}

func (c *cluster) shift(dx, dy float64) {
	c.minX, c.maxX, c.minY, c.maxY = c.minX+dx, c.maxX+dx, c.minY+dy, c.maxY+dy
	c.dx, c.dy = dx, dy
}

// scopeColors는 범위 색 개수 (style.css의 .sc0~.sc6).
const scopeColors = 7

// svg는 그래프를 SVG로 그린다. small(문서 옆 작은 그래프)이면 w×h에 맞춰 줄이고, 아니면
// 원래 크기로 그려 화면에서 확대해 본다. 라벨은 문서 ID만 쓰고 범위는 묶음 이름으로 보인다.
func (g *graph) svg(w, h float64, here string, small bool) template.HTML {
	cs := g.layout(w, h)
	for _, c := range cs {
		for _, i := range c.nodes {
			g.nodes[i].x += c.dx
			g.nodes[i].y += c.dy
		}
	}
	scopeClass := map[string]string{}
	for _, l := range g.legend() {
		scopeClass[l.Name] = l.Class
	}
	// 보이는 범위
	minX, minY, maxX, maxY := 0.0, 0.0, 0.0, 0.0
	for i, c := range cs {
		if i == 0 || c.minX < minX {
			minX = c.minX
		}
		if i == 0 || c.minY-titleSpace < minY {
			minY = c.minY - titleSpace
		}
		if i == 0 || c.maxX > maxX {
			maxX = c.maxX
		}
		if i == 0 || c.maxY > maxY {
			maxY = c.maxY
		}
	}
	pad := 30.0
	scale := 1.0
	vw, vh := maxX-minX+2*pad, maxY-minY+2*pad
	ox, oy := pad-minX, pad-minY
	if small {
		// 작은 그래프는 주어진 크기에 맞춘다(확대 없음).
		scale = math.Min(w/vw, h/vh)
		if scale > 1.4 {
			scale = 1.4
		}
		ox = (w-(maxX-minX)*scale)/2 - minX*scale
		oy = (h-(maxY-minY)*scale)/2 - minY*scale
		vw, vh = w, h
	}
	if len(g.nodes) == 0 {
		vw, vh = w, h
	}
	px := func(x float64) float64 { return ox + x*scale }
	py := func(y float64) float64 { return oy + y*scale }
	esc := template.HTMLEscapeString
	var b strings.Builder
	cls := "graph"
	if small {
		cls += " small"
	}
	fmt.Fprintf(&b, `<svg class="%s" viewBox="0 0 %.0f %.0f" preserveAspectRatio="xMidYMid meet" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="%s">`, cls, vw, vh, html.EscapeString(T("document link graph")))
	b.WriteString(`<defs><marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerUnits="userSpaceOnUse" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" class="arrowhead"/></marker></defs>`)
	b.WriteString(`<g class="viewport">`)
	if !small && len(cs) > 1 {
		b.WriteString(`<g class="clusters">`)
		for _, c := range cs {
			fmt.Fprintf(&b, `<text class="cluster %s" x="%.1f" y="%.1f" data-box="%.0f %.0f %.0f %.0f">%s</text>`,
				scopeClass[c.scope], px(c.minX), py(c.minY-titleSpace+16), px(c.minX), py(c.minY-titleSpace), (c.maxX-c.minX)*scale, (c.maxY-c.minY+titleSpace)*scale, esc(c.scope))
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`<g class="edges">`)
	for _, e := range g.edges {
		a, c := g.nodes[e.from], g.nodes[e.to]
		r := radius(c, small)*scale + 1.5
		x1, y1, x2, y2 := px(a.x), py(a.y), px(c.x), py(c.y)
		dx, dy := x2-x1, y2-y1
		d := math.Max(math.Hypot(dx, dy), 0.01)
		x2, y2 = x2-dx/d*r, y2-dy/d*r
		cross := ""
		if a.doc.Scope != c.doc.Scope {
			cross = ` class="cross"`
		}
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" data-a="%d" data-b="%d"%s marker-end="url(#arrow)"/>`,
			x1, y1, x2, y2, e.from, e.to, cross)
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
		label := d.ID
		if small || len(cs) == 1 {
			label = wiki.Ref(d, here)
		}
		r := radius(nd, small) * scale
		fmt.Fprintf(&b, `<a href="%s" class="node %s%s" data-i="%d" data-key="%s" data-deg="%d" data-title="%s" data-summary="%s" data-graph="%s"><title>%s %s — %s</title>`,
			esc(docHref(d)), esc(st), focus, i, esc(nodeKey(d)), nd.deg, esc(d.Title), esc(d.Summary), esc("/graph?focus="+url.QueryEscape(nodeKey(d))), esc(nodeKey(d)), esc(d.Title), esc(d.Summary))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" class="%s"/>`, px(nd.x), py(nd.y), r, scopeClass[d.Scope])
		if !small || nd.focus || len(g.nodes) <= 12 {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" data-r="%.1f">%s</text>`, px(nd.x), py(nd.y)+r+12, r, esc(label))
		}
		b.WriteString(`</a>`)
	}
	b.WriteString(`</g></g></svg>`)
	return template.HTML(b.String())
}

func radius(nd *gnode, small bool) float64 {
	r := 5 + 1.6*math.Sqrt(float64(nd.deg))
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
