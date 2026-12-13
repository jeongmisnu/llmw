package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileReplacesAndKeepsLinks(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.md")
	if err := WriteFile(p, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(p, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "two" {
		t.Fatalf("%q", b)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(p, link); err == nil {
		if err := WriteFile(link, []byte("three"), 0o644); err != nil {
			t.Fatal(err)
		}
		if st, _ := os.Lstat(link); st.Mode()&os.ModeSymlink == 0 {
			t.Fatal("링크가 파일로 바뀜")
		}
		if b, _ := os.ReadFile(p); string(b) != "three" {
			t.Fatalf("링크 대상: %q", b)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*llmw-*")); len(left) != 0 {
		t.Fatalf("임시 파일이 남음: %v", left)
	}
}

func TestCreateFileRefusesExisting(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ADR-0001.md")
	if err := CreateFile(p, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CreateFile(p, []byte("second"), 0o644); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("이미 있는 파일: %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != "first" {
		t.Fatalf("덮어씀: %q", b)
	}
}

func TestLockIsExclusive(t *testing.T) {
	root := t.TempDir()
	a, err := LockWiki(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	old := LockWait
	LockWait = 100e6
	defer func() { LockWait = old }()
	if _, err := LockWiki(root, nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("두 번째 잠금: %v", err)
	}
	a.Unlock()
	b, err := LockWiki(root, nil)
	if err != nil {
		t.Fatalf("푼 뒤: %v", err)
	}
	b.Unlock()
}
