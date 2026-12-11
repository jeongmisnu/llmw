package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, text string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommitTreeRead(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.md", "one\n")
	write(t, root, "d/b.md", "two\n")
	write(t, root, "d/._b.md", "mac junk\n")
	write(t, root, ".git/x.md", "not ours\n")
	write(t, root, "c.txt", "not a doc\n")
	s, _ := Open(root)
	ch, err := s.Changes()
	if err != nil || len(ch) != 2 || ch[0].Path != "a.md" || ch[1].Path != "d/b.md" {
		t.Fatalf("changes: %+v %v", ch, err)
	}
	sv, err := s.Commit(ch, Save{By: "AI", Message: "first\nline"}, nil)
	if err != nil || sv.N != 1 || sv.Message != "first line" {
		t.Fatalf("commit: %+v %v", sv, err)
	}
	write(t, root, "a.md", "one!\n")
	os.Remove(filepath.Join(root, "d", "b.md"))
	ch, _ = s.Changes()
	if len(ch) != 2 || ch[0].Op != Modified || ch[1].Op != Deleted {
		t.Fatalf("changes 2: %+v", ch)
	}
	if _, err := s.Commit(ch, Save{By: "user", Message: "second"}, nil); err != nil {
		t.Fatal(err)
	}
	// 다시 열어도 같다
	s2, err := Open(root)
	if err != nil || len(s2.Saves) != 2 || s2.Saves[1].By != "user" {
		t.Fatalf("reopen: %+v %v", s2, err)
	}
	if _, ok := s2.Tree(0)["d/b.md"]; ok {
		t.Fatal("지운 파일이 남음")
	}
	b, err := s2.Read(s2.Tree(1)["d/b.md"])
	if err != nil || string(b) != "two\n" {
		t.Fatalf("read: %q %v", b, err)
	}
	if s2.FirstSeen("a.md") != 1 || s2.FirstSeen("zz.md") != 0 {
		t.Fatal("FirstSeen")
	}
	if ch, _ := s2.Changes(); len(ch) != 0 {
		t.Fatalf("저장 뒤 바뀐 것: %+v", ch)
	}
	// 같은 내용은 한 번만
	n := 0
	filepath.WalkDir(filepath.Join(root, Dir, ObjectsDir), func(p string, d os.DirEntry, err error) error {
		if !d.IsDir() {
			n++
		}
		return nil
	})
	if n != 3 {
		t.Fatalf("objects %d", n)
	}
}

func TestNumberTakenByOther(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.md", "x\n")
	s, _ := Open(root)
	other, _ := Open(root)
	ch, _ := s.Changes()
	s.Commit(ch, Save{By: "AI", Message: "a"}, nil)
	sv, err := other.Commit(ch, Save{By: "AI", Message: "b"}, nil) // 같은 번호를 먼저 씀
	if err != nil || sv.N != 2 {
		t.Fatalf("%+v %v", sv, err)
	}
}

func TestLineDiff(t *testing.T) {
	a := "1\n2\n3\n4\n5\n6\n7\n8\n"
	b := "1\n2\n3\nfour\n5\n6\n7\n8\nnine\n"
	d := LineDiff(a, b, 1)
	for _, want := range []string{"@@ 3\n 3\n-4\n+four\n 5\n", "@@ 8\n 8\n+nine\n"} {
		if !strings.Contains(d, want) {
			t.Errorf("%q 없음:\n%s", want, d)
		}
	}
	if LineDiff(a, a, 2) != "" {
		t.Error("같은 글인데 차이")
	}
	if d := LineDiff("", "new\n", 2); d != "@@ 1\n+new\n" {
		t.Errorf("새 파일: %q", d)
	}
}

func TestSourceGuard(t *testing.T) {
	src := t.TempDir()
	write(t, src, "go.mod", "module github.com/jeongmisnu/llmw\n\ngo 1.22\n")
	if SourceGuard(filepath.Join(src, "example")) == nil {
		t.Fatal("llmw 소스 안인데 통과")
	}
	if SourceGuard(t.TempDir()) != nil {
		t.Fatal("따로 둔 위키인데 거부")
	}
}
