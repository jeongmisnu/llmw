package app

// MCP settings that llmw init/link writes inside a code repository, so the AI tools there can use
// `llmw mcp` without the user editing JSON or TOML by hand (SPEC-first-run).
// Only files in the repository are touched. Settings in the user's home folder are never changed.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// mcpServerName is the server name llmw adds to every tool's MCP settings.
const mcpServerName = "llmw"

// mcpTarget is one AI tool's MCP settings file in a repository.
type mcpTarget struct {
	agent string
	file  string
	key   string   // JSON object that holds the servers ("mcpServers", or "servers" for VS Code); "" = TOML
	args  []string // arguments after `llmw`
	typed bool     // write "type": "stdio"
}

// Cursor and VS Code do not say which folder they start a server in, so the server is told where the
// repository is with --repo ${workspaceFolder}. The others start it in the project folder
// (Grok Build is a terminal tool, so the server starts where grok was started).
var mcpTargets = []mcpTarget{
	{agent: "claude", file: ".mcp.json", key: "mcpServers", args: []string{"mcp"}, typed: true},
	{agent: "gpt", file: ".codex/config.toml", args: []string{"mcp"}},
	{agent: "gemini", file: ".gemini/settings.json", key: "mcpServers", args: []string{"mcp"}},
	{agent: "cursor", file: ".cursor/mcp.json", key: "mcpServers", args: []string{"mcp", "--repo", "${workspaceFolder}"}, typed: true},
	{agent: "vscode", file: ".vscode/mcp.json", key: "servers", args: []string{"mcp", "--repo", "${workspaceFolder}"}, typed: true},
	{agent: "grok", file: ".grok/config.toml", args: []string{"mcp"}},
}

func mcpTargetFor(agent string) *mcpTarget {
	if agent == "codex" {
		agent = "gpt"
	}
	for i := range mcpTargets {
		if mcpTargets[i].agent == agent {
			return &mcpTargets[i]
		}
	}
	return nil
}

func (t mcpTarget) entry() map[string]any {
	m := map[string]any{"command": "llmw", "args": t.args}
	if t.typed {
		m["type"] = "stdio"
	}
	return m
}

// setMCP adds (on) or removes the llmw server in one tool's MCP settings file. Other servers and
// settings stay as they are. A file that held only the llmw server is removed.
func setMCP(e *Env, repo string, t mcpTarget, on bool) error {
	if t.key == "" {
		return setMCPToml(e, repo, t, on)
	}
	p := filepath.Join(repo, filepath.FromSlash(t.file))
	raw := readOrEmpty(p)
	if raw == "" && !on {
		return nil
	}
	settings := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &settings); err != nil {
			return fmt.Errorf(T("%s is not plain JSON (comments?), so llmw left it alone: %v"), t.file, err)
		}
	}
	servers, _ := settings[t.key].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	cur, has := servers[mcpServerName]
	if on {
		if has && sameJSON(cur, t.entry()) {
			return nil
		}
		servers[mcpServerName] = t.entry()
	} else {
		if !has {
			return nil
		}
		delete(servers, mcpServerName)
	}
	if len(servers) == 0 {
		delete(settings, t.key)
	} else {
		settings[t.key] = servers
	}
	if len(settings) == 0 {
		return removeFile(e, repo, p)
	}
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(settings); err != nil {
		return err
	}
	return writeIfChanged(e, repo, p, buf.String())
}

const (
	tomlStart = "# llmw mcp: llmw link adds and removes this block"
	tomlEnd   = "# /llmw mcp"
)

var tomlBlockRE = regexp.MustCompile(`(?s)\n*` + regexp.QuoteMeta(tomlStart) + `.*?` + regexp.QuoteMeta(tomlEnd) + `\n?`)

// setMCPToml writes [mcp_servers.llmw] for Codex and Grok Build as a marked block. A table the user wrote is left alone.
func setMCPToml(e *Env, repo string, t mcpTarget, on bool) error {
	p := filepath.Join(repo, filepath.FromSlash(t.file))
	raw := readOrEmpty(p)
	rest := tomlBlockRE.ReplaceAllString(raw, "\n")
	rest = strings.Trim(rest, "\n")
	if on && strings.Contains(rest, "[mcp_servers."+mcpServerName+"]") {
		return fmt.Errorf(T("%s already has [mcp_servers.llmw] written by hand, so llmw left it alone"), t.file)
	}
	if !on {
		if raw == "" || !tomlBlockRE.MatchString(raw) {
			return nil
		}
		if strings.TrimSpace(rest) == "" {
			return removeFile(e, repo, p)
		}
		return writeIfChanged(e, repo, p, rest+"\n")
	}
	q := make([]string, len(t.args))
	for i, a := range t.args {
		q[i] = fmt.Sprintf("%q", a)
	}
	block := tomlStart + "\n[mcp_servers." + mcpServerName + "]\ncommand = \"llmw\"\nargs = [" + strings.Join(q, ", ") + "]\n" + tomlEnd + "\n"
	text := block
	if rest != "" {
		text = rest + "\n\n" + block
	}
	return writeIfChanged(e, repo, p, text)
}

// removeFile removes a file llmw made, and records it like writeIfChanged does.
func removeFile(e *Env, base, p string) error {
	if _, err := os.Stat(p); err != nil {
		return nil
	}
	if e.files != nil {
		e.files.add(base, p, changeRemoved)
		if e.files.dry {
			return nil
		}
	} else {
		rel, _ := filepath.Rel(base, p)
		fmt.Fprintln(e.Out, "- "+filepath.ToSlash(rel))
	}
	return os.Remove(p)
}

// ---------- which AI tools are on this computer ----------

// agentInfo is one AI tool llmw can connect, in the order init offers them.
type agentInfo struct {
	name, label string
	commands    []string // commands on PATH that show the tool is installed
	dirs        []string // folders under the home folder that show it was used
	apps        []string // macOS app bundles
}

var agentInfos = []agentInfo{
	{"claude", "Claude Code", []string{"claude"}, []string{".claude"}, nil},
	{"gpt", "Codex", []string{"codex"}, []string{".codex"}, nil},
	{"gemini", "Gemini CLI", []string{"gemini"}, []string{".gemini"}, nil},
	{"cursor", "Cursor", []string{"cursor"}, []string{".cursor"}, []string{"/Applications/Cursor.app"}},
	{"vscode", "VS Code", []string{"code"}, []string{".vscode"}, []string{"/Applications/Visual Studio Code.app"}},
	{"grok", "Grok Build", []string{"grok"}, []string{".grok"}, nil},
}

func agentLabel(name string) string {
	if name == "codex" {
		name = "gpt"
	}
	for _, a := range agentInfos {
		if a.name == name {
			return a.label
		}
	}
	return name
}

// detectAgents lists the AI tools that look installed. A variable so tests do not see this computer.
var detectAgents = func() []string {
	home, _ := os.UserHomeDir()
	var out []string
	for _, a := range agentInfos {
		found := false
		for _, c := range a.commands {
			if _, err := exec.LookPath(c); err == nil {
				found = true
			}
		}
		for _, d := range a.dirs {
			if st, err := os.Stat(filepath.Join(home, d)); err == nil && st.IsDir() && home != "" {
				found = true
			}
		}
		for _, d := range a.apps {
			if _, err := os.Stat(d); err == nil {
				found = true
			}
		}
		if found {
			out = append(out, a.name)
		}
	}
	return out
}

// llmwOnPath says whether the AI tools can start `llmw` (hooks and MCP settings call it by name).
var llmwOnPath = func() bool {
	_, err := exec.LookPath("llmw")
	return err == nil
}
