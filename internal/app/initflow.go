package app

// llmw init in a code folder: one run takes a first-time user from nothing to a linked folder
// (SPEC-first-run). It makes the wiki when there is none, picks or makes the project, picks the
// AI tools (what this computer has is the default), offers MCP, shows every file it will write
// and asks before writing anything, then sums up what it did and what to do next.

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

type changeKind int

const (
	changeNew changeKind = iota
	changeEdited
	changeRemoved
)

type fileChange struct {
	abs  string
	kind changeKind
}

// fileLog collects the files a link writes. dry: collect only, write nothing.
type fileLog struct {
	dry   bool
	items []fileChange
	notes []string
}

func (f *fileLog) add(_, p string, k changeKind) {
	for _, it := range f.items {
		if it.abs == p {
			return
		}
	}
	f.items = append(f.items, fileChange{abs: p, kind: k})
}

func (k changeKind) mark(p term.Painter) string {
	switch k {
	case changeNew:
		return p.Green("+")
	case changeRemoved:
		return p.Red("-")
	}
	return p.Yellow("~")
}

// shortPath shows a path relative to the repository, or with ~ for the home folder.
func shortPath(repo, home, p string) string {
	if rel, err := filepath.Rel(repo, p); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	if home != "" {
		if rel, err := filepath.Rel(home, p); err == nil && !strings.HasPrefix(rel, "..") {
			return "~/" + filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(p)
}

// describeFile says in a few words what a file llmw writes is for.
func describeFile(rel string, mcp bool) string {
	switch rel {
	case locate.LinkFile:
		return T("which wiki project this folder uses")
	case "AGENTS.md":
		return T("the llmw guide AI tools read (one block)")
	case "CLAUDE.md", "GEMINI.md":
		return T("one line that points to AGENTS.md")
	case ".claude/settings.json":
		return T("Claude Code hooks: wiki context at session start, reminders")
	case ".codex/hooks.json":
		return T("Codex hooks: wiki context at session start, reminders")
	case ".gemini/settings.json":
		if mcp {
			return T("Gemini CLI hooks and MCP server")
		}
		return T("Gemini CLI hooks: wiki context at session start, reminders")
	case ".mcp.json":
		return T("Claude Code MCP server")
	case ".codex/config.toml":
		return T("Codex MCP server (Codex reads it in trusted projects)")
	case ".cursor/mcp.json":
		return T("Cursor MCP server")
	case ".vscode/mcp.json":
		return T("VS Code MCP server")
	case ".grok/config.toml":
		return T("Grok Build MCP server (Grok reads it in trusted folders)")
	}
	if strings.HasSuffix(rel, "/"+skillName+"/SKILL.md") {
		return T("the llmw skill: the guide AI tools load when they work with the wiki")
	}
	if strings.HasSuffix(rel, "llmw/config") {
		return T("llmw settings: where your wiki is")
	}
	return ""
}

// initRepo is `llmw init` in a code folder.
func initRepo(e *Env) int {
	in := bufio.NewReader(stdin)
	p := e.paint(e.Out)
	repo, _ := filepath.Abs(repoRoot(e.cwd()))
	home, _ := os.UserHomeDir()
	defaultWiki := filepath.Join(home, "llm-wiki")

	// 1. wiki
	var root, cfgWiki string
	var w *wiki.Wiki
	newWiki := false
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Cwd: e.Global.Cwd})
	switch {
	case errors.Is(err, locate.ErrNotFound):
		dir, ok := askWikiDir(e, in, home, defaultWiki)
		if !ok {
			return ExitFail
		}
		root, newWiki = dir, !locate.IsWiki(dir)
		if dir != defaultWiki {
			cfgWiki = dir
		}
	case err != nil:
		return e.fail(err)
	default:
		root = r.Root
		if r.RootFrom == "--wiki" || strings.HasSuffix(r.RootFrom, locate.EnvRoot) {
			cfgWiki = root
		}
	}
	if root == repo {
		return e.fail(errors.New(T("cannot link the wiki repository itself (run this in a code repository)")))
	}
	if !newWiki {
		if w, err = wiki.Load(root); err != nil {
			return e.fail(err)
		}
	}

	// 2. project
	key, title, ok := askProject(e, in, root, w, defaultKey(repo))
	if !ok {
		return ExitFail
	}

	// 3. AI tools and MCP
	agents, ok := askAgents(e, in, detectAgents())
	if !ok {
		return ExitFail
	}
	mcp := false
	if slices.ContainsFunc(agents, func(a string) bool { return mcpTargetFor(a) != nil }) {
		yn, ok := ask(e, in, p.Bold(T("Let these tools use the wiki through MCP too (llmw mcp)? [Y/n] ")))
		if !ok {
			return ExitFail
		}
		mcp = isYes(yn, true)
	}

	// 4. preview, then ask
	plan := &fileLog{dry: true}
	e.files = plan
	err = linkRepo(e, repo, key, agents, "", &mcp, cfgWiki)
	e.files = nil
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintln(e.Out)
	fmt.Fprintln(e.Out, p.Bold(T("llmw will do this:")))
	type row struct{ mark, path, what string }
	var rows []row
	if newWiki {
		rows = append(rows, row{p.Green("+"), shortPath(repo, home, root) + "/", T("new wiki")})
	}
	if title != "" {
		rows = append(rows, row{p.Green("+"), shortPath(repo, home, filepath.Join(root, "projects", key)) + "/", fmt.Sprintf(T("new project %q in the wiki"), title)})
	}
	for _, it := range plan.items {
		sp := shortPath(repo, home, it.abs)
		rows = append(rows, row{it.kind.mark(p), sp, describeFile(sp, mcp)})
	}
	if len(rows) == 0 {
		fmt.Fprintln(e.Out, p.Dim(T("  nothing to change: this folder is already linked this way")))
	}
	width := 0
	for _, rw := range rows {
		width = max(width, term.Width(rw.path))
	}
	for _, rw := range rows {
		fmt.Fprintf(e.Out, "  %s %s  %s\n", rw.mark, term.Pad(rw.path, width), p.Dim(rw.what))
	}
	if len(rows) > 0 {
		fmt.Fprintln(e.Out, p.Dim(T("  Files you already have keep their content; llmw adds its own part. llmw unlink undoes it.")))
		fmt.Fprintln(e.Out, p.Dim(T("  AI tool settings in your home folder are not changed.")))
		yn, ok := ask(e, in, p.Bold(T("Go ahead? [Y/n] ")))
		if !ok {
			return ExitFail
		}
		if !isYes(yn, true) {
			fmt.Fprintln(e.Out, T("Stopped. Nothing was changed."))
			return ExitOK
		}
	}

	// 5. do it
	quiet := *e
	quiet.Out = io.Discard
	if newWiki {
		if code := initWiki(&quiet, root); code != ExitOK {
			return code
		}
		if w, err = wiki.Load(root); err != nil {
			return e.fail(err)
		}
	}
	if title != "" {
		if err := addProject(&quiet, root, key, title); err != nil {
			return e.fail(err)
		}
		if code := quiet.reindex(root); code != ExitOK {
			return code
		}
	}
	if newWiki {
		// 처음 쓰는 사용자가 저장을 몰라도 새 위키에 첫 저장이 남게 한다.
		var serr bytes.Buffer
		if code := Run([]string{"--wiki", root, "--no-color", "save", "-m", "llmw init: " + key}, io.Discard, &serr); code != ExitOK {
			// 첫 저장이 안 돼도 연결은 계속하되, 조용히 넘어가지 않고 알린다
			fmt.Fprintf(e.Err, T("warning: the first save of the new wiki failed (%s). Run llmw save later\n"), strings.TrimSpace(serr.String()))
		}
	}
	done := &fileLog{}
	e.files = done
	err = linkRepo(e, repo, key, agents, "", &mcp, cfgWiki)
	e.files = nil
	if err != nil {
		return e.fail(err)
	}
	printInitSummary(e, initResult{repo: repo, home: home, root: root, key: key, newWiki: newWiki,
		newProject: title != "", agents: agents, mcp: mcp, files: done})
	return ExitOK
}

