package i18n

// Wiki content language: the language of what llmw writes into a wiki and of what the AI reads
// (templates, INDEX.md, change history, writing rules, llmw guide, llmw context, the AGENTS.md block).
// It belongs to the wiki (`lang:` in <wiki>/.llmw/config), not to the user, so that every user
// of a shared wiki writes the same document format.
//
// Each language is a folder content/<lang>/:
//   wiki.po            short texts, as in locales/ (English msgid → translation). Not needed for English.
//   templates/*.md     document templates for llmw new
//   guide.md rules.md  llmw guide, llmw guide rules
//   dict.md            llmw guide dict (search dictionary rules)
//   AGENTS.md          entry file of a new wiki
//   agents-block.md    block that llmw link writes into a code repository's AGENTS.md
// A missing file or text falls back to English.

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
)

// LegacyContent is the language of a wiki whose config names none: wikis made before
// languages existed were written in Korean.
const LegacyContent = "ko"

//go:embed content
var contentFS embed.FS

var (
	contentMu       sync.RWMutex
	contentCurrent  = LegacyContent
	contentOnce     sync.Once
	contentCatalogs = map[string]map[string]string{}
	contentErr      error
)

func loadContent() {
	entries, err := contentFS.ReadDir("content")
	if err != nil {
		contentErr = err
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m := map[string]string{}
		if b, err := contentFS.ReadFile("content/" + e.Name() + "/wiki.po"); err == nil {
			if m, err = ParsePO(string(b)); err != nil {
				contentErr = fmt.Errorf("content/%s/wiki.po: %w", e.Name(), err)
				return
			}
		}
		contentCatalogs[e.Name()] = m
	}
}

func contentCatalog(lang string) (map[string]string, bool) {
	contentOnce.Do(loadContent)
	m, ok := contentCatalogs[lang]
	return m, ok
}

// ContentLoadError reports a broken content file (tests use it).
func ContentLoadError() error { contentOnce.Do(loadContent); return contentErr }

// ContentLanguages lists the wiki languages: English first.
func ContentLanguages() []string {
	contentOnce.Do(loadContent)
	out := []string{Default}
	var rest []string
	for l := range contentCatalogs {
		if l != Default {
			rest = append(rest, l)
		}
	}
	sort.Strings(rest)
	return append(out, rest...)
}

// ContentSupported reports whether lang has a content folder.
func ContentSupported(lang string) bool {
	_, ok := contentCatalog(Normalize(lang))
	return ok
}

// ContentCatalog returns a copy of one wiki language's texts (tests use it).
func ContentCatalog(lang string) map[string]string {
	src, _ := contentCatalog(lang)
	out := make(map[string]string, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

// SetContent picks the wiki language. Empty means LegacyContent; an unknown code leaves
// the current language and returns false.
func SetContent(lang string) bool {
	lang = Normalize(lang)
	if lang == "" {
		lang = LegacyContent
	}
	if !ContentSupported(lang) {
		return false
	}
	contentMu.Lock()
	contentCurrent = lang
	contentMu.Unlock()
	return true
}

// ContentLang is the current wiki language.
func ContentLang() string {
	contentMu.RLock()
	defer contentMu.RUnlock()
	return contentCurrent
}

// C translates an English wiki text into the current wiki language.
func C(msg string) string { return CIn(ContentLang(), msg) }

// CIn translates an English wiki text into lang.
func CIn(lang, msg string) string {
	if m, _ := contentCatalog(lang); m != nil {
		if s := m[msg]; s != "" {
			return s
		}
	}
	return msg
}

// CAll is msg in every wiki language (English first, no duplicates). Parsers use it to read
// files written in any language, such as change history.
func CAll(msg string) []string {
	out := []string{msg}
	for _, l := range ContentLanguages() {
		if s := CIn(l, msg); s != msg && !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// CList splits a comma-separated list text (such as the relative time words) of the current wiki language.
func CList(msg string) []string {
	var out []string
	for _, s := range strings.Split(C(msg), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ContentFile is a file of the current wiki language pack (e.g. "templates/adr.md", "guide.md"),
// falling back to English.
func ContentFile(name string) (string, error) { return ContentFileIn(ContentLang(), name) }

// ContentFileIn is ContentFile for a given language.
func ContentFileIn(lang, name string) (string, error) {
	if b, err := contentFS.ReadFile("content/" + lang + "/" + name); err == nil {
		return string(b), nil
	}
	b, err := contentFS.ReadFile("content/" + Default + "/" + name)
	return string(b), err
}

// ContentFiles lists the files of one wiki language pack (tests use it).
func ContentFiles(lang string) []string {
	var out []string
	_ = fs.WalkDir(contentFS, "content/"+lang, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, strings.TrimPrefix(p, "content/"+lang+"/"))
		}
		return nil
	})
	sort.Strings(out)
	return out
}
