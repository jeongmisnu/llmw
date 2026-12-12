package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemeCommand(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	file := filepath.Join(dir, "llmw", "config")
	wikiDir := t.TempDir() // 위키 없음: 사용자 설정만으로 동작

	code, out, errs := run("--wiki", wikiDir, "theme", "paper", "--mode", "dark", "--set", "accent=#1d6b5f")
	if code != 0 || !strings.Contains(out, "테마: paper") || !strings.Contains(out, file) {
		t.Fatalf("%d\n%s\n%s", code, out, errs)
	}
	b, _ := os.ReadFile(file)
	if string(b) != "theme: paper\ntheme.accent: #1d6b5f\ntheme.mode: dark\n" {
		t.Errorf("file:\n%s", b)
	}
	if code, _, _ := run("theme", "nope"); code != ExitUsage {
		t.Errorf("unknown preset: %d", code)
	}
	if code, _, _ := run("theme", "--set", "accent=red;}"); code != ExitUsage {
		t.Errorf("bad value: %d", code)
	}
	if code, _, _ := run("theme", "--set", "accent"); code != ExitUsage {
		t.Errorf("no =: %d", code)
	}
	if b2, _ := os.ReadFile(file); string(b2) != string(b) {
		t.Errorf("refused commands changed the file:\n%s", b2)
	}
	// 대비가 낮으면 저장은 하고 종료 코드 1.
	if code, _, errs := run("--wiki", wikiDir, "theme", "--unset", "accent", "--set", "dark.accent=#222222"); code != ExitFail || !strings.Contains(errs, "accent") {
		t.Errorf("low contrast: %d %s", code, errs)
	}
	if code, _, _ := run("--wiki", wikiDir, "theme", "--reset"); code != 0 {
		t.Errorf("reset: %d", code)
	}
	if b, _ := os.ReadFile(file); len(b) != 0 {
		t.Errorf("after reset:\n%s", b)
	}
}
