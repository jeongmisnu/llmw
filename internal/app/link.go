package app

// init·link·unlink: 코드 저장소를 위키 프로젝트와 잇는다 (SPEC-llmw "진입 파일과 자동 주입", ADR-0008).

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

const (
	blockStart = "<!-- llmw -->"
	blockEnd   = "<!-- /llmw -->"
	importLine = "@AGENTS.md"
)

// Agents는 link --agents 값과 만드는 진입 파일 (gpt·codex는 AGENTS.md를 바로 읽는다).
// Cursor와 VS Code(Copilot)도 AGENTS.md를 바로 읽는다. 둘은 훅이 없고 MCP 설정만 쓴다 (SPEC-first-run).
// Grok Build도 AGENTS.md를 바로 읽는다. 훅은 있지만 SessionStart 출력을 맥락에 넣지 않아 MCP 설정만 쓴다.
var Agents = map[string]string{"claude": "CLAUDE.md", "gemini": "GEMINI.md", "gpt": "", "codex": "", "cursor": "", "vscode": "", "grok": ""}

// hookTarget은 AI 도구별 SessionStart 훅 설정 파일.
// Claude·Codex는 stdout 글을 맥락으로 넣고, Gemini는 stdout이 JSON이어야 한다 (hookSpecificOutput.additionalContext).
//
// 훅 명령을 돌리는 셸은 도구와 운영체제마다 다르다:
//   - Claude Code: macOS·Linux는 sh, Windows는 Git Bash (없으면 PowerShell)
//   - Gemini CLI: macOS·Linux는 bash, Windows는 PowerShell
//   - Codex: macOS·Linux는 $SHELL, Windows는 commandWindows를 cmd.exe로
//
// 훅 파일은 저장소에 커밋되어 여러 운영체제가 함께 쓰므로, Claude·Gemini 명령은 sh와 PowerShell이
// 모두 읽을 수 있는 한 글(polyglot)로 쓰고, Codex는 commandWindows를 따로 넣는다.
type hookTarget struct {
	agent, file string
	root        string // 저장소 루트를 R에 넣는 sh 식 (R=<root>)
	psRoot      string // 같은 일을 하는 PowerShell 식 ("" = PowerShell 부분 없음)
	json        bool
	cmdWindows  bool           // Codex: Windows용 commandWindows (cmd.exe)
	extra       map[string]any // 훅 항목에 더할 필드 (timeout 단위가 도구마다 다름)
}

var hookTargets = []hookTarget{
	{agent: "claude", file: ".claude/settings.json", root: `"$CLAUDE_PROJECT_DIR"`, psRoot: `$env:CLAUDE_PROJECT_DIR`,
		extra: map[string]any{"timeout": 10}},
	{agent: "gpt", file: ".codex/hooks.json", root: `"$(git rev-parse --show-toplevel 2>/dev/null || pwd)"`, cmdWindows: true,
		extra: map[string]any{"timeout": 10}},
	// Gemini는 명령 글의 $GEMINI_PROJECT_DIR를 셸에 맞게 따옴표 친 경로로 바꿔 넣으므로 sh 쪽은 따옴표 없이 받는다.
	{agent: "gemini", file: ".gemini/settings.json", root: `$GEMINI_PROJECT_DIR`, psRoot: `$env:GEMINI_PROJECT_DIR`, json: true,
		extra: map[string]any{"name": "", "timeout": 10000}},
}

func targetFor(agent string) *hookTarget {
	if agent == "codex" {
		agent = "gpt"
	}
	for i := range hookTargets {
		if hookTargets[i].agent == agent {
			return &hookTargets[i]
		}
	}
	return nil
}

// hookKind는 llmw가 넣는 훅 하나: 세션 시작 맥락(context), 문서별 스킬 알림(skill), 메모리 파일 쓰기 알림(memory, memory.go), 저장할 것 후보 모으기(keep, keep.go).
type hookKind struct {
	marker string                    // 우리 훅인지 알아보는 명령 조각
	name   string                    // Gemini 훅 이름
	event  func(t hookTarget) string // 도구별 이벤트 이름
	match  func(t hookTarget) string // 도구별 matcher ("" = 없음)
	args   func(t hookTarget) string
}

