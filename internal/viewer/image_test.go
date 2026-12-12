package viewer

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImages(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	os.MkdirAll(filepath.Join(root, "decisions"), 0o755)
	os.MkdirAll(filepath.Join(root, "assets"), 0o755)
	os.MkdirAll(filepath.Join(root, ".llmw"), 0o755)
	doc := "---\nid: ADR-0001\ntitle: t\nstatus: draft\nsummary: s\n---\n## 결정\n" +
		"![로그인 <화면>](../assets/ok%20x.png)\n\n![없음](../assets/gone.png)\n\n![바깥](https://example.com/a.png)\n"
	os.WriteFile(filepath.Join(root, "decisions", "ADR-0001-x.md"), []byte(doc), 0o644)
	os.WriteFile(filepath.Join(root, "assets", "ok x.png"), []byte("PNGDATA"), 0o644)
	os.WriteFile(filepath.Join(root, "assets", "a.svg"), []byte("<svg/>"), 0o644)
	os.WriteFile(filepath.Join(root, ".llmw", "secret.png"), []byte("no"), 0o644)
	os.WriteFile(filepath.Join(outside, "out.png"), []byte("no"), 0o644)
	os.Symlink(filepath.Join(outside, "out.png"), filepath.Join(root, "assets", "link.png"))
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	code, body := get(t, h, "GET", "/d/common/ADR-0001")
	if code != 200 || !strings.Contains(body, `<img src="/a/assets/ok%20x.png" alt="로그인 &lt;화면&gt;" loading="lazy">`) {
		t.Fatalf("img: %d\n%s", code, body)
	}
	if !strings.Contains(body, `class="img-missing"`) || !strings.Contains(body, `class="img-out" href="https://example.com/a.png"`) {
		t.Fatalf("없는·바깥 이미지 표시:\n%s", body)
	}
	if strings.Contains(body, `src="https://`) {
		t.Fatal("바깥 이미지를 불러옴")
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/a/assets/ok%20x.png", nil))
	if rec.Code != 200 || rec.Body.String() != "PNGDATA" || rec.Header().Get("Content-Type") != "image/png" ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("/a/: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}
	for _, u := range []string{"/a/assets/a.svg", "/a/.llmw/secret.png", "/a/assets/link.png", "/a/../" + filepath.Base(outside) + "/out.png",
		"/a/decisions/ADR-0001-x.md", "/a/assets/gone.png", "/a/assets/ok%20x.png?save=1"} {
		if code, _ := get(t, h, "GET", u); code == 200 {
			t.Errorf("%s: %d", u, code)
		}
	}
	if code, _ := get(t, h, "POST", "/a/assets/ok%20x.png"); code != 405 {
		t.Errorf("POST: %d", code)
	}
}
