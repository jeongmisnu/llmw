package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jeongmisnu/llmw/internal/approval"
)

var codeRe = regexp.MustCompile(`\b[A-Z]{4}\b`)

// terminal은 llmw가 사용자의 터미널에서 도는 것처럼 한다: "agree"면 사용자가 확인 낱말을 그대로 치고,
// "refuse"면 다른 글을 친다. "none"은 AI 도구처럼 터미널이 없다 (go test의 기본).
func terminal(t *testing.T, mode string) {
	t.Helper()
	old := askUser
	t.Cleanup(func() { askUser = old })
	askUser = func(e *Env, prompt string) (string, bool) {
		switch mode {
		case "agree":
			m := codeRe.FindAllString(prompt[strings.LastIndex(prompt, "\n"):], -1)
			if len(m) == 0 {
				t.Fatalf("no code in prompt %q", prompt)
			}
			return strings.ToLower(m[len(m)-1]), true // 대소문자는 가리지 않는다
		case "refuse":
			return "no", true
		}
		return "", false
	}
}

func confirmedADR(t *testing.T, w string) string {
	t.Helper()
	if code, out, errw := runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "사과는 빨강", "--summary", "색", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %d %s %s", code, out, errw)
	}
	if code, _, errw := run("--wiki", w, "-p", "aa", "set", "ADR-0001", "confirmed"); code != ExitOK {
		t.Fatalf("confirm: %s", errw)
	}
	return filepath.Join(w, "projects", "aa", "decisions")
}

// --approved 글만으로는 끝맺은 문서가 바뀌지 않는다. 사용자의 허락(llmw allow)이 있어야 한다.
func TestApprovedTextIsNotPermission(t *testing.T) {
	w := newWiki(t)
	confirmedADR(t, w)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}

	code, _, errw := A("set", "ADR-0001", "summary=바뀐 색", "--approved", "사용자: 좋아")
	if code != ExitNeedsApproval || !strings.Contains(errw, "llmw allow aa:ADR-0001") {
		t.Fatalf("approved text alone: %d %q", code, errw)
	}
	// 큰 본문 변경을 허락 없이 fix로 하면 표기 수정으로 빠져나가지 않고 거부된다
	if code, _, _ := A("fix", "ADR-0001", "한다.", "하지 않기로 하고 다른 길로 간다.", "--note", "x"); code != ExitNeedsApproval {
		t.Fatalf("big fix without permission: %d", code)
	}
	// 거부되면 허락 요청이 남는다
	if _, out, _ := A("allow", "--list"); !strings.Contains(out, "aa:ADR-0001") {
		t.Fatalf("request not listed: %q", out)
	}
	// AI 도구(터미널 없음)는 허락을 만들 수 없다
	if code, _, errw := A("allow", "ADR-0001"); code != ExitNeedsApproval || !strings.Contains(errw, "terminal") && !strings.Contains(errw, "터미널") {
		t.Fatalf("allow without terminal: %d %q", code, errw)
	}
	// 사용자가 다른 글을 치면 허락하지 않는다
	terminal(t, "refuse")
	if code, _, _ := A("allow", "ADR-0001"); code != ExitNeedsApproval {
		t.Fatalf("wrong code accepted: %d", code)
	}
	// 사용자가 한 번 허락 → 한 번만 바뀐다
	terminal(t, "agree")
	if code, out, errw := A("allow", "ADR-0001"); code != ExitOK {
		t.Fatalf("allow: %d %s %s", code, out, errw)
	}
	terminal(t, "none")
	code, out, errw := A("set", "ADR-0001", "summary=바뀐 색", "--approved", "사용자: 좋아")
	if code != ExitOK || !strings.Contains(errw, "llmw changes") {
		t.Fatalf("with permission: %d %q %q", code, out, errw)
	}
	if code, _, _ := A("set", "ADR-0001", "summary=또 바뀐 색"); code != ExitNeedsApproval {
		t.Fatalf("once permission used twice: %d", code)
	}
	if _, out, _ := A("allow", "--list"); strings.Contains(out, "allowed") || strings.Contains(out, "허락함") {
		t.Fatalf("used permission still listed: %q", out)
	}
	// 이력에 허락과 스냅샷이 남는다
	_, out, _ = A("history", "ADR-0001", "--full")
	if !strings.Contains(out, "- grant: once terminal") || !strings.Contains(out, "- before: ") {
		t.Fatalf("history:\n%s", out)
	}
}