var (
	sessionHook = hookKind{
		marker: "context --hook",
		name:   "llmw-context",
		event:  func(hookTarget) string { return "SessionStart" },
		match:  func(hookTarget) string { return "" },
		args: func(t hookTarget) string {
			if t.json {
				return "context --hook-json"
			}
			return "context --hook"
		},
	}
	// skillHook은 문서별 스킬 알림. 파일을 읽거나 고치기 전에(Gemini는 BeforeTool이 맥락을 못 넣어 AfterTool)
	// 그 문서의 스킬을 알려 준다. Codex는 파일을 셸로 읽으므로 Bash와 apply_patch를 본다.
	skillHook = hookKind{
		marker: "skill --hook",
		name:   "llmw-skill",
		event: func(t hookTarget) string {
			if t.agent == "gemini" {
				return "AfterTool"
			}
			return "PreToolUse"
		},
		match: func(t hookTarget) string {
			switch t.agent {
			case "gemini":
				return "read_file|read_many_files|write_file|replace|run_shell_command"
			case "gpt":
				return "Bash|apply_patch"
			}
			return "Read|Edit|MultiEdit|Write|Bash"
		},
		args: func(hookTarget) string { return "skill --hook" },
	}
	hookKinds = []hookKind{sessionHook, skillHook, memoryHook, keepHook, promptHook}
)

// HookCommand는 훅 명령. 위키 저장소 안이면 그 저장소의 cli/bin/llmw, 코드 저장소면 PATH의 llmw → 위키 클론 순서로 찾고,
// 없으면 조용히 끝난다 (세션을 막지 않음).
func HookCommand(t hookTarget, inWiki bool) string { return hookCommand(t, sessionHook, inWiki) }

// hookCommand는 훅 명령 글. PowerShell 부분이 있는 도구는 sh와 PowerShell이 모두 읽는 한 글을 만든다:
//
//	set x `# <#`      sh: `...`는 주석만 든 명령 치환이라 `set x`. PowerShell: `#는 글자 #, <#부터 블록 주석
//	<sh 명령>; exit 0  sh는 여기서 끝난다 (PowerShell에겐 주석)
//	#>                sh에겐 주석, PowerShell에겐 블록 주석 끝
//	<PowerShell 명령>
func hookCommand(t hookTarget, k hookKind, inWiki bool) string {
	sh := shHookCommand(t, k, inWiki)
	if t.psRoot == "" {
		return sh
	}
	return "set x `# <#`\n" + sh + "; exit 0\n#>\n" + psHookCommand(t, k, inWiki)
}

func shHookCommand(t hookTarget, k hookKind, inWiki bool) string {
	cands := `llmw "$R/../llm-wiki/cli/bin/llmw" "$HOME/llm-wiki/cli/bin/llmw" /home/user/llm-wiki/cli/bin/llmw /home/claude/llm-wiki/cli/bin/llmw`
	if inWiki {
		cands = `"$R/cli/bin/llmw" llmw`
	}
	tail := "true"
	if t.json {
		tail = "echo '{}'"
	}
	// 경로로 찾은 후보는 지금 사용자 것일 때만 실행한다 ([ -O ]): 공유 컴퓨터에서 다른 사용자가
	// 고정 경로(/home/claude 등)에 둔 실행 파일을 대신 돌리지 않게. PATH의 llmw는 사용자가 고른 것이라 그대로.
	return fmt.Sprintf(`R=%s; for c in %s; do { [ "$c" = llmw ] || [ -O "$c" ]; } && command -v "$c" >/dev/null 2>&1 && exec "$c" %s; done; %s`, t.root, cands, k.args(t), tail)
}

// psHookCommand는 Windows PowerShell(5.1)과 pwsh에서 같은 일을 한다. 위키 클론의 cli/bin에서는 이 컴퓨터에 맞는 .exe를 고른다.
func psHookCommand(t hookTarget, k hookKind, inWiki bool) string {
	exe := `cli\bin\llmw-windows-$a.exe`
	cands := `'llmw', "$R\..\llm-wiki\` + exe + `", "$HOME\llm-wiki\` + exe + `"`
	if inWiki {
		cands = `"$R\` + exe + `", 'llmw'`
	}
	tail := "exit 0"
	if t.json {
		tail = "'{}'; exit 0"
	}
	return fmt.Sprintf("$R = %s; $a = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }\n"+
		"foreach ($c in @(%s)) { if (Get-Command $c -ErrorAction SilentlyContinue) { & $c %s; exit $LASTEXITCODE } }\n%s",
		t.psRoot, cands, k.args(t), tail)
}

