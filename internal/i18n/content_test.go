package i18n

import (
	"strings"
	"testing"
)

// Every wiki language has the same files as English.
func TestContentFiles(t *testing.T) {
	want := ContentFiles(Default)
	if len(want) == 0 {
		t.Fatal("no English wiki files")
	}
	for _, lang := range ContentLanguages() {
		have := map[string]bool{}
		for _, f := range ContentFiles(lang) {
			have[f] = true
		}
		for _, f := range want {
			if !have[f] {
				t.Errorf("content/%s: missing %s", lang, f)
			}
		}
	}
}

// The code finds sections and lines of documents by the texts in wiki.po, so a language's
// templates must use exactly those texts.
func TestTemplatesMatchWikiTexts(t *testing.T) {
	file := func(lang, name string) string {
		s, err := ContentFileIn(lang, name)
		if err != nil {
			t.Fatalf("%s/%s: %v", lang, name, err)
		}
		return s
	}
	for _, lang := range ContentLanguages() {
		c := func(msg string) string { return CIn(lang, msg) }
		checks := []struct{ file, text string }{
			{"templates/adr.md", "\n## " + c("Alternatives considered") + "\n"},
			{"templates/adr.md", "| " + c("Alternative") + " |"},
			{"templates/adr.md", "summary: " + c("one-line summary for the index") + "\n"},
			{"templates/spec.md", "\n## " + c("Content") + "\n"},
			{"templates/spec.md", "\n## " + c("Not doing") + "\n"},
			{"templates/spec.md", c("rejected alternative, with its reason")},
			{"templates/plan.md", "\n## " + c("Not doing") + "\n"},
			{"templates/log.md", "\n" + c("- Next:")},
			{"templates/log.md", "summary: " + c("one-line summary") + "\n"},
			{"templates/project.md", "summary: " + c("what the project builds, in one line") + "\n"},
			{"agents-block.md", "{{key}}"},
		}
		for _, k := range checks {
			if !strings.Contains(file(lang, k.file), k.text) {
				t.Errorf("content/%s/%s does not contain %q", lang, k.file, k.text)
			}
		}
		if g := c("# Glossary\n\nUse one name per concept: the one written here. Put synonyms in \"Words not to use\".\n\n| Term | Meaning | Words not to use |\n| --- | --- | --- |\n"); !strings.Contains(g, c("not to use")) {
			t.Errorf("%s: the glossary header must contain %q", lang, c("not to use"))
		}
	}
}

// Parsers read history written in any wiki language.
func TestCAll(t *testing.T) {
	got := CAll("reason")
	if len(got) < 2 || got[0] != "reason" || !contains(got, "이유") {
		t.Fatalf("%q", got)
	}
}
