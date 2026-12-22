package app

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/locate"
)

// noAgentsFound keeps tests from seeing the AI tools of the computer they run on.
func noAgentsFound(t *testing.T, found ...string) {
	t.Helper()
	oldD, oldP := detectAgents, llmwOnPath
	detectAgents = func() []string { return found }
	llmwOnPath = func() bool { return true }
	t.Cleanup(func() { detectAgents, llmwOnPath = oldD, oldP })
}

// firstRun runs llmw init in a new repository named name, on a computer with no wiki yet.
func firstRun(t *testing.T, name, answers string, found ...string) (code int, out, errw, repo, home string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv(locate.EnvRoot, "")
	noAgentsFound(t, found...)
	repo = filepath.Join(t.TempDir(), name)
	os.MkdirAll(repo, 0o755)
	exec.Command("git", "-C", repo, "init", "-q").Run()
	f := filepath.Join(t.TempDir(), "in")
	os.WriteFile(f, []byte(answers), 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	oldwd, _ := os.Getwd()
	os.Chdir(repo)
	defer os.Chdir(oldwd)
	var o, e bytes.Buffer
	code = Run([]string{"init"}, &o, &e)
	return code, o.String(), e.String(), repo, home
}

func readJSON(t *testing.T, p string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return m
}

func TestInitFirstRun(t *testing.T) {
	// Enter for everything: wiki in ~/llm-wiki, a project named after the folder, the tools found, MCP, go ahead.
	code, out, errw, repo, home := firstRun(t, "My App", "\n\n\n\n\n\n", "claude", "cursor")
	if code != ExitOK {
		t.Fatalf("code %d\n%s\n%s", code, out, errw)
	}
	wikiDir := filepath.Join(home, "llm-wiki")
	if !locate.IsWiki(wikiDir) {
		t.Fatalf("no wiki in ~/llm-wiki:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(wikiDir, "projects", "my-app", "PROJECT.md")); err != nil {
		t.Fatalf("project: %v\n%s", err, out)
	}
	for _, want := range []string{"아직 위키가 없습니다", "Enter: ~/llm-wiki", "Enter: 새 프로젝트 my-app",
		"1) Claude Code  (이 컴퓨터에 있음)", "(Enter: 1,4)", "llmw가 할 일:", "+ ~/llm-wiki/", "새 위키",
		"+ .mcp.json", "+ .cursor/mcp.json", "Cursor MCP 서버", "홈 폴더의 AI 도구 설정은 바꾸지 않습니다",
		"끝: My App 폴더를 위키에 연결했습니다", "지침 · 훅 · 스킬 · MCP", "Cursor       지침 · 스킬 · MCP",
		"+ .claude/skills/llmw/SKILL.md", "+ .agents/skills/llmw/SKILL.md", "llmw 스킬: AI 도구가 위키를 다룰 때", "다음에 할 일:", "설정 › MCP"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".llmw-link")); !strings.Contains(string(b), "key: my-app") || !strings.Contains(string(b), "mcp: true") {
		t.Errorf(".llmw-link: %q", b)
	}
	srv := readJSON(t, filepath.Join(repo, ".mcp.json"))["mcpServers"].(map[string]any)["llmw"].(map[string]any)
	if srv["command"] != "llmw" || srv["type"] != "stdio" {
		t.Errorf(".mcp.json: %v", srv)
	}
	cur := readJSON(t, filepath.Join(repo, ".cursor", "mcp.json"))["mcpServers"].(map[string]any)["llmw"].(map[string]any)
	if args, _ := json.Marshal(cur["args"]); string(args) != `["mcp","--repo","${workspaceFolder}"]` {
		t.Errorf("cursor args: %s", args)
	}
	if _, err := os.Stat(filepath.Join(repo, ".claude", "settings.json")); err != nil {
		t.Errorf("claude hooks: %v", err)
	}
	// ~/llm-wiki is found without a settings file, and nothing else in the home folder is touched,
	// except llmw's own list of linked repositories (for llmw upgrade --all).
	var inHome []string
	filepath.Walk(home, func(p string, info os.FileInfo, err error) error {
		if rel, _ := filepath.Rel(home, p); err == nil && !info.IsDir() && !strings.HasPrefix(rel, "llm-wiki") &&
			filepath.ToSlash(rel) != ".config/llmw/repos" {
			inHome = append(inHome, rel)
		}
		return nil
	})
	if len(inHome) > 0 {
		t.Errorf("files written in the home folder: %v", inHome)
	}
	// The linked folder now works: context finds the new project.
	oldwd, _ := os.Getwd()
	os.Chdir(repo)
	defer os.Chdir(oldwd)
	if code, out, errw := run("context"); code != ExitOK || !strings.Contains(out, "my-app") {
		t.Errorf("context: %d %s %s", code, out, errw)
	}
	// Running init again changes nothing.
}

func TestInitFirstRunDeclined(t *testing.T) {
	code, out, _, repo, home := firstRun(t, "app", "\n\n\n1\n\nn\n")
	if code != ExitOK || !strings.Contains(out, "아무것도 바꾸지 않았습니다") {
		t.Fatalf("declined: %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(home, "llm-wiki")); err == nil {
		t.Error("wiki made after no")
	}
	entries, _ := os.ReadDir(repo)
	for _, e := range entries {
		if e.Name() != ".git" {
			t.Errorf("file written after no: %s", e.Name())
		}
	}
}

func TestInitOtherWikiPlace(t *testing.T) {
	place := filepath.Join(t.TempDir(), "notes")
	code, out, errw, _, home := firstRun(t, "app", place+"\n\n\n1\nn\n\n")
	if code != ExitOK || !locate.IsWiki(place) {
		t.Fatalf("code %d\n%s\n%s", code, out, errw)
	}
	cfg := filepath.Join(home, ".config", "llmw", "config")
	if b, _ := os.ReadFile(cfg); !strings.Contains(string(b), "wiki: "+place) {
		t.Errorf("config: %q", b)
	}
	if !strings.Contains(out, "~/.config/llmw/config") || !strings.Contains(out, "llmw 설정: 위키 위치") {
		t.Errorf("preview does not show the settings file:\n%s", out)
	}
}

func TestLinkMCPAndUnlink(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	exec.Command("git", "-C", repo, "init", "-q").Run()
	// A VS Code file with another server, and a Codex config with other settings, stay as they are.
	os.MkdirAll(filepath.Join(repo, ".vscode"), 0o755)
	os.WriteFile(filepath.Join(repo, ".vscode", "mcp.json"), []byte(`{"servers": {"other": {"command": "x"}}}`), 0o644)
	os.MkdirAll(filepath.Join(repo, ".codex"), 0o755)
	os.WriteFile(filepath.Join(repo, ".codex", "config.toml"), []byte("model = \"m\"\n"), 0o644)
	oldwd, _ := os.Getwd()
	os.Chdir(repo)
	defer os.Chdir(oldwd)
	if code, out, errw := run("--wiki", w, "link", "aa", "--agents", "claude,gpt,vscode", "--mcp"); code != ExitOK {
		t.Fatalf("link: %d %s %s", code, out, errw)
	}
	vs := readJSON(t, filepath.Join(repo, ".vscode", "mcp.json"))["servers"].(map[string]any)
	if vs["other"] == nil || vs["llmw"] == nil {
		t.Errorf("vscode: %v", vs)
	}
	toml, _ := os.ReadFile(filepath.Join(repo, ".codex", "config.toml"))
	if !strings.HasPrefix(string(toml), "model = \"m\"\n\n") || !strings.Contains(string(toml), "[mcp_servers.llmw]\ncommand = \"llmw\"\nargs = [\"mcp\"]") {
		t.Errorf("codex: %q", toml)
	}
	// Linking again without --mcp keeps MCP, and changes nothing.
	if code, out, _ := run("--wiki", w, "link", "aa", "--agents", "claude,gpt,vscode"); code != ExitOK || strings.Contains(out, "~ ") {
		t.Errorf("relink: %d %q", code, out)
	}
	// Dropping a tool removes its server only.
	run("--wiki", w, "link", "aa", "--agents", "claude,gpt")
	vs = readJSON(t, filepath.Join(repo, ".vscode", "mcp.json"))["servers"].(map[string]any)
	if vs["llmw"] != nil || vs["other"] == nil {
		t.Errorf("vscode after drop: %v", vs)
	}
	if code, out, errw := run("unlink"); code != ExitOK {
		t.Fatalf("unlink: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(repo, ".mcp.json")); err == nil {
		t.Error(".mcp.json left after unlink")
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".codex", "config.toml")); string(b) != "model = \"m\"\n" {
		t.Errorf("codex after unlink: %q", b)
	}
}

func TestMCPRepoFlag(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	os.WriteFile(filepath.Join(repo, locate.LinkFile), []byte("key: aa\nagents: [claude]\n"), 0o644)
	oldwd, _ := os.Getwd()
	defer os.Chdir(oldwd)
	t.Setenv(locate.EnvRoot, w)
	old := mcpStdin
	mcpStdin = strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"llmw_status","arguments":{}}}` + "\n")
	defer func() { mcpStdin = old }()
	code, out, errw := run("mcp", "--repo", repo)
	if code != ExitOK || !strings.Contains(out, "aa") {
		t.Fatalf("mcp --repo: %d %s %s", code, out, errw)
	}
}

func TestInitGrok(t *testing.T) {
	// Grok Build reads AGENTS.md itself and gets the llmw server in .grok/config.toml. No hooks:
	// Grok does not pass a session start hook's output to the model.
	code, out, errw, repo, _ := firstRun(t, "grok-app", "\n\n\n\n\n\n", "grok")
	if code != ExitOK {
		t.Fatalf("code %d\n%s\n%s", code, out, errw)
	}
	for _, want := range []string{"6) Grok Build  (이 컴퓨터에 있음)", "(Enter: 6)", "+ .grok/config.toml",
		"Grok Build MCP 서버", "/hooks-trust"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	b, err := os.ReadFile(filepath.Join(repo, ".grok", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); !strings.Contains(s, "[mcp_servers.llmw]\ncommand = \"llmw\"\nargs = [\"mcp\"]\n") {
		t.Errorf(".grok/config.toml:\n%s", s)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "AGENTS.md")); !strings.Contains(string(b), "llmw") {
		t.Errorf("AGENTS.md: %q", b)
	}
	for _, f := range []string{".grok/hooks", ".claude", "CLAUDE.md", "GEMINI.md", ".mcp.json"} {
		if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(f))); err == nil {
			t.Errorf("%s written for Grok only", f)
		}
	}
}

func TestLinkGrokKeepsUserConfig(t *testing.T) {
	// Settings the user wrote in .grok/config.toml stay; unlink takes only the llmw block away.
	w := newWiki(t)
	repo := t.TempDir()
	exec.Command("git", "-C", repo, "init", "-q").Run()
	os.MkdirAll(filepath.Join(repo, ".grok"), 0o755)
	mine := "[mcp_servers.notes]\nurl = \"https://example.com/mcp\"\n"
	os.WriteFile(filepath.Join(repo, ".grok", "config.toml"), []byte(mine), 0o644)
	oldwd, _ := os.Getwd()
	os.Chdir(repo)
	defer os.Chdir(oldwd)
	if code, out, errw := run("--wiki", w, "link", "aa", "--agents", "grok", "--mcp"); code != ExitOK {
		t.Fatalf("link: %d %s %s", code, out, errw)
	}
	b, _ := os.ReadFile(filepath.Join(repo, ".grok", "config.toml"))
	if s := string(b); !strings.HasPrefix(s, mine) || !strings.Contains(s, "[mcp_servers.llmw]") {
		t.Errorf("after link:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(repo, ".grok", "hooks")); err == nil {
		t.Error(".grok/hooks written")
	}
	if code, out, errw := run("unlink"); code != ExitOK {
		t.Fatalf("unlink: %d %s %s", code, out, errw)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".grok", "config.toml")); string(b) != mine {
		t.Errorf("after unlink:\n%s", b)
	}
}