// cmdHookCommand는 Codex가 Windows에서 cmd.exe로 돌리는 commandWindows. 위키 저장소면 cli\bin\llmw.cmd를 먼저 쓴다.
func cmdHookCommand(t hookTarget, k hookKind, inWiki bool) string {
	run := fmt.Sprintf(`where llmw >nul 2>nul && llmw %s || exit /b 0`, k.args(t))
	if inWiki {
		return fmt.Sprintf(`if exist "cli\bin\llmw.cmd" (call "cli\bin\llmw.cmd" %s) else (%s)`, k.args(t), run)
	}
	return run
}

// hookEntry는 설정 파일에 넣는 훅 항목 하나.
func hookEntry(t hookTarget, k hookKind, inWiki bool) map[string]any {
	h := map[string]any{"type": "command", "command": hookCommand(t, k, inWiki)}
	if t.cmdWindows {
		h["commandWindows"] = cmdHookCommand(t, k, inWiki)
	}
	for key, v := range t.extra {
		h[key] = v
	}
	if _, ok := h["name"]; ok {
		h["name"] = k.name
	}
	return h
}

// setHooks는 도구 하나에 llmw 훅을 모두 넣거나(on) 뺀다.
func setHooks(e *Env, repo string, t hookTarget, inWiki, on bool) error {
	for _, k := range hookKinds {
		var entry map[string]any
		if on {
			entry = hookEntry(t, k, inWiki)
		}
		if err := setHook(e, repo, t, k, entry, on); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	register(command{name: "init", usage: "init | init --wiki [path]", summary: "connect a code repository to a wiki project (asks). --wiki makes a new wiki", v1: true, run: cmdInit})
	register(command{name: "link", usage: "link <key> --agents claude,gpt,gemini,cursor,vscode,grok [--mcp | --no-mcp] [--path wiki-path]", summary: "init without questions (for AI and scripts)", v1: true, run: cmdLink})
	register(command{name: "unlink", usage: "unlink", summary: "undo link (removes .llmw-link, the llmw block, hooks, MCP settings, the llmw skill)", v1: true, run: cmdUnlink})
}

// AgentsBlock은 코드 저장소 AGENTS.md에 넣는 llmw 블록. 글은 위키 언어를 따른다 (content/<언어>/agents-block.md).
func AgentsBlock(key string) string {
	text, _ := i18n.ContentFile("agents-block.md")
	return blockStart + "\n" + strings.ReplaceAll(text, "{{key}}", key) + blockEnd
}

var blockRE = regexp.MustCompile(`(?s)` + regexp.QuoteMeta(blockStart) + `.*?` + regexp.QuoteMeta(blockEnd) + `\n?`)

// upsertBlock은 text의 llmw 블록을 바꾸거나 끝에 붙인다.
func upsertBlock(text, block string) string {
	if blockRE.MatchString(text) {
		return blockRE.ReplaceAllLiteralString(text, block+"\n")
	}
	if strings.TrimSpace(text) == "" {
		return block + "\n"
	}
	return strings.TrimRight(text, "\n") + "\n\n" + block + "\n"
}

func readOrEmpty(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return wiki.NormalizeNewlines(string(b))
}

// writeIfChanged는 내용이 바뀔 때만 쓰고, 바뀐 파일을 out에 한 줄로 알린다.
// e.files가 있으면 알리는 대신 기록하고, e.files.dry면 쓰지 않고 기록만 한다 (init 미리 보기, SPEC-first-run).
func writeIfChanged(e *Env, base, p, text string) error {
	old, err := os.ReadFile(p)
	if (err == nil && wiki.NormalizeNewlines(string(old)) == text) || (err != nil && text == "") {
		return nil
	}
	if e.files != nil {
		kind := changeNew
		if err == nil {
			kind = changeEdited
		}
		e.files.add(base, p, kind)
		if e.files.dry {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if e.wrote == nil {
		e.wrote = map[string]bool{}
	}
	if !e.wrote[p] && e.files == nil {
		e.wrote[p] = true
		rel, _ := filepath.Rel(base, p)
		fmt.Fprintln(e.Out, e.paint(e.Out).Yellow("~")+" "+filepath.ToSlash(rel))
	}
	return store.WriteFile(p, []byte(text), 0o644)
}

func ensureImport(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == importLine {
			return text
		}
	}
	if strings.TrimSpace(text) == "" {
		return importLine + "\n"
	}
	return importLine + "\n\n" + text
}

// repoRoot는 cwd부터 위로 올라가 .git이 있는 코드 저장소 루트를 찾는다 (git 명령은 부르지 않는다). 없으면 cwd.
func repoRoot(cwd string) string {
	dir, _ := filepath.Abs(cwd)
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return cwd
		}
		dir = parent
	}
}

