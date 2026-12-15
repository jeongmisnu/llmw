package app

// 업그레이드 회귀 시험 (위키 SPEC-llmw-stable "업그레이드 회귀 시험"):
// 공개한 llmw로 만든 위키(testdata/compat/<판>)를 지금 llmw가 읽고, upgrade·save해도 문서와 저장 기록이 그대로인지 본다.

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// keptFiles는 업그레이드가 바꾸면 안 되는 파일: 문서, 변경 이력, 저장 기록. (INDEX.md, AGENTS.md, 훅 설정은 llmw가 다시 쓸 수 있다)
func keptFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		base := filepath.Base(rel)
		if base == "INDEX.md" || base == "AGENTS.md" || strings.HasPrefix(rel, ".claude/") || strings.HasPrefix(rel, ".codex/") || strings.HasPrefix(rel, ".gemini/") || rel == ".llmw/config" {
			return nil
		}
		b, _ := os.ReadFile(p)
		out[rel] = string(b)
		return nil
	})
	return out
}

func sameKept(t *testing.T, step string, before, after map[string]string) {
	t.Helper()
	for k, v := range before {
		if after[k] != v {
			t.Errorf("%s changed %s", step, k)
		}
	}
}

func TestCompat(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join("testdata", "compat", "v*"))
	if len(dirs) == 0 {
		t.Fatal("no compat data")
	}
	for _, src := range dirs {
		t.Run(filepath.Base(src), func(t *testing.T) {
			tmp := t.TempDir()
			w, repo := filepath.Join(tmp, "wiki"), filepath.Join(tmp, "repo")
			copyTree(t, filepath.Join(src, "wiki"), w)
			copyTree(t, filepath.Join(src, "repo"), repo)
			exec.Command("git", "-C", repo, "init", "-q").Run()
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", "")
			t.Setenv("LLMW_ROOT", "")
			in := func(dir string, args ...string) (int, string, string) {
				old, _ := os.Getwd()
				os.Chdir(dir)
				defer os.Chdir(old)
				return run(append([]string{"--wiki", w}, args...)...)
			}
			orig := keptFiles(t, w)

			// 읽기
			if code, out, errw := in(w, "check"); code != ExitOK && code != ExitFail || !strings.Contains(out+errw, "3") {
				t.Fatalf("check: %d %q %q", code, out, errw)
			}
			for _, args := range [][]string{{"ls", "--all"}, {"show", "ADR-0001"}, {"-p", "demo", "show", "SPEC-sync"}, {"find", "Markdown"}, {"history", "ADR-0001"}, {"log", "--saves"}} {
				if code, out, errw := in(w, args...); code != ExitOK {
					t.Fatalf("%v: %d %q %q", args, code, out, errw)
				}
			}
			code, out, errw := in(repo, "context")
			if code != ExitOK || !strings.Contains(out, "ADR-0001") || !strings.Contains(out, "SPEC-sync") || !strings.Contains(out, "Q-0001") {
				t.Fatalf("context in linked repo: %d %q %q", code, out, errw)
			}
			sameKept(t, "reading", orig, keptFiles(t, w))

			// upgrade: 두 번째는 바꿀 것이 없다
			if code, out, errw := in(repo, "upgrade"); code != ExitOK {
				t.Fatalf("upgrade: %d %q %q", code, out, errw)
			}
			snapW, snapR := snapshot(t, w), snapshot(t, repo)
			if code, out, errw := in(repo, "upgrade"); code != ExitOK || snapshot(t, w) != snapW || snapshot(t, repo) != snapR {
				t.Fatalf("second upgrade changed files: %d %q %q", code, out, errw)
			}
			sameKept(t, "upgrade", orig, keptFiles(t, w))

			// 쓰기: 새 문서와 저장이 옛 저장 기록 위에 이어진다
			if code, out, errw := in(w, "-p", "demo", "new", "adr", "Keep the demo small", "--summary", "one file per idea"); code != ExitOK {
				t.Fatalf("new: %d %q %q", code, out, errw)
			}
			if code, out, errw := in(w, "save", "-m", "after upgrade"); code != ExitOK {
				t.Fatalf("save: %d %q %q", code, out, errw)
			}
			code, out, errw = in(w, "log", "--saves")
			if code != ExitOK || !strings.Contains(out, "after upgrade") || !strings.Contains(out, "first save") {
				t.Fatalf("log after save: %d %q %q", code, out, errw)
			}
			if code, out, errw := in(w, "diff", "1"); code != ExitOK {
				t.Fatalf("diff against an old save: %d %q %q", code, out, errw)
			}
			sameKept(t, "writing", orig, keptFiles(t, w))
		})
	}
}
