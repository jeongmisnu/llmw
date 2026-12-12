package viewer

// 테마: 사용자가 뷰어 모습(색·글꼴·글자 크기·밀도·너비·라이트/다크)을 바꾼다.
// 설정은 `theme*` 줄이고, 순서는 --theme > 사용자 설정 > 위키 .llmw/config > 기본.
// 결과는 /static/theme.css 하나로, style.css 다음에 실린다. 인라인 스타일·외부 리소스는 없다 (CSP 그대로).
// 값은 형식을 검사해서 넣는다. 위키 파일은 읽기만 한다.

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// 테마 출처 (설정 화면에서 값이 어디서 왔는지 보여 줄 때 쓴다).
const (
	FromDefault = "default"
	FromPreset  = "preset"
	FromWiki    = "wiki"
	FromUser    = "user"
	FromFlag    = "flag"
)

// colorTokens는 라이트·다크 값을 따로 가질 수 있는 색 이름. style.css의 --이름과 같다.
var colorTokens = []string{
	"bg", "panel", "fg", "muted", "line", "accent", "code",
	"ok", "ok-bg", "warn", "warn-bg", "info", "info-bg", "off", "off-bg", "bad",
}

// 색이 아닌 토큰과 그 형식.
var otherTokens = map[string]string{
	"font-body":     "font",
	"font-mono":     "font",
	"font-size":     "size",
	"line-height":   "number",
	"content-width": "length",
	"side-width":    "length",
}

// defaultLight·defaultDark는 style.css의 기본값과 같다 (TestThemeDefaultsMatchCSS가 확인). 대비 검사에 쓴다.
var defaultLight = map[string]string{
	"bg": "#fbfaf8", "panel": "#f2f0ec", "fg": "#1f1f1d", "muted": "#6b6862", "line": "#e2ded7",
	"accent": "#2f5fb3", "code": "#efece6",
	"ok": "#2e7d4f", "ok-bg": "#e3f2e8", "warn": "#9a6400", "warn-bg": "#fbefd6",
	"info": "#2f5fb3", "info-bg": "#e3ebf8", "off": "#7a7670", "off-bg": "#ecebe8", "bad": "#a33a3a",
}

var defaultDark = map[string]string{
	"bg": "#1b1b1a", "panel": "#232321", "fg": "#e9e6e1", "muted": "#9c978f", "line": "#34332f",
	"accent": "#8fb3f0", "code": "#2b2a27",
	"ok": "#7fcf9c", "ok-bg": "#1f3428", "warn": "#e8bd6a", "warn-bg": "#3a2f1a",
	"info": "#8fb3f0", "info-bg": "#1f2a3d", "off": "#a19c95", "off-bg": "#2c2b28", "bad": "#e08a8a",
}

// Presets는 기본으로 들어 있는 테마. 값은 설정 줄과 같은 키 (theme. 뒤 부분).
var Presets = map[string]map[string]string{
	"default": {},
	"paper": {
		"bg": "#f7f3ea", "panel": "#efe9dc", "fg": "#2a2620", "muted": "#6a6254", "line": "#ddd5c4",
		"accent": "#8a4b1f", "code": "#ebe4d4", "info": "#2f5a9e",
		"dark.bg": "#1e1c18", "dark.panel": "#26231e", "dark.fg": "#e8e2d6", "dark.muted": "#a39b8c",
		"dark.line": "#3a362e", "dark.accent": "#d9a273", "dark.code": "#2e2a24", "dark.off-bg": "#302c25",
		"font-body": `"Iowan Old Style", "Apple Garamond", Georgia, "Noto Serif KR", AppleMyungjo, serif`,
		"font-size": "16px", "line-height": "1.75",
	},
	"contrast": {
		"bg": "#ffffff", "panel": "#f3f3f3", "fg": "#000000", "muted": "#3d3d3d", "line": "#8a8a8a",
		"accent": "#0040a8", "code": "#ececec",
		"ok": "#1d5c36", "ok-bg": "#e3f2e8", "warn": "#6b4500", "warn-bg": "#fbefd6",
		"info": "#0040a8", "info-bg": "#e3ebf8", "off": "#444444", "off-bg": "#e8e8e8", "bad": "#8f1f1f",
		"dark.bg": "#000000", "dark.panel": "#111111", "dark.fg": "#ffffff", "dark.muted": "#cfcfcf",
		"dark.line": "#777777", "dark.accent": "#9cc2ff", "dark.code": "#1a1a1a",
		"dark.ok": "#9be3b5", "dark.ok-bg": "#10261a", "dark.warn": "#ffd27a", "dark.warn-bg": "#2d2310",
		"dark.info": "#9cc2ff", "dark.info-bg": "#101c30", "dark.off": "#d0d0d0", "dark.off-bg": "#222222",
		"dark.bad": "#ff9e9e",
	},
	"compact": {
		"density": "compact", "font-size": "14px",
	},
}

