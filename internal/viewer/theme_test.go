package viewer

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// style.css의 기본 색과 theme.go의 기본값이 같아야 대비 검사가 맞다.
func TestThemeDefaultsMatchCSS(t *testing.T) {
	b, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(b)
	darkAt := strings.Index(css, "@media (prefers-color-scheme: dark)")
	if darkAt < 0 {
		t.Fatal("no dark block")
	}
	check := func(part string, want map[string]string, label string) {
		for k, v := range want {
			re := regexp.MustCompile(`--` + regexp.QuoteMeta(k) + `:\s*(#[0-9a-fA-F]+);`)
			m := re.FindStringSubmatch(part)
			if m == nil || !strings.EqualFold(m[1], v) {
				t.Errorf("%s --%s: style.css %v, theme.go %s", label, k, m, v)
			}
		}
	}
	check(css[:darkAt], defaultLight, "light")
	check(css[darkAt:], defaultDark, "dark")
	for _, k := range colorTokens {
		if _, ok := defaultLight[k]; !ok {
			t.Errorf("defaultLight has no %s", k)
		}
	}
	for k := range otherTokens {
		if !strings.Contains(css, "--"+k+":") {
			t.Errorf("style.css has no --%s", k)
		}
	}
}

// 기본으로 든 프리셋은 대비 경고가 없어야 한다.
func TestPresetsPassContrast(t *testing.T) {
	for _, name := range PresetNames {
		th := LoadTheme(ThemeConfig{Flag: name})
		if th.Preset != name {
			t.Errorf("%s: preset %s", name, th.Preset)
		}
		th.Values["mode"] = "auto"
		th.Warnings = nil
		// 모드 auto이므로 라이트·다크 둘 다 검사한다.
		th.checkContrast()
		if len(th.Warnings) > 0 && name != "default" {
			t.Errorf("%s: %v", name, th.Warnings)
		}
		for k, v := range Presets[name] {
			if e := checkToken(k, v); e != "" {
				t.Errorf("%s: %s: %s", name, k, e)
			}
		}
	}
	for name := range Presets {
		found := false
		for _, n := range PresetNames {
			found = found || n == name
		}
		if !found {
			t.Errorf("preset %s not in PresetNames", name)
		}
	}
}

func TestThemeDefaultIsEmpty(t *testing.T) {
	th := LoadTheme(ThemeConfig{})
	css, warns := th.CSS()
	if len(th.Warnings)+len(warns) > 0 {
		t.Fatal(th.Warnings, warns)
	}
	if strings.Contains(css, "--") {
		t.Errorf("default theme should not change variables:\n%s", css)
	}
}

func TestThemePriority(t *testing.T) {
	dir := t.TempDir()
	wikiRoot := filepath.Join(dir, "wiki")
	user := filepath.Join(dir, "cfg", "config")
	writeFile(t, filepath.Join(wikiRoot, ".llmw", "config"), "lang: ko\ntheme: paper\ntheme.accent: #114488 # team color\ntheme.font-size: 17px\n")
	writeFile(t, user, "wiki: ~/w\ntheme.font-size: 18px\ntheme.dark.accent: #99bbff\n")

	th := LoadTheme(ThemeConfig{UserConfig: user, WikiRoot: wikiRoot})
	if th.Preset != "paper" || th.Sources[""] != FromWiki {
		t.Errorf("preset %s from %s", th.Preset, th.Sources[""])
	}
	want := map[string][2]string{
		"accent":      {"#114488", FromWiki},
		"font-size":   {"18px", FromUser},
		"dark.accent": {"#99bbff", FromUser},
		"line-height": {"1.75", FromPreset},
	}
	for k, w := range want {
		if th.Values[k] != w[0] || th.Sources[k] != w[1] {
			t.Errorf("%s = %q from %s, want %q from %s", k, th.Values[k], th.Sources[k], w[0], w[1])
		}
	}
	// --theme이 프리셋을 이기지만 사용자 값은 남는다.
	th = LoadTheme(ThemeConfig{Flag: "compact", UserConfig: user, WikiRoot: wikiRoot})
	if th.Preset != "compact" || th.Values["font-size"] != "18px" || th.Values["density"] != "compact" {
		t.Errorf("flag: %s %v", th.Preset, th.Values)
	}
	css, _ := th.CSS()
	for _, s := range []string{"--font-size: 18px;", "--row-pad: 4px;", "--accent: #114488;", "@media (prefers-color-scheme: dark) { :root {", "--accent: #99bbff;"} {
		if !strings.Contains(css, s) {
			t.Errorf("css has no %q:\n%s", s, css)
		}
	}
	lines := strings.Join(th.ConfigLines(), "\n")
	if !strings.Contains(lines, "theme: compact") || !strings.Contains(lines, "theme.font-size: 18px") || strings.Contains(lines, "theme.density") {
		t.Errorf("config lines:\n%s", lines)
	}
}

