package app

// 판 고르기 (위키 SPEC-llmw-versions): llmw versions로 공개된 판을 보고, llmw use로 원하는 판을 받아 바꾸거나
// 바로 전 판으로 되돌린다. 사용자 설정의 pin 줄로 판을 고정하면 새 판 알림이 꺼진다.
// 자동 업데이트는 없다. 바꾸는 것은 늘 사용자가 터미널에서 직접 한다 (MCP에서는 막는다).
// Homebrew·go install로 깐 llmw는 그 설치 방법의 기록과 어긋나지 않게 직접 바꾸지 않고 명령을 알려 준다.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/release"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "versions", usage: "versions [--all]",
		summary: "list the published llmw versions: date, beta, the one in use, and whether it works with this wiki", run: cmdVersions})
	register(command{name: "use", usage: "use <version> [--pin] [--force] [--yes] | use --previous | use --unpin",
		summary: "switch this llmw to another published version, or back to the previous one (run it in a terminal)", run: cmdUse})
}

// 테스트에서 바꾼다.
var (
	exePath = os.Executable
	// buildInfo는 go install이 기록한 모듈 판 ("" 또는 "(devel)"이면 go install 판이 아님).
	buildInfo = func() string {
		if bi, ok := debug.ReadBuildInfo(); ok {
			return bi.Main.Version
		}
		return ""
	}
	// runNew는 바꾼 llmw로 명령 하나를 돌려 출력을 돌려준다.
	runNew = func(exe string, args ...string) string {
		out, _ := exec.Command(exe, args...).CombinedOutput()
		return string(out)
	}
)

// 설치 방법
const (
	installFile = "file" // 직접 받은 파일·한 줄 설치·소스 빌드: llmw use가 바꾼다
	installBrew = "brew"
	installGo   = "go"
)

// installMethod는 지금 llmw가 어떻게 깔렸는지 본다.
func installMethod(exe string) string {
	p := exe
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		p = r
	}
	p = filepath.ToSlash(p)
	if strings.Contains(p, "/Cellar/") || strings.Contains(p, "/homebrew/") || strings.Contains(p, "/linuxbrew/") {
		return installBrew
	}
	if Version == "0.0.1-dev" {
		if v := buildInfo(); v != "" && v != "(devel)" && inGoBin(p) {
			return installGo
		}
	}
	return installFile
}

// inGoBin은 p가 go install이 쓰는 폴더(GOBIN, GOPATH/bin, ~/go/bin)에 있는지.
func inGoBin(p string) bool {
	dir := filepath.Dir(filepath.FromSlash(p))
	var dirs []string
	if b := os.Getenv("GOBIN"); b != "" {
		dirs = append(dirs, b)
	}
	for _, g := range filepath.SplitList(os.Getenv("GOPATH")) {
		dirs = append(dirs, filepath.Join(g, "bin"))
	}
	if h, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(h, "go", "bin"))
	}
	for _, d := range dirs {
		if samePath(d, dir) {
			return true
		}
	}
	return false
}

// previousDir는 바꾸기 전 llmw를 하나 남겨 두는 곳 (~/.config/llmw/previous).
func previousDir() string { return filepath.Join(filepath.Dir(userConfigFile()), "previous") }

func previousExe() string {
	n := "llmw"
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return filepath.Join(previousDir(), n)
}

// previousVersion은 남겨 둔 llmw의 판 ("" = 없음).
func previousVersion() string {
	if _, err := os.Stat(previousExe()); err != nil {
		return ""
	}
	b, _ := os.ReadFile(filepath.Join(previousDir(), "version"))
	if v := strings.TrimSpace(string(b)); v != "" {
		return v
	}
	return "?"
}

// wikiFormatHere는 찾은 위키의 형식 번호 (위키를 못 찾으면 0).
func wikiFormatHere(e *Env) (int, string) {
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil || r == nil {
		return 0, ""
	}
	return wiki.Format(r.Root), r.Root
}

// tagOf는 판 이름을 v가 붙은 태그로 (0.1.0-beta.2 → v0.1.0-beta.2).
func tagOf(s string) string {
	if v, ok := release.Parse(s); ok {
		return v.String()
	}
	return s
}

