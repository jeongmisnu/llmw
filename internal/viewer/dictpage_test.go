package viewer

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/learn"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func TestDictPage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".llmw", "config"), "lang: ko\n")
	doc := filepath.Join(root, "decisions", "ADR-0001-weather.md")
	writeFile(t, doc, "---\nid: ADR-0001\ntitle: 날씨 바꾸기\nstatus: draft\nsummary: 날씨가 바뀌는 때\n---\n\n## 결정\n- 주기는 1시간\n")
	miss := func(word string) {
		t.Helper()
		wk, err := wiki.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		d := wk.Resolve("ADR-0001", wiki.Common)
		if d == nil {
			t.Fatal("no doc")
		}
		learn.Found(wk, "k", []string{word}, nil)
		learn.Opened(wk, "k", d)
	}
	miss("사이클")
	miss("<b>기후</b>")
	miss("기후")
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	s.Local = true
	h := s.Handler()
	const host = "127.0.0.1:8070"
	send := func(origin string, v url.Values) (int, string) {
		req := httptest.NewRequest("POST", "http://"+host+"/dict", strings.NewReader(v.Encode()))
		req.Host = host
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	form := func(act, word, as string) url.Values {
		return url.Values{"token": {s.token}, "act": {act}, "word": {word}, "doc": {"common:ADR-0001"}, "as": {as}}
	}
	_, home := get(t, h, "GET", "/")
	_, page := get(t, h, "GET", "/dict")
	if !strings.Contains(home, "확인할 검색 사전 후보 2개") || !strings.Contains(page, "사이클") || !strings.Contains(page, "기후") || strings.Contains(page, "<b>기후") {
		t.Fatalf("home/page:\n%s", page)
	}
	words := func() int {
		f, err := dict.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		return len(f.Words)
	}
	// 거부: 다른 사이트, 틀린 토큰, 후보에 없는 낱말, 고를 수 없는 말
	bad := form("add", "사이클", "")
	bad.Set("token", "x")
	for name, c := range map[string]struct {
		origin string
		v      url.Values
		code   int
	}{
		"origin": {"http://evil.example", form("add", "사이클", ""), 403},
		"token":  {"http://" + host, bad, 403},
		"word":   {"http://" + host, form("add", "없는말", ""), 409},
		"as":     {"http://" + host, form("add", "사이클", "없는말"), 409},
		"act":    {"http://" + host, form("edit", "사이클", ""), 400},
	} {
		if code, _ := send(c.origin, c.v); code != c.code {
			t.Errorf("%s: %d, want %d", name, code, c.code)
		}
	}
	if words() != 0 {
		t.Fatal("거부했는데 사전이 바뀜")
	}
	before, _ := os.ReadFile(doc)
	if code, _ := send("http://"+host, form("add", "사이클", "날씨")); code != 303 {
		t.Fatalf("add: %d", code)
	}
	if code, _ := send("http://"+host, form("drop", "기후", "")); code != 303 {
		t.Fatalf("drop: %d", code)
	}
	if code, _ := send("http://"+host, form("add", "사이클", "날씨")); code != 409 {
		t.Errorf("두 번 누름: %d", code)
	}
	if words() != 1 {
		t.Fatalf("사전 줄 %d", words())
	}
	if after, _ := os.ReadFile(doc); string(after) != string(before) {
		t.Error("문서가 바뀜")
	}
	if _, page = get(t, h, "GET", "/dict"); !strings.Contains(page, "지금은 확인할 것이 없어요") || !strings.Contains(page, "<td>날씨</td><td>사이클</td>") {
		t.Errorf("after:\n%s", page)
	}
	s.Local = false
	if code, _ := send("http://"+host, form("drop", "사이클", "")); code != 403 {
		t.Errorf("not local: %d", code)
	}
}
