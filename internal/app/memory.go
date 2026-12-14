package app

// memory: AI 도구의 자기 메모리(CLAUDE.md, MEMORY.md, 메모리 폴더 등)와 위키의 경계.
// 훅은 AI가 메모리 파일을 쓰려 할 때 "기획이면 위키에" 한 줄을 넣는다. 막지 않는다.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "memory", usage: "memory [--hook]",
		summary: "which files count as AI memory, and the memory/wiki boundary (--hook: reminder when a tool writes one)", v1: true, run: cmdMemory})
}

// memoryNames는 이름만으로 메모리 파일로 보는 파일 (대소문자 무시).
var memoryNames = []string{"CLAUDE.md", "CLAUDE.local.md", "GEMINI.md", "AGENTS.md", "AGENTS.override.md", "MEMORY.md"}

// memoryHook은 메모리 파일 쓰기 알림 훅. Gemini는 BeforeTool이 맥락을 못 넣어 AfterTool.
var memoryHook = hookKind{
	marker: "memory --hook",
	name:   "llmw-memory",
	event: func(t hookTarget) string {
		if t.agent == "gemini" {
			return "AfterTool"
		}
		return "PreToolUse"
	},
	match: func(t hookTarget) string {
		switch t.agent {
		case "gemini":
			return "write_file|replace"
		case "gpt":
			return "apply_patch|Bash"
		}
		return "Write|Edit|MultiEdit"
	},
	args: func(hookTarget) string { return "memory --hook" },
}

// IsMemoryFile은 p가 AI 메모리 파일인지: 이름이 memoryNames 중 하나이거나 .claude/ 아래 memory/ 폴더의 파일.
func IsMemoryFile(p string) bool {
	if p == "" {
		return false
	}
	s := filepath.ToSlash(p)
	base := s[strings.LastIndex(s, "/")+1:]
	for _, n := range memoryNames {
		if strings.EqualFold(base, n) {
			return true
		}
	}
	if i := strings.Index(s, ".claude/"); i >= 0 && strings.Contains(s[i:], "/memory/") {
		return true
	}
	return false
}

// inWikiFolder는 p 위의 폴더에 위키 표시(.llmw/)가 있는지. 위키의 진입 파일은 llmw가 관리하므로 알리지 않는다.
func inWikiFolder(p string) bool {
	dir := filepath.Dir(p)
	for {
		if locate.IsWiki(dir) {
			return true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

var (
	patchFileRE  = regexp.MustCompile(`(?m)^\*\*\* (?:Add|Update) File: (.+)$`)
	shellWriteRE = regexp.MustCompile(`(?:>>?|\btee(?:\s+-a)?)\s*['"]?([^\s'";|&<>]+\.md)\b`)
)

func cmdMemory(e *Env) int {
	fs := newFlags(e, "memory")
	hook := fs.Bool("hook", false, "tool hook: reads the tool call JSON on stdin; never fails")
	plugin := fs.Bool("plugin", false, "hook of the llmw plugin: stay quiet when the repository has its own llmw hooks")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	if *hook && *plugin && pluginHookSkip(e) {
		return ExitOK
	}
	useWikiLanguage(e)
	if *hook {
		memoryHookRun(e)
		return ExitOK
	}
	fmt.Fprintln(e.Out, T("AI memory files (the hook reminds when an AI tool writes one):"))
	fmt.Fprintln(e.Out, "  "+strings.Join(memoryNames, ", "))
	fmt.Fprintln(e.Out, T("  files in a memory/ folder under .claude/ (e.g. ~/.claude/projects/*/memory/)"))
	fmt.Fprintln(e.Out, T("  files inside the wiki folder are not counted"))
	fmt.Fprintln(e.Out, C("Plans, decisions, questions and to-dos go in the wiki, not in AI memory. Memory keeps only how to work (build, commands, code rules) and wiki IDs."))
	return ExitOK
}

// useWikiLanguage는 찾을 수 있으면 위키 언어로 글을 쓴다 (위키 전체는 읽지 않는다).
func useWikiLanguage(e *Env) {
	if r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd}); err == nil {
		wiki.UseLanguage(r.Root)
	}
}

// memoryHookRun은 도구가 메모리 파일을 쓰려 할 때 경계 규칙을 맥락으로 넣는다. 무엇이 잘못돼도 조용히 끝난다.
func memoryHookRun(e *Env) {
	var in hookInput
	raw, _ := io.ReadAll(io.LimitReader(stdin, 1<<20))
	_ = json.Unmarshal(raw, &in)
	if in.Event == "" {
		in.Event = "PreToolUse"
	}
	var cands []string
	for _, k := range []string{"file_path", "path", "absolute_path", "notebook_path"} {
		if v, ok := in.ToolInput[k].(string); ok && v != "" {
			cands = append(cands, v)
		}
	}
	if patch, _ := in.ToolInput["input"].(string); patch != "" { // Codex apply_patch
		for _, m := range patchFileRE.FindAllStringSubmatch(patch, -1) {
			cands = append(cands, strings.TrimSpace(m[1]))
		}
	}
	if cmd, _ := in.ToolInput["command"].(string); cmd != "" { // Codex Bash: 셸로 쓰는 경우 (리디렉션·tee·apply_patch)
		for _, m := range shellWriteRE.FindAllStringSubmatch(cmd, -1) {
			cands = append(cands, m[1])
		}
		for _, m := range patchFileRE.FindAllStringSubmatch(cmd, -1) {
			cands = append(cands, strings.TrimSpace(m[1]))
		}
	}
	cwd := in.Cwd
	if cwd == "" {
		cwd = e.cwd()
	}
	var hit string
	for _, p := range cands {
		if !IsMemoryFile(p) {
			continue
		}
		if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
			if home, err := os.UserHomeDir(); err == nil {
				p = filepath.Join(home, p[2:])
			}
		} else if !filepath.IsAbs(p) {
			p = filepath.Join(cwd, p)
		}
		if inWikiFolder(p) {
			continue
		}
		hit = p
		break
	}
	if hit == "" {
		if in.Event != "PreToolUse" { // Gemini는 stdout이 JSON이어야 한다
			fmt.Fprintln(e.Out, "{}")
		}
		return
	}
	name := filepath.Base(hit)
	msg := fmt.Sprintf(C("%s is an AI memory file. If this is a plan, decision, question or to-do, write it in the llmw wiki instead (`llmw note \"title\" \"body\"`, or `llmw guide`). Memory keeps only how to work and wiki IDs."), name)
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": in.Event, "additionalContext": msg}})
	fmt.Fprintln(e.Out, string(b))
}