func cmdVersions(e *Env) int {
	fs := newFlags(e, "versions")
	all := fs.Bool("all", false, "show every published version, not just the last 10")
	meta := fs.Bool("meta", false, "print this llmw's "+release.MetaFile+" (used by the release workflow)")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	if *meta {
		b, _ := json.MarshalIndent(release.Meta{Tag: tagOf(versionString()), WikiFormat: wiki.KnownFormat, FormatCheck: true}, "", "  ")
		fmt.Fprintln(e.Out, string(b))
		return ExitOK
	}
	p := e.paint(e.Out)
	mine, isRelease := release.FromBuild(versionString())
	pin := release.Pin(userConfigFile())
	fmt.Fprintf(e.Out, T("llmw in use: %s (%s)\n"), versionString(), installLabel(e))
	if pin != "" {
		fmt.Fprintf(e.Out, T("pinned to %s: new versions are not announced (`llmw use --unpin` to undo)\n"), pin)
	}
	if prev := previousVersion(); prev != "" {
		fmt.Fprintf(e.Out, T("previous version kept: %s (`llmw use --previous` goes back)\n"), prev)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rels, err := release.List(ctx)
	if err != nil {
		// 네트워크가 안 돼도 실패로 끝내지 않는다.
		fmt.Fprintf(e.Out, T("could not read the list of versions (%v). Check your internet connection and try again\n"), err)
		return ExitOK
	}
	if len(rels) == 0 {
		fmt.Fprintln(e.Out, T("no published versions yet"))
		return ExitOK
	}
	shown := rels
	if !*all && len(shown) > 10 {
		shown = shown[:10]
	}
	format, _ := wikiFormatHere(e)
	metas := release.Metas(ctx, shown)
	newest, hasNew := release.Newest(rels, mine)
	fmt.Fprintln(e.Out)
	w := 0
	for _, r := range shown {
		w = max(w, len(r.Tag))
	}
	for i, r := range shown {
		mark, notes := "  ", []string{}
		if isRelease && r.Version.String() == mine.String() {
			mark = p.Green("* ")
			notes = append(notes, p.Green(T("in use")))
		}
		if pin != "" && tagOf(pin) == r.Version.String() {
			notes = append(notes, T("pinned"))
		}
		if hasNew && pin == "" && r.Tag == newest.Tag {
			notes = append(notes, p.Yellow(T("new")))
		}
		kind := T("stable")
		if r.Prerelease {
			kind = T("beta")
		}
		fmt.Fprintf(e.Out, "%s%-*s  %s  %s  %s", mark, w, r.Tag, r.Date, padRight(kind, 6), compatText(metas[i], format))
		if len(notes) > 0 {
			fmt.Fprint(e.Out, "  "+strings.Join(notes, ", "))
		}
		fmt.Fprintln(e.Out)
	}
	if len(shown) < len(rels) {
		fmt.Fprintf(e.Out, T("  … %d older (--all)\n"), len(rels)-len(shown))
	}
	fmt.Fprintln(e.Out)
	if !isRelease {
		fmt.Fprintln(e.Out, T("This llmw is a development or test build, not one of the published versions."))
	}
	fmt.Fprintf(e.Out, T("switch: llmw use <version>   go back: llmw use --previous   release notes: %s\n"), release.Page)
	return ExitOK
}

// padRight는 화면 폭(한글 2칸)으로 오른쪽을 채운다.
func padRight(s string, n int) string {
	w := 0
	for _, r := range s {
		if r >= 0x1100 {
			w += 2
		} else {
			w++
		}
	}
	if w < n {
		s += strings.Repeat(" ", n-w)
	}
	return s
}

// compatText는 판이 이 위키와 맞는지 한마디로.
func compatText(m *release.Meta, format int) string {
	switch {
	case m == nil:
		return T("works with this wiki: unknown")
	case format == 0:
		return fmt.Sprintf(T("reads wiki format %d"), m.WikiFormat)
	case format > m.WikiFormat:
		return fmt.Sprintf(T("cannot change this wiki (wiki format %d is newer)"), format)
	case !m.FormatCheck:
		return T("works with this wiki (no format check)")
	}
	return T("works with this wiki")
}

func installLabel(e *Env) string {
	exe, err := exePath()
	if err != nil {
		return T("unknown location")
	}
	switch installMethod(exe) {
	case installBrew:
		return fmt.Sprintf(T("installed with Homebrew: %s"), exe)
	case installGo:
		return fmt.Sprintf(T("installed with go install: %s"), exe)
	}
	return exe
}

func cmdUse(e *Env) int {
	fs := newFlags(e, "use")
	prev := fs.Bool("previous", false, "go back to the version kept before the last switch")
	pin := fs.Bool("pin", false, "after switching, pin this version (new versions are not announced)")
	unpin := fs.Bool("unpin", false, "remove the pin")
	force := fs.Bool("force", false, "switch even though another version is pinned")
	yes := fs.Bool("yes", false, "switch to a version that cannot check the wiki format (or whose format is unknown)")
	pos, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	cfg := userConfigFile()
	if *unpin {
		if len(pos) > 0 || *prev {
			fmt.Fprintln(e.Err, T("error: --unpin takes no version"))
			return ExitUsage
		}
		if release.Pin(cfg) == "" {
			fmt.Fprintln(e.Out, T("no version is pinned"))
			return ExitOK
		}
		if err := release.SetPin(cfg, ""); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, T("unpinned (%s). New versions are announced again\n"), cfg)
		return ExitOK
	}
	if (len(pos) == 1) == *prev || len(pos) > 1 {
		fmt.Fprintln(e.Err, T("error: give one version (see `llmw versions`), or --previous"))
		return ExitUsage
	}
	exe, err := exePath()
	if err != nil {
		return e.fail(err)
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	want := ""
	if *prev {
		want = previousVersion()
		if want == "" {
			return e.fail(errors.New(T("no previous version is kept. `llmw use <version>` keeps the one it replaces")))
		}
	} else {
		want = tagOf(pos[0])
		if _, ok := release.Parse(want); !ok {
			fmt.Fprintf(e.Err, T("error: %q is not a version such as v0.1.0-beta.2 (see `llmw versions`)\n"), pos[0])
			return ExitUsage
		}
	}

	// Homebrew·go install은 그 방법으로 바꾼다.
	switch installMethod(exe) {
	case installBrew:
		fmt.Fprintf(e.Out, T("This llmw was installed with Homebrew (%s), so llmw does not replace it: Homebrew would lose track of it.\n"), exe)
		fmt.Fprintln(e.Out, T("  newest version:        brew upgrade llmw"))
		fmt.Fprintln(e.Out, T("  stay on this version:  brew pin llmw"))
		fmt.Fprintf(e.Out, T("  another version:       brew uninstall llmw, then install it with LLMW_VERSION=%s (see the README)\n"), want)
		return ExitFail
	case installGo:
		fmt.Fprintf(e.Out, T("This llmw was installed with go install (%s), so llmw does not replace it. Run:\n"), exe)
		fmt.Fprintf(e.Out, "  go install github.com/jeongmisnu/llmw/cmd/llmw@%s\n", want)
		return ExitFail
	}

	if p := release.Pin(cfg); p != "" && tagOf(p) != tagOf(want) && !*force {
		return e.fail(fmt.Errorf(T("llmw is pinned to %s. Add --force to switch anyway, or `llmw use --unpin` first"), p))
	}
	cur := versionString()
	if mine, ok := release.FromBuild(cur); ok && mine.String() == tagOf(want) && !*prev {
		fmt.Fprintf(e.Out, T("already using %s\n"), want)
		return pinAfter(e, *pin, want)
	}
	format, _ := wikiFormatHere(e)

	var bin []byte
	var meta *release.Meta
	if *prev {
		b, err := os.ReadFile(previousExe())
		if err != nil {
			return e.fail(err)
		}
		bin = b
		if m, ok := release.KnownMeta(tagOf(want)); ok {
			meta = &m
		} else if m, ok := localMeta(previousExe()); ok {
			meta = &m
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		rels, err := release.List(ctx)
		if err != nil {
			return e.fail(fmt.Errorf(T("could not read the list of versions: %v"), err))
		}
		r, ok := release.Find(rels, want)
		if !ok {
			return e.fail(fmt.Errorf(T("no published version %s. See `llmw versions`"), want))
		}
		want = r.Tag
		if m, ok := release.MetaOf(ctx, r); ok {
			meta = &m
		}
		if stop := formatStop(e, meta, format, want, *yes); stop >= 0 {
			return stop
		}
		fmt.Fprintf(e.Out, T("downloading %s (%s) …\n"), want, release.ThisAsset())
		bin, err = release.Download(ctx, r, release.ThisAsset())
		if err != nil {
			return e.fail(err)
		}
	}
	if *prev {
		if stop := formatStop(e, meta, format, want, *yes); stop >= 0 {
			return stop
		}
	}
	if err := replaceExe(exe, bin, cur); err != nil {
		return e.fail(fmt.Errorf(T("could not replace %s: %v (nothing was changed)"), exe, err))
	}
	if noUse(want) {
		// 그 판에는 llmw use가 없으므로 되돌리는 법을 따로 알린다.
		fmt.Fprintf(e.Out, T("now using %s (%s). It has no `llmw use`, so to come back copy the kept version over it:\n  %s\n"), want, exe, copyBack(exe))
	} else {
		fmt.Fprintf(e.Out, T("now using %s (%s). The version before, %s, is kept: `llmw use --previous` goes back\n"), want, exe, cur)
	}
	if code := pinAfter(e, *pin, want); code != ExitOK {
		return code
	}
	// 바꾼 llmw가 보는 안내 글·훅 상태. 옛 판으로 내리면 새 글을 "손댄 글"로 보고 건드리지 않는다.
	if _, root := wikiFormatHere(e); root != "" {
		fmt.Fprintln(e.Out, T("\nWhat `llmw upgrade` would change now (--dry-run):"))
		args := []string{"--wiki", root}
		if e.Global.Project != "" {
			args = append(args, "-p", e.Global.Project)
		}
		fmt.Fprint(e.Out, indent(runNew(exe, append(args, "upgrade", "--dry-run")...)))
		if m, ok := release.Parse(want); ok {
			if c, ok := release.FromBuild(cur); ok && m.Less(c) {
				fmt.Fprintln(e.Out, T("An older llmw does not know the newer AGENTS.md text, so it reports that text as edited and leaves it as it is. That is expected."))
			}
		}
	}
	return ExitOK
}

// FirstWithUse는 llmw use가 처음 들어간 판.
const FirstWithUse = "v0.1.0-beta.3"

// noUse는 판에 llmw use가 없는지 (그보다 옛 판).
func noUse(tag string) bool {
	v, ok := release.Parse(tag)
	first, _ := release.Parse(FirstWithUse)
	return ok && v.Less(first)
}

// copyBack은 남겨 둔 llmw를 exe 자리로 되돌리는 명령.
func copyBack(exe string) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf(`Copy-Item "%s" "%s" -Force`, previousExe(), exe)
	}
	return fmt.Sprintf(`cp "%s" "%s"`, previousExe(), exe)
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return ""
	}
	return "  " + strings.ReplaceAll(s, "\n", "\n  ") + "\n"
}

