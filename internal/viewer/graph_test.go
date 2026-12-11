package viewer

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

func fixture(t *testing.T) *wiki.Wiki {
	t.Helper()
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	wk, err := wiki.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return wk
}

func keys(g *graph) string {
	var out []string
	for _, n := range g.nodes {
		out = append(out, n.key)
	}
	return strings.Join(out, " ")
}

func TestBuildGraph(t *testing.T) {
	wk := fixture(t)
	all := buildGraph(wk, GraphOptions{})
	if strings.Contains(keys(all), "LOG-") || strings.Contains(keys(all), "common:ADR-0002") {
		t.Errorf("기본은 세션·대체 문서를 뺀다: %s", keys(all))
	}
	if !strings.Contains(keys(buildGraph(wk, GraphOptions{Logs: true, Hidden: true})), "common:ADR-0002") {
		t.Error("hidden 포함 안 됨")
	}
	myapp := buildGraph(wk, GraphOptions{Scope: "myapp"})
	if k := keys(myapp); !strings.Contains(k, "myapp:ADR-0001") || !strings.Contains(k, "common:ADR-0003") || strings.Contains(k, "qq:") {
		t.Errorf("범위 그래프: %s", k)
	}
	focus := buildGraph(wk, GraphOptions{Focus: "myapp:ADR-0001", Depth: 1, Hidden: true})
	if len(focus.nodes) < 2 || !focus.nodes[focus.index["myapp:ADR-0001"]].focus {
		t.Errorf("중심 그래프: %s", keys(focus))
	}
	for _, e := range all.edges {
		if e.from == e.to {
			t.Error("자기 자신 연결")
		}
	}
	svg := string(all.svg(800, 600, "common", false))
	if !strings.HasPrefix(svg, "<svg") || strings.Contains(svg, "NaN") || strings.Contains(svg, "style=") {
		t.Errorf("SVG: %.200s", svg)
	}
	if again := string(buildGraph(wk, GraphOptions{}).svg(800, 600, "common", false)); again != svg {
		t.Error("같은 위키인데 배치가 다르다")
	}
}

func TestSearch(t *testing.T) {
	if got := strings.Join(terms(`  가 "나 다"  가 B `), "|"); got != "가|나 다|b" {
		t.Errorf("terms: %q", got)
	}
	wk := fixture(t)
	hits := search(wk, SearchOptions{Query: "myapp 결정"})
	if len(hits) == 0 || hits[0].Ref != "myapp:ADR-0001" {
		t.Fatalf("AND 검색: %+v", hits)
	}
	if hits := search(wk, SearchOptions{Query: "myapp 없는낱말"}); len(hits) != 0 {
		t.Errorf("모든 낱말이 있어야 함: %+v", hits)
	}
	if hits := search(wk, SearchOptions{Query: "ADR", Scope: "myapp"}); len(hits) == 0 || strings.Contains(hits[0].Ref, "common:") {
		t.Errorf("범위 필터: %+v", hits)
	}
	if hits := search(wk, SearchOptions{Query: "ADR", Status: "superseded"}); len(hits) != 1 {
		t.Errorf("상태 필터: %+v", hits)
	}
	h := string(highlight([]rune("<b>값</b> 값"), []rune("<b>값</b> 값"), []string{"값"}, 0, 10))
	if h != "&lt;b&gt;<mark>값</mark>&lt;/b&gt; <mark>값</mark>" {
		t.Errorf("강조: %q", h)
	}
}