func (e *Env) cwd() string {
	if e.Global.Cwd != "" {
		return e.Global.Cwd
	}
	wd, _ := os.Getwd()
	return wd
}

func cmdLink(e *Env) int {
	fs := newFlags(e, "link")
	agents := fs.String("agents", "", "AI tools in use: claude,gpt,gemini,cursor,vscode,grok (comma-separated)")
	path := fs.String("path", "", "wiki path to write in .llmw-link (only when it is the same on every machine)")
	mcpOn := fs.Bool("mcp", false, "also add the llmw MCP server to each tool's MCP settings in this repository")
	mcpOff := fs.Bool("no-mcp", false, "remove the llmw MCP server from those settings")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 1 || (*mcpOn && *mcpOff) {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("link").usage))
		return ExitUsage
	}
	list, err := parseAgents(*agents)
	if err != nil {
		return e.fail(err)
	}
	var mcp *bool // nil: as before
	if *mcpOn || *mcpOff {
		mcp = mcpOn
	}
	return doLink(e, args[0], list, *path, mcp)
}

// parseAgents는 --agents 값을 확인한다.
func parseAgents(v string) ([]string, error) {
	var list []string
	for _, a := range splitList(v) {
		a = strings.ToLower(a)
		if _, ok := Agents[a]; !ok {
			return nil, fmt.Errorf(T("unknown AI %q (claude, gpt, gemini, cursor, vscode, grok)"), a)
		}
		list = append(list, a)
	}
	return list, nil
}

func doLink(e *Env, key string, agents []string, path string, mcp *bool) int {
	g := e.Global
	g.Project = key
	e2 := *e
	e2.Global = g
	r, _, err := e2.open()
	if err != nil {
		return e.fail(err)
	}
	if key == wiki.Common {
		return e.fail(errors.New(T("cannot link to common. Create a project first with `llmw project add <key> \"name\"`")))
	}
	repo := repoRoot(e.cwd())
	if abs, _ := filepath.Abs(repo); abs == r.Root {
		return e.fail(errors.New(T("cannot link the wiki repository itself (run this in a code repository)")))
	}
	cfgWiki := ""
	if r.RootFrom == "--wiki" || strings.HasSuffix(r.RootFrom, locate.EnvRoot) {
		cfgWiki = r.Root
	}
	if err := linkRepo(e, repo, key, agents, path, mcp, cfgWiki); err != nil {
		return e.fail(err)
	}
	p := e.paint(e.Out)
	fmt.Fprint(e.Out, p.Label(fmt.Sprintf(T("linked: %s → %s (%s)\n"), filepath.Base(repo), p.Key(key), strings.Join(agents, ",")), p.Green))
	return ExitOK
}

