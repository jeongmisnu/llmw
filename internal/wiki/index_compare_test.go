package wiki

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// scripts/wiki.py(옛 Python 도구)가 동작 명세다.
// LLMW_COMPARE_WIKI에 scripts/wiki.py가 있는 위키 경로를 주면,
// 같은 위키 사본 두 개에서 wiki.py index와 Go WriteIndexes를 돌려 INDEX.md가 같은지 본다.

// wikiRoot는 비교할 위키 루트. 없으면 테스트를 건너뛴다.
func wikiRoot(t *testing.T) string {
	root := os.Getenv("LLMW_COMPARE_WIKI")
	if root == "" {
		t.Skip("LLMW_COMPARE_WIKI 없음")
	}
	if _, err := os.Stat(filepath.Join(root, "scripts", "wiki.py")); err != nil {
		t.Skip("scripts/wiki.py 없음")
	}
	return root
}

func python(t *testing.T) string {
	p, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 없음")
	}
	return p
}

// copyWiki는 src를 dst로 복사한다. .git, cli, 기존 INDEX.md는 뺀다.
func copyWiki(t *testing.T, src, dst string) {
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() && (rel == ".git" || rel == "cli") {
			return filepath.SkipDir
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Name() == "INDEX.md" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func indexes(t *testing.T, root string) map[string]string {
	out := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "INDEX.md" {
			rel, _ := filepath.Rel(root, p)
			b, _ := os.ReadFile(p)
			out[filepath.ToSlash(rel)] = string(b)
		}
		return nil
	})
	return out
}

// normalize는 경고 줄 순서를 맞춘다. wiki.py는 링크를 set으로 돌아 경고 순서가 실행마다 다를 수 있다.
func normalize(text string) string {
	head, warns, ok := strings.Cut(text, "\n## 경고\n")
	if !ok {
		return text
	}
	lines := strings.Split(strings.TrimRight(warns, "\n"), "\n")
	sort.Strings(lines)
	return head + "\n## 경고\n" + strings.Join(lines, "\n") + "\n"
}

func compare(t *testing.T, src string, scripts string) {
	py := python(t)
	a, b := t.TempDir(), t.TempDir()
	copyWiki(t, src, a)
	copyWiki(t, src, b)
	for _, dir := range []string{a, b} {
		copyWiki(t, scripts, filepath.Join(dir, "scripts"))
	}
	cmd := exec.Command(py, "-I", filepath.Join(a, "scripts", "wiki.py"), "index")
	cmd.Dir = a
	if out, err := cmd.CombinedOutput(); err != nil && !strings.Contains(string(out), "경고") {
		t.Fatalf("wiki.py index: %v\n%s", err, out)
	}
	w, err := Load(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteIndexes(); err != nil {
		t.Fatal(err)
	}
	want, got := indexes(t, a), indexes(t, b)
	if len(want) == 0 {
		t.Fatal("wiki.py가 INDEX.md를 만들지 않음")
	}
	for path, wt := range want {
		gt, ok := got[path]
		if !ok {
			t.Errorf("%s: llmw가 만들지 않음", path)
			continue
		}
		if normalize(wt) != normalize(gt) {
			t.Errorf("%s 다름\n--- wiki.py\n%s\n--- llmw\n%s", path, wt, gt)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("%s: wiki.py는 만들지 않음", path)
		}
	}
}

// TestIndexMatchesWikiPy: 실제 위키(이 저장소)에서 비교.
func TestIndexMatchesWikiPy(t *testing.T) {
	root := wikiRoot(t)
	compare(t, root, filepath.Join(root, "scripts"))
}

// TestIndexMatchesWikiPyFixture: 경고·대체·보관·다른 범위 링크가 있는 작은 위키에서 비교.
func TestIndexMatchesWikiPyFixture(t *testing.T) {
	root := wikiRoot(t)
	compare(t, filepath.Join("testdata", "fixture"), filepath.Join(root, "scripts"))
}
