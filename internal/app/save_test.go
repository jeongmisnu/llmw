package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/store"
)

// save는 git 없이 위키 폴더 안에만 기록한다.
func TestSaveDiffRestore(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	if code, out, errw := W("save", "-m", "처음"); code != ExitOK || !strings.Contains(out, "처음") {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(w, ".git")); err == nil {
		t.Fatal("git 저장소가 생김")
	}
	if code, out, _ := W("save"); code != ExitOK || !strings.Contains(out, "바뀐 것 없음") {
		t.Fatalf("두 번째 save: %d %s", code, out)
	}
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "결정 하나", "--summary", "요약", "--body", "-")
	if code, out, _ := W("status"); code != ExitOK || !strings.Contains(out, "llmw save") {
		t.Fatalf("status: %d %s", code, out)
	}
	if code, out, _ := W("diff"); code != ExitOK || !strings.Contains(out, "A projects/aa/decisions/ADR-0001") || !strings.Contains(out, "+## 결정") {
		t.Fatalf("diff: %d %s", code, out)
	}
	if code, out, errw := W("save"); code != ExitOK || !strings.Contains(out, "ADR-0001") {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
	if code, _, _ := W("sync"); code != ExitUsage {
		t.Fatalf("sync가 남아 있음: %d", code) // 원격 동기화는 클라우드 버전 때 새로 만든다
	}
	// 확정한 뒤 손대고 되돌리기
	if code, _, errw := W("set", "ADR-0001", "confirmed"); code != ExitOK {
		t.Fatalf("set: %s", errw)
	}
	W("save", "-m", "확정")
	if code, _, errw := W("fix", "ADR-0001", "한다.", "안 한다.", "--note", "뒤집음", "--approved", "뒤집어"); code != ExitOK {
		t.Fatalf("fix: %s", errw)
	}
	W("save", "-m", "뒤집음")
	if code, _, _ := W("restore", "ADR-0001", "--save", "3"); code != ExitNeedsApproval {
		t.Fatalf("허락 없이 끝맺은 문서를 되돌림: %d", code)
	}
	terminal(t, "agree")
	if code, out, errw := W("restore", "ADR-0001", "--save", "3", "--approved", "원래대로"); code != ExitOK {
		t.Fatalf("restore: %d %s %s", code, out, errw)
	}
	p := filepath.Join(w, "projects", "aa", "decisions")
	ents, _ := os.ReadDir(p)
	b, _ := os.ReadFile(filepath.Join(p, ents[0].Name()))
	if !strings.Contains(string(b), "\n한다.\n") {
		t.Fatalf("되돌아가지 않음:\n%s", b)
	}
	if code, out, _ := W("check"); strings.Contains(out, "이력 없는") {
		t.Fatalf("restore가 이력을 안 남김: %d %s", code, out)
	}
	if code, out, _ := W("log", "--saves", "-n", "2"); code != ExitOK || !strings.Contains(out, "뒤집음") || strings.Contains(out, "처음") {
		t.Fatalf("log --saves: %d %s", code, out)
	}
	// 지운 문서를 경로로 되살리기
	os.Remove(filepath.Join(p, ents[0].Name()))
	rel := "projects/aa/decisions/" + ents[0].Name()
	if code, _, errw := W("restore", rel, "--save", "2"); code != ExitOK {
		t.Fatalf("되살리기: %s", errw)
	}
	if _, err := os.Stat(filepath.Join(p, ents[0].Name())); err != nil {
		t.Fatal("파일이 안 생김")
	}
	if code, out, _ := W("context"); code != ExitOK || !strings.Contains(out, "저장 4") {
		t.Fatalf("context 머리: %s", out)
	}
}

// 위키가 llmw 소스 폴더 안에 있으면 저장하지 않는다 (공개 저장소에 기록이 섞이지 않게).
func TestSaveRefusesInsideLLMWSource(t *testing.T) {
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "go.mod"), []byte("module github.com/jeongmisnu/llmw\n"), 0o644)
	w := filepath.Join(src, "mywiki")
	if code, out, errw := run("init", "--wiki", w); code != ExitOK && code != ExitFail {
		t.Fatalf("init: %d %s %s", code, out, errw)
	}
	if code, _, errw := run("--wiki", w, "save"); code != ExitFail || !strings.Contains(errw, "llmw") {
		t.Fatalf("거부 안 함: %d %s", code, errw)
	}
	if _, err := os.Stat(filepath.Join(w, store.Dir, store.SavesDir)); err == nil {
		t.Fatal("저장 기록이 생김")
	}
}

func TestImportGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git 없음")
	}
	w := newWiki(t)
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", w, "-c", "user.name=tester", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "첫 커밋")
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "결정", "--summary", "s", "--body", "-")
	git("add", "-A")
	git("commit", "-qm", "결정 추가")
	if code, out, errw := run("--wiki", w, "import-git"); code != ExitOK || !strings.Contains(out, "2") {
		t.Fatalf("import-git: %d %s %s", code, out, errw)
	}
	st, _ := store.Open(w)
	if len(st.Saves) != 2 || st.Saves[1].Message != "결정 추가" || st.Saves[1].By != "tester" || !strings.HasPrefix(st.Saves[1].Source, "git ") {
		t.Fatalf("저장 기록: %+v", st.Saves)
	}
	if ch, _ := st.Changes(); len(ch) != 0 {
		t.Fatalf("가져온 뒤 차이: %+v", ch)
	}
	if code, _, _ := run("--wiki", w, "import-git"); code != ExitFail {
		t.Fatal("두 번 가져옴")
	}
}