type initResult struct {
	repo, home, root, key string
	newWiki, newProject   bool
	agents                []string
	mcp                   bool
	files                 *fileLog
}

func printInitSummary(e *Env, r initResult) {
	p := e.paint(e.Out)
	fmt.Fprintln(e.Out)
	fmt.Fprintln(e.Out, p.Label(fmt.Sprintf(T("Done: %s is linked to the wiki."), filepath.Base(r.repo)), p.Green))
	labels := []string{T("wiki"), T("project"), T("AI tools"), T("files")}
	lw := 0
	for _, l := range labels {
		lw = max(lw, term.Width(l))
	}
	line := func(label, value string) {
		fmt.Fprintf(e.Out, "  %s  %s\n", p.Dim(term.Pad(label, lw)), value)
	}
	isNew := func(b bool) string {
		if b {
			return p.Dim("  " + T("(new)"))
		}
		return ""
	}
	line(labels[0], shortPath("", r.home, r.root)+isNew(r.newWiki))
	line(labels[1], p.Key(r.key)+isNew(r.newProject))
	nw := 0
	for _, a := range r.agents {
		nw = max(nw, term.Width(agentLabel(a)))
	}
	refused := func(file string) bool {
		return slices.ContainsFunc(r.files.notes, func(n string) bool { return strings.HasPrefix(n, file+" ") })
	}
	for i, a := range r.agents {
		parts := []string{T("instructions")}
		if targetFor(a) != nil {
			parts = append(parts, T("hooks"))
		}
		if d, ok := skillDirs[a]; ok && !refused(skillFileRel(d)) {
			parts = append(parts, T("skill"))
		}
		if t := mcpTargetFor(a); r.mcp && t != nil && !refused(t.file) {
			parts = append(parts, "MCP")
		}
		label := ""
		if i == 0 {
			label = labels[2]
		}
		line(label, term.Pad(agentLabel(a), nw)+"  "+p.Dim(strings.Join(parts, " · ")))
	}
	var fl []string
	for _, it := range r.files.items {
		fl = append(fl, it.kind.mark(p)+" "+shortPath(r.repo, r.home, it.abs))
	}
	if len(fl) == 0 {
		line(labels[3], p.Dim(T("no change")))
	} else {
		line(labels[3], strings.Join(fl, "  "))
	}
	for _, n := range r.files.notes {
		fmt.Fprintln(e.Out, "  "+p.Yellow(n))
	}
	if !llmwOnPath() {
		fmt.Fprintln(e.Out, "  "+p.Yellow(T("llmw is not on your PATH, so AI tools cannot start it. Add the folder that holds llmw to PATH, then open a new terminal.")))
	}

	fmt.Fprintln(e.Out)
	fmt.Fprintln(e.Out, p.Bold(T("Next:")))
	step := func(s string) { fmt.Fprintln(e.Out, "  - "+s) }
	for _, a := range r.agents {
		switch a {
		case "claude":
			if r.mcp {
				step(T("Claude Code: start it again in this folder. It asks once whether to use the llmw server in .mcp.json"))
			} else {
				step(T("Claude Code: start it again in this folder"))
			}
		case "gpt", "codex":
			step(T("Codex: trust this project, then trust the hooks once with /hooks"))
		case "gemini":
			step(T("Gemini CLI: start it again in this folder"))
		case "cursor":
			if r.mcp {
				step(T("Cursor: turn on llmw under Settings › MCP"))
			}
		case "vscode":
			if r.mcp {
				step(T("VS Code: open .vscode/mcp.json and press Start above llmw, then use Copilot in agent mode"))
			}
		case "grok":
			if r.mcp {
				step(T("Grok Build: start it in this folder and trust the folder once with /hooks-trust, so it starts the llmw server"))
			}
		}
	}
	step(T("Try asking the AI: \"Read the wiki context with llmw and tell me what is there\""))
	step(T("Commit .llmw-link, AGENTS.md and the tool settings so your team gets the same setup"))
}