// PresetNames는 프리셋 이름을 정해진 순서로.
var PresetNames = []string{"default", "paper", "contrast", "compact"}

// Theme은 합쳐진 테마 설정.
type Theme struct {
	Preset   string
	Values   map[string]string // 키(theme. 뒤) → 값. 검사를 통과한 것만
	Sources  map[string]string // 키 → From*
	CSSFile  string            // 사용자 CSS 파일 (절대 경로), 없으면 ""
	Warnings []string
}

// ThemeConfig는 테마를 읽을 곳.
type ThemeConfig struct {
	Flag       string // --theme 값
	UserConfig string // 사용자 설정 파일 경로
	WikiRoot   string // 위키 루트 (.llmw/config를 읽는다)
}

// configLine은 설정 파일의 theme 줄 하나.
type configLine struct {
	key, val string
}

// readThemeLines는 `key: value` 설정 파일에서 theme 줄만 읽는다. 없는 파일은 빈 목록.
func readThemeLines(file string) []configLine {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []configLine
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k != "theme" && !strings.HasPrefix(k, "theme.") {
			continue
		}
		v = strings.TrimSpace(stripComment(v))
		out = append(out, configLine{k, v})
	}
	return out
}

// stripComment는 따옴표 밖의 " #" 뒤를 지운다. 색 값 #fff는 지우지 않는다.
func stripComment(v string) string {
	in := byte(0)
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case in != 0:
			if c == in {
				in = 0
			}
		case c == '"' || c == '\'':
			in = c
		case c == '#' && (i == 0 || v[i-1] == ' ' || v[i-1] == '\t') && !isHexAfter(v[i:]):
			return v[:i]
		}
	}
	return v
}

var hexStart = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}\b`)

func isHexAfter(s string) bool { return hexStart.MatchString(s) }

// LoadTheme은 설정을 읽어 테마를 만든다. 잘못된 값은 버리고 Warnings에 남긴다.
func LoadTheme(c ThemeConfig) *Theme {
	th := &Theme{Preset: "default", Values: map[string]string{}, Sources: map[string]string{}}
	var wikiLines, userLines []configLine
	if c.WikiRoot != "" {
		wikiLines = readThemeLines(filepath.Join(c.WikiRoot, ".llmw", "config"))
	}
	if c.UserConfig != "" {
		userLines = readThemeLines(c.UserConfig)
	}

	// 프리셋: 뒤에 오는 것이 이긴다.
	presetFrom := FromDefault
	pick := func(name, from string) {
		if name == "" {
			return
		}
		if _, ok := Presets[name]; !ok {
			th.warn(fmt.Sprintf(T("theme: unknown preset %q (presets: %s)"), name, strings.Join(PresetNames, ", ")))
			return
		}
		th.Preset, presetFrom = name, from
	}
	for _, l := range wikiLines {
		if l.key == "theme" {
			pick(l.val, FromWiki)
		}
	}
	for _, l := range userLines {
		if l.key == "theme" {
			pick(l.val, FromUser)
		}
	}
	pick(c.Flag, FromFlag)
	for k, v := range Presets[th.Preset] {
		th.Values[k], th.Sources[k] = v, FromPreset
	}
	if th.Preset != "default" {
		th.Sources[""] = presetFrom
	}

	apply := func(lines []configLine, from, base string) {
		for _, l := range lines {
			if l.key == "theme" {
				continue
			}
			k := strings.TrimPrefix(l.key, "theme.")
			if k == "css" {
				p := expandPath(l.val, base)
				if p == "" {
					continue
				}
				th.CSSFile, th.Sources["css"] = p, from
				continue
			}
			if err := checkToken(k, l.val); err != "" {
				th.warn(fmt.Sprintf(T("theme: %s: %s"), l.key, err))
				continue
			}
			th.Values[k], th.Sources[k] = l.val, from
		}
	}
	apply(wikiLines, FromWiki, c.WikiRoot)
	userBase := ""
	if c.UserConfig != "" {
		userBase = filepath.Dir(c.UserConfig)
	}
	apply(userLines, FromUser, userBase)
	th.checkContrast()
	return th
}

func (th *Theme) warn(s string) { th.Warnings = append(th.Warnings, s) }

func expandPath(p, base string) string {
	p = strings.Trim(p, `"'`)
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(h, strings.TrimPrefix(p, "~"))
		}
	}
	if !filepath.IsAbs(p) && base != "" {
		p = filepath.Join(base, p)
	}
	return p
}

