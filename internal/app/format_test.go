package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 새 위키는 format: 1을 적고, 더 새 형식의 위키는 읽기 명령만 받는다 (SPEC-llmw-stable).
func TestFormatGuard(t *testing.T) {
	w := newWiki(t)
	cfg := filepath.Join(w, ".llmw", "config")
	b, _ := os.ReadFile(cfg)
	if !strings.Contains(string(b), "\nformat: 1\n") || wiki.Format(w) != 1 {
		t.Fatalf("new wiki config:\n%s", b)
	}
	if code, out, errw := run("--wiki", w, "new", "adr", "옛 형식에서 만들기"); code != ExitOK {
		t.Fatalf("new on format 1: %d %s %s", code, out, errw)
	}

	os.WriteFile(cfg, []byte(strings.Replace(string(b), "format: 1", "format: 2   # newer", 1)), 0o644)
	if wiki.Format(w) != 2 {
		t.Fatalf("format: %d", wiki.Format(w))
	}
	before := snapshot(t, w)
	for _, args := range [][]string{{"new", "adr", "x"}, {"set", "ADR-0001", "status=confirmed"}, {"index"}, {"save", "-m", "x"}, {"upgrade"}} {
		code, out, errw := run(append([]string{"--wiki", w}, args...)...)
		if code == ExitOK || !strings.Contains(errw, "형식 2") {
			t.Fatalf("%v on format 2: %d %q %q", args, code, out, errw)
		}
	}
	for _, args := range [][]string{{"ls"}, {"show", "ADR-0001"}, {"context"}, {"find", "형식"}, {"guide"}} {
		if code, out, errw := run(append([]string{"--wiki", w}, args...)...); code != ExitOK {
			t.Fatalf("%v (read) on format 2: %d %q %q", args, code, out, errw)
		}
	}
	if after := snapshot(t, w); after != before {
		t.Fatal("the wiki changed under a newer format")
	}

	// format이 없으면 1 (기존 위키)
	os.WriteFile(cfg, []byte("lang: ko\n"), 0o644)
	if wiki.Format(w) != 1 {
		t.Fatal("missing format must read as 1")
	}
}

// snapshot은 위키 폴더의 파일 이름과 내용을 한 문자열로 모은다.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var sb strings.Builder
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			b, _ := os.ReadFile(p)
			sb.WriteString(p + "\n" + string(b) + "\n")
		}
		return nil
	})
	return sb.String()
}
