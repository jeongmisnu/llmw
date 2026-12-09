package wiki

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	RecentLogs = 3
	// GeneratedNote는 scripts/wiki.py와 같은 문구다. ADR-0003 대체 뒤 llmw로 바꾼다.
	GeneratedNote = "> 자동 생성 파일. 직접 고치지 말고 `./wiki index`를 실행할 것."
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
		{"확정 (confirmed) — 재설계 금지", g.Confirmed},
		{"진행 중 (draft / proposed)", g.InProgress},
		{"열린 질문", g.OpenQuestions},
	} {
		out = append(out, "## "+sec.heading)
		for _, d := range sec.docs {
			out = append(out, w.line(d, s.Key))
		}
		if len(sec.docs) == 0 {
			out = append(out, "- (없음)")
		}
		out = append(out, "")
	}
	out = append(out, fmt.Sprintf("## 최근 세션 (최신 %d개)", RecentLogs))
	for _, d := range g.RecentLogs {
		out = append(out, fmt.Sprintf("- %s — %s", d.ID, d.Summary))
	}
	if len(g.RecentLogs) == 0 {
		out = append(out, "- (없음)")
	}
	out = append(out, "", fmt.Sprintf("_숨김: 대체·폐기·답변 완료·보관 문서 %d개 (`./wiki find`로 찾기)_", g.Hidden))
	return out
}

func metaOr(m Meta, key, def string) string {
	if m.Has(key) {
		return m.Get(key)
	}
	return def
}

// ProjectLines는 루트 INDEX의 프로젝트 목록 줄이다.
func (w *Wiki) ProjectLines() []string {
	var lines []string
	for _, s := range w.Scopes {
		if s.Key == Common {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s %s (%s) — %s · 문서 %d개, 열린 질문 %d개 [projects/%s/INDEX.md]",
			s.Key, metaOr(s.Meta, "title", s.Key), metaOr(s.Meta, "status", "?"), metaOr(s.Meta, "summary", ""),
			len(s.Docs), len(s.Group().OpenQuestions), s.Key))
	}
	return lines
}

// Render는 범위 하나의 INDEX.md 줄들이다.
func (w *Wiki) Render(s *Scope) []string {
	if s.Key != Common {
		out := []string{fmt.Sprintf("# INDEX — %s: %s", s.Key, metaOr(s.Meta, "title", s.Key)), "", GeneratedNote,
			"> 같은 프로젝트 문서는 ID 그대로, 다른 범위는 `키:ID` (공용 = `common:`).",
			"> 공용 결정은 루트 INDEX.md의 '공용' 부분을 따른다.", ""}
		return append(out, w.sections(s)...)
	}
	out := []string{"# INDEX", "", GeneratedNote,
		"> 형식: ID 제목 — 요약 [경로] · ← 이 문서를 가리키는 문서", "",
		"## 프로젝트 (작업할 프로젝트의 INDEX로 이동)"}
	if pl := w.ProjectLines(); len(pl) > 0 {
		out = append(out, pl...)
	} else {
		out = append(out, "- (없음) — `./wiki project add <키> \"이름\"`로 추가")
	}
	out = append(out, "", "# 공용 (모든 프로젝트에 적용)", "")
	out = append(out, w.sections(s)...)
	if len(w.Warnings) > 0 {
		out = append(out, "", "## 경고")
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
		if err := os.WriteFile(filepath.Join(s.Dir, "INDEX.md"), []byte(w.RenderText(s)), 0o644); err != nil {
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
