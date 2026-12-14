package store

import (
	"os"
	"path/filepath"
	"testing"
)

// 검색 사전(.llmw/dict.json)은 숨은 폴더 안이지만 저장 대상이다. 그 밖의 .llmw 파일은 아니다.
func TestDictTracked(t *testing.T) {
	for rel, want := range map[string]bool{
		".llmw/dict.json":              true,
		"projects/aa/.llmw/dict.json":  true,
		".llmw/config":                 false,
		".llmw/saves/000001.md":        false,
		"projects/aa/.llmw/other.json": false,
		"a/b/.llmw/dict.json":          false,
	} {
		if Tracked(rel) != want {
			t.Errorf("Tracked(%s) != %v", rel, want)
		}
	}
	root := t.TempDir()
	for _, p := range []string{".llmw/dict.json", "projects/aa/.llmw/dict.json", ".llmw/saves/000001.md", "a.md"} {
		os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755)
		os.WriteFile(filepath.Join(root, p), []byte("x"), 0o644)
	}
	got, err := (&Store{Root: root}).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[".llmw/dict.json"] == "" || got["projects/aa/.llmw/dict.json"] == "" || got["a.md"] == "" {
		t.Fatalf("Scan: %v", got)
	}
}
