package app

// 터미널에서 인자 없이 llmw를 치면 여는 메뉴 화면 (ADR-0021 제안).
// 뷰어 설정 화면(ADR-0017)과 같은 일만 한다: 프로젝트·연결·훅·upgrade·저장 기록 보기·화면 언어·뷰어 열기.
// 기획 문서는 바꾸지 않는다. 동작은 모두 같은 명령(Run)을 불러서 한다.
// 터미널이 아니면(AI 도구, 파이프) 이 화면은 열리지 않고 예전처럼 도움말을 찍는다.

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/viewer"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// menuWanted는 인자 없는 llmw가 메뉴를 열지: 입력과 출력이 모두 사용자의 터미널일 때만.
func menuWanted(out io.Writer) bool {
	return out == io.Writer(os.Stdout) && term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stdout)
}

type menuItem struct {
	label, note string
	group       int                // 묶음이 바뀌면 빈 줄
	run         func(m *menu) bool // false면 메뉴를 끝낸다
}

type menu struct {
	g       Global
	in      *bufio.Reader
	out     io.Writer
	p       term.Painter
	restore func()
	status  string // 바로 전 동작의 결과 한 줄
}

func runMenu(g Global) int {
	m := &menu{g: g, in: bufio.NewReader(os.Stdin), out: os.Stdout}
	if code := m.raw(); code != ExitOK {
		return code
	}
	defer m.cooked()
	fmt.Fprint(m.out, "\x1b[?25l") // 커서 숨김
	defer fmt.Fprint(m.out, "\x1b[?25h")
	sel := 0
	for {
		items := m.mainItems()
		i, ok := m.choose(T("What do you want to do?"), items, sel)
		if !ok {
			break
		}
		sel = i
		if !items[i].run(m) {
			break
		}
	}
	m.clear()
	return ExitOK
}

func (m *menu) raw() int {
	r, err := term.MakeRaw(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, T("error: %v\n"), err)
		return ExitFail
	}
	m.restore = r
	m.p = term.For(os.Stdout, m.g.NoColor)
	return ExitOK
}

func (m *menu) cooked() {
	if m.restore != nil {
		m.restore()
		m.restore = nil
	}
}

func (m *menu) clear() { fmt.Fprint(m.out, "\x1b[H\x1b[2J") }

// nl은 raw 모드에서도 줄 처음으로 돌아가는 줄바꿈.
func (m *menu) nl() string {
	if m.restore != nil {
		return "\r\n"
	}
	return "\n"
}

// where는 메뉴 위에 보이는 위키와 지금 폴더의 연결 상태.
func (m *menu) where() (root, repo string, link *locate.Link, inWiki bool) {
	g := m.g
	g.Project = ""
	r, err := locate.Find(locate.Options{Wiki: g.Wiki, Cwd: g.Cwd})
	if err == nil {
		root = r.Root
	}
	wd, _ := os.Getwd()
	repo = repoRoot(wd)
	if l, err := locate.ReadLink(filepath.Join(repo, locate.LinkFile)); err == nil {
		link = l
	}
	if root != "" {
		if rel, err := filepath.Rel(root, wd); err == nil && !strings.HasPrefix(rel, "..") {
			inWiki = true
		}
	}
	return
}

