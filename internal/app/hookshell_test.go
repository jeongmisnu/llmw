package app

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// 훅 명령을 실제 셸로 돌려 본다: macOS·Linux의 sh, Windows의 Git Bash·PowerShell·cmd.
// 셸이 없는 컴퓨터에서는 그 경우만 건너뛴다 (CI가 세 운영체제에서 모두 돈다).

type hookShell struct {
	name string
	argv func(cmd string) []string
	ps   bool // PowerShell (Gemini는 명령 끝에 종료 코드 검사를 붙인다)
}

func findShells() []hookShell {
	var out []hookShell
	sh := ""
	if runtime.GOOS == "windows" {
		for _, p := range []string{`C:\Program Files\Git\bin\bash.exe`, `C:\Program Files\Git\usr\bin\bash.exe`} {
			if _, err := os.Stat(p); err == nil {
				sh = p
				break
			}
		}
	} else if p, err := exec.LookPath("sh"); err == nil {
		sh = p
	}
	if sh != "" {
		out = append(out, hookShell{name: "sh", argv: func(c string) []string { return []string{sh, "-c", c} }})
	}
	for _, n := range []string{"pwsh", "powershell"} {
		if p, err := exec.LookPath(n); err == nil {
			p := p
			out = append(out, hookShell{name: n, ps: true, argv: func(c string) []string {
				return []string{p, "-NoProfile", "-NonInteractive", "-Command", c}
			}})
		}
	}
	return out
}

// fakeLLMW는 이 테스트 바이너리를 dir/name에 복사한다. LLMW_FAKE=1이면 받은 인자와 stdin을 찍고 끝난다 (main_test.go).
func fakeLLMW(t *testing.T, dir, name string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		// 나란히 도는 테스트가 막 쓴 실행 파일을 돌리면 "text file busy"가 날 수 있어, 쓰지 않고 잇는다.
		// Windows는 실행 중인 파일의 링크를 지우지 못하므로 복사한다.
		if os.MkdirAll(dir, 0o755) == nil && os.Link(self, filepath.Join(dir, name)) == nil {
			return
		}
	}
	src, err := os.Open(self)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		t.Fatal(err)
	}
	dst.Close()
}

func exeName(base string) string {
	if runtime.GOOS == "windows" {
		return base + ".exe"
	}
	return base
}

// runHook은 훅 명령을 도구가 하듯 돌린다. Gemini는 $GEMINI_PROJECT_DIR를 따옴표 친 경로로 바꿔 넣고,
// PowerShell이면 끝에 종료 코드 검사를 붙인다.
func runHook(t *testing.T, sh hookShell, tg hookTarget, command, repo, home, pathDirs, stdin string) (string, int) {
	t.Helper()
	if tg.agent == "gemini" {
		command = strings.ReplaceAll(command, "$GEMINI_PROJECT_DIR", "'"+repo+"'")
		if sh.ps {
			command += "; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }"
		}
	}
	argv := sh.argv(command)
	c := exec.Command(argv[0], argv[1:]...)
	c.Dir = repo
	env := []string{"LLMW_FAKE=1", "HOME=" + home, "USERPROFILE=" + home, "PATH=" + pathDirs,
		"CLAUDE_PROJECT_DIR=" + repo, "GEMINI_PROJECT_DIR=" + repo}
	for _, k := range []string{"SystemRoot", "SYSTEMROOT", "windir", "TEMP", "TMP", "PATHEXT", "ComSpec", "PSModulePath", "PROCESSOR_ARCHITECTURE", "LOCALAPPDATA", "APPDATA", "ProgramFiles"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	c.Env = env
	c.Stdin = strings.NewReader(stdin)
	out, err := c.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("%s: %v", sh.name, err)
	}
	return strings.TrimSpace(string(out)), code
}

// basePath는 셸이 돌기 위해 꼭 필요한 PATH (llmw는 없음).
func basePath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("SystemRoot"), "System32")
	}
	return "/usr/bin:/bin"
}