// formatStop은 판이 이 위키를 다룰 수 없으면 멈춘다 (종료 코드). 괜찮으면 -1.
func formatStop(e *Env, m *release.Meta, format int, want string, yes bool) int {
	switch {
	case m != nil && format > m.WikiFormat:
		return e.fail(fmt.Errorf(T("%s knows wiki format %d, but this wiki uses format %d. It would not be able to change this wiki, so nothing was changed"), want, m.WikiFormat, format))
	case m == nil && !yes:
		return e.fail(fmt.Errorf(T("llmw cannot tell which wiki format %s reads. Add --yes to switch anyway"), want))
	case m != nil && !m.FormatCheck && !yes:
		return e.fail(fmt.Errorf(T("%s does not check the wiki format, so it may change a wiki made by a newer llmw. Add --yes to switch anyway"), want))
	}
	return -1
}

func pinAfter(e *Env, pin bool, tag string) int {
	if !pin {
		return ExitOK
	}
	if err := release.SetPin(userConfigFile(), tag); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("pinned to %s in %s: new versions are not announced\n"), tag, userConfigFile())
	return ExitOK
}

// localMeta는 남겨 둔 llmw에게 직접 물어 형식 정보를 얻는다 (versions --meta가 있는 판만).
func localMeta(exe string) (release.Meta, bool) {
	var m release.Meta
	out := runNew(exe, "versions", "--meta")
	if json.Unmarshal([]byte(out), &m) != nil || m.WikiFormat == 0 {
		return m, false
	}
	return m, true
}