// linkRepo는 코드 저장소 쪽 파일을 모두 쓴다: .llmw-link, AGENTS.md 블록, 진입 파일, 훅, MCP 설정.
// cfgWiki가 있고 사용자 설정 파일이 아직 없으면 그 위키를 기본 위키로 적는다.
// mcp가 nil이면 예전 연결 그대로다. e.files.dry면 아무것도 쓰지 않고 바뀔 파일만 모은다.
func linkRepo(e *Env, repo, key string, agents []string, path string, mcp *bool, cfgWiki string) error {
	oldKey := ""
	var oldAgents []string
	oldMCP := false
	if l, err := locate.ReadLink(filepath.Join(repo, locate.LinkFile)); err == nil {
		oldKey, oldAgents, oldMCP = l.Key, l.Agents, l.MCP
	}
	mcpOn := oldMCP
	if mcp != nil {
		mcpOn = *mcp
	}
	link := C("# llmw link. Commit this file.\n") + "key: " + key + "\n"
	if path != "" {
		link += "path: " + path + "\n"
	}
	link += "agents: " + wiki.FormatList(agents) + "\n"
	if mcpOn {
		link += "mcp: true\n"
	}
	steps := []struct{ p, text string }{{filepath.Join(repo, locate.LinkFile), link}}
	// 손댄 블록은 덮어쓰지 않는다 (SPEC-agents-upgrade). 나머지 연결은 그대로 한다.
	if text, err := linkBlock(readOrEmpty(filepath.Join(repo, "AGENTS.md")), key, oldKey); err != nil {
		e.note(err.Error())
	} else {
		steps = append(steps, struct{ p, text string }{filepath.Join(repo, "AGENTS.md"), text})
	}
	for _, a := range agents {
		if f := Agents[a]; f != "" {
			p := filepath.Join(repo, f)
			steps = append(steps, struct{ p, text string }{p, ensureImport(readOrEmpty(p))})
		}
	}
	for _, s := range steps {
		if err := writeIfChanged(e, repo, s.p, s.text); err != nil {
			return err
		}
	}
	for _, a := range agents {
		if t := targetFor(a); t != nil {
			if err := setHooks(e, repo, *t, false, true); err != nil {
				return fmt.Errorf("%s: %v", t.file, err)
			}
			if t.agent == "gpt" && e.files == nil {
				fmt.Fprintln(e.Out, T("  Codex: trust this hook once in /hooks before it runs"))
			}
		}
	}
	// 다시 연결하면서 뺀 AI 도구의 llmw 훅은 지운다 (메뉴의 훅 끄기). 그 도구의 다른 설정은 그대로다.
	chosen := func(a string) bool {
		return slices.ContainsFunc(agents, func(b string) bool { return mcpTargetFor(b) == mcpTargetFor(a) })
	}
	for _, a := range oldAgents {
		t := targetFor(a)
		if t == nil || slices.ContainsFunc(agents, func(b string) bool { return targetFor(b) == t }) {
			continue
		}
		if err := setHooks(e, repo, *t, false, false); err != nil {
			return fmt.Errorf("%s: %v", t.file, err)
		}
	}
	// llmw 스킬 (SKILL.md): 고른 도구가 읽는 폴더에 쓰고, 이제 아무도 안 읽는 곳에서는 지운다 (SPEC-ai-skills).
	linkSkills(e, repo, agents, oldAgents)
	// MCP: 고른 도구에는 넣고, 예전에 넣었던 도구 중 빠진 것(또는 MCP를 끈 경우 전부)에서는 뺀다.
	for _, a := range agents {
		if t := mcpTargetFor(a); t != nil && mcpOn {
			if err := setMCP(e, repo, *t, true); err != nil {
				e.note(err.Error())
			}
		}
	}
	if oldMCP {
		for _, a := range oldAgents {
			t := mcpTargetFor(a)
			if t == nil || (mcpOn && chosen(a)) {
				continue
			}
			if err := setMCP(e, repo, *t, false); err != nil {
				e.note(err.Error())
			}
		}
	}
	if old := readOrEmpty(filepath.Join(repo, "CLAUDE.md")); strings.Contains(old, "llm-wiki/CLAUDE.md") {
		e.note(T("note: CLAUDE.md has an old wiki import line (llm-wiki/CLAUDE.md). The llmw block replaces it, so you can remove it"))
	}
	if cfgWiki != "" {
		cfg := userConfigFile()
		if _, err := os.Stat(cfg); os.IsNotExist(err) {
			// Without --wiki or LLMW_ROOT, which wiki would llmw (and so the hooks) find here?
			// Only when none, the wiki becomes the default. When another one is found, the user
			// setting is left alone: writing it would switch every other folder to this wiki.
			other, ferr := locate.Find(locate.Options{Cwd: repo, Getenv: func(k string) string {
				if k == locate.EnvRoot {
					return ""
				}
				return os.Getenv(k)
			}})
			switch {
			case ferr == nil && samePath(other.Root, cfgWiki):
			case ferr == nil:
				e.note(fmt.Sprintf(T("note: without --wiki, llmw finds another wiki from this folder (%s), so AI tools here will use that one. Your default wiki was not changed. To use %s here, link again with --path %s"), other.Root, cfgWiki, cfgWiki))
			default:
				home, _ := os.UserHomeDir()
				if err := writeIfChanged(e, home, cfg, T("# llmw default wiki (step 4 of finding a wiki)\n")+"wiki: "+cfgWiki+"\n"); err != nil {
					return err
				}
				e.note(fmt.Sprintf(T("note: %s is now your default wiki (%s), so AI tools find it without --wiki"), cfgWiki, cfg))
			}
		}
	}
	if e.files == nil || !e.files.dry {
		rememberRepo(repo) // llmw upgrade --all이 찾아가게
	}
	return nil
}

