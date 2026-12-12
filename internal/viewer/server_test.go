package viewer

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func get(t *testing.T, h http.Handler, method, url string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	b, _ := io.ReadAll(rec.Result().Body)
	return rec.Code, string(b)
}

func TestServer(t *testing.T) {
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	cases := []struct {
		url  string
		code int
		want string
	}{
		{"/", 200, "ADR-0001 제목"},
		{"/s/myapp", 200, "myapp 결정"},
		{"/s/nope", 404, ""},
		{"/d/myapp/ADR-0001", 200, `href="/d/common/ADR-0003"`},
		{"/d/common/ADR-0002", 200, "이 결정은 대체되었다"},
		{"/d/common/ADR-0003", 200, "이 문서를 가리킴"},
		{"/d/myapp/ADR-0001", 200, "이 문서가 가리킴"},
		{"/d/common/NOPE", 404, ""},
		{"/search?q=myapp", 200, "myapp:ADR-0001"},
		{"/raw/decisions/ADR-0002.md", 200, "superseded_by"},
		{"/static/style.css", 200, ":root"},
		{"/static/graph.js", 200, "mouseenter"},
		{"/graph", 200, "<svg"},
		{"/graph?scope=myapp", 200, "myapp:ADR-0001"},
		{"/graph?scope=nope", 404, ""},
		{"/graph?focus=myapp:ADR-0001", 200, "중심"},
		{"/graph?focus=myapp:NOPE", 404, ""},
		{"/search?q=myapp+결정&scope=myapp", 200, "<mark>"},
		{"/d/myapp/ADR-0001", 200, `class="graph small"`},
		{"/", 200, `id="attention"`},
		{"/", 200, "qq:Q-0001"},
		{"/search?status=superseded", 200, "ADR-0002"},
		{"/search?kind=questions&scope=qq", 200, "qq:Q-0001"},
		{"/static/app.js", 200, "keydown"},
		{"/d/common/ADR-0002", 200, "<th>대체한 결정</th>"},
	}
	for _, c := range cases {
		code, body := get(t, h, "GET", c.url)
		if code != c.code || !strings.Contains(body, c.want) {
			t.Errorf("%s: %d (기대 %d), %q 포함? %v", c.url, code, c.code, c.want, strings.Contains(body, c.want))
		}
	}
	for _, u := range []string{"/raw/../../go.mod", "/raw/decisions/../../../go.mod", "/raw/%2e%2e/%2e%2e/go.mod", "/raw/.git/config", "/raw/../wiki.go"} {
		if code, body := get(t, h, "GET", u); code == 200 {
			t.Errorf("%s: 위키 밖 파일이 보임: %q", u, body)
		}
	}
	for _, m := range []string{"POST", "PUT", "DELETE", "PATCH"} {
		if code, _ := get(t, h, m, "/"); code != http.StatusMethodNotAllowed {
			t.Errorf("%s: %d, 405여야 함", m, code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Errorf("CSP: %q", csp)
	}
}

func TestListMore(t *testing.T) {
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	old := listMax
	listMax = 1
	defer func() { listMax = old }()
	_, home := get(t, h, "GET", "/")
	if !strings.Contains(home, `href="/s/common/list/`) {
		t.Errorf("home has no see-all link")
	}
	for _, c := range []struct {
		url  string
		code int
		want string
	}{
		{"/s/common/list/all-open", 200, "qq:Q-0001"},
		{"/s/myapp/list/confirmed", 200, "myapp 결정"},
		{"/s/myapp/list/nope", 404, ""},
		{"/s/nope/list/confirmed", 404, ""},
	} {
		code, body := get(t, h, "GET", c.url)
		if code != c.code || !strings.Contains(body, c.want) {
			t.Errorf("%s: %d, want %d with %q", c.url, code, c.code, c.want)
		}
	}
}

func TestLinksMore(t *testing.T) {
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	old := listMax
	listMax = 0
	defer func() { listMax = old }()
	_, doc := get(t, h, "GET", "/d/common/ADR-0003")
	if !strings.Contains(doc, `<details class="rest">`) || !strings.Contains(doc, "myapp:ADR-0001") {
		t.Errorf("doc does not fold the rest of its links in place")
	}
}
