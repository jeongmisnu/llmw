package wiki

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// SetFields가 scripts/wiki.py의 set_fields와 같은 글을 내는지 본다.
func TestSetFieldsMatchesPython(t *testing.T) {
	root := wikiRoot(t)
	py := python(t)
	tmpl, err := os.ReadFile(filepath.Join(root, "decisions", "_template.md"))
	if err != nil {
		t.Fatal(err)
	}
	ups := []Update{{"id", "ADR-0042"}, {"title", "한글 제목"}, {"status", "confirmed"},
		{"supersedes", "[ADR-0001, myapp:ADR-0002]"}, {"new_key", "값"}, {"superseded_by", "ADR-0050"}}
	got, err := SetFields(string(tmpl), ups)
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "doc.md")
	os.WriteFile(f, tmpl, 0o644)
	script := `import sys; sys.path.insert(0, sys.argv[1]); import wiki; from pathlib import Path
wiki.set_fields(Path(sys.argv[2]), {"id": "ADR-0042", "title": "한글 제목", "status": "confirmed",
 "supersedes": ["ADR-0001", "myapp:ADR-0002"], "new_key": "값", "superseded_by": "ADR-0050"})`
	if out, err := exec.Command(py, "-c", script, filepath.Join(root, "scripts"), f).CombinedOutput(); err != nil {
		t.Fatalf("python: %v %s", err, out)
	}
	want, _ := os.ReadFile(f)
	if got != string(want) {
		t.Fatalf("다름\n--- go\n%s\n--- python\n%s", got, want)
	}
}

func TestNextIDAndHelpers(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "decisions"), 0o755)
	os.WriteFile(filepath.Join(dir, "decisions", "ADR-0007-x.md"), []byte("---\nid: ADR-0007\n---\n"), 0o644)
	if id, _ := NextID(dir, Kinds["adr"], ""); id != "ADR-0008" {
		t.Fatal(id)
	}
	Now = func() time.Time { return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC) }
	defer func() { Now = time.Now }()
	if id, _ := NextID(dir, Kinds["log"], ""); id != "LOG-20261209-01" {
		t.Fatal(id)
	}
	if _, err := NextID(dir, Kinds["spec"], "Bad Name"); err == nil {
		t.Fatal("잘못된 이름 통과")
	}
	if got := AddToList("[a, b]", "b", "c"); got != "[a, b, c]" {
		t.Fatal(got)
	}
	if got := Section("## A\nx\n## B\ny\n", "B"); got != "y" {
		t.Fatal(got)
	}
}

func TestHistoryRoundTrip(t *testing.T) {
	h := &History{ID: "ADR-0001", Path: filepath.Join(t.TempDir(), "history", "ADR-0001.md")}
	in := []*Entry{
		{Date: "2026-12-09", Kind: KindFinish, Actor: "AI", State: StateNone, Approved: `민뚜: "좋아"`,
			Fields: []FieldChange{{Key: "status", Old: "proposed", New: "confirmed", HadOld: true}}, Hash: "aaa"},
		{Date: "2026-12-09", Kind: KindTypo, Actor: "AI", State: StatePending, Note: "오탈자",
			Old: "여러\n줄", New: "여러 줄", HasText: true, Hash: "bbb"},
		{Date: "2026-12-09", Kind: KindTypo, Actor: "AI", State: StatePending,
			Fields: []FieldChange{{Key: "related", New: "[Q-0001]"}}, Hash: "ccc"},
	}
	for _, e := range in {
		if err := h.Append(e); err != nil {
			t.Fatal(err)
		}
	}
	text, _ := os.ReadFile(h.Path)
	out, err := parseEntries(string(text))
	if err != nil || len(out) != 3 {
		t.Fatal(err, len(out))
	}
	if out[0].Approved != `민뚜: "좋아"` || out[0].Fields[0] != in[0].Fields[0] {
		t.Fatalf("%+v", out[0])
	}
	if out[1].Old != "여러\n줄" || out[1].New != "여러 줄" || out[1].Note != "오탈자" || out[1].N != 2 {
		t.Fatalf("%+v", out[1])
	}
	if out[2].Fields[0].HadOld || out[2].Fields[0].New != "[Q-0001]" {
		t.Fatalf("%+v", out[2])
	}
}