// samePath reports whether two folder paths name the same folder.
func samePath(a, b string) bool {
	if ea, err := filepath.EvalSymlinks(a); err == nil {
		a = ea
	}
	if eb, err := filepath.EvalSymlinks(b); err == nil {
		b = eb
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// userConfigFile은 사용자 설정 파일 (~/.config/llmw/config, XDG_CONFIG_HOME).
func userConfigFile() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "llmw", "config")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "llmw", "config")
}

// note는 연결하며 알릴 말. init 요약이 모으는 중이면 거기에 모은다.
func (e *Env) note(msg string) {
	if e.files != nil {
		e.files.notes = append(e.files.notes, msg)
		return
	}
	fmt.Fprintln(e.Out, "  "+msg)
}

// setHook은 도구 설정 파일의 k 이벤트에 llmw 훅을 넣거나(on) 뺀다. 명령이 바뀌었으면 새것으로 바꾼다.
func setHook(e *Env, repo string, t hookTarget, k hookKind, entry map[string]any, on bool) error {
	event, matcher := k.event(t), k.match(t)
	p := filepath.Join(repo, filepath.FromSlash(t.file))
	raw := readOrEmpty(p)
	if raw == "" && !on {
		return nil
	}
	settings := map[string]any{}
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &settings); err != nil {
			return err
		}
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	groups, _ := hooks[event].([]any)
	var kept []any
	found := false
	for _, gr := range groups {
		m, _ := gr.(map[string]any)
		hs, _ := m["hooks"].([]any)
		isOurs, same := false, false
		gm, _ := m["matcher"].(string)
		for _, h := range hs {
			if hm, _ := h.(map[string]any); hm != nil {
				if c, _ := hm["command"].(string); strings.Contains(c, k.marker) {
					isOurs, same = true, sameJSON(hm, entry) && gm == matcher
				}
			}
		}
		if isOurs {
			if on && same && !found {
				found = true
				kept = append(kept, gr)
			}
			if !on {
				found = true
			}
			continue // 옛 llmw 훅은 지운다
		}
		kept = append(kept, gr)
	}
	if on && found && len(kept) == len(groups) {
		return nil
	}
	if !on && !found {
		return nil
	}
	if len(kept) == 0 && !on && strings.TrimSpace(raw) != "" && len(settings) == 1 && len(hooks) == 1 {
		// llmw가 만든 파일이면 지운다
		return removeFile(e, repo, p)
	}
	if on && !found {
		g := map[string]any{"hooks": []any{entry}}
		if matcher != "" {
			g["matcher"] = matcher
		}
		kept = append(kept, g)
	}
	if len(kept) == 0 {
		delete(hooks, event)
	} else {
		hooks[event] = kept
	}
	if len(hooks) == 0 {
		delete(settings, "hooks")
	} else {
		settings["hooks"] = hooks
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

// sameJSON은 두 값이 JSON으로 같은지 (설정 파일에서 읽은 숫자는 float64라 그대로는 비교할 수 없다).
func sameJSON(a, b any) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && string(x) == string(y)
}

func cmdUnlink(e *Env) int {
	repo := repoRoot(e.cwd())
	lp := filepath.Join(repo, locate.LinkFile)
	if _, err := os.Stat(lp); err != nil {
		return e.fail(fmt.Errorf(T("not linked (no %s)"), locate.LinkFile))
	}
	if err := os.Remove(lp); err != nil {
		return e.fail(err)
	}
	fmt.Fprintln(e.Out, "- "+locate.LinkFile)
	forgetRepo(repo)
	ap := filepath.Join(repo, "AGENTS.md")
	rest := blockRE.ReplaceAllString(readOrEmpty(ap), "")
	if strings.TrimSpace(rest) == "" {
		if _, err := os.Stat(ap); err == nil {
			os.Remove(ap)
			fmt.Fprintln(e.Out, "- AGENTS.md")
		}
		// AGENTS.md가 없어졌으니 가리키는 줄도 뺀다
		for _, f := range []string{"CLAUDE.md", "GEMINI.md"} {
			p := filepath.Join(repo, f)
			text := readOrEmpty(p)
			if text == "" {
				continue
			}
			var lines []string
			for _, l := range strings.Split(text, "\n") {
				if strings.TrimSpace(l) != importLine {
					lines = append(lines, l)
				}
			}
			nt := strings.TrimLeft(strings.Join(lines, "\n"), "\n")
			if strings.TrimSpace(nt) == "" {
				os.Remove(p)
				fmt.Fprintln(e.Out, "- "+f)
			} else if err := writeIfChanged(e, repo, p, nt); err != nil {
				return e.fail(err)
			}
		}
	} else if err := writeIfChanged(e, repo, ap, strings.TrimRight(rest, "\n")+"\n"); err != nil {
		return e.fail(err)
	}
	for _, t := range hookTargets {
		if err := setHooks(e, repo, t, false, false); err != nil {
			return e.fail(fmt.Errorf("%s: %v", t.file, err))
		}
	}
	for _, t := range mcpTargets {
		if err := setMCP(e, repo, t, false); err != nil {
			e.note(err.Error())
		}
	}
	unlinkSkills(e, repo)
	return ExitOK
}