var (
	reHex    = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	reFunc   = regexp.MustCompile(`^(rgb|rgba|hsl|hsla)\([0-9.,%\s/deg+-]+\)$`)
	reLength = regexp.MustCompile(`^\d+(\.\d+)?(px|rem|em|ch|%)$`)
	reSize   = regexp.MustCompile(`^\d+(\.\d+)?px$`)
	reNumber = regexp.MustCompile(`^\d+(\.\d+)?$`)
	reFont   = regexp.MustCompile(`^[\p{L}\p{N} _\-,."']+$`)
)

// checkToken은 키와 값을 검사한다. 문제가 있으면 사용자에게 보일 설명, 없으면 "".
func checkToken(k, v string) string {
	switch k {
	case "mode":
		if v == "auto" || v == "light" || v == "dark" {
			return ""
		}
		return fmt.Sprintf(T("%q is not auto, light or dark"), v)
	case "density":
		if v == "comfortable" || v == "compact" {
			return ""
		}
		return fmt.Sprintf(T("%q is not comfortable or compact"), v)
	}
	name := strings.TrimPrefix(k, "dark.")
	if isColorToken(name) {
		if reHex.MatchString(v) || reFunc.MatchString(v) {
			return ""
		}
		return fmt.Sprintf(T("%q is not a color (#rrggbb, rgb() or hsl())"), v)
	}
	if name != k {
		return T("unknown key")
	}
	switch otherTokens[k] {
	case "font":
		if reFont.MatchString(v) && strings.Count(v, `"`)%2 == 0 && strings.Count(v, `'`)%2 == 0 {
			return ""
		}
		return fmt.Sprintf(T("%q is not a list of font names"), v)
	case "size":
		if reSize.MatchString(v) {
			if n, _ := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64); n >= 10 && n <= 32 {
				return ""
			}
		}
		return fmt.Sprintf(T("%q is not a size between 10px and 32px"), v)
	case "number":
		if reNumber.MatchString(v) {
			if n, _ := strconv.ParseFloat(v, 64); n >= 1 && n <= 3 {
				return ""
			}
		}
		return fmt.Sprintf(T("%q is not a number between 1 and 3"), v)
	case "length":
		if reLength.MatchString(v) {
			return ""
		}
		return fmt.Sprintf(T("%q is not a length (px, rem, em, ch or %%)"), v)
	}
	return T("unknown key")
}

func isColorToken(k string) bool {
	for _, c := range colorTokens {
		if c == k {
			return true
		}
	}
	return false
}

// modeColors는 한 모드에서 테마가 바꾼 색만. 라이트는 X, 다크는 dark.X.
func (th *Theme) modeColors(dark bool) map[string]string {
	out := map[string]string{}
	for _, k := range colorTokens {
		key := k
		if dark {
			key = "dark." + k
		}
		if v, ok := th.Values[key]; ok {
			out[k] = v
		}
	}
	return out
}

// colors는 한 모드의 최종 색: 바꾼 색 > 그 모드의 기본.
func (th *Theme) colors(dark bool) map[string]string {
	base := defaultLight
	if dark {
		base = defaultDark
	}
	return merge(base, th.modeColors(dark))
}

// 대비 검사할 짝: 글자, 배경, 필요한 비율.
var contrastPairs = []struct {
	fg, bg string
	min    float64
}{
	{"fg", "bg", 4.5}, {"fg", "panel", 4.5}, {"muted", "bg", 4.5}, {"muted", "panel", 4.5},
	{"accent", "bg", 4.5},
	{"ok", "ok-bg", 4.5}, {"warn", "warn-bg", 4.5}, {"info", "info-bg", 4.5}, {"off", "off-bg", 4.5},
	{"bad", "bg", 4.5},
}

