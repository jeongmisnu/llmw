package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 인자 없는 llmw는 터미널이 아니면 메뉴 대신 예전처럼 도움말과 종료 코드 2.
func TestBareLLMWNotTerminal(t *testing.T) {
	var out bytes.Buffer
	if menuWanted(&out) {
		t.Fatal("menu for a buffer")
	}
	if code, out, _ := run(); code != ExitUsage || !strings.Contains(out, "llmw ") {
		t.Fatalf("bare llmw: %d %q", code, out)
	}
}

func TestSetConfigLine(t *testing.T) {
	f := filepath.Join(t.TempDir(), "llmw", "config")
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(setConfigLine(f, "lang", "ko"))
	os.WriteFile(f, []byte("# 설명\nwiki: /w\nlang: en\n"), 0o644)
	must(setConfigLine(f, "lang", "ko"))
	if b, _ := os.ReadFile(f); string(b) != "# 설명\nwiki: /w\nlang: ko\n" {
		t.Fatalf("replace: %q", b)
	}
	must(setConfigLine(f, "lang", ""))
	if b, _ := os.ReadFile(f); string(b) != "# 설명\nwiki: /w\n" {
		t.Fatalf("remove: %q", b)
	}
	must(setConfigLine(f, "theme", "dark"))
	if b, _ := os.ReadFile(f); string(b) != "# 설명\nwiki: /w\ntheme: dark\n" {
		t.Fatalf("append: %q", b)
	}
}

func TestAgentsOnFrom(t *testing.T) {
	on := agentsOn([]string{"claude", "codex"})
	if !on[0] || !on[1] || on[2] || strings.Join(agentsFrom(on), ",") != "claude,gpt" {
		t.Fatalf("%v", on)
	}
}

// 다시 연결하면서 뺀 AI 도구의 훅은 지운다 (메뉴의 훅 끄기).
func TestRelinkRemovesDroppedHooks(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	if code, out, errw := g("link", "aa", "--agents", "claude,gpt"); code != ExitOK {
		t.Fatalf("link: %d %q %q", code, out, errw)
	}
	if !strings.Contains(readFile(t, filepath.Join(repo, ".codex", "hooks.json")), "llmw") {
		t.Fatal("codex hooks missing")
	}
	if code, out, errw := g("link", "aa", "--agents", "claude"); code != ExitOK {
		t.Fatalf("relink: %d %q %q", code, out, errw)
	}
	if b, err := os.ReadFile(filepath.Join(repo, ".codex", "hooks.json")); err == nil && strings.Contains(string(b), "llmw") {
		t.Fatalf("codex hooks left: %s", b)
	}
	if !strings.Contains(readFile(t, filepath.Join(repo, ".claude", "settings.json")), "llmw") {
		t.Fatal("claude hooks removed")
	}
}
