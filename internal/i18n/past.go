package i18n

// Past versions of the files that llmw writes into other people's files once and never
// rewrites by itself: the AGENTS.md block of a code repository (agents-block.md), the
// AGENTS.md of a new wiki, and the llmw skill file (skill.md, which holds guide.md).
// `llmw upgrade` replaces such a text only when it is exactly one of these versions, so
// that text a user or another AI changed is never overwritten.
//
// past/<lang>/<name without .md>/<n>.md, n = 1, 2, ... oldest first. The newest one must be
// the same as content/<lang>/<name> (a test checks it): when you change that file, copy the
// new text to the next number.

import (
	"embed"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

//go:embed past
var pastFS embed.FS

// PastFiles are the content files whose past versions llmw keeps.
var PastFiles = []string{"agents-block.md", "AGENTS.md", "skill.md", "guide.md"}

// PastVersions lists every version of a content file (such as "agents-block.md") that llmw
// has written in lang, oldest first. The last one is the current version.
func PastVersions(lang, name string) []string {
	dir := "past/" + lang + "/" + strings.TrimSuffix(name, ".md")
	entries, err := fs.ReadDir(pastFS, dir)
	if err != nil {
		return nil
	}
	type v struct {
		n    int
		text string
	}
	var vs []v
	for _, e := range entries {
		n, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".md"))
		if err != nil || e.IsDir() {
			continue
		}
		b, err := pastFS.ReadFile(path.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		vs = append(vs, v{n, string(b)})
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].n < vs[j].n })
	out := make([]string, len(vs))
	for i, x := range vs {
		out[i] = x.text
	}
	return out
}

// PastLanguages lists the languages that have past versions.
func PastLanguages() []string {
	entries, _ := fs.ReadDir(pastFS, "past")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// KnownVersions is every version of a content file that llmw has written, in every language.
func KnownVersions(name string) []string {
	var out []string
	for _, lang := range PastLanguages() {
		out = append(out, PastVersions(lang, name)...)
	}
	return out
}