// checkContrast는 쓰이는 모드에서 테마가 바꾼 색이 든 짝만 WCAG AA 기준으로 검사한다.
func (th *Theme) checkContrast() {
	mode := th.Values["mode"]
	for _, dark := range []bool{false, true} {
		if (mode == "light" && dark) || (mode == "dark" && !dark) {
			continue
		}
		label := T("light")
		if dark {
			label = T("dark")
		}
		c, changed := th.colors(dark), th.modeColors(dark)
		for _, p := range contrastPairs {
			if _, a := changed[p.fg]; !a {
				if _, b := changed[p.bg]; !b {
					continue
				}
			}
			r, ok := contrast(c[p.fg], c[p.bg])
			if !ok || r >= p.min {
				continue
			}
			th.warn(fmt.Sprintf(T("theme (%s): %s on %s has contrast %.1f:1, below %.1f:1"), label, p.fg, p.bg, r, p.min))
		}
	}
}

// FocusFallback은 accent가 배경과 3:1이 안 되면 true (포커스 테두리를 fg로 바꾼다).
func (th *Theme) focusFallback(dark bool) bool {
	c := th.colors(dark)
	r, ok := contrast(c["accent"], c["bg"])
	return ok && r < 3
}

// contrast는 두 색의 WCAG 대비 비율. 읽을 수 없는 색이면 ok=false.
func contrast(a, b string) (float64, bool) {
	la, ok1 := luminance(a)
	lb, ok2 := luminance(b)
	if !ok1 || !ok2 {
		return 0, false
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), true
}

func luminance(c string) (float64, bool) {
	r, g, b, ok := parseColor(c)
	if !ok {
		return 0, false
	}
	lin := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b), true
}

