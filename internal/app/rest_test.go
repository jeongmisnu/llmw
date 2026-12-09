package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const adrBody = "## 결정\n한다.\n\n## 이유\n- 근거\n\n## 검토한 대안\n| 대안 | 버린 이유 |\n| --- | --- |\n| 다른 길 | 느리다 |\n\n## 다시 볼 조건\n- 없음\n"

func TestLog(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) { return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...) }
	for _, title := range []string{"옛 결정", "새 결정"} {
		if code, out, errw := runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", title, "--summary", "요약", "--body", "-"); code != ExitOK {
			t.Fatalf("new: %d %s %s", code, out, errw)
		}
	}
	W("set", "ADR-0001", "confirmed")
	W("set", "ADR-0002", "confirmed")
	if code, out, errw := W("supersede", "ADR-0001", "ADR-0002", "--approved", "바꾸자"); code != ExitOK {
		t.Fatalf("supersede: %d %s %s", code, out, errw)
	}
	code, out, _ := W("log")
	if code != ExitOK || !strings.Contains(out, "ADR-0001 상태: status confirmed→superseded") || !strings.Contains(out, "기록 [confirmed] 새 결정") {
		t.Fatalf("log: %d\n%s", code, out)
	}
	code, out, _ = W("log", "ADR-0002")
	if code != ExitOK || !strings.Contains(out, "계보: ADR-0001(superseded) → ADR-0002(confirmed)") {
		t.Fatalf("log ID: %d\n%s", code, out)
	}
	if code, out, _ := W("log", "-n", "1"); !strings.Contains(out, "생략") || code != ExitOK {
		t.Fatalf("log -n: %d\n%s", code, out)
	}
}

func TestRenumber(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) { return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...) }
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "우리 쪽", "--summary", "a", "--slug", "ours", "--body", "-")
	if code, _, _ := W("renumber", "ADR-0001"); code != ExitFail {
		t.Fatalf("충돌 없는데 바꿈: %d", code)
	}
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", w, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "ours")
	// 다른 브랜치에서 같은 번호로 만든 문서가 합쳐진 상황 + 그 문서를 가리키는 질문
	dec := filepath.Join(w, "projects", "aa", "decisions")
	b, _ := os.ReadFile(filepath.Join(dec, "ADR-0001-ours.md"))
	theirs := strings.Replace(strings.Replace(string(b), "우리 쪽", "저쪽", 1), "summary: a", "summary: b", 1)
	os.WriteFile(filepath.Join(dec, "ADR-0001-theirs.md"), []byte(theirs), 0o644)
	runIn(t, "## 질문\n[[ADR-0001]] 저쪽 결정 따름?\n", "--wiki", w, "-p", "aa", "new", "q", "질문", "--summary", "q", "--body", "-", "--meta", "related=[ADR-0001]")
	if code, out, _ := W("check"); code != ExitFail || !strings.Contains(out, "중복 ID ADR-0001") {
		t.Fatalf("중복 경고 없음: %d %s", code, out)
	}
	code, out, errw := W("renumber", "ADR-0001", "--refs", "Q-0001")
	if code != ExitOK || !strings.Contains(out, "ADR-0001 → ADR-0002: projects/aa/decisions/ADR-0001-theirs.md → projects/aa/decisions/ADR-0002-theirs.md") ||
		!strings.Contains(out, "참조 고침: Q-0001") {
		t.Fatalf("renumber: %d %s %s", code, out, errw)
	}
	nb, _ := os.ReadFile(filepath.Join(dec, "ADR-0002-theirs.md"))
	if !strings.Contains(string(nb), "id: ADR-0002") || !strings.Contains(string(nb), "저쪽") {
		t.Fatalf("새 파일: %s", nb)
	}
	q, _ := os.ReadFile(filepath.Join(w, "projects", "aa", "questions", "Q-0001.md"))
	if !strings.Contains(string(q), "[[ADR-0002]]") || !strings.Contains(string(q), "related: [ADR-0002]") {
		t.Fatalf("참조가 안 바뀜: %s", q)
	}
	if code, out, _ := W("check"); strings.Contains(out, "중복 ID") || strings.Contains(out, "없는 ID") {
		t.Fatalf("renumber 뒤 check: %d %s", code, out)
	}
}
