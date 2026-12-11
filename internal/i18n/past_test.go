package i18n

import (
	"strings"
	"testing"
)

// The newest past version of each file is the current one. If this fails, you changed
// content/<lang>/<file>: copy it to past/<lang>/<file without .md>/<next number>.md, so that
// `llmw upgrade` can still recognize (and replace) the text users already have.
func TestPastVersionsEndWithCurrent(t *testing.T) {
	for _, lang := range ContentLanguages() {
		for _, name := range PastFiles {
			vs := PastVersions(lang, name)
			if len(vs) == 0 {
				t.Errorf("past/%s/%s: no versions", lang, strings.TrimSuffix(name, ".md"))
				continue
			}
			cur, err := ContentFileIn(lang, name)
			if err != nil {
				t.Fatal(err)
			}
			if vs[len(vs)-1] != cur {
				t.Errorf("content/%s/%s changed: copy it to past/%s/%s/%d.md", lang, name, lang, strings.TrimSuffix(name, ".md"), len(vs)+1)
			}
		}
	}
}

// No two versions of a file are the same.
func TestPastVersionsDistinct(t *testing.T) {
	for _, lang := range PastLanguages() {
		for _, name := range PastFiles {
			seen := map[string]int{}
			for i, v := range PastVersions(lang, name) {
				if j, ok := seen[v]; ok {
					t.Errorf("past/%s/%s: versions %d and %d are the same", lang, name, j+1, i+1)
				}
				seen[v] = i
			}
		}
	}
}

func TestBlockVersionsHaveKey(t *testing.T) {
	for _, lang := range PastLanguages() {
		for i, v := range PastVersions(lang, "agents-block.md") {
			if !strings.Contains(v, "{{key}}") {
				t.Errorf("past/%s/agents-block/%d.md has no {{key}}", lang, i+1)
			}
		}
	}
}
