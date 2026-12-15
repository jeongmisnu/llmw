package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 파이프로 읽는 출력(AI 도구)은 색과 새 레이아웃이 없어야 한다 (SPEC-cli-output).
func TestPipedOutputUnchanged(t *testing.T) {
	w := newWiki(t)
	_, plain, _ := run("--wiki", w, "project", "list")
	wl, _ := wiki.Load(w)
	if plain != strings.Join(wl.ProjectLines(), "\n")+"\n" || strings.Contains(plain, "\x1b") {
		t.Fatalf("project list in a pipe changed: %q", plain)
	}
	// AI용 출력은 터미널 색을 강제해도 같다.
	for _, args := range [][]string{{"context", "-p", "aa"}, {"guide"}, {"project", "list"}, {"status"}, {"where"}} {
		_, before, _ := run(append([]string{"--wiki", w}, args...)...)
		t.Setenv("CLICOLOR_FORCE", "1")
		_, forced, _ := run(append([]string{"--wiki", w, "--no-color"}, args...)...)
		t.Setenv("CLICOLOR_FORCE", "")
		if args[0] != "project" && before != forced {
			t.Errorf("%v changed with color forced off: %q → %q", args, before, forced)
		}
		if args[0] == "context" || args[0] == "guide" {
			t.Setenv("CLICOLOR_FORCE", "1")
			_, colored, _ := run(append([]string{"--wiki", w}, args...)...)
			t.Setenv("CLICOLOR_FORCE", "")
			if colored != before {
				t.Errorf("%v must never be colored: %q", args, colored)
			}
		}
	}
}

func TestProjectListTerminal(t *testing.T) {
	clearNoColor(t)
	w := newWiki(t)
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("COLUMNS", "40")
	_, out, _ := run("--wiki", w, "project", "list")
	if !strings.Contains(out, "\x1b[1;36maa\x1b[0m") || !strings.Contains(out, "문서 0 · 열린 질문 0") || strings.Contains(out, "INDEX.md") {
		t.Fatalf("terminal layout: %q", out)
	}
	// --no-color인 터미널: 같은 레이아웃, 색 없이. 긴 설명은 폭에 맞게 자른다.
	var b bytes.Buffer
	ps := []wiki.ProjectInfo{{Key: "aa", Title: "에이", Status: "active", Summary: strings.Repeat("긴 설명 ", 20), Docs: 3, OpenQuestions: 1},
		{Key: "bbbb", Title: "Bee", Status: "paused"}}
	printProjects(&b, term.Terminal(40, false), ps, true)
	want := " 1) aa    에이  active  문서 3 · 열린 질문 1\n" +
		"          긴 설명 긴 설명 긴 설명 긴…\n" +
		" 2) bbbb  Bee   paused  문서 0 · 열린 질문 0\n"
	if b.String() != want {
		t.Fatalf("--no-color layout:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestErrorColor(t *testing.T) {
	clearNoColor(t)
	t.Setenv("CLICOLOR_FORCE", "1")
	_, _, errw := run("nosuch")
	if !strings.HasPrefix(errw, "\x1b[1;31m오류:\x1b[0m") {
		t.Fatalf("error label: %q", errw)
	}
	t.Setenv("CLICOLOR_FORCE", "")
	if _, _, errw := run("nosuch"); strings.Contains(errw, "\x1b") {
		t.Fatalf("piped error colored: %q", errw)
	}
}

// initWith는 코드 저장소에서 stdin 답으로 llmw init을 돌린다.
func initWith(t *testing.T, w, answers string) (int, string, string, string) {
	t.Helper()
	repo := t.TempDir()
	exec.Command("git", "-C", repo, "init", "-q").Run()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	noAgentsFound(t)
	f := filepath.Join(t.TempDir(), "in")
	os.WriteFile(f, []byte(answers), 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	oldwd, _ := os.Getwd()
	os.Chdir(repo)
	defer os.Chdir(oldwd)
	var out, errw bytes.Buffer
	code := Run([]string{"--wiki", w, "init"}, &out, &errw)
	return code, out.String(), errw.String(), repo
}

func TestInitFlow(t *testing.T) {
	w := newWiki(t)
	// 번호로 고르기. 잘못된 번호는 다시 묻는다.
	code, out, errw, repo := initWith(t, w, "7\n1\n9\n1\nn\n\n")
	if code != ExitOK || !strings.Contains(out, "7번 프로젝트는 없습니다") || !strings.Contains(out, `번호 오류: "9"`) {
		t.Fatalf("by number: %d %q %q", code, out, errw)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".llmw-link")); !strings.Contains(string(b), "key: aa") {
		t.Fatalf("link: %q", b)
	}
	// 없는 키면 새로 만들지 묻고 만든다. AI 도구는 그다음에 묻는다.
	code, out, errw, repo = initWith(t, w, "Bad Key\nnewone\n\n새 프로젝트\n1\nn\n\n")
	if code != ExitOK || !strings.Contains(out, "'newone' 프로젝트가 없습니다") || !strings.Contains(out, "projects/newone/  위키에 새 프로젝트") {
		t.Fatalf("create: %d %q %q", code, out, errw)
	}
	if b, _ := os.ReadFile(filepath.Join(w, "projects", "newone", "PROJECT.md")); !strings.Contains(string(b), "title: 새 프로젝트") {
		t.Fatalf("PROJECT.md: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".llmw-link")); !strings.Contains(string(b), "key: newone") {
		t.Fatalf("link new: %q", b)
	}
	// 만들지 않겠다고 하면 다시 묻고, 입력이 끝나면 실패로 끝낸다.
	if code, _, errw, _ := initWith(t, w, "other\nn\n"); code != ExitFail || !strings.Contains(errw, "입력이 끝남") {
		t.Fatalf("declined then EOF: %d %q", code, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "other")); err == nil {
		t.Fatal("declined project was created")
	}
}

// clearNoColor는 NO_COLOR·TERM=dumb인 환경에서도 색 시험이 돌게 한다 (그 둘이 CLICOLOR_FORCE보다 앞선다).
func clearNoColor(t *testing.T) {
	t.Helper()
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm")
}