// replaceExe는 exe를 bin으로 바꾸고, 바꾸기 전 파일은 previous에 남긴다 (하나만).
// --previous이면 남겨 둔 것과 지금 것이 맞바뀐다 (지금 것이 새 "바로 전 판"). 새 파일을 같은 폴더에 다 쓴 뒤 이름만 바꾸므로
// 중간에 멈춰도 지금 llmw는 그대로다.
func replaceExe(exe string, bin []byte, cur string) error {
	old, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	if bytes.Equal(old, bin) {
		return nil
	}
	dir := filepath.Dir(exe)
	tmp := filepath.Join(dir, ".llmw-new-"+filepath.Base(exe))
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return err
	}
	defer os.Remove(tmp)
	// 지금 것을 남긴다: 먼저 임시 이름으로 쓰고, 다 쓰면 바꾼다.
	if err := os.MkdirAll(previousDir(), 0o755); err != nil {
		return err
	}
	ptmp := previousExe() + ".tmp"
	if err := os.WriteFile(ptmp, old, 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		// 돌고 있는 exe는 덮어쓸 수 없지만 이름은 바꿀 수 있다. 남은 .old는 다음 번에 지운다.
		gone := exe + ".old"
		os.Remove(gone)
		if err := os.Rename(exe, gone); err != nil {
			os.Remove(ptmp)
			return err
		}
		if err := os.Rename(tmp, exe); err != nil {
			os.Rename(gone, exe)
			os.Remove(ptmp)
			return err
		}
	} else if err := os.Rename(tmp, exe); err != nil {
		os.Remove(ptmp)
		return err
	}
	if err := os.Rename(ptmp, previousExe()); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(previousDir(), "version"), []byte(cur+"\n"), 0o644)
}