func (m *menu) header() {
	p := m.p
	nl := m.nl()
	m.clear()
	root, repo, link, inWiki := m.where()
	if logoFits(p.Width(), term.Rows(os.Stdout)) {
		fmt.Fprint(m.out, nl)
		for _, l := range logoLines(p) {
			fmt.Fprint(m.out, l+nl)
		}
		fmt.Fprint(m.out, nl)
	} else {
		fmt.Fprint(m.out, " "+p.Accent("▌")+p.Bold("llmw")+nl)
	}
	label := func(s string) string { return " " + p.Dim(term.Pad(s, 10)) }
	if root == "" {
		fmt.Fprint(m.out, label(T("wiki"))+p.Yellow(T("not found (llmw init --wiki <path> makes one)"))+nl)
	} else {
		fmt.Fprint(m.out, label(T("wiki"))+root+nl)
	}
	switch {
	case inWiki:
		fmt.Fprint(m.out, label(T("this folder"))+T("inside the wiki")+nl)
	case link != nil:
		fmt.Fprint(m.out, label(T("this folder"))+filepath.Base(repo)+p.Dim(" → ")+p.Key(link.Key)+p.Dim("  "+strings.Join(link.Agents, " · "))+nl)
	default:
		fmt.Fprint(m.out, label(T("this folder"))+filepath.Base(repo)+p.Dim("  "+T("not linked"))+nl)
	}
	fmt.Fprint(m.out, label(T("version"))+p.Dim(Version)+nl)
	if m.status != "" {
		fmt.Fprint(m.out, nl+" "+m.status+nl)
		m.status = ""
	}
	fmt.Fprint(m.out, " "+rule(p)+nl+nl)
}

// keyHelp는 화면 아래 키 안내: 키는 굵게, 설명은 흐리게.
func (m *menu) keyHelp(pairs ...string) string {
	var b []string
	for i := 0; i+1 < len(pairs); i += 2 {
		b = append(b, m.p.Bold(pairs[i])+" "+m.p.Dim(pairs[i+1]))
	}
	return " " + strings.Join(b, m.p.Dim("   "))
}

// choose는 방향키로 하나를 고른다. Esc·q면 false.
func (m *menu) choose(title string, items []menuItem, sel int) (int, bool) {
	if sel >= len(items) {
		sel = 0
	}
	status := m.status
	for {
		m.status = status
		m.header()
		p, nl := m.p, m.nl()
		fmt.Fprint(m.out, " "+p.Bold(title)+nl+nl)
		lw := 0
		for _, it := range items {
			lw = max(lw, term.Width(it.label))
		}
		for i, it := range items {
			if i > 0 && it.group != items[i-1].group {
				fmt.Fprint(m.out, nl)
			}
			mark, label := "   ", it.label
			if i == sel {
				mark, label = " "+p.Accent("▌")+" ", p.Bold(label)
				if !p.Color() {
					mark = " > "
				}
			}
			line := mark + term.Pad(label, lw)
			if it.note != "" {
				note := term.Truncate(it.note, p.Width()-lw-8)
				if i == sel {
					line += "   " + note
				} else {
					line += "   " + p.Dim(note)
				}
			}
			fmt.Fprint(m.out, line+nl)
		}
		fmt.Fprint(m.out, nl+m.keyHelp("↑↓", T("move"), "enter", T("choose"), "esc", T("back"), "q", T("quit"))+nl)
		k, r, err := term.ReadKey(m.in)
		if err != nil {
			return 0, false
		}
		switch k {
		case term.KeyUp:
			sel = (sel + len(items) - 1) % len(items)
		case term.KeyDown:
			sel = (sel + 1) % len(items)
		case term.KeyHome:
			sel = 0
		case term.KeyEnd:
			sel = len(items) - 1
		case term.KeyEnter, term.KeyRight:
			return sel, true
		case term.KeyEsc, term.KeyQuit, term.KeyLeft:
			return 0, false
		case term.KeyOther:
			if r >= '1' && r <= '9' && int(r-'1') < len(items) {
				return int(r - '1'), true
			}
		}
	}
}

