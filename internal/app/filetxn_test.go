package app

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 중간에 실패하면 앞서 한 쓰기·옮기기·지우기를 모두 되돌린다.
func TestFileTxnRollback(t *testing.T) {
	root := t.TempDir()
	p := func(n string) string { return filepath.Join(root, n) }
	os.WriteFile(p("doc.md"), []byte("old doc\n"), 0o644)
	os.WriteFile(p("img.png"), []byte("png"), 0o644)
	os.WriteFile(p("hist.md"), []byte("old history\n"), 0o644)

	tx := newFileTxn(root)
	steps := []error{
		tx.write(p("new.md"), []byte("moved doc\n")),
		tx.rename(p("img.png"), p("img2.png")),
		tx.remove(p("doc.md")),
		tx.touch(p("hist.md")),
		os.WriteFile(p("hist.md"), []byte("new history\n"), 0o644),
		tx.write(p("doc.md"), []byte("again\n")), // 지운 뒤 다시 써도 처음 상태로 돌아간다
	}
	for i, err := range steps {
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if err := tx.rollback(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"doc.md": "old doc\n", "img.png": "png", "hist.md": "old history\n"} {
		if b, err := os.ReadFile(p(name)); err != nil || string(b) != want {
			t.Errorf("%s: %q %v", name, b, err)
		}
	}
	for _, name := range []string{"new.md", "img2.png"} {
		if _, err := os.Stat(p(name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s left behind", name)
		}
	}
}

// 옮길 자리에 파일이 있으면 덮어쓰지 않는다.
func TestFileTxnRenameKeepsExisting(t *testing.T) {
	root := t.TempDir()
	a, b := filepath.Join(root, "a.png"), filepath.Join(root, "b.png")
	os.WriteFile(a, []byte("a"), 0o644)
	os.WriteFile(b, []byte("b"), 0o644)
	if err := newFileTxn(root).rename(a, b); err == nil {
		t.Fatal("overwrote")
	}
	if got, _ := os.ReadFile(b); string(got) != "b" {
		t.Errorf("b: %q", got)
	}
}

// 풀면 너무 큰 zip(zip 폭탄)은 한도에서 멈춘다.
func TestReadZipLimit(t *testing.T) {
	defer func(e, total int64) { zipMaxEntry, zipMaxTotal = e, total }(zipMaxEntry, zipMaxTotal)
	zipMaxEntry, zipMaxTotal = 1<<10, 4<<10
	mk := func(files map[string]int) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, n := range files {
			f, _ := zw.Create(name)
			f.Write(bytes.Repeat([]byte("a"), n))
		}
		zw.Close()
		return buf.Bytes()
	}
	budget := zipMaxTotal
	if err := readZip(mk(map[string]int{"ok.md": 500}), map[string][]byte{}, true, &budget); err != nil {
		t.Fatal(err)
	}
	budget = zipMaxTotal
	if err := readZip(mk(map[string]int{"big.md": 2 << 10}), map[string][]byte{}, true, &budget); err == nil || !strings.Contains(err.Error(), "big.md") {
		t.Fatalf("one big file: %v", err)
	}
	budget = zipMaxTotal
	many := map[string]int{}
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		many[n+".md"] = 1000
	}
	if err := readZip(mk(many), map[string][]byte{}, true, &budget); err == nil {
		t.Fatal("total limit not applied")
	}
	// 머리의 크기를 꾸며도 실제로 읽는 양에서 끊는다
	data := mk(map[string]int{"liar.md": 2 << 10})
	i := bytes.Index(data, []byte("PK\x01\x02")) // 중앙 디렉터리의 풀린 크기를 작게 꾸민다
	copy(data[i+24:i+28], []byte{10, 0, 0, 0})
	budget = zipMaxTotal
	if err := readZip(data, map[string][]byte{}, true, &budget); err == nil {
		t.Fatal("forged size read in full")
	}
}
