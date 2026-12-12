package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

// linkedRepo는 위키 w의 프로젝트 aa에 연결된 코드 저장소와, 그 안에서 llmw를 부르는 함수를 만든다.
func linkedRepo(t *testing.T, w string) (string, func(args ...string) (int, string, string)) {
	t.Helper()
	repo := t.TempDir()
	exec.Command("git", "-C", repo, "init", "-q").Run()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	g := func(args ...string) (int, string, string) {
		var out, errw bytes.Buffer
		old, _ := os.Getwd()
		os.Chdir(repo)
		defer os.Chdir(old)
		c := Run(append([]string{"--wiki", w}, args...), &out, &errw)
		return c, out.String(), errw.String()
	}
	if code, out, errw := g("link", "aa", "--agents", "claude"); code != ExitOK {
		t.Fatalf("link: %d %q %q", code, out, errw)
	}
	return repo, g
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// 옛 판 블록은 새 판으로 바뀌고, 블록 밖의 글은 그대로 남는다.
func TestUpgradeOldBlock(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	ap := filepath.Join(repo, "AGENTS.md")
	cur := readFile(t, ap)
	old := blockFrom(i18n.PastVersions("ko", "agents-block.md")[0], "aa")
	if strings.Contains(cur, old) {
		t.Fatal("the first version must differ from the current one")
	}
	text := "# 내 규칙\n- 지키기\n\n" + old + "\n\n## 끝 규칙\n- 그대로\n"
	os.WriteFile(ap, []byte(text), 0o644)

	if code, out, _ := g("upgrade", "--dry-run"); code != ExitOK || !strings.Contains(out, "--dry-run") {
		t.Fatalf("dry-run: %d %q", code, out)
	}
	if readFile(t, ap) != text {
		t.Fatal("--dry-run wrote the file")
	}
	if code, out, _ := g("context"); code != ExitOK || !strings.Contains(out, "llmw upgrade") {
		t.Errorf("context does not mention the old version: %q", out)
	}
	if code, out, errw := g("upgrade"); code != ExitOK {
		t.Fatalf("upgrade: %d %q %q", code, out, errw)
	}
	want := "# 내 규칙\n- 지키기\n\n" + AgentsBlock("aa") + "\n\n## 끝 규칙\n- 그대로\n"
	if got := readFile(t, ap); got != want {
		t.Errorf("after upgrade:\n%s\nwant:\n%s", got, want)
	}
	if _, out, _ := g("upgrade"); strings.Contains(out, "~ ") || strings.Contains(out, "! ") {
		t.Errorf("second upgrade changed something: %q", out)
	}
	if _, out, _ := g("context"); strings.Contains(out, "llmw upgrade") {
		t.Errorf("context still mentions upgrade: %q", out)
	}
}

// 손댄 블록은 upgrade도 link도 덮어쓰지 않는다. context도 알리지 않는다.
func TestUpgradeKeepsEditedBlock(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	ap := filepath.Join(repo, "AGENTS.md")
	edited := strings.Replace(readFile(t, ap), blockEnd, "- 내가 더한 줄\n"+blockEnd, 1)
	os.WriteFile(ap, []byte(edited), 0o644)

	code, out, _ := g("upgrade")
	if code != ExitFail || !strings.Contains(out, "upgrade --show") {
		t.Errorf("upgrade on an edited block: %d %q", code, out)
	}
	if readFile(t, ap) != edited {
		t.Error("upgrade overwrote an edited block")
	}
	if _, out, _ := g("link", "aa", "--agents", "claude"); !strings.Contains(out, "upgrade --show") {
		t.Errorf("link did not warn: %q", out)
	}
	if readFile(t, ap) != edited {
		t.Error("link overwrote an edited block")
	}
	if _, out, _ := g("context"); strings.Contains(out, "llmw upgrade") {
		t.Errorf("context nags about an edited block: %q", out)
	}
	if _, out, _ := g("upgrade", "--show"); !strings.Contains(out, AgentsBlock("aa")) {
		t.Errorf("--show does not print the new block: %q", out)
	}
}

// 표시가 깨졌으면 아무것도 쓰지 않는다.
func TestUpgradeBrokenMarks(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	ap := filepath.Join(repo, "AGENTS.md")
	for _, text := range []string{
		"# 규칙\n" + blockStart + "\n## 끝 표시 없음\n",
		AgentsBlock("aa") + "\n\n" + AgentsBlock("aa") + "\n",
		blockEnd + "\n" + blockStart + "\n",
	} {
		os.WriteFile(ap, []byte(text), 0o644)
		if code, out, _ := g("upgrade"); code != ExitFail || !strings.Contains(out, "<!-- llmw -->") {
			t.Errorf("upgrade on broken marks: %d %q", code, out)
		}
		g("link", "aa", "--agents", "claude")
		if readFile(t, ap) != text {
			t.Errorf("broken marks were rewritten:\n%s", readFile(t, ap))
		}
	}
}

// link로 키를 바꿀 때 옛 키의 블록은 손댄 것이 아니다.
func TestLinkNewKeyReplacesBlock(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	if code, out, errw := g("project", "add", "bb", "비"); code != ExitOK {
		t.Fatalf("project add: %d %q %q", code, out, errw)
	}
	if code, out, errw := g("link", "bb", "--agents", "claude"); code != ExitOK {
		t.Fatalf("link bb: %d %q %q", code, out, errw)
	}
	if got := readFile(t, filepath.Join(repo, "AGENTS.md")); !strings.Contains(got, AgentsBlock("bb")) {
		t.Errorf("block not moved to the new key:\n%s", got)
	}
}

// 위키 AGENTS.md: 옛 판이면 바꾸고, 손댔으면 그대로 둔다. CRLF와 끝 빈 줄은 같은 글로 본다.
func TestUpgradeWikiAgents(t *testing.T) {
	w := newWiki(t)
	ap := filepath.Join(w, "AGENTS.md")
	cur := readFile(t, ap)
	lang := i18n.ContentLang()
	vs := i18n.PastVersions(lang, "AGENTS.md")
	old := strings.ReplaceAll(vs[0], "\n", "\r\n") + "\n"
	os.WriteFile(ap, []byte(old), 0o644)
	if code, out, errw := run("--wiki", w, "upgrade"); code != ExitOK || !strings.Contains(out, "~ ") {
		t.Fatalf("upgrade: %d %q %q", code, out, errw)
	}
	if readFile(t, ap) != cur {
		t.Errorf("wiki AGENTS.md not updated:\n%s", readFile(t, ap))
	}
	edited := cur + "\n## 내 규칙\n- 지키기\n"
	os.WriteFile(ap, []byte(edited), 0o644)
	if code, _, _ := run("--wiki", w, "upgrade"); code != ExitFail {
		t.Errorf("upgrade on edited wiki AGENTS.md: %d", code)
	}
	if readFile(t, ap) != edited {
		t.Error("edited wiki AGENTS.md was overwritten")
	}
}

func TestFindBlock(t *testing.T) {
	b := AgentsBlock("k")
	cases := []struct {
		text string
		want agentsState
	}{
		{"", stateMissing},
		{"# x\n", stateMissing},
		{"a\n" + b + "\nz\n", stateCurrent},
		{b + b, stateBroken},
		{blockStart + "\n", stateBroken},
		{blockEnd + "\n" + blockStart, stateBroken},
	}
	for _, c := range cases {
		if _, got := findBlock(c.text); got != c.want {
			t.Errorf("findBlock(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

// 옛 llmw로 연결한 저장소: 새 훅(메모리 알림)이 빠져 있으면 context가 알리고, upgrade가 채운다.
// 사용자가 넣은 다른 훅과 설정은 그대로 둔다.
func TestUpgradeHooks(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	sp := filepath.Join(repo, ".claude", "settings.json")
	cur := readFile(t, sp)
	// 옛 판 흉내: 메모리 훅을 빼고, 사용자 훅과 설정을 더한다
	var s map[string]any
	if err := json.Unmarshal([]byte(cur), &s); err != nil {
		t.Fatal(err)
	}
	hooks := s["hooks"].(map[string]any)
	var kept []any
	for _, gr := range hooks["PreToolUse"].([]any) {
		if !strings.Contains(fmt.Sprint(gr), "memory --hook") {
			kept = append(kept, gr)
		}
	}
	kept = append(kept, map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": "echo mine"}}})
	hooks["PreToolUse"] = kept
	s["permissions"] = map[string]any{"allow": []any{"Bash(ls)"}}
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(sp, b, 0o644)

	if _, out, _ := g("context"); !strings.Contains(out, "훅이 옛 판") {
		t.Errorf("context does not mention old hooks: %q", out)
	}
	if code, out, _ := g("upgrade", "--dry-run"); code != ExitOK || !strings.Contains(out, ".claude/settings.json") || !strings.Contains(out, "--dry-run") {
		t.Fatalf("dry-run: %d %q", code, out)
	}
	if readFile(t, sp) != string(b) {
		t.Fatal("--dry-run wrote the file")
	}
	if code, out, errw := g("upgrade"); code != ExitOK || !strings.Contains(out, "훅을 새 판으로") {
		t.Fatalf("upgrade: %d %q %q", code, out, errw)
	}
	got := readFile(t, sp)
	for _, x := range []string{"memory --hook", "skill --hook", "context --hook", "echo mine", "Bash(ls)"} {
		if !strings.Contains(got, x) {
			t.Errorf("settings.json에 %q 없음:\n%s", x, got)
		}
	}
	if !hooksCurrent(repo, *targetFor("claude"), false) {
		t.Error("hooks not current after upgrade")
	}
	if _, out, _ := g("upgrade"); strings.Contains(out, "~ ") || strings.Contains(out, "! ") {
		t.Errorf("second upgrade changed something: %q", out)
	}
	if _, out, _ := g("context"); strings.Contains(out, "llmw upgrade") {
		t.Errorf("context still mentions upgrade: %q", out)
	}
	// 고르지 않은 도구의 훅 파일은 만들지 않는다
	if _, err := os.Stat(filepath.Join(repo, ".gemini", "settings.json")); err == nil {
		t.Error("upgrade made .gemini/settings.json")
	}
}
