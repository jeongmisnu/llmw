package app

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

func run(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	code := Run(args, &out, &errw)
	return code, out.String(), errw.String()
}

func TestSplitGlobal(t *testing.T) {
	g, rest, err := splitGlobal([]string{"ls", "-p", "myapp", "--wiki=/w", "--all"})
	if err != nil || g.Project != "myapp" || g.Wiki != "/w" || strings.Join(rest, " ") != "ls --all" {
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
	for _, name := range strings.Fields("init link unlink where context status save fix history revert " +
		"new set supersede answer ls find show path index check project log renumber ack") {
		if lookup(name) == nil {
			t.Errorf("명령 자리 없음: %s", name)
		}
	}
}

func TestReadCommandsOnFixture(t *testing.T) {
	fx, _ := filepath.Abs(filepath.Join("..", "wiki", "testdata", "fixture"))
	if code, out, _ := run("--wiki", fx, "find", "한글"); code != ExitOK || !strings.Contains(out, "myapp:SPEC-한글 [draft]") {
		t.Fatalf("find: %d %q", code, out)
	}
	if code, out, _ := run("--wiki", fx, "-p", "myapp", "path", "SPEC-한글"); code != ExitOK || out != "projects/myapp/specs/한글.md\n" {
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

// 사용자용 도움말: 모든 명령이 개요와 명령별 설명을 갖고, 사용법의 옵션을 빠뜨리지 않는다.
func TestHelpCoversCommands(t *testing.T) {
	optRE := regexp.MustCompile(`--[a-z][a-z-]*`)
	for lang, ht := range helpByLang {
		for _, c := range commands {
			if !regexp.MustCompile(`(?m)^  ` + c.name + ` `).MatchString(ht.overview) {
				t.Errorf("%s: 개요에 없음: %s", lang, c.name)
			}
			h, ok := ht.commands[c.name]
			if !ok {
				t.Errorf("%s: 명령 도움말 없음: %s", lang, c.name)
				continue
			}
			if !strings.HasPrefix(h, "llmw "+c.name+" — ") {
				t.Errorf("%s: %s 도움말 첫 줄: %q", lang, c.name, strings.SplitN(h, "\n", 2)[0])
			}
			for _, o := range optRE.FindAllString(c.usage, -1) {
				if !strings.Contains(h, o) {
					t.Errorf("%s: %s 도움말에 옵션 %s 없음", lang, c.name, o)
				}
			}
		}
		for name := range ht.commands {
			if lookup(name) == nil && !helpTopics[name] {
				t.Errorf("%s: 없는 명령의 도움말: %s", lang, name)
			}
		}
		// 모든 언어가 같은 항목을 갖는다.
		for name := range helpByLang[i18n.Default].commands {
			if _, ok := ht.commands[name]; !ok {
				t.Errorf("%s: 영어에는 있는 도움말이 없음: %s", lang, name)
			}
		}
	}
	if _, ok := helpByLang["ko"]; !ok {
		t.Fatal("한국어 도움말 없음")
	}
}

func TestHelpDispatch(t *testing.T) {
	if code, out, _ := run("help"); code != ExitOK || !strings.Contains(out, "llmw help <명령>") {
		t.Fatalf("help: %d %q", code, out)
	}
	if code, out, _ := run("help", "save"); code != ExitOK || !strings.HasPrefix(out, "llmw save — ") {
		t.Fatalf("help save: %d %q", code, out)
	}
	if code, _, _ := run("help", "nope"); code != ExitUsage {
		t.Fatalf("help nope: %d", code)
	}
	// --help는 명령을 실행하지 않는다 (index가 파일을 쓰지 않음)
	dir := t.TempDir()
	cases := map[string][]string{
		"index": {"--wiki", dir, "index", "--help"},
		"new":   {"--wiki", dir, "new", "adr", "x", "-h"},
		"fix":   {"fix", "-h"},
	}
	for name, args := range cases {
		code, out, errw := run(args...)
		if code != ExitOK || !strings.HasPrefix(out, "llmw "+name+" — ") || errw != "" {
			t.Fatalf("%v: %d %q %q", args, code, out, errw)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("--help가 파일을 만듦: %v", entries)
	}
}

// 흔한 CLI 관례: --help/-h/-v, help --help, 비슷한 명령 제안, 모르는 옵션 오류, -- 뒤는 값.
func TestCLIConventions(t *testing.T) {
	for _, a := range [][]string{{"--help"}, {"-h"}, {"help", "--help"}, {"help", "-h"}, {"--help", "help"}} {
		if code, out, _ := run(a...); code != ExitOK || !strings.Contains(out, "llmw help <명령>") {
			t.Errorf("%v: %d", a, code)
		}
	}
	for _, a := range []string{"--version", "-v", "-V", "version"} {
		if code, out, _ := run(a); code != ExitOK || !strings.HasPrefix(out, "llmw ") {
			t.Errorf("%s: %d %q", a, code, out)
		}
	}
	if code, _, errw := run("stauts"); code != ExitUsage || !strings.Contains(errw, "llmw status") {
		t.Errorf("제안: %d %q", code, errw)
	}
	if code, _, errw := run("ls", "--bogus"); code != ExitUsage || !strings.Contains(errw, "모르는 옵션 --bogus") {
		t.Errorf("모르는 옵션: %d %q", code, errw)
	}
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	note := fs.String("note", "", "")
	pos, err := parse(fs, []string{"ID", "- 목록 줄", "--note", "n", "--", "--note", "-h"})
	if err != nil || *note != "n" || strings.Join(pos, "|") != "ID|- 목록 줄|--note|-h" {
		t.Errorf("parse: %v %q %q", err, *note, pos)
	}
}

func TestVersionString(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "v0.1.0-beta.1"
	if code, out, _ := run("-v"); code != ExitOK || out != "llmw 0.1.0-beta.1\n" {
		t.Fatalf("-v: %d %q", code, out)
	}
}