// pick은 체크 목록. Space로 켜고 끄고 Enter로 정한다.
func (m *menu) pick(title string, labels []string, on []bool) ([]bool, bool) {
	sel := 0
	on = append([]bool(nil), on...)
	for {
		m.header()
		p, nl := m.p, m.nl()
		fmt.Fprint(m.out, " "+p.Bold(title)+nl+nl)
		for i, l := range labels {
			box := p.Dim("○")
			if on[i] {
				box = p.Accent("●")
			}
			mark := "   "
			if i == sel {
				mark, l = " "+p.Accent("▌")+" ", p.Bold(l)
				if !p.Color() {
					mark = " > "
				}
			}
			if !p.Color() {
				box = "[ ]"
				if on[i] {
					box = "[x]"
				}
			}
			fmt.Fprint(m.out, mark+box+" "+l+nl)
		}
		fmt.Fprint(m.out, nl+m.keyHelp("↑↓", T("move"), "space", T("on/off"), "enter", T("save"), "esc", T("cancel"))+nl)
		k, _, err := term.ReadKey(m.in)
		if err != nil {
			return nil, false
		}
		switch k {
		case term.KeyUp:
			sel = (sel + len(labels) - 1) % len(labels)
		case term.KeyDown:
			sel = (sel + 1) % len(labels)
		case term.KeySpace:
			on[sel] = !on[sel]
		case term.KeyEnter:
			return on, true
		case term.KeyEsc, term.KeyQuit, term.KeyLeft:
			return nil, false
		}
	}
}

// input은 한 줄을 받는다 (잠시 보통 모드로).
func (m *menu) input(prompt string) (string, bool) {
	m.cooked()
	defer m.raw()
	fmt.Fprint(m.out, "\x1b[?25h"+m.p.Bold(prompt))
	defer fmt.Fprint(m.out, "\x1b[?25l")
	s, err := m.in.ReadString('\n')
	if err != nil && s == "" {
		return "", false
	}
	return strings.TrimSpace(s), true
}

// run은 llmw 명령 하나를 그대로 돌리고 출력을 보여 준 뒤 Enter를 기다린다.
func (m *menu) run(args ...string) int {
	m.cooked()
	defer m.raw()
	m.clear()
	fmt.Fprint(m.out, "\x1b[?25h"+m.p.Dim("$ llmw "+strings.Join(args, " "))+"\n")
	code := Run(append(m.globalArgs(), args...), os.Stdout, os.Stderr)
	m.wait()
	fmt.Fprint(m.out, "\x1b[?25l")
	return code
}

func (m *menu) wait() {
	fmt.Fprint(m.out, "\n"+m.p.Dim(T("Press Enter to go back to the menu"))+" ")
	m.in.ReadString('\n')
}

func (m *menu) globalArgs() []string {
	var a []string
	if m.g.Wiki != "" {
		a = append(a, "--wiki", m.g.Wiki)
	}
	if m.g.Lang != "" {
		a = append(a, "--lang", m.g.Lang)
	}
	if m.g.NoColor {
		a = append(a, "--no-color")
	}
	return a
}

func (m *menu) done(code int, ok string) {
	if code == ExitOK {
		m.status = m.p.Green("✓ ") + ok
	} else {
		m.status = m.p.Yellow(T("! the last action failed (see the output above)"))
	}
}

func (m *menu) mainItems() []menuItem {
	root, _, link, inWiki := m.where()
	var items []menuItem
	add := func(g int, label, note string, run func(*menu) bool) {
		items = append(items, menuItem{label: label, note: note, group: g, run: run})
	}
	if root != "" {
		add(0, T("Projects"), T("list the wiki's projects"), (*menu).showProjects)
		add(0, T("New project"), T("same as llmw project add"), (*menu).newProject)
		if !inWiki {
			if link == nil {
				add(1, T("Link this folder"), T("connect this code repository to a project (llmw link)"), (*menu).linkFolder)
			} else {
				add(1, T("AI tool hooks"), T("turn Claude Code, Codex and Gemini CLI hooks on or off"), (*menu).hooks)
				add(1, T("Link to another project"), fmt.Sprintf(T("now: %s"), link.Key), (*menu).linkFolder)
				add(1, T("Unlink this folder"), T("llmw unlink"), (*menu).unlink)
			}
		}
		add(2, T("Update llmw text and hooks"), T("llmw upgrade (keeps text you edited)"), func(m *menu) bool {
			m.done(m.run("upgrade"), T("upgraded"))
			return true
		})
		if len(linkedRepos()) > 1 {
			add(2, T("Update every linked repository"), T("llmw upgrade --all (keeps text you edited)"), func(m *menu) bool {
				m.done(m.run("upgrade", "--all"), T("upgraded"))
				return true
			})
		}
		add(2, T("Save history"), T("recent saves (read only)"), func(m *menu) bool {
			m.run("log", "--saves", "-n", "20")
			return true
		})
		add(2, T("Open the viewer"), T("llmw serve --open. Ctrl-C stops it"), func(m *menu) bool {
			m.run("serve", "--open")
			return true
		})
	}
	add(3, T("Language"), fmt.Sprintf(T("screen language: %s"), i18n.Lang()), (*menu).language)
	add(3, T("Viewer theme"), T("preset and light or dark (same as llmw theme)"), (*menu).theme)
	add(3, T("Help"), T("llmw help"), func(m *menu) bool { m.run("help"); return true })
	add(3, T("Quit"), "", func(*menu) bool { return false })
	return items
}

