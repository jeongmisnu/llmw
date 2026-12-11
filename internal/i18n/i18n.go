// Package i18n picks the language of user-facing output and translates messages.
//
// Source strings in the code are English. Each other language is one file,
// locales/<lang>.po, that maps an English message (msgid) to its translation (msgstr).
// A message with no translation falls back to English. See TRANSLATING.md.
package i18n

import (
	"bufio"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Default is the language used when nothing else picks one. It is also the language of the source strings.
const Default = "en"

// EnvLang is the environment variable that picks the language (for example LLMW_LANG=ko).
const EnvLang = "LLMW_LANG"

//go:embed locales/*.po
var localeFS embed.FS

var (
	mu       sync.RWMutex
	current  = Default
	catalogs = map[string]map[string]string{}
	loadOnce sync.Once
	loadErr  error
)

func load() {
	entries, err := localeFS.ReadDir("locales")
	if err != nil {
		loadErr = err
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".po") {
			continue
		}
		b, err := localeFS.ReadFile("locales/" + name)
		if err != nil {
			loadErr = err
			return
		}
		m, err := ParsePO(string(b))
		if err != nil {
			loadErr = fmt.Errorf("locales/%s: %w", name, err)
			return
		}
		catalogs[strings.TrimSuffix(name, ".po")] = m
	}
}

func catalog(lang string) map[string]string {
	loadOnce.Do(load)
	return catalogs[lang]
}

// LoadError reports a broken locale file (tests use it).
func LoadError() error { loadOnce.Do(load); return loadErr }

// Languages lists the supported language codes: the default first, then the locale files.
func Languages() []string {
	loadOnce.Do(load)
	out := []string{Default}
	var rest []string
	for l := range catalogs {
		if l != Default {
			rest = append(rest, l)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// Catalog returns a copy of one language's messages (tests and tools use it).
func Catalog(lang string) map[string]string {
	src := catalog(lang)
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// Supported reports whether lang has a locale file (or is the default).
func Supported(lang string) bool {
	return lang == Default || catalog(lang) != nil
}

// Set picks the output language. An unsupported language leaves the current one and returns false.
func Set(lang string) bool {
	lang = Normalize(lang)
	if !Supported(lang) {
		return false
	}
	mu.Lock()
	current = lang
	mu.Unlock()
	return true
}

// Lang is the current output language.
func Lang() string {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

// T translates an English message into the current language.
// Pass a constant string so that the message can be found in the locale files.
func T(msg string) string {
	l := Lang()
	if l == Default {
		return msg
	}
	if s, ok := catalog(l)[msg]; ok && s != "" {
		return s
	}
	return msg
}

// Normalize turns a locale name into a language code: "ko_KR.UTF-8" → "ko", "EN" → "en".
func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "_-.@"); i >= 0 {
		s = s[:i]
	}
	return s
}

// Source says where the language came from (shown by `llmw where`).
type Source struct {
	Lang string
	From string
}

// Detect picks the language: flag, LLMW_LANG, `lang:` in the user config file,
// the system locale (LC_ALL, LC_MESSAGES, LANG; on Windows, the display language), then English.
// Values that name an unsupported language are skipped.
func Detect(flag string, getenv func(string) string, configFile string) Source {
	if getenv == nil {
		getenv = os.Getenv
	}
	try := func(v, from string) (Source, bool) {
		if v == "" {
			return Source{}, false
		}
		l := Normalize(v)
		if l == "c" || l == "posix" || !Supported(l) {
			return Source{}, false
		}
		return Source{l, from}, true
	}
	if s, ok := try(flag, "--lang"); ok {
		return s
	}
	if s, ok := try(getenv(EnvLang), EnvLang); ok {
		return s
	}
	if configFile != "" {
		if s, ok := try(ConfigLang(configFile), configFile); ok {
			return s
		}
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := getenv(k); v != "" {
			// The first one that is set decides, as in POSIX. An unsupported one means the default.
			if s, ok := try(v, k); ok {
				return s
			}
			return Source{Default, k}
		}
	}
	if s, ok := try(systemLocale(), SystemLocaleSource); ok {
		return s
	}
	return Source{Default, "default"}
}

// SystemLocaleSource is the Source.From of a language taken from the operating system
// (Windows has no LANG variable: llmw asks Windows for its display language).
const SystemLocaleSource = "Windows display language"

// systemLocale is the operating system's language when no locale variable is set.
// Only Windows answers (syslocale_windows.go); elsewhere the variables above are the system locale.
var systemLocale = func() string { return "" }

// ConfigFile is the user config file: $XDG_CONFIG_HOME/llmw/config or ~/.config/llmw/config.
func ConfigFile(getenv func(string) string) string {
	if getenv == nil {
		getenv = os.Getenv
	}
	if x := getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "llmw", "config")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "llmw", "config")
}

// ConfigLang reads `lang: <code>` from a `key: value` config file.
func ConfigLang(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.SplitN(sc.Text(), "#", 2)[0], ":")
		if ok && strings.TrimSpace(k) == "lang" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// ParsePO reads a small subset of the gettext PO format:
//
//	# comment
//	msgid "English message\n"
//	msgstr "번역\n"
//
// Strings use Go/C escapes and may continue on following lines that hold only a quoted string.
// An empty msgstr means "not translated yet".
func ParsePO(text string) (map[string]string, error) {
	m := map[string]string{}
	var id, str *strings.Builder
	var cur *strings.Builder
	flush := func(line int) error {
		if id == nil {
			return nil
		}
		if str == nil {
			return fmt.Errorf("line %d: msgid without msgstr", line)
		}
		k := id.String()
		if _, dup := m[k]; dup {
			return fmt.Errorf("line %d: duplicate msgid %q", line, k)
		}
		m[k] = str.String()
		id, str, cur = nil, nil, nil
		return nil
	}
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		n := i + 1
		l := strings.TrimSpace(raw)
		switch {
		case l == "" || strings.HasPrefix(l, "#"):
			continue
		case strings.HasPrefix(l, "msgid "):
			if err := flush(n); err != nil {
				return nil, err
			}
			id = &strings.Builder{}
			cur = id
			l = strings.TrimSpace(strings.TrimPrefix(l, "msgid "))
		case strings.HasPrefix(l, "msgstr "):
			if id == nil || str != nil {
				return nil, fmt.Errorf("line %d: msgstr without msgid", n)
			}
			str = &strings.Builder{}
			cur = str
			l = strings.TrimSpace(strings.TrimPrefix(l, "msgstr "))
		case strings.HasPrefix(l, `"`):
			if cur == nil {
				return nil, fmt.Errorf("line %d: string outside an entry", n)
			}
		default:
			return nil, fmt.Errorf("line %d: unexpected %q", n, l)
		}
		s, err := strconv.Unquote(l)
		if err != nil {
			return nil, fmt.Errorf("line %d: bad string %s: %v", n, l, err)
		}
		cur.WriteString(s)
	}
	if err := flush(len(lines)); err != nil {
		return nil, err
	}
	return m, nil
}
