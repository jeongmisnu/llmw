package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

func TestResolveImage(t *testing.T) {
	cases := []struct {
		target, rel string
		remote      bool
		bad         bool
	}{
		{"../assets/ADR-0001-a.png", "assets/ADR-0001-a.png", false, false},
		{`..\assets\a.png`, "assets/a.png", false, false},
		{"https://example.com/a.png", "", true, false},
		{"../../a.png", "", false, true},
		{"/etc/a.png", "", false, true},
		{"file:///a.png", "", false, true},
		{"data:image/png;base64,AAAA", "", false, true},
		{"C:/a.png", "", false, true},
	}
	for _, c := range cases {
		rel, remote, bad := ResolveImage("decisions/ADR-0001-x.md", c.target)
		if rel != c.rel || remote != c.remote || (bad != "") != c.bad {
			t.Errorf("%s: %q %v %q", c.target, rel, remote, bad)
		}
	}
}

func TestImageWarnings(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "decisions"), 0o755)
	os.MkdirAll(filepath.Join(root, "assets"), 0o755)
	body := "## 결정\n" +
		"![화면](../assets/ok.png)\n" +
		"![](../assets/noalt.png)\n" +
		"![없음](../assets/gone.png)\n" +
		"![대소문자](../assets/Case.png)\n" +
		"![svg](../assets/a.svg)\n" +
		"![밖](../../out.png)\n" +
		"![바깥](https://example.com/a.png)\n" +
		"![역슬래시](..\\assets\\ok.png)\n" +
		"`![코드](../assets/code.png)`\n" +
		"```\n![블록](../assets/block.png)\n```\n"
	doc := "---\nid: ADR-0001\ntitle: t\nstatus: draft\nsummary: s\n---\n" + body
	os.WriteFile(filepath.Join(root, "decisions", "ADR-0001-x.md"), []byte(doc), 0o644)
	for _, f := range []string{"ok.png", "noalt.png", "case.png", "a.svg", "unused.webp", "Unused.webp"} {
		os.WriteFile(filepath.Join(root, "assets", f), []byte("x"), 0o644)
	}
	i18n.Set("en")
	defer i18n.Set("ko")
	w, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(w.Warnings, "\n")
	for _, want := range []string{
		"ADR-0001-x.md:9: image has no alt text",
		":10: image file is missing → ../assets/gone.png",
		"../assets/Case.png (letter case differs from assets/case.png)",
		"unsupported image format",
		"image path leaves the wiki",
		"outside image is not loaded",
		"image path uses \\",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("경고 없음: %q\n%s", want, all)
		}
	}
	// 대소문자만 다른 두 파일은 대소문자를 가리는 파일 시스템(Linux)에서만 함께 있을 수 있다.
	if ents, _ := os.ReadDir(filepath.Join(root, "assets")); len(ents) == 6 {
		if !strings.Contains(all, "letter case (one file on Windows and macOS): assets/Unused.webp, assets/unused.webp") {
			t.Errorf("대소문자 충돌 경고 없음\n%s", all)
		}
	}
	for _, no := range []string{"code.png", "block.png", "ok.png →"} {
		if strings.Contains(all, no) {
			t.Errorf("나오면 안 되는 경고: %q\n%s", no, all)
		}
	}
	unused := strings.Join(w.UnusedImages(), "\n")
	if !strings.Contains(unused, "assets/unused.webp") || strings.Contains(unused, "assets/ok.png") {
		t.Errorf("안 쓰는 이미지: %s", unused)
	}
}