// ---------- init ----------

func cmdInit(e *Env) int {
	fs := newFlags(e, "init")
	newWiki := fs.Bool("wiki", false, "create a new wiki")
	hooksOnly := fs.Bool("hooks", false, "add Claude, Codex and Gemini session start hooks to the wiki repository itself")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	if *hooksOnly {
		r, _, err := e.open()
		if err != nil {
			return e.fail(err)
		}
		return writeWikiHooks(e, r.Root)
	}
	if *newWiki {
		dir := e.cwd()
		if len(args) == 1 {
			dir = args[0]
		}
		return initWiki(e, dir)
	}
	return initRepo(e)
}

// isYes는 예/아니오 답. 빈 답은 def.
func isYes(s string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return def
	case "y", "yes", "예", "네", "ㅇ":
		return true
	}
	return false
}

// stdin은 테스트에서 바꾼다.
var stdin = os.Stdin

func initWiki(e *Env, dir string) int {
	dir, _ = filepath.Abs(dir)
	if locate.IsWiki(dir) {
		return e.fail(fmt.Errorf(T("already a wiki: %s"), dir))
	}
	// 새 위키의 언어는 지금 출력 언어 (--lang, LLMW_LANG, ...). 위키 글이 없는 언어면 영어.
	lang := i18n.Lang()
	if !i18n.SetContent(lang) {
		lang = i18n.Default
		i18n.SetContent(lang)
	}
	agentsText, _ := i18n.ContentFile("AGENTS.md")
	files := map[string]string{
		filepath.Join(locate.MarkerDir, "config"): C("# llmw wiki root marker. The folder that holds this one is the wiki root.\n") +
			C("# lang: the language of the wiki's documents, templates and AI guide.\n") + "lang: " + lang + "\n" +
			C("# format: the wiki file format. Set by llmw; do not change it by hand.\n") + fmt.Sprintf("format: %d\n", wiki.KnownFormat),
		"AGENTS.md":   agentsText,
		"CLAUDE.md":   importLine + "\n",
		"GEMINI.md":   importLine + "\n",
		"glossary.md": C("# Glossary\n\nUse one name per concept: the one written here. Put synonyms in \"Words not to use\".\n\n| Term | Meaning | Words not to use |\n| --- | --- | --- |\n"),
	}
	for _, kind := range wiki.Kinds {
		t, _ := wiki.Template("", kind.Name)
		files[filepath.Join(kind.Folder, "_template.md")] = t
	}
	pt, _ := wiki.Template("", "project")
	files[filepath.Join("projects", "_template", "PROJECT.md")] = pt
	for _, f := range wiki.Folders {
		if err := os.MkdirAll(filepath.Join(dir, f), 0o755); err != nil {
			return e.fail(err)
		}
	}
	for _, rel := range wiki.SortedKeys(files) {
		p := filepath.Join(dir, rel)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := writeIfChanged(e, dir, p, files[rel]); err != nil {
			return e.fail(err)
		}
	}
	if code := writeWikiHooks(e, dir); code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, T("new wiki: %s → `llmw project add <key> \"name\"`\n"), dir)
	return e.reindex(dir)
}

// writeWikiHooks는 위키 저장소 자체에서 세션이 시작될 때 공용 context가 들어가게 한다.
func writeWikiHooks(e *Env, root string) int {
	for _, t := range hookTargets {
		if err := setHooks(e, root, t, true, true); err != nil {
			return e.fail(fmt.Errorf("%s: %v", t.file, err))
		}
	}
	return ExitOK
}
