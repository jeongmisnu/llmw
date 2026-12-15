package wiki

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

const (
	RecentLogs = 3
	// generatedNote는 INDEX.md 머리의 안내. 한국어는 scripts/wiki.py와 같은 문구다.
	generatedNote = "> Generated file. Do not edit it; run `llmw index`."
)

func (w *Wiki) line(d *Doc, here string) string {
	path := d.Path
	if here != Common {
		path = strings.TrimPrefix(path, "projects/"+here+"/")
	}
	text := fmt.Sprintf("- %s %s — %s [%s]", d.ID, d.Title, d.Summary, path)
	var refs []string
	for _, r := range w.backlinks[ref{d.Scope, d.ID}] {
		if strings.HasPrefix(r.id, "LOG-") {
			continue
		}
		if r.scope == here {
			refs = append(refs, r.id)
		} else {
			refs = append(refs, r.scope+":"+r.id)
		}
	}
	if len(refs) > 0 {
		sort.Strings(refs)
		text += " · ← " + strings.Join(dedup(refs), ", ")
	}
	return text
}

// Groups는 INDEX 한 범위의 묶음이다.
type Groups struct {
	Confirmed, InProgress, OpenQuestions, RecentLogs []*Doc
	Hidden                                           int
}

// Group은 wiki.py의 sections 분류를 그대로 따른다.
func (s *Scope) Group() Groups {
	var g Groups
	for _, d := range s.Docs {
		if HiddenStatus[d.Status] || d.Folder == "archive" {
			g.Hidden++
		}
		if d.Folder == "sessions" {
			g.RecentLogs = append(g.RecentLogs, d)
		}
		if d.Folder == "sessions" || d.Folder == "archive" || HiddenStatus[d.Status] {
			continue
		}
		switch {
		case d.Status == "confirmed":
			g.Confirmed = append(g.Confirmed, d)
		case d.Folder == "questions":
			g.OpenQuestions = append(g.OpenQuestions, d)
		default:
			g.InProgress = append(g.InProgress, d)
		}
	}
	byID := func(ds []*Doc) {
		sort.SliceStable(ds, func(i, j int) bool { return ds[i].ID < ds[j].ID })
	}
	byID(g.Confirmed)
	byID(g.InProgress)
	byID(g.OpenQuestions)
	sort.SliceStable(g.RecentLogs, func(i, j int) bool { return g.RecentLogs[i].ID > g.RecentLogs[j].ID })
	if len(g.RecentLogs) > RecentLogs {
		g.RecentLogs = g.RecentLogs[:RecentLogs]
	}
	return g
}

func (w *Wiki) sections(s *Scope) []string {
	g := s.Group()
	var out []string
	for _, sec := range []struct {
		heading string
		docs    []*Doc
	}{
		{C("confirmed — do not redesign"), g.Confirmed},
		{C("in progress (draft / proposed)"), g.InProgress},
		{C("open questions"), g.OpenQuestions},
	} {
		out = append(out, "## "+sec.heading)
		for _, d := range sec.docs {
			out = append(out, w.line(d, s.Key))
		}
		if len(sec.docs) == 0 {
			out = append(out, C("- (none)"))
		}
		out = append(out, "")
	}
	out = append(out, fmt.Sprintf(C("## recent sessions (latest %d)"), RecentLogs))
	for _, d := range g.RecentLogs {
		out = append(out, fmt.Sprintf("- %s — %s", d.ID, d.Summary))
	}
	if len(g.RecentLogs) == 0 {
		out = append(out, C("- (none)"))
	}
	out = append(out, "", fmt.Sprintf(C("_hidden: %d superseded, deprecated, answered or archived documents (find them with `llmw find`)_"), g.Hidden))
	return out
}

func metaOr(m Meta, key, def string) string {
	if m.Has(key) {
		return m.Get(key)
	}
	return def
}

// ProjectInfo는 프로젝트 하나의 요약 (project list, init).
type ProjectInfo struct {
	Key, Title, Status, Summary string
	Docs, OpenQuestions         int
}

// Projects는 common을 뺀 프로젝트 요약 목록.
func (w *Wiki) Projects() []ProjectInfo {
	var out []ProjectInfo
	for _, s := range w.Scopes {
		if s.Key == Common {
			continue
		}
		out = append(out, ProjectInfo{Key: s.Key, Title: metaOr(s.Meta, "title", s.Key), Status: metaOr(s.Meta, "status", "?"),
			Summary: metaOr(s.Meta, "summary", ""), Docs: len(s.Docs), OpenQuestions: len(s.Group().OpenQuestions)})
	}
	return out
}

// ProjectLines는 루트 INDEX의 프로젝트 목록 줄이다.
func (w *Wiki) ProjectLines() []string {
	var lines []string
	for _, p := range w.Projects() {
		lines = append(lines, fmt.Sprintf(C("- %s %s (%s) — %s · %d documents, %d open questions [projects/%s/INDEX.md]"),
			p.Key, p.Title, p.Status, p.Summary, p.Docs, p.OpenQuestions, p.Key))
	}
	return lines
}

// Render는 범위 하나의 INDEX.md 줄들이다.
func (w *Wiki) Render(s *Scope) []string {
	if s.Key != Common {
		out := []string{fmt.Sprintf("# INDEX — %s: %s", s.Key, metaOr(s.Meta, "title", s.Key)), "", C(generatedNote),
			C("> Documents in the same project by ID, other scopes as `key:ID` (common = `common:`)."),
			C("> Common decisions are in the 'common' part of the root INDEX.md."), ""}
		return append(out, w.sections(s)...)
	}
	out := []string{"# INDEX", "", C(generatedNote),
		C("> Format: ID title — summary [path] · ← documents that point to it"), "",
		C("## projects (go to the INDEX of the project you work on)")}
	if pl := w.ProjectLines(); len(pl) > 0 {
		out = append(out, pl...)
	} else {
		out = append(out, C("- (none) — add one with `llmw project add <key> \"name\"`"))
	}
	out = append(out, "", C("# common (applies to every project)"), "")
	out = append(out, w.sections(s)...)
	if len(w.Warnings) > 0 {
		out = append(out, "", C("## warnings"))
		for _, warn := range w.Warnings {
			out = append(out, "- "+warn)
		}
	}
	return out
}

// RenderText는 파일에 쓰는 형태 (끝 줄바꿈 포함).
func (w *Wiki) RenderText(s *Scope) string { return strings.Join(w.Render(s), "\n") + "\n" }

// WriteIndexes는 모든 범위의 INDEX.md를 다시 쓴다.
func (w *Wiki) WriteIndexes() error {
	for _, s := range w.Scopes {
		if err := store.WriteFileIn(w.Root, filepath.Join(s.Dir, "INDEX.md"), []byte(w.RenderText(s)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// dedup은 정렬된 목록에서 이웃한 중복을 지운다 (wiki.py는 set이라 중복이 없다).
func dedup(sorted []string) []string {
	out := sorted[:0]
	for i, v := range sorted {
		if i == 0 || v != sorted[i-1] {
			out = append(out, v)
		}
	}
	return out
}
