package app

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	code := Run(args, &out, &errw)
	return code, out.String(), errw.String()
}

func TestSplitGlobal(t *testing.T) {
	g, rest, err := splitGlobal([]string{"ls", "-p", "pf", "--wiki=/w", "--all"})
	if err != nil || g.Project != "pf" || g.Wiki != "/w" || strings.Join(rest, " ") != "ls --all" {
		t.Fatalf("%+v %v %v", g, rest, err)
	}
	if _, _, err := splitGlobal([]string{"ls", "-p"}); err == nil {
		t.Fatal("값 없는 -p 통과")
	}
}

func TestDispatch(t *testing.T) {
	if code, out, _ := run("--version"); code != ExitOK || !strings.HasPrefix(out, "llmw ") {
		t.Fatalf("version: %d %q", code, out)
	}
	if code, _, _ := run(); code != ExitUsage {
		t.Fatalf("인자 없음: %d", code)
	}
	if code, _, _ := run("nope"); code != ExitUsage {
		t.Fatalf("모르는 명령: %d", code)
	}
	if len(stubs) != 0 {
		t.Fatalf("구현 전 명령이 남음: %v", stubs)
	}
}

// SPEC-llmw의 v1 명령이 모두 자리를 갖는지.
func TestSpecCommandsRegistered(t *testing.T) {
	for _, name := range strings.Fields("init link unlink where context status sync fix history revert " +
		"new set supersede answer ls find show path index check project log renumber ack") {
		if lookup(name) == nil {
			t.Errorf("명령 자리 없음: %s", name)
		}
	}
}

func TestReadCommandsOnFixture(t *testing.T) {
	fx, _ := filepath.Abs(filepath.Join("..", "wiki", "testdata", "fixture"))
	if code, out, _ := run("--wiki", fx, "find", "한글"); code != ExitOK || !strings.Contains(out, "pf:SPEC-한글 [draft]") {
		t.Fatalf("find: %d %q", code, out)
	}
	if code, out, _ := run("--wiki", fx, "-p", "pf", "path", "SPEC-한글"); code != ExitOK || out != "projects/pf/specs/한글.md\n" {
		t.Fatalf("path: %d %q", code, out)
	}
	if code, out, _ := run("--wiki", fx, "show", "ADR-0003"); code != ExitOK || !strings.Contains(out, "## TL;DR") {
		t.Fatalf("show: %d %q", code, out)
	}
	if code, out, _ := run("--wiki", fx, "check"); code != ExitFail || !strings.Contains(out, "경고 12개") {
		t.Fatalf("check: %d %q", code, out)
	}
	if code, _, errw := run("--wiki", fx, "-p", "zz", "ls"); code != ExitFail || !strings.Contains(errw, "'zz' 없음") {
		t.Fatalf("없는 키: %d %q", code, errw)
	}
}