func TestThemeRejectsBadValues(t *testing.T) {
	dir := t.TempDir()
	user := filepath.Join(dir, "config")
	writeFile(t, user, strings.Join([]string{
		"theme: nope",
		"theme.accent: red; } body { display: none",
		"theme.bg: url(http://x)",
		`theme.font-body: Inter; } * { color: red`,
		"theme.font-size: 4px",
		"theme.line-height: 9",
		"theme.mode: sepia",
		"theme.density: tight",
		"theme.side-width: calc(1px)",
		"theme.dark.font-size: 15px",
		"theme.colour: #fff",
		"theme.fg: #222",
	}, "\n"))
	th := LoadTheme(ThemeConfig{UserConfig: user})
	if th.Preset != "default" {
		t.Errorf("preset %s", th.Preset)
	}
	if len(th.Values) != 1 || th.Values["fg"] != "#222" {
		t.Errorf("values %v", th.Values)
	}
	if len(th.Warnings) != 11 {
		t.Errorf("%d warnings: %s", len(th.Warnings), strings.Join(th.Warnings, "\n"))
	}
	css, _ := th.CSS()
	if want := "/* llmw theme: default */\n@media (prefers-color-scheme: light) { :root { --fg: #222; }\n}\n"; css != want {
		t.Errorf("css:\n%s", css)
	}
	for _, bad := range []string{"display", "url(", "color: red"} {
		if strings.Contains(css, bad) {
			t.Errorf("css has %q:\n%s", bad, css)
		}
	}
}

func TestThemeContrastWarning(t *testing.T) {
	dir := t.TempDir()
	user := filepath.Join(dir, "config")
	writeFile(t, user, "theme.mode: light\ntheme.accent: #eeeeee\ntheme.muted: hsl(0, 0%, 80%)\n")
	th := LoadTheme(ThemeConfig{UserConfig: user})
	got := strings.Join(th.Warnings, "\n")
	if !strings.Contains(got, "accent") || !strings.Contains(got, "muted") {
		t.Errorf("warnings: %s", got)
	}
	if strings.Contains(got, "다크") || strings.Contains(got, "dark") {
		t.Errorf("light mode should not check dark: %s", got)
	}
	css, _ := th.CSS()
	if !strings.Contains(css, "--focus: var(--fg);") || !strings.Contains(css, "color-scheme: light") {
		t.Errorf("css:\n%s", css)
	}
}

func TestThemeCSSFile(t *testing.T) {
	dir := t.TempDir()
	user := filepath.Join(dir, "config")
	writeFile(t, user, "theme.css: viewer.css\n")
	writeFile(t, filepath.Join(dir, "viewer.css"), "@import url(http://x/a.css);\nh1 { color: teal; background: url(\"http://x/b.png\"); }\n.x { content: \"\\2014\"; }\n")
	th := LoadTheme(ThemeConfig{UserConfig: user})
	css, warns := th.CSS()
	if !strings.Contains(css, "h1 { color: teal; background: none; }") {
		t.Errorf("css:\n%s", css)
	}
	for _, bad := range []string{"@import", "http://", `\`} {
		if strings.Contains(css, bad) {
			t.Errorf("css has %q:\n%s", bad, css)
		}
	}
	if len(warns) != 1 {
		t.Errorf("warns %v", warns)
	}
	os.Remove(filepath.Join(dir, "viewer.css"))
	if _, warns = th.CSS(); len(warns) != 1 {
		t.Errorf("missing file: %v", warns)
	}
}

func TestContrastMath(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"#000", "#fff", 21},
		{"#fff", "#fff", 1},
		{"rgb(0, 0, 0)", "hsl(0, 0%, 100%)", 21},
		{"#777777", "#ffffff", 4.48},
	}
	for _, c := range cases {
		r, ok := contrast(c.a, c.b)
		if !ok || r < c.want-0.02 || r > c.want+0.02 {
			t.Errorf("%s/%s = %.2f %v, want %.2f", c.a, c.b, r, ok, c.want)
		}
	}
}

func TestServerTheme(t *testing.T) {
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s.UserConfig = filepath.Join(dir, "config")
	writeFile(t, s.UserConfig, "theme: paper\ntheme.fg: #fbfaf0\n")
	h := s.Handler()
	code, body := get(t, h, "GET", "/static/theme.css")
	if code != 200 || !strings.Contains(body, "/* llmw theme: paper */") || !strings.Contains(body, "--fg: #fbfaf0;") {
		t.Errorf("%d\n%s", code, body)
	}
	_, page := get(t, h, "GET", "/")
	if !strings.Contains(page, `href="/static/theme.css"`) || !strings.Contains(page, "테마 경고") {
		t.Errorf("page has no theme link or warnings")
	}
	if code, _ := get(t, h, "POST", "/static/theme.css"); code != 405 {
		t.Errorf("POST = %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, ".llmw", "theme.css")); err == nil {
		t.Error("viewer wrote into the wiki")
	}
}