func TestHookCommandsInShells(t *testing.T) {
	shells := findShells()
	if len(shells) == 0 {
		t.Skip("no sh or PowerShell")
	}
	sep := string(os.PathListSeparator)
	for _, sh := range shells {
		for _, tg := range hookTargets {
			if tg.psRoot == "" && sh.ps {
				continue // Codex는 Windows에서 commandWindows를 cmd.exe로 돌린다 (아래 테스트)
			}
			for _, k := range hookKinds {
				name := sh.name + "/" + tg.agent + "/" + k.name
				t.Run(name, func(t *testing.T) {
					t.Parallel() // Windows는 셸 하나 띄우는 데 몇 초라, 훅이 늘면 차례로는 10분 제한을 넘는다
					tmp := t.TempDir()
					home := filepath.Join(tmp, "home")
					repo := filepath.Join(tmp, "code", "my app") // 빈칸 있는 경로
					os.MkdirAll(home, 0o755)
					os.MkdirAll(repo, 0o755)
					cmd := hookCommand(tg, k, false)
					wantArgs := "ARGS[" + k.args(tg) + "] STDIN[{\"x\":1}]"

					// 1. 아무 데도 llmw가 없으면 조용히 성공한다 (Gemini는 {}).
					out, code := runHook(t, sh, tg, cmd, repo, home, basePath(), `{"x":1}`)
					want := ""
					if tg.json {
						want = "{}"
					}
					if code != 0 || out != want {
						t.Fatalf("no llmw: code %d, out %q", code, out)
					}

					// 2. PATH의 llmw를 부르고 stdin을 넘긴다.
					bin := filepath.Join(tmp, "bin")
					fakeLLMW(t, bin, exeName("llmw"))
					out, code = runHook(t, sh, tg, cmd, repo, home, bin+sep+basePath(), `{"x":1}`)
					if code != 0 || out != wantArgs {
						t.Fatalf("PATH llmw: code %d, out %q", code, out)
					}

					// 3. PATH에 없으면 저장소 옆 llm-wiki 클론의 cli/bin을 쓴다.
					clone := filepath.Join(tmp, "code", "llm-wiki", "cli", "bin")
					if sh.ps {
						fakeLLMW(t, clone, "llmw-windows-amd64.exe")
						fakeLLMW(t, clone, "llmw-windows-arm64.exe")
					} else if runtime.GOOS == "windows" {
						// Git Bash: vendor.sh가 만드는 것처럼 sh 실행 스크립트가 .exe를 부른다
						fakeLLMW(t, clone, "llmw-windows-amd64.exe")
						os.WriteFile(filepath.Join(clone, "llmw"), []byte("#!/bin/sh\nexec \"$(dirname \"$0\")/llmw-windows-amd64.exe\" \"$@\"\n"), 0o755)
					} else {
						fakeLLMW(t, clone, "llmw")
					}
					out, code = runHook(t, sh, tg, cmd, repo, home, basePath(), `{"x":1}`)
					if code != 0 || out != wantArgs {
						t.Fatalf("wiki clone llmw: code %d, out %q", code, out)
					}
				})
			}
		}
	}
}

func TestCodexWindowsCommand(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd.exe only on Windows")
	}
	tg := *targetFor("gpt")
	cmdExe := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	shell := hookShell{name: "cmd", argv: func(c string) []string { return []string{cmdExe, "/d", "/s", "/c", c} }}
	for _, k := range hookKinds {
		t.Run(k.name, func(t *testing.T) {
			tmp := t.TempDir()
			repo := filepath.Join(tmp, "my app")
			os.MkdirAll(repo, 0o755)
			c := cmdHookCommand(tg, k, false)
			if out, code := runHook(t, shell, tg, c, repo, tmp, basePath(), `{"x":1}`); code != 0 || out != "" {
				t.Fatalf("no llmw: code %d, out %q", code, out)
			}
			bin := filepath.Join(tmp, "bin")
			fakeLLMW(t, bin, "llmw.exe")
			want := "ARGS[" + k.args(tg) + "] STDIN[{\"x\":1}]"
			if out, code := runHook(t, shell, tg, c, repo, tmp, bin+";"+basePath(), `{"x":1}`); code != 0 || out != want {
				t.Fatalf("PATH llmw: code %d, out %q", code, out)
			}
		})
	}
}
