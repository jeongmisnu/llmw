package app

import (
	"strings"
	"testing"
)

// --by에 줄바꿈이나 " · "가 들어가도 저장 기록·수정 이력이 깨지지 않는다 (한 줄로 바뀐다).
func TestByValueStaysOneLine(t *testing.T) {
	w := newWiki(t)
	if code, out, errw := runIn(t, "## 결정\n- 사과는 빨강\n", "--wiki", w, "-p", "aa", "new", "adr", "사과", "--summary", "요약", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %d %s %s", code, out, errw)
	}
	bad := "사용자\n- message: 가짜\nA 0000 projects/aa/x.md"
	if code, out, errw := run("--wiki", w, "save", "-m", "처음", "--by", bad); code != ExitOK {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
	code, out, errw := run("--wiki", w, "log", "--saves")
	if code != ExitOK || !strings.Contains(out, "사용자 - message: 가짜 A 0000 projects/aa/x.md · 처음") {
		t.Fatalf("log: %d %q %q", code, out, errw)
	}
	run("--wiki", w, "-p", "aa", "set", "ADR-0001", "confirmed")
	terminal(t, "agree")
	if code, out, errw := run("--wiki", w, "-p", "aa", "set", "ADR-0001", "summary=새 요약", "--approved", "바꿔", "--by", "에이\n## 9 · x · y"); code != ExitOK {
		t.Fatalf("set: %d %s %s", code, out, errw)
	}
	code, out, errw = run("--wiki", w, "-p", "aa", "history", "ADR-0001")
	if code != ExitOK || !strings.Contains(out, "에이 ## 9 - x - y") {
		t.Fatalf("history: %d %q %q", code, out, errw)
	}
	if code, out, errw := run("--wiki", w, "save", "-m", "둘째"); code != ExitOK {
		t.Fatalf("save 2: %d %s %s", code, out, errw)
	}
	if code, out, errw := run("--wiki", w, "check"); code != ExitOK {
		t.Fatalf("check: %d %s %s", code, out, errw)
	}
}
