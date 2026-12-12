package app

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/viewer"
)

func init() {
	register(command{name: "theme", usage: "theme [<preset>] [--mode auto|light|dark] [--set key=value]... [--unset key]... [--reset]",
		summary: "show or change the viewer theme (saved in your user settings)", v1: true, run: cmdTheme})
}

// cmdTheme은 뷰어 테마를 보여 주거나 사용자 설정 파일에 저장한다 (ADR-0020). 위키는 바꾸지 않는다.
func cmdTheme(e *Env) int {
	fs := newFlags(e, "theme")
	mode := fs.String("mode", "", "auto (follow the system), light or dark")
	var sets, unsets multi
	fs.Var(&sets, "set", "key=value, e.g. accent=#1d6b5f, dark.accent=#7cc4b6, font-size=16px (repeatable)")
	fs.Var(&unsets, "unset", "remove one theme line, e.g. accent (repeatable)")
	reset := fs.Bool("reset", false, "remove every theme line from your user settings (back to the default look)")
	pos, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	if len(pos) > 1 {
		fmt.Fprintf(e.Err, T("error: too many arguments\n"))
		fs.Usage()
		return ExitUsage
	}
	file := i18n.ConfigFile(os.Getenv)

	change := map[string]string{}
	if len(pos) == 1 {
		change["theme"] = pos[0]
	}
	if *mode != "" {
		change["mode"] = *mode
	}
	for _, s := range sets {
		k, v, ok := strings.Cut(s, "=")
		k = strings.TrimPrefix(strings.TrimSpace(k), "theme.")
		if !ok || k == "" {
			fmt.Fprintf(e.Err, T("error: --set needs key=value, got %q\n"), s)
			return ExitUsage
		}
		change[k] = strings.TrimSpace(v)
	}
	for _, k := range unsets {
		change[strings.TrimPrefix(strings.TrimSpace(k), "theme.")] = ""
	}
	for k, v := range change {
		if v == "" {
			continue
		}
		if err := viewer.CheckThemeSetting(k, v); err != nil {
			fmt.Fprintf(e.Err, T("error: %v\n"), err)
			return ExitUsage
		}
	}
	if len(change) > 0 || *reset {
		if err := viewer.SaveThemeSettings(file, change, *reset); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, T("saved in %s. Reload the viewer to see it.\n"), file)
	}

	// 지금 테마. 위키를 못 찾아도 사용자 설정만으로 보여 준다.
	root := ""
	if r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd}); err == nil {
		root = r.Root
	}
	th := viewer.LoadTheme(viewer.ThemeConfig{UserConfig: file, WikiRoot: root})
	printTheme(e, th, file, root)
	if len(th.Warnings) > 0 {
		return ExitFail
	}
	return ExitOK
}

func printTheme(e *Env, th *viewer.Theme, file, root string) {
	from := func(s string) string {
		switch s {
		case viewer.FromUser:
			return T("your settings")
		case viewer.FromWiki:
			return T("wiki settings")
		case viewer.FromPreset:
			return T("preset")
		case viewer.FromFlag:
			return "--theme"
		}
		return T("default")
	}
	src := th.Sources[""]
	if th.Preset == "default" {
		src = viewer.FromDefault
	}
	fmt.Fprintf(e.Out, T("theme: %s (%s)\n"), th.Preset, from(src))
	fmt.Fprintf(e.Out, T("presets: %s\n"), strings.Join(viewer.PresetNames, ", "))
	keys := make([]string, 0, len(th.Values))
	for k := range th.Values {
		if th.Sources[k] != viewer.FromPreset {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(e.Out, "  %-16s %-24s %s\n", k, th.Values[k], from(th.Sources[k]))
	}
	if th.CSSFile != "" {
		fmt.Fprintf(e.Out, "  %-16s %-24s %s\n", "css", th.CSSFile, from(th.Sources["css"]))
	}
	fmt.Fprintf(e.Out, T("your settings: %s\n"), file)
	if root != "" {
		fmt.Fprintf(e.Out, T("wiki settings: %s/.llmw/config (yours win)\n"), root)
	}
	for _, w := range th.Warnings {
		fmt.Fprintln(e.Err, w)
	}
}