// parseColor는 #rgb(a)·#rrggbb(aa)·rgb()·hsl()을 0~1 RGB로. 투명도는 무시한다.
func parseColor(c string) (r, g, b float64, ok bool) {
	c = strings.TrimSpace(c)
	if reHex.MatchString(c) {
		h := c[1:]
		if len(h) == 3 || len(h) == 4 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		v, err := strconv.ParseUint(h[:6], 16, 32)
		if err != nil {
			return 0, 0, 0, false
		}
		return float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255, true
	}
	open := strings.IndexByte(c, '(')
	if open < 0 || !strings.HasSuffix(c, ")") {
		return 0, 0, 0, false
	}
	fn := c[:open]
	args := strings.FieldsFunc(c[open+1:len(c)-1], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(args) < 3 {
		return 0, 0, 0, false
	}
	num := func(s string, scale float64) (float64, bool) {
		pct := strings.HasSuffix(s, "%")
		s = strings.TrimSuffix(strings.TrimSuffix(s, "%"), "deg")
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		if pct {
			return v / 100, true
		}
		return v / scale, true
	}
	switch fn {
	case "rgb", "rgba":
		var ok1, ok2, ok3 bool
		r, ok1 = num(args[0], 255)
		g, ok2 = num(args[1], 255)
		b, ok3 = num(args[2], 255)
		return clamp(r), clamp(g), clamp(b), ok1 && ok2 && ok3
	case "hsl", "hsla":
		h, ok1 := num(args[0], 1)
		s, ok2 := num(args[1], 100)
		l, ok3 := num(args[2], 100)
		if !(ok1 && ok2 && ok3) {
			return 0, 0, 0, false
		}
		if strings.HasSuffix(args[0], "%") {
			h *= 360
		}
		r, g, b = hslToRGB(math.Mod(math.Mod(h, 360)+360, 360), clamp(s), clamp(l))
		return r, g, b, true
	}
	return 0, 0, 0, false
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func hslToRGB(h, s, l float64) (float64, float64, float64) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	return r + m, g + m, b + m
}

var (
	reImport = regexp.MustCompile(`(?i)@import[^;]*;?`)
	reURL    = regexp.MustCompile(`(?i)url\s*\([^)]*\)`)
	reEscape = regexp.MustCompile(`\\`)
)

// maxCSSFile은 사용자 CSS 파일의 최대 크기.
const maxCSSFile = 256 << 10

// CSS는 /static/theme.css 내용과 그때 생긴 경고. 사용자 CSS 파일은 요청마다 다시 읽는다.
func (th *Theme) CSS() (string, []string) {
	var warns []string
	var b strings.Builder
	b.WriteString("/* llmw theme: " + th.Preset + " */\n")
	mode := th.Values["mode"]

	common := map[string]string{}
	for k, v := range th.Values {
		if k != "mode" && k != "density" && !strings.HasPrefix(k, "dark.") && !isColorToken(k) {
			common[k] = v
		}
	}
	if th.Values["density"] == "compact" {
		common["row-pad"], common["nav-pad"] = "4px", "3px"
	}
	light, dark := th.modeColors(false), th.modeColors(true)
	// style.css는 다크 색을 @media 안에 둔다. 같은 :root 규칙이라 뒤에 오는 이 파일이 이기므로,
	// 자동 모드의 라이트 색은 라이트일 때만 적용되게 @media로 감싼다.
	switch mode {
	case "light":
		writeVars(&b, ":root", merge(common, fill(defaultLight, light)), th.focusFallback(false))
		b.WriteString(":root { color-scheme: light; }\n")
	case "dark":
		writeVars(&b, ":root", merge(common, fill(defaultDark, dark)), th.focusFallback(true))
		b.WriteString(":root { color-scheme: dark; }\n")
	default:
		writeVars(&b, ":root", common, false)
		if len(light) > 0 || th.focusFallback(false) {
			writeVars(&b, "@media (prefers-color-scheme: light) { :root", light, th.focusFallback(false))
			b.WriteString("}\n")
		}
		if len(dark) > 0 || th.focusFallback(true) {
			writeVars(&b, "@media (prefers-color-scheme: dark) { :root", dark, th.focusFallback(true))
			b.WriteString("}\n")
		}
	}

	if th.CSSFile != "" {
		data, err := os.ReadFile(th.CSSFile)
		switch {
		case err != nil:
			warns = append(warns, fmt.Sprintf(T("theme: cannot read %s"), th.CSSFile))
		case len(data) > maxCSSFile:
			warns = append(warns, fmt.Sprintf(T("theme: %s is larger than 256 KB, not used"), th.CSSFile))
		default:
			css, removed := cleanCSS(string(data))
			if removed {
				warns = append(warns, fmt.Sprintf(T("theme: %s: removed @import, url() and escapes (outside resources are not loaded)"), th.CSSFile))
			}
			b.WriteString("\n/* " + filepath.Base(th.CSSFile) + " */\n")
			b.WriteString(css)
			b.WriteString("\n")
		}
	}
	return b.String(), warns
}

// cleanCSS는 사용자 CSS에서 외부 리소스를 부를 수 있는 것(@import, url(), 역슬래시 이스케이프)을 뺀다.
func cleanCSS(s string) (string, bool) {
	out := reImport.ReplaceAllString(s, "")
	out = reURL.ReplaceAllString(out, "none")
	out = reEscape.ReplaceAllString(out, "")
	out = strings.ReplaceAll(out, "</", "<\\/")
	return out, out != s
}

func merge(a, b map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

// fill은 base에 over를 덮은 색 전체.
func fill(base, over map[string]string) map[string]string {
	return merge(base, over)
}

func writeVars(b *strings.Builder, sel string, vars map[string]string, focusFG bool) {
	if len(vars) == 0 && !focusFG {
		return
	}
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b.WriteString(sel + " {")
	for _, k := range keys {
		b.WriteString(" --" + k + ": " + vars[k] + ";")
	}
	if focusFG {
		b.WriteString(" --focus: var(--fg);")
	}
	b.WriteString(" }\n")
}

// ConfigLines는 지금 테마를 만드는 설정 줄 (사용자 설정 파일용). 설정 화면에 보여 주거나 저장할 때 쓴다.
func (th *Theme) ConfigLines() []string {
	var out []string
	if th.Preset != "default" {
		out = append(out, "theme: "+th.Preset)
	}
	keys := make([]string, 0, len(th.Values))
	for k := range th.Values {
		if th.Sources[k] != FromPreset {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, "theme."+k+": "+th.Values[k])
	}
	if th.CSSFile != "" {
		out = append(out, "theme.css: "+th.CSSFile)
	}
	return out
}