// 아주 작은 표기 수정은 허락 없이 보류로 적용되고, 기록·경고가 남는다.
func TestSmallFixPendingAndLogged(t *testing.T) {
	w := newWiki(t)
	confirmedADR(t, w)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	code, out, errw := A("fix", "ADR-0001", "한다.", "한다!", "--note", "문장 부호")
	if code != ExitOK || !strings.Contains(out, "표기") || !strings.Contains(errw, "aa:ADR-0001") {
		t.Fatalf("small fix: %d %q %q", code, out, errw)
	}
	_, ctx, _ := A("context")
	if !strings.Contains(ctx, "llmw changes") {
		t.Fatalf("context has no warning:\n%s", ctx)
	}
	_, out, _ = A("changes")
	if !strings.Contains(out, "aa:ADR-0001") {
		t.Fatalf("changes: %q", out)
	}
	// AI는 확인 처리를 못 하고, 사용자는 한다
	if code, _, _ := A("changes", "--seen"); code != ExitNeedsApproval {
		t.Fatalf("seen without terminal: %d", code)
	}
	terminal(t, "agree")
	if code, _, errw := A("changes", "--seen"); code != ExitOK {
		t.Fatalf("seen: %d %s", code, errw)
	}
	if _, ctx, _ := A("context"); strings.Contains(ctx, "llmw changes") {
		t.Fatalf("warning stays after review:\n%s", ctx)
	}
}

// 사용자가 터미널에서 직접 바꾸면 그 자리에서 확인 낱말로 허락한다.
func TestUserTerminalConfirmsInPlace(t *testing.T) {
	w := newWiki(t)
	confirmedADR(t, w)
	terminal(t, "agree")
	if code, out, errw := run("--wiki", w, "-p", "aa", "set", "ADR-0001", "summary=새 색"); code != ExitOK {
		t.Fatalf("in place: %d %s %s", code, out, errw)
	}
	terminal(t, "refuse")
	if code, _, _ := run("--wiki", w, "-p", "aa", "set", "ADR-0001", "summary=다른 색"); code != ExitNeedsApproval {
		t.Fatalf("refused in place: %d", code)
	}
}

// 지속 허락은 기한까지 여러 번 쓰고, 기한이 지나면 끝난다. 범위 전체 허락도 된다.
func TestAlwaysPermissionExpires(t *testing.T) {
	w := newWiki(t)
	confirmedADR(t, w)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	terminal(t, "agree")
	if code, _, errw := A("allow", "--all", "--always", "--for", "2h"); code != ExitOK {
		t.Fatalf("allow all: %s", errw)
	}
	terminal(t, "none")
	for _, v := range []string{"하나", "둘"} {
		if code, _, errw := A("set", "ADR-0001", "summary="+v); code != ExitOK {
			t.Fatalf("always %s: %d %s", v, code, errw)
		}
	}
	defer func(f func() time.Time) { approval.Now = f }(approval.Now)
	approval.Now = func() time.Time { return time.Now().Add(3 * time.Hour) }
	if code, _, _ := A("set", "ADR-0001", "summary=셋"); code != ExitNeedsApproval {
		t.Fatalf("expired permission used: %d", code)
	}
}

// 손으로 고친 끝맺은 문서는 허락이 있어야 기록되고, 스냅샷으로 되돌릴 수 있다.
func TestRecordNeedsPermissionAndRevertsFromSnapshot(t *testing.T) {
	w := newWiki(t)
	dir := confirmedADR(t, w)
	ents, _ := os.ReadDir(dir)
	file := filepath.Join(dir, ents[0].Name())
	before := readF(t, file)
	if code, _, errw := run("--wiki", w, "save", "-m", "확정"); code != ExitOK {
		t.Fatalf("save: %s", errw)
	}
	os.WriteFile(file, []byte(before+"\n손으로 더한 줄\n"), 0o644)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	if code, _, _ := A("history", "ADR-0001", "--record", "손으로 고침"); code != ExitNeedsApproval {
		t.Fatalf("record without permission: %d", code)
	}
	terminal(t, "agree")
	if code, out, errw := A("history", "ADR-0001", "--record", "손으로 고침"); code != ExitOK {
		t.Fatalf("record: %d %s %s", code, out, errw)
	}
	_, out, _ := A("history", "ADR-0001")
	n := strings.Fields(strings.Split(strings.TrimSpace(out), "\n")[len(strings.Split(strings.TrimSpace(out), "\n"))-2])[0]
	if code, out, errw := A("revert", "ADR-0001", n); code != ExitOK {
		t.Fatalf("revert from snapshot: %d %s %s", code, out, errw)
	}
	if got := readF(t, file); strings.Contains(got, "손으로 더한 줄") {
		t.Fatalf("not reverted:\n%s", got)
	}
}

func TestSmallEdit(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"사과는 빨강이다.", "사과는 빨강이다!", true},
		{"[[ADR-0001]]", "[[ADR-0010]]", true},
		{"사과는 빨강이다.", "사과는 초록이고 맛이 시다.", false},
		{"한 줄", "한 줄\n둘째 줄", false},
	} {
		if smallEdit(c.a, c.b) != c.want {
			t.Errorf("smallEdit(%q, %q) = %v", c.a, c.b, !c.want)
		}
	}
}