func (m *menu) wiki() (string, *wiki.Wiki, bool) {
	root, _, _, _ := m.where()
	w, err := wiki.Load(root)
	if err != nil {
		m.status = m.p.Yellow(err.Error())
		return "", nil, false
	}
	return root, w, true
}

func (m *menu) showProjects() bool {
	_, w, ok := m.wiki()
	if !ok {
		return true
	}
	m.cooked()
	m.clear()
	printProjects(m.out, m.p, w.Projects(), false)
	m.wait()
	m.raw()
	return true
}

func (m *menu) newProject() bool {
	root, _, ok := m.wiki()
	if !ok {
		return true
	}
	m.header()
	key, ok := m.input(T("new project key (lowercase letters, digits, hyphens): "))
	if !ok || key == "" {
		return true
	}
	if !wiki.ValidName(key) || key == wiki.Common || locate.KeyExists(root, key) {
		m.status = m.p.Yellow(fmt.Sprintf(T("bad or existing key %q"), key))
		return true
	}
	title, ok := m.input(fmt.Sprintf(T("project name (Enter: %s): "), key))
	if !ok {
		return true
	}
	if title == "" {
		title = key
	}
	code := m.run("project", "add", key, title)
	m.done(code, fmt.Sprintf(T("created project %s"), m.p.Key(key)))
	return true
}

// chooseProject는 프로젝트 하나를 고른다.
func (m *menu) chooseProject(title string) (string, bool) {
	_, w, ok := m.wiki()
	if !ok {
		return "", false
	}
	var items []menuItem
	for _, x := range w.Projects() {
		items = append(items, menuItem{label: x.Key, note: x.Title + " · " + x.Summary})
	}
	if len(items) == 0 {
		m.status = m.p.Yellow(T("(no projects)"))
		return "", false
	}
	i, ok := m.choose(title, items, 0)
	if !ok {
		return "", false
	}
	return items[i].label, true
}

var agentNames = []string{"claude", "gpt", "gemini", "cursor", "vscode", "grok"}

func agentLabels() []string {
	return []string{"Claude Code", "Codex (GPT)", "Gemini CLI", "Cursor", "VS Code", "Grok Build"}
}

func (m *menu) linkFolder() bool {
	key, ok := m.chooseProject(T("Link this folder to which project?"))
	if !ok {
		return true
	}
	_, _, link, _ := m.where()
	on := make([]bool, len(agentNames))
	on[0] = true
	if link != nil {
		on = agentsOn(link.Agents)
	}
	on, ok = m.pick(T("Which AI tools do you use here?"), agentLabels(), on)
	if !ok {
		return true
	}
	m.done(m.run("link", key, "--agents", strings.Join(agentsFrom(on), ",")), fmt.Sprintf(T("linked to %s"), m.p.Key(key)))
	return true
}

func (m *menu) hooks() bool {
	_, _, link, _ := m.where()
	if link == nil {
		return true
	}
	on, ok := m.pick(T("Hooks for which AI tools? (session start, skill and memory reminders)"), agentLabels(), agentsOn(link.Agents))
	if !ok {
		return true
	}
	m.done(m.run("link", link.Key, "--agents", strings.Join(agentsFrom(on), ",")), T("hooks updated"))
	return true
}

