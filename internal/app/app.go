// Package app은 llmw 명령 디스패치와 공통 옵션을 맡는다.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// Version은 빌드 때 -ldflags "-X .../app.Version=..."로 바꿀 수 있다.
var Version = "0.0.1-dev"

// 종료 코드
const (
	ExitOK             = 0
	ExitFail           = 1 // 실행 실패 또는 check 경고
	ExitUsage          = 2 // 사용법 오류
	ExitNotImplemented = 3 // 아직 구현 전 명령
)

// Env는 명령 하나가 받는 실행 환경.
type Env struct {
	Args   []string // 명령 이름 뒤의 인자 (공통 옵션 제거 후)
	Out    io.Writer
	Err    io.Writer
	Global Global
}

// Global은 어느 위치에 써도 되는 공통 옵션.
type Global struct {
	Wiki    string // --wiki <경로>
	Project string // -p, --project <키>
	Cwd     string // 테스트용. 비면 현재 폴더
}

type command struct {
	name    string
	usage   string
	summary string
	v1      bool // SPEC-llmw의 v1 범위
	run     func(*Env) int
}

var commands []command

func register(c command) { commands = append(commands, c) }

func lookup(name string) *command {
	for i := range commands {
		if commands[i].name == name {
			return &commands[i]
		}
	}
	return nil
}

// Run은 llmw 진입점. args는 프로그램 이름을 뺀 인자.
func Run(args []string, out, errw io.Writer) int {
	g, rest, err := splitGlobal(args)
	if err != nil {
		fmt.Fprintf(errw, "오류: %v\n", err)
		return ExitUsage
	}
	if len(rest) == 0 || rest[0] == "-h" || rest[0] == "--help" || rest[0] == "help" {
		if len(rest) > 1 {
			if c := lookup(rest[1]); c != nil {
				fmt.Fprintf(out, "사용법: llmw %s\n  %s\n", c.usage, c.summary)
				return ExitOK
			}
		}
		printHelp(out)
		if len(rest) == 0 {
			return ExitUsage
		}
		return ExitOK
	}
	if rest[0] == "--version" || rest[0] == "version" {
		fmt.Fprintf(out, "llmw %s\n", Version)
		return ExitOK
	}
	c := lookup(rest[0])
	if c == nil {
		fmt.Fprintf(errw, "오류: 모르는 명령 %q. `llmw help`로 목록 보기\n", rest[0])
		return ExitUsage
	}
	return c.run(&Env{Args: rest[1:], Out: out, Err: errw, Global: g})
}

// splitGlobal은 --wiki, -p/--project를 위치와 상관없이 뽑아낸다 (wiki.py도 -p를 명령 앞뒤 모두 받는다).
func splitGlobal(args []string) (Global, []string, error) {
	var g Global
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		name, val, hasVal := strings.Cut(a, "=")
		var dst *string
		if name == "--wiki" && len(rest) > 0 && rest[0] == "init" {
			rest = append(rest, a) // `init --wiki [경로]`는 새 위키 만들기
			continue
		}
		switch name {
		case "--wiki":
			dst = &g.Wiki
		case "-p", "--project":
			dst = &g.Project
		default:
			rest = append(rest, a)
			continue
		}
		if !hasVal {
			if i+1 >= len(args) {
				return g, nil, fmt.Errorf("%s 뒤에 값이 필요함", name)
			}
			i++
			val = args[i]
		}
		*dst = val
	}
	return g, rest, nil
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "llmw %s — LLM 전용 위키 관리\n\n", Version)
	fmt.Fprintln(w, "사용법: llmw [--wiki <경로>] [-p <키>] <명령> [인자]")
	fmt.Fprintln(w, "\n명령 (* = 다음 버전):")
	sorted := append([]command(nil), commands...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].name < sorted[j].name })
	for _, c := range sorted {
		mark := " "
		if c.run == nil || isStub(c.name) {
			mark = "*"
		}
		fmt.Fprintf(w, " %s %-10s %s\n", mark, c.name, c.summary)
	}
	fmt.Fprintln(w, "\n`llmw help <명령>`으로 사용법 보기.")
}

// newFlags는 명령별 FlagSet. 오류는 Env.Err로 보낸다.
func newFlags(e *Env, name string) *flag.FlagSet {
	fs := flag.NewFlagSet("llmw "+name, flag.ContinueOnError)
	fs.SetOutput(e.Err)
	return fs
}

// parse는 플래그와 위치 인자를 섞어 써도 되게 파싱한다.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		// "- 목록 줄"처럼 -로 시작하지만 이 명령의 플래그가 아닌 값은 위치 인자다 (fix의 옛·새 글).
		for len(args) > 0 && strings.HasPrefix(args[0], "-") && args[0] != "--" && fs.Lookup(flagName(args[0])) == nil &&
			flagName(args[0]) != "h" && flagName(args[0]) != "help" {
			pos = append(pos, args[0])
			args = args[1:]
		}
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

func flagName(a string) string {
	n, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
	return n
}

// open은 위키를 찾아 읽는다. 키가 없는 프로젝트면 오류.
func (e *Env) open() (*locate.Result, *wiki.Wiki, error) {
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		if errors.Is(err, locate.ErrNotFound) {
			return nil, nil, fmt.Errorf("%w. --wiki <경로>, LLMW_ROOT, 또는 `llmw link`로 연결", err)
		}
		return nil, nil, err
	}
	if !locate.KeyExists(r.Root, r.Key) {
		return nil, nil, fmt.Errorf("프로젝트 '%s' 없음 (%s). `llmw project list`로 확인", r.Key, r.KeyFrom)
	}
	w, err := wiki.Load(r.Root)
	if err != nil {
		return nil, nil, err
	}
	return r, w, nil
}

func (e *Env) fail(err error) int {
	fmt.Fprintf(e.Err, "오류: %v\n", err)
	return ExitFail
}
