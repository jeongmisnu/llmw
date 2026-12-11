package i18n

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// These patterns find the English messages in the source:
//   - T("...") in Go code
//   - usage: "..." and summary: "..." in command registrations (translated when printed)
//   - {{t "..."}} and (t "...") in viewer templates
var (
	goCallRE   = regexp.MustCompile(`\bT\(("(?:[^"\\]|\\.)*")\)`)
	goWikiRE   = regexp.MustCompile(`\bC(?:List)?\(("(?:[^"\\]|\\.)*")\)`)
	goFieldRE  = regexp.MustCompile(`\b(?:usage|summary): ("(?:[^"\\]|\\.)*")`)
	tmplCallRE = regexp.MustCompile(`\bt ("(?:[^"\\]|\\.)*")`)
	verbRE     = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
)

// sourceMessages walks internal/ and returns the messages that must be translated,
// and the Go sources (messages passed through a variable, such as status names, appear there as literals).
func sourceMessages(t *testing.T, wikiTexts bool) (map[string]string, map[string]bool) {
	t.Helper()
	msgs := map[string]string{}
	lits := map[string]bool{}
	root := ".."
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		isGo := strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go")
		isTmpl := strings.HasSuffix(p, ".html")
		if !isGo && !isTmpl {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		src := string(b)
		add := func(re *regexp.Regexp) {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				s, err := strconv.Unquote(m[1])
				if err != nil {
					t.Errorf("%s: cannot read %s: %v", p, m[1], err)
					continue
				}
				msgs[s] = p
			}
		}
		if isGo && wikiTexts {
			add(goWikiRE)
			lits[src] = true
		} else if isGo {
			add(goCallRE)
			add(goFieldRE)
			lits[src] = true
		} else if !wikiTexts {
			add(tmplCallRE)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return msgs, lits
}

func inSource(srcs map[string]bool, id string) bool {
	q := strconv.Quote(id)
	for s := range srcs {
		if strings.Contains(s, q) {
			return true
		}
	}
	return false
}

func hasLetters(s string) bool { return regexp.MustCompile(`[A-Za-z]`).MatchString(s) }

func verbs(s string) []string {
	return verbRE.FindAllString(s, -1) // order matters: the arguments are passed in English order
}

// Every locale must translate every message, keep the same printf verbs, and carry no stale entries.
func TestCatalogsComplete(t *testing.T) {
	if err := LoadError(); err != nil {
		t.Fatal(err)
	}
	msgs, lits := sourceMessages(t, false)
	for _, lang := range Languages() {
		if lang != Default {
			checkCatalog(t, lang+".po", Catalog(lang), msgs, lits)
		}
	}
}

// Every wiki language must translate every wiki text (C("..."), CList("...")) in the same way.
func TestWikiCatalogsComplete(t *testing.T) {
	if err := ContentLoadError(); err != nil {
		t.Fatal(err)
	}
	msgs, lits := sourceMessages(t, true)
	for _, lang := range ContentLanguages() {
		if lang != Default {
			checkCatalog(t, "content/"+lang+"/wiki.po", ContentCatalog(lang), msgs, lits)
		}
	}
}

func checkCatalog(t *testing.T, name string, cat map[string]string, msgs map[string]string, lits map[string]bool) {
	t.Helper()
	{
		var missing []string
		for m, file := range msgs {
			if !hasLetters(m) {
				continue // e.g. usage lines with no words to translate
			}
			if cat[m] == "" {
				missing = append(missing, file+": "+strconv.Quote(m))
			}
		}
		sort.Strings(missing)
		for _, m := range missing {
			t.Errorf("%s: missing translation for %s", name, m)
		}
		for id, str := range cat {
			if _, ok := msgs[id]; !ok && !inSource(lits, id) {
				t.Errorf("%s: msgid not used in the source: %q", name, id)
			}
			if str == "" {
				continue
			}
			if a, b := verbs(id), verbs(str); strings.Join(a, " ") != strings.Join(b, " ") {
				t.Errorf("%s: printf verbs differ for %q: %v vs %v", name, id, a, b)
			}
		}
	}
}

func TestDetect(t *testing.T) {
	old := systemLocale
	defer func() { systemLocale = old }()
	systemLocale = func() string { return "" }
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	os.WriteFile(cfg, []byte("wiki: /x\nlang: ko # 한국어\n"), 0o644)
	cases := []struct {
		flag string
		env  map[string]string
		cfg  string
		want Source
	}{
		{"", nil, "", Source{"en", "default"}},
		{"ko", map[string]string{"LLMW_LANG": "en"}, "", Source{"ko", "--lang"}},
		{"", map[string]string{"LLMW_LANG": "ko_KR"}, "", Source{"ko", "LLMW_LANG"}},
		{"", map[string]string{"LANG": "en_US.UTF-8"}, cfg, Source{"ko", cfg}},
		{"", map[string]string{"LANG": "ko_KR.UTF-8"}, "", Source{"ko", "LANG"}},
		{"", map[string]string{"LC_ALL": "fr_FR.UTF-8", "LANG": "ko_KR.UTF-8"}, "", Source{"en", "LC_ALL"}},
		{"", map[string]string{"LANG": "C"}, "", Source{"en", "LANG"}},
		{"xx", map[string]string{"LLMW_LANG": "ko"}, "", Source{"ko", "LLMW_LANG"}},
	}
	for i, c := range cases {
		if got := Detect(c.flag, env(c.env), c.cfg); got != c.want {
			t.Errorf("case %d: got %+v, want %+v", i, got, c.want)
		}
	}
	// Windows: no locale variable, so the display language decides; a variable still wins.
	systemLocale = func() string { return "ko-KR" }
	if got := Detect("", env(nil), ""); got != (Source{"ko", SystemLocaleSource}) {
		t.Errorf("windows: got %+v", got)
	}
	if got := Detect("", env(map[string]string{"LANG": "en_US.UTF-8"}), ""); got != (Source{"en", "LANG"}) {
		t.Errorf("windows with LANG: got %+v", got)
	}
	systemLocale = func() string { return "fr-FR" }
	if got := Detect("", env(nil), ""); got != (Source{"en", "default"}) {
		t.Errorf("windows fr: got %+v", got)
	}
}

func TestTranslate(t *testing.T) {
	defer Set(Default)
	Set("ko")
	if got := T("nothing to do"); got != "손볼 것 없음" {
		t.Errorf("ko: %q", got)
	}
	if got := T("a message nobody translated"); got != "a message nobody translated" {
		t.Errorf("fallback: %q", got)
	}
	if Set("xx") || Lang() != "ko" {
		t.Error("unsupported language must not change the current one")
	}
	Set("en")
	if got := T("nothing to do"); got != "nothing to do" {
		t.Errorf("en: %q", got)
	}
}

func TestParsePO(t *testing.T) {
	m, err := ParsePO("# c\nmsgid \"a\\n\"\nmsgstr \"\"\n\"b\"\n\"c\\n\"\n\nmsgid \"x\"\nmsgstr \"\"\n")
	if err != nil {
		t.Fatal(err)
	}
	if m["a\n"] != "bc\n" || m["x"] != "" {
		t.Fatalf("%q", m)
	}
	for _, bad := range []string{"msgid \"a\"\n", "msgstr \"a\"\n", "msgid \"a\"\nmsgstr \"b\"\nmsgid \"a\"\nmsgstr \"c\"\n", "msgid a\nmsgstr \"b\"\n"} {
		if _, err := ParsePO(bad); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}