// askWikiDir asks where to make the wiki when there is none yet.
func askWikiDir(e *Env, in *bufio.Reader, home, def string) (string, bool) {
	p := e.paint(e.Out)
	fmt.Fprintln(e.Out, p.Bold(T("No wiki yet.")))
	fmt.Fprintln(e.Out, p.Dim(T("llmw keeps the plans and decisions of your projects in one wiki folder that every AI tool reads.")))
	ans, ok := ask(e, in, p.Bold(fmt.Sprintf(T("Where should it go? (Enter: %s): "), shortPath("", home, def))))
	if !ok {
		return "", false
	}
	if ans == "" {
		return def, true
	}
	if ans == "~" {
		ans = home
	} else if strings.HasPrefix(ans, "~/") || strings.HasPrefix(ans, `~\`) {
		ans = filepath.Join(home, ans[2:])
	}
	abs, err := filepath.Abs(ans)
	if err != nil {
		return "", false
	}
	return abs, true
}

// defaultKey makes a project key from the folder name ("" when it cannot).
func defaultKey(repo string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(filepath.Base(repo)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	k := strings.Trim(b.String(), "-")
	if !wiki.ValidName(k) || k == wiki.Common {
		return ""
	}
	return k
}

// ask는 질문 하나를 묻고 답 한 줄을 받는다. 입력이 끝나면(EOF) false.
func ask(e *Env, in *bufio.Reader, prompt string) (string, bool) {
	fmt.Fprint(e.Out, prompt)
	s, err := in.ReadString('\n')
	if err != nil && s == "" {
		fmt.Fprintln(e.Out)
		fmt.Fprintln(e.Err, e.paint(e.Err).Label(T("error: no answer (input ended)"), e.paint(e.Err).Red))
		return "", false
	}
	return strings.TrimSpace(s), true
}

// askProject는 연결할 프로젝트를 번호나 키로 고르게 한다. 없는 키면 새로 만들지 묻는다 (SPEC-cli-output).
// Enter는 폴더 이름으로 만든 키 def. 새 프로젝트면 title에 이름이 온다 (만드는 것은 미리 보기 뒤).
func askProject(e *Env, in *bufio.Reader, root string, w *wiki.Wiki, def string) (key, title string, ok bool) {
	p := e.paint(e.Out)
	var ps []wiki.ProjectInfo
	if w != nil {
		ps = w.Projects()
	}
	if len(ps) > 0 {
		fmt.Fprintln(e.Out, p.Bold(T("projects:")))
		if p.Rich() {
			printProjects(e.Out, p, ps, true)
		} else {
			for i, l := range w.ProjectLines() {
				fmt.Fprintf(e.Out, "  %d) %s\n", i+1, strings.TrimPrefix(l, "- "))
			}
		}
	}
	exists := func(k string) bool { return w != nil && k != wiki.Common && locate.KeyExists(root, k) }
	prompt := T("project number or key (a new key creates a project): ")
	if len(ps) == 0 {
		prompt = T("project key for this folder (lowercase letters, digits, hyphens): ")
	}
	if def != "" {
		hint := fmt.Sprintf(T("Enter: new project %s"), def)
		if exists(def) {
			hint = fmt.Sprintf(T("Enter: %s"), def)
		}
		prompt = strings.TrimSuffix(prompt, ": ") + " (" + hint + "): "
	}
	warn := func(format string, a ...any) { fmt.Fprintln(e.Out, p.Yellow(fmt.Sprintf(format, a...))) }
	for {
		ans, ok := ask(e, in, p.Bold(prompt))
		if !ok {
			return "", "", false
		}
		if ans == "" {
			if def == "" {
				continue
			}
			ans = def
		}
		if n, err := strconv.Atoi(ans); err == nil {
			if n < 1 || n > len(ps) {
				warn(T("no project number %d"), n)
				continue
			}
			return ps[n-1].Key, "", true
		}
		if exists(ans) {
			return ans, "", true
		}
		if !wiki.ValidName(ans) || ans == wiki.Common {
			warn(T("bad key %q (lowercase letters, digits and hyphens; not 'common')"), ans)
			continue
		}
		if len(ps) > 0 {
			yn, ok := ask(e, in, fmt.Sprintf(T("no project '%s'. Create it? [Y/n] "), p.Key(ans)))
			if !ok {
				return "", "", false
			}
			if !isYes(yn, true) {
				continue
			}
		}
		name, ok := ask(e, in, fmt.Sprintf(T("project name (Enter: %s): "), ans))
		if !ok {
			return "", "", false
		}
		if name == "" {
			name = ans
		}
		return ans, name, true
	}
}

// askAgents는 쓰는 AI 도구를 번호로 받는다. 이 컴퓨터에서 찾은 도구가 기본값이다. 잘못된 번호면 다시 묻는다.
func askAgents(e *Env, in *bufio.Reader, found []string) ([]string, bool) {
	p := e.paint(e.Out)
	fmt.Fprintln(e.Out, p.Bold(T("AI tools in use:")))
	var def []string
	for i, a := range agentInfos {
		mark := ""
		if slices.Contains(found, a.name) {
			mark = p.Dim("  " + T("(found on this computer)"))
			def = append(def, strconv.Itoa(i+1))
		}
		fmt.Fprintf(e.Out, "  %d) %s%s\n", i+1, a.label, mark)
	}
	prompt := T("numbers, comma-separated: ")
	if len(def) > 0 {
		prompt = fmt.Sprintf(T("numbers, comma-separated (Enter: %s): "), strings.Join(def, ","))
	}
	for {
		ans, ok := ask(e, in, p.Bold(prompt))
		if !ok {
			return nil, false
		}
		if ans == "" {
			if len(def) == 0 {
				continue
			}
			ans = strings.Join(def, ",")
		}
		var agents []string
		bad := ""
		for _, s := range splitList(ans) {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > len(agentInfos) {
				bad = s
				break
			}
			if a := agentInfos[n-1].name; !slices.Contains(agents, a) {
				agents = append(agents, a)
			}
		}
		if bad != "" {
			fmt.Fprintln(e.Out, p.Yellow(fmt.Sprintf(T("bad number: %q"), bad)))
			continue
		}
		if len(agents) == 0 {
			continue
		}
		return agents, true
	}
}
