// Package app은 llmw 명령 디스패치와 공통 옵션을 맡는다.
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// Version은 빌드 때 -ldflags "-X .../app.Version=..."로 바꿀 수 있다 (build.sh, 릴리스 워크플로는 git 태그를 넣는다).
var Version = "0.0.1-dev"

// versionString은 llmw -v가 보여 주는 버전. ldflags가 없으면 go install이 기록한 모듈 버전(태그)을 쓴다.
// 앞의 v는 뗀다 (v0.1.0-beta.1 → 0.1.0-beta.1).
func versionString() string {
	v := Version
	if v == "0.0.1-dev" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			v = bi.Main.Version
		}
	}
	return strings.TrimPrefix(v, "v")
}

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
	wrote  map[string]bool // writeIfChanged가 이미 알린 파일 (같은 파일을 두 번 알리지 않음)
	files  *fileLog        // 있으면 쓰는 파일을 알리지 않고 여기에 모은다 (init 미리 보기·요약)
}

// Global은 어느 위치에 써도 되는 공통 옵션.
type Global struct {
	Wiki    string // --wiki <경로>
	Project string // -p, --project <키>
	Cwd     string // 테스트용. 비면 현재 폴더
	Lang    string // --lang <코드>. 사용자용 출력 언어
	NoColor bool   // --no-color. 터미널에서도 색 없이 (SPEC-cli-output)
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
	setLanguage(g.Lang)
	if err != nil {
		fmt.Fprint(errw, term.For(errw, g.NoColor).Label(fmt.Sprintf(T("error: %v\n"), err), term.For(errw, g.NoColor).Red))
		return ExitUsage
	}
	if len(rest) == 0 || isHelpArg(rest[0]) || rest[0] == "help" {
		// llmw help <명령>. `llmw help --help`, `llmw --help help`는 전체 도움말.
		if len(rest) > 1 && rest[1] != "help" && !isHelpArg(rest[1]) {
			c := lookup(rest[1])
			if h, ok := helpTopic(rest[1]); c == nil && ok {
				fmt.Fprint(out, paintHelp(term.For(out, g.NoColor), h, false)) // 명령이 아닌 주제 (llmw help lang)
				return ExitOK
			}
			if c == nil {
				unknownCommand(errw, rest[1], g.NoColor)
				return ExitUsage
			}
			printCommandHelp(out, c, g.NoColor)
			return ExitOK
		}
		if len(rest) == 0 && menuWanted(out) {
			return runMenu(g) // 터미널의 사용자만. AI 도구·파이프는 아래 도움말 그대로
		}
		printHelp(out, g.NoColor)
		if len(rest) == 0 {
			return ExitUsage
		}
		return ExitOK
	}
	switch rest[0] {
	case "--version", "-v", "-V", "version":
		fmt.Fprintf(out, "llmw %s\n", versionString())
		return ExitOK
	}
	c := lookup(rest[0])
	if c == nil {
		unknownCommand(errw, rest[0], g.NoColor)
		return ExitUsage
	}
	if wantsHelp(rest[1:]) {
		printCommandHelp(out, c, g.NoColor)
		return ExitOK
	}
	env := &Env{Args: rest[1:], Out: out, Err: errw, Global: g}
	if err := formatGuard(c.name, env); err != nil {
		return env.fail(err)
	}
	return c.run(env)
}

// langSource는 이번 실행의 출력 언어와 그 근거 (llmw where가 보여준다).
var langSource i18n.Source

// setLanguage는 사용자용 출력 언어를 정한다: --lang, LLMW_LANG, 사용자 설정 파일의 lang:, 시스템 로캘, 영어 순.
// AI용 출력(guide, context)과 위키에 쓰는 글은 여기서 바뀌지 않는다.
func setLanguage(flag string) {
	langSource = i18n.Detect(flag, os.Getenv, i18n.ConfigFile(os.Getenv))
	i18n.Set(langSource.Lang)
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
		if a == "--no-color" {
			g.NoColor = true
			continue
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
		case "--lang":
			dst = &g.Lang
		default:
			rest = append(rest, a)
			continue
		}
		if !hasVal {
			if i+1 >= len(args) {
				return g, nil, fmt.Errorf(T("%s needs a value"), name)
			}
			i++
			val = args[i]
		}
		*dst = val
	}
	return g, rest, nil
}

// newFlags는 명령별 FlagSet. 오류는 Env.Err로 보낸다.
func newFlags(e *Env, name string) *flag.FlagSet {
	fs := flag.NewFlagSet("llmw "+name, flag.ContinueOnError)
	fs.SetOutput(e.Err)
	// Go 기본 Usage(플래그 전체 목록) 대신 한 줄. 자세한 설명은 --help.
	fs.Usage = func() { fmt.Fprintf(e.Err, T("more: llmw %s --help\n"), name) }
	return fs
}

// parse는 플래그와 위치 인자를 섞어 써도 되게 파싱한다.
// "--" 뒤는 모두 위치 인자다. 옵션처럼 생긴 모르는 인자(--bogus)는 오류.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var tail []string
	for i, a := range args {
		if a == "--" {
			args, tail = args[:i], args[i+1:]
			break
		}
	}
	var pos []string
	for {
		// "- 목록 줄"처럼 -로 시작하지만 이 명령의 플래그가 아닌 값은 위치 인자다 (fix의 옛·새 글).
		for len(args) > 0 && strings.HasPrefix(args[0], "-") && fs.Lookup(flagName(args[0])) == nil &&
			flagName(args[0]) != "h" && flagName(args[0]) != "help" {
			if optionLike.MatchString(args[0]) {
				fmt.Fprintf(fs.Output(), T("error: unknown option %s\n"), args[0])
				fs.Usage()
				return nil, fmt.Errorf(T("unknown option %s"), args[0])
			}
			pos = append(pos, args[0])
			args = args[1:]
		}
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return append(pos, tail...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

// optionLike는 옵션 이름처럼 생긴 인자 (-x, --name, --name=값). "- 목록 줄", "-1"은 아니다.
var optionLike = regexp.MustCompile(`^--?[A-Za-z][A-Za-z0-9-]*(=.*)?$`)

func flagName(a string) string {
	n, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
	return n
}

// open은 위키를 찾아 읽는다. 키가 없는 프로젝트면 오류.
func (e *Env) open() (*locate.Result, *wiki.Wiki, error) {
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil {
		if errors.Is(err, locate.ErrNotFound) {
			return nil, nil, fmt.Errorf(T("%w. Use --wiki <path>, LLMW_ROOT, or connect with `llmw link`"), err)
		}
		return nil, nil, err
	}
	if !locate.KeyExists(r.Root, r.Key) {
		return nil, nil, fmt.Errorf(T("no project '%s' (%s). See `llmw project list`"), r.Key, r.KeyFrom)
	}
	w, err := wiki.Load(r.Root)
	if err != nil {
		return nil, nil, err
	}
	return r, w, nil
}

func (e *Env) fail(err error) int {
	p := e.paint(e.Err)
	fmt.Fprint(e.Err, p.Label(fmt.Sprintf(T("error: %v\n"), err), p.Red))
	return ExitFail
}

// paint는 w에 쓸 때의 색칠 도구. 파이프·파일이면 색 없이 예전 그대로 (SPEC-cli-output).
func (e *Env) paint(w io.Writer) term.Painter { return term.For(w, e.Global.NoColor) }