func (m *menu) unlink() bool {
	i, ok := m.choose(T("Unlink this folder? llmw removes .llmw-link, its AGENTS.md block and its hooks"),
		[]menuItem{{label: T("No")}, {label: T("Yes, unlink")}}, 0)
	if ok && i == 1 {
		m.done(m.run("unlink"), T("unlinked"))
	}
	return true
}

func (m *menu) language() bool {
	items := []menuItem{{label: "English", note: "en"}, {label: "한국어", note: "ko"}, {label: T("Follow the system"), note: T("remove lang from the settings file")}}
	i, ok := m.choose(T("Screen language (saved in your llmw settings file)"), items, 0)
	if !ok {
		return true
	}
	val := []string{"en", "ko", ""}[i]
	file := i18n.ConfigFile(os.Getenv)
	if err := setConfigLine(file, "lang", val); err != nil {
		m.status = m.p.Yellow(err.Error())
		return true
	}
	setLanguage(m.g.Lang)
	m.status = m.p.Green("✓ ") + fmt.Sprintf(T("saved in %s"), file)
	return true
}

// theme은 뷰어 테마를 고른다: 프리셋, 그다음 밝게·어둡게. llmw theme과 같은 명령을 부른다.
func (m *menu) theme() bool {
	var items []menuItem
	for _, n := range viewer.PresetNames {
		items = append(items, menuItem{label: n, note: viewer.PresetNote(n)})
	}
	i, ok := m.choose(T("Viewer theme"), items, 0)
	if !ok {
		return true
	}
	preset := viewer.PresetNames[i]
	modes := []string{"auto", "light", "dark"}
	j, ok := m.choose(T("Light or dark?"), []menuItem{
		{label: T("Follow the system"), note: "auto"},
		{label: T("Light"), note: "light"},
		{label: T("Dark"), note: "dark"}}, 0)
	if !ok {
		return true
	}
	var out, errw bytes.Buffer
	if Run(append(m.globalArgs(), "theme", preset, "--mode", modes[j]), &out, &errw) != ExitOK {
		m.status = m.p.Yellow(strings.TrimSpace(errw.String()))
		return true
	}
	m.status = m.p.Green("✓ ") + fmt.Sprintf(T("theme: %s, %s. Reload the viewer to see it"), preset, modes[j])
	return true
}

func agentsOn(list []string) []bool {
	on := make([]bool, len(agentNames))
	for i, a := range agentNames {
		for _, l := range list {
			if l == a || (a == "gpt" && l == "codex") {
				on[i] = true
			}
		}
	}
	return on
}

func agentsFrom(on []bool) []string {
	var out []string
	for i, b := range on {
		if b {
			out = append(out, agentNames[i])
		}
	}
	return out
}

// setConfigLine은 사용자 설정 파일의 "key: 값" 줄을 바꾼다. val이 비면 그 줄을 지운다. 다른 줄은 그대로 둔다.
func setConfigLine(file, key, val string) error {
	var lines []string
	if b, err := os.ReadFile(file); err == nil {
		lines = strings.Split(strings.TrimRight(wiki.NormalizeNewlines(string(b)), "\n"), "\n")
	}
	var out []string
	done := false
	for _, l := range lines {
		k, _, ok := strings.Cut(l, ":")
		if ok && strings.TrimSpace(k) == key && !strings.HasPrefix(strings.TrimSpace(l), "#") {
			if val != "" && !done {
				out = append(out, key+": "+val)
			}
			done = true
			continue
		}
		out = append(out, l)
	}
	if !done && val != "" {
		out = append(out, key+": "+val)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	text := strings.TrimLeft(strings.Join(out, "\n"), "\n")
	if text != "" {
		text += "\n"
	}
	return store.WriteFile(file, []byte(text), 0o644)
}
