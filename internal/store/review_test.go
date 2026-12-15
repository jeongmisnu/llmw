package store

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// 저장 기록은 임시 파일에 다 쓴 뒤 붙인다: 저장 폴더에 임시 파일이 남지 않고 내용이 온전하다.
func TestCommitLeavesNoTemp(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a.md", "apple\n")
	s, _ := Open(root)
	ch, _ := s.Changes()
	if _, err := s.Commit(ch, Save{By: "test", Message: "first"}, nil); err != nil {
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(s.dir(SavesDir))
	if len(ents) != 1 || ents[0].Name() != "000001.md" {
		t.Fatalf("saves: %v", ents)
	}
	s2, err := Open(root)
	if err != nil || len(s2.Saves) != 1 || s2.Saves[0].Message != "first" {
		t.Fatalf("reopen: %+v %v", s2, err)
	}
}

func TestValidHash(t *testing.T) {
	good := HashBytes([]byte("x"))
	for h, want := range map[string]bool{
		good:                            true,
		strings.ToUpper(good):           false,
		good[:63]:                       false,
		"../../../../etc/passwd":        false,
		strings.Repeat("g", 64):         false,
		"ab/" + strings.Repeat("0", 61): false,
	} {
		if ValidHash(h) != want {
			t.Errorf("ValidHash(%q) = %v", h, !want)
		}
	}
}

// 조작된 저장 파일의 해시로 objects 밖 파일을 읽지 않는다.
func TestBadHashRefused(t *testing.T) {
	root := t.TempDir()
	if _, err := parseSave("# llmw save\n\n- date: x\n\nA ../../secret a.md\n"); err == nil {
		t.Error("bad hash parsed")
	}
	s := &Store{Root: root}
	if _, err := s.Read("../../../../etc/hostname"); err == nil {
		t.Error("Read followed a path in the hash")
	}
}

// 줄바꿈이 든 파일 이름은 저장 대상이 아니다 (저장 파일은 한 줄에 경로 하나).
func TestNewlineNameNotTracked(t *testing.T) {
	if Tracked("a\nM 0 b.md") || Tracked("a\r.md") {
		t.Error("name with a newline is tracked")
	}
	if runtime.GOOS == "windows" {
		return
	}
	root := t.TempDir()
	write(t, root, "ok.md", "fine\n")
	write(t, root, "bad\nname.md", "odd\n")
	s, _ := Open(root)
	ch, _ := s.Changes()
	if _, err := s.Commit(ch, Save{By: "test"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(root); err != nil {
		t.Fatalf("save file broken: %v", err)
	}
}

// 위키 안 링크가 위키 밖을 가리키면 쓰지 않는다.
func TestWriteFileInRefusesOutside(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.md")
	os.WriteFile(outside, []byte("keep\n"), 0o644)
	link := filepath.Join(root, "link.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := WriteFileIn(root, link, []byte("changed\n"), 0o644); !errors.Is(err, ErrOutside) {
		t.Fatalf("wrote outside: %v", err)
	}
	if b, _ := os.ReadFile(outside); string(b) != "keep\n" {
		t.Errorf("outside file changed: %q", b)
	}
	os.Mkdir(filepath.Join(root, "d"), 0o755)
	os.Symlink(filepath.Dir(outside), filepath.Join(root, "d", "out"))
	if err := WriteFileIn(root, filepath.Join(root, "d", "out", "new.md"), []byte("x"), 0o644); !errors.Is(err, ErrOutside) {
		t.Fatalf("wrote through a linked folder: %v", err)
	}
	// 위키 안을 가리키는 링크와 링크로 연 위키 자체는 괜찮다
	inside := filepath.Join(root, "real.md")
	os.WriteFile(inside, []byte("a\n"), 0o644)
	os.Symlink(inside, filepath.Join(root, "alias.md"))
	if err := WriteFileIn(root, filepath.Join(root, "alias.md"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	via := filepath.Join(t.TempDir(), "wiki")
	os.Symlink(root, via)
	if err := WriteFileIn(via, filepath.Join(via, "real.md"), []byte("c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(inside); string(b) != "c\n" {
		t.Errorf("inside: %q", b)
	}
}

// 위키가 링크 폴더 아래에 있어도 (macOS /var → /private/var) 아직 없는 하위 폴더의 파일은 위키 안이다.
func TestInsideNotYetCreated(t *testing.T) {
	real := t.TempDir()
	via := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, via); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := Inside(via, filepath.Join(via, ".llmw", "new", "file.log")); err != nil {
		t.Fatal(err)
	}
	if err := Inside(via, filepath.Join(via, "..", "x.md")); err == nil {
		t.Fatal("outside path accepted")
	}
}
