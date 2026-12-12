package term

import (
	"bytes"
	"strings"
	"testing"
)

func env(m map[string]string) func() {
	old := Getenv
	Getenv = func(k string) string { return m[k] }
	return func() { Getenv = old }
}

func TestFor(t *testing.T) {
	var b bytes.Buffer
	defer env(map[string]string{})()
	if p := For(&b, false); p.Color() || p.Rich() || p.Width() != 80 {
		t.Fatalf("pipe must be plain: %+v", p)
	}
	env(map[string]string{"CLICOLOR_FORCE": "1", "COLUMNS": "120"})
	if p := For(&b, false); !p.Color() || !p.Rich() || p.Width() != 120 || p.Bold("x") != "\x1b[1mx\x1b[0m" {
		t.Fatalf("CLICOLOR_FORCE: %+v", p)
	}
	if p := For(&b, true); p.Color() {
		t.Fatal("--no-color must beat CLICOLOR_FORCE")
	}
	env(map[string]string{"CLICOLOR_FORCE": "1", "NO_COLOR": "1"})
	if p := For(&b, false); p.Color() || p.Bold("x") != "x" {
		t.Fatal("NO_COLOR must beat CLICOLOR_FORCE")
	}
	env(map[string]string{"CLICOLOR_FORCE": "1", "TERM": "dumb"})
	if p := For(&b, false); p.Color() {
		t.Fatal("TERM=dumb")
	}
}

func TestWidth(t *testing.T) {
	for s, w := range map[string]int{"abc": 3, "한글": 4, "a한b": 4, "\x1b[1m굵게\x1b[0m": 4, "é": 1} {
		if got := Width(s); got != w {
			t.Errorf("Width(%q) = %d, want %d", s, got, w)
		}
	}
	if got := Truncate("한국어 설명입니다", 9); got != "한국어…" || Width(got) > 9 {
		t.Errorf("Truncate: %q", got)
	}
	if got := Truncate("short", 9); got != "short" {
		t.Errorf("Truncate short: %q", got)
	}
	if got := Pad("한", 4); got != "한  " {
		t.Errorf("Pad: %q", got)
	}
	p := Terminal(80, true)
	if got := p.Label("오류: 무엇", p.Red); !strings.HasPrefix(got, "\x1b[1;31m오류:\x1b[0m 무엇") {
		t.Errorf("Label: %q", got)
	}
}
