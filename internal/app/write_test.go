package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// newWiki는 init --wiki로 빈 위키를 만들고 프로젝트 aa를 더한다.
func newWiki(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if code, out, errw := run("init", "--wiki", dir); code != ExitOK && code != ExitFail {
		t.Fatalf("init --wiki: %d %s %s", code, out, errw)
	}
	if code, out, errw := run("--wiki", dir, "project", "add", "aa", "에이"); code != ExitOK {
		t.Fatalf("project add: %d %s %s", code, out, errw)
	}
	myapp := filepath.Join(dir, "projects", "aa", "PROJECT.md")
	b, _ := os.ReadFile(myapp)
	os.WriteFile(myapp, []byte(strings.Replace(string(b), "무엇을 만드는 프로젝트인지 한 줄", "테스트 프로젝트", 1)), 0o644)
	return dir
}

func runIn(t *testing.T, stdinText string, args ...string) (int, string, string) {
	t.Helper()
	if stdinText != "" {
		f := filepath.Join(t.TempDir(), "stdin")
		os.WriteFile(f, []byte(stdinText), 0o644)
		fh, _ := os.Open(f)
		old := os.Stdin
		os.Stdin = fh
		defer func() { os.Stdin = old; fh.Close() }()
	}
	var out, errw bytes.Buffer
	code := Run(args, &out, &errw)
	return code, out.String(), errw.String()
}

func TestWriteFlow(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	body := "## 결정\n한다.\n\n## 이유\n- 근거\n\n## 검토한 대안\n| 대안 | 버린 이유 |\n| --- | --- |\n| 다른 길 | 느리다 |\n\n## 다시 볼 조건\n- 없음\n"
	code, out, errw := runIn(t, body, "--wiki", w, "-p", "aa", "new", "adr", "첫 결정", "--summary", "요약", "--slug", "first", "--body", "-")
	if code != ExitOK || !strings.HasPrefix(out, "+ aa:ADR-0001 projects/aa/decisions/ADR-0001-first.md") || strings.Contains(out, "섹션 없음") {
		t.Fatalf("new: %d %q %q", code, out, errw)
	}
	if code, out, _ := W("set", "ADR-0001", "confirmed"); code != ExitOK || !strings.Contains(out, "이력 1(끝맺음)") {
		t.Fatalf("set confirmed: %d %q", code, out)
	}
	if code, _, errw := W("set", "ADR-0001", "summary=바뀜"); code != ExitNeedsApproval || !strings.Contains(errw, "--approved") {
		t.Fatalf("허락 없는 변경: %d %q", code, errw)
	}
	if code, out, _ := W("fix", "ADR-0001", "한다.", "한다 (확정).", "--note", "표기"); code != ExitOK || !strings.Contains(out, "이력 2(표기)") {
		t.Fatalf("fix: %d %q", code, out)
	}
	if code, out, _ := W("status"); code != ExitOK || !strings.Contains(out, "확인 대기: ADR-0001(1)") {
		t.Fatalf("status: %q", out)
	}
	if code, out, _ := W("revert", "ADR-0001", "2"); code != ExitOK || !strings.Contains(out, "이력 3(되돌림)") {
		t.Fatalf("revert: %d %q", code, out)
	}
	b, _ := os.ReadFile(filepath.Join(w, "projects/aa/decisions/ADR-0001-first.md"))
	if !strings.Contains(string(b), "\n한다.\n") || !strings.Contains(string(b), "revision: 3") {
		t.Fatalf("되돌린 본문:\n%s", b)
	}
	if code, out, _ := W("ack", "ADR-0001", "all"); code != ExitOK || !strings.Contains(out, "확인 2개") {
		t.Fatalf("ack: %q", out)
	}
	// llmw 밖에서 바꾸면 check가 잡고, 기록하면 풀린다
	os.WriteFile(filepath.Join(w, "projects/aa/decisions/ADR-0001-first.md"), append(b, "추가\n"...), 0o644)
	if code, out, _ := W("check"); code != ExitFail || !strings.Contains(out, "이력 없는 변경") {
		t.Fatalf("check: %d %q", code, out)
	}
	if code, _, _ := W("history", "ADR-0001", "--record", "손으로 고침", "--approved", "사용자: 좋아"); code != ExitNeedsApproval {
		t.Fatalf("record without permission: %d", code)
	}
	terminal(t, "agree")
	if code, out, _ := W("history", "ADR-0001", "--record", "손으로 고침", "--approved", "사용자: 좋아"); code != ExitOK || !strings.Contains(out, "(내용)") {
		t.Fatalf("record: %d %q", code, out)
	}
	if code, out, _ := W("check"); code != ExitOK {
		t.Fatalf("기록 뒤 check: %q", out)
	}
	W("new", "adr", "둘째 결정", "--summary", "s")
	terminal(t, "none")
	if code, _, _ := W("supersede", "ADR-0001", "ADR-0002", "--approved", "사용자: 바꿔"); code != ExitNeedsApproval {
		t.Fatalf("supersede 허락 없음: %d", code)
	}
	terminal(t, "agree")
	if code, out, _ := W("supersede", "ADR-0001", "ADR-0002", "--approved", "사용자: 바꿔"); code != ExitOK || !strings.Contains(out, "superseded") {
		t.Fatalf("supersede: %d %q", code, out)
	}
	W("new", "q", "물음", "--summary", "q")
	if code, out, _ := W("answer", "Q-0001", "ADR-0002"); code != ExitOK || !strings.Contains(out, "answered by ADR-0002") {
		t.Fatalf("answer: %q", out)
	}
	if code, out, _ := W("set", "ADR-0002", "affects+=Q-0001"); code != ExitOK || !strings.Contains(out, "affects []→[Q-0001]") {
		t.Fatalf("set +=: %d %q", code, out)
	}
	// 같은 키 += 두 번은 둘 다 더한다 (뒤 것이 앞 것을 덮지 않는다)
	if code, out, _ := W("set", "ADR-0002", "related+=ADR-0001", "related+=Q-0001"); code != ExitOK || !strings.Contains(out, "related -→[ADR-0001, Q-0001]") || strings.Count(out, "related") != 1 {
		t.Fatalf("set += twice: %d %q", code, out)
	}
	if code, out, _ := W("history", "ADR-0001"); code != ExitOK || !strings.Contains(out, `허락: "사용자: 바꿔"`) {
		t.Fatalf("history: %q", out)
	}
	if code, out, errw := W("fix", "ADR-0002", "## 결정", "## 결정 ", "--note", "x"); code != ExitOK {
		t.Fatalf("fix: %d %q %q", code, out, errw)
	}
	if code, out, errw := W("fix", "ADR-0002", "- 핵심 근거 2~3개", "- 근거 하나", "--note", "-로 시작하는 글"); code != ExitOK {
		t.Fatalf("fix '-' 글: %d %q %q", code, out, errw)
	}
	idx, _ := os.ReadFile(filepath.Join(w, "projects/aa/INDEX.md"))
	if !strings.Contains(string(idx), "ADR-0002 둘째 결정") {
		t.Fatalf("INDEX 안 바뀜:\n%s", idx)
	}
}

func TestContextBudget(t *testing.T) {
	w := newWiki(t)
	for i := 0; i < 30; i++ {
		run("--wiki", w, "-p", "aa", "new", "adr", strings.Repeat("긴 제목 ", 5), "--summary", strings.Repeat("요약 문장 ", 10))
	}
	code, out, _ := run("--wiki", w, "-p", "aa", "context", "--budget", "500")
	if code != ExitOK || EstTokens(out) > 520 || !strings.Contains(out, "생략: ") {
		t.Fatalf("budget: %d tokens=%d\n%s", code, EstTokens(out), out)
	}
	if _, full, _ := run("--wiki", w, "-p", "aa", "context", "--full"); EstTokens(full) <= EstTokens(out) {
		t.Fatal("--full이 더 짧음")
	}
	if code, out, _ := run("--wiki", w, "-p", "aa", "context", "--json"); code != ExitOK || !strings.Contains(out, `"scope": "aa"`) {
		t.Fatalf("json: %q", out)
	}
}

func TestLinkUnlink(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	exec.Command("git", "-C", repo, "init", "-q").Run()
	os.WriteFile(filepath.Join(repo, "CLAUDE.md"), []byte("# 기존\n"), 0o644)
	os.MkdirAll(filepath.Join(repo, ".claude"), 0o755)
	os.WriteFile(filepath.Join(repo, ".claude", "settings.json"), []byte(`{"permissions": {"allow": ["Bash(ls)"]}}`), 0o644)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	g := func(args ...string) (int, string, string) {
		var out, errw bytes.Buffer
		old, _ := os.Getwd()
		os.Chdir(repo)
		defer os.Chdir(old)
		c := Run(args, &out, &errw)
		return c, out.String(), errw.String()
	}
	if code, out, errw := g("--wiki", w, "link", "aa", "--agents", "claude,gemini,gpt"); code != ExitOK {
		t.Fatalf("link: %d %q %q", code, out, errw)
	}
	for f, want := range map[string]string{".llmw-link": "key: aa", "AGENTS.md": blockStart, "CLAUDE.md": "@AGENTS.md\n\n# 기존",
		"GEMINI.md": "@AGENTS.md", ".claude/settings.json": "context --hook", ".gemini/settings.json": "context --hook-json",
		".codex/hooks.json": "git rev-parse --show-toplevel"} {
		if b, _ := os.ReadFile(filepath.Join(repo, f)); !strings.Contains(string(b), want) {
			t.Errorf("%s에 %q 없음:\n%s", f, want, b)
		}
	}
	for f, want := range map[string][]string{
		".claude/settings.json": {`"PreToolUse"`, `"matcher": "Read|Edit|MultiEdit|Write|Bash"`, "skill --hook",
			`"matcher": "Write|Edit|MultiEdit"`, "memory --hook"},
		".codex/hooks.json": {`"PreToolUse"`, `"matcher": "Bash|apply_patch"`, "skill --hook",
			`"matcher": "apply_patch|Bash"`, "memory --hook"},
		".gemini/settings.json": {`"AfterTool"`, "skill --hook", `"name": "llmw-skill"`, `"name": "llmw-context"`,
			`"matcher": "write_file|replace"`, `"name": "llmw-memory"`}} {
		b, _ := os.ReadFile(filepath.Join(repo, f))
		for _, x := range want {
			if !strings.Contains(string(b), x) {
				t.Errorf("%s에 %q 없음:\n%s", f, x, b)
			}
		}
	}
	// 두 번 해도 같은 결과 (바뀐 파일 없음)
	if _, out, _ := g("--wiki", w, "link", "aa", "--agents", "claude,gemini,gpt"); strings.Contains(out, "~ ") {
		t.Errorf("다시 link가 파일을 바꿈: %q", out)
	}
	if code, out, _ := g("--wiki", w, "context", "--hook"); code != ExitOK || !strings.Contains(out, "범위 aa") {
		t.Fatalf("hook: %q", out)
	}
	if code, out, _ := g("--wiki", w, "context", "--hook-json"); code != ExitOK || !strings.HasPrefix(out, `{"hookSpecificOutput":{"additionalContext":"# llmw context`) {
		t.Fatalf("hook-json: %q", out)
	}
	if code, _, errw := g("unlink"); code != ExitOK {
		t.Fatal(errw)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "CLAUDE.md")); string(b) != "# 기존\n" {
		t.Errorf("CLAUDE.md 복원 안 됨: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".claude", "settings.json")); strings.Contains(string(b), "hook") || !strings.Contains(string(b), "Bash(ls)") {
		t.Errorf(".claude/settings.json: %s", b)
	}
	for _, f := range []string{".llmw-link", "AGENTS.md", "GEMINI.md", ".gemini/settings.json", ".codex/hooks.json"} {
		if _, err := os.Stat(filepath.Join(repo, f)); err == nil {
			t.Errorf("%s 남음", f)
		}
	}
}

func TestGuide(t *testing.T) {
	if code, out, _ := run("guide"); code != ExitOK || EstTokens(out) > 900 || !strings.Contains(out, "--approved") {
		t.Fatalf("guide: %d %d", code, EstTokens(out))
	}
	if code, out, _ := run("guide", "adr"); code != ExitOK || !strings.Contains(out, "## 다시 볼 조건") {
		t.Fatalf("guide adr: %q", out)
	}
}

// 진행 중 문서가 개수로 접혀도 최근에 고친 몇 개는 제목이 보인다.
func TestContextRecentTitles(t *testing.T) {
	w := newWiki(t)
	old := wiki.Now
	defer func() { wiki.Now = old }()
	day := func(n int) { wiki.Now = func() time.Time { return time.Date(2026, 1, n, 9, 0, 0, 0, time.UTC) } }
	W := func(args ...string) string {
		t.Helper()
		code, out, errw := run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
		if code != ExitOK {
			t.Fatalf("%v: %d %q %q", args, code, out, errw)
		}
		return out
	}
	for i := 1; i <= 12; i++ {
		day(i)
		W("new", "spec", "s"+pad4(i), "설계 "+strconv.Itoa(i), "--summary", strings.Repeat("요약 문장 ", 10))
	}
	W("save", "-m", "처음")
	// 같은 날 고친 셋: 저장 안 한 것이 먼저, 그다음 나중에 저장한 것
	day(20)
	W("set", "SPEC-s0007", "summary=일곱")
	W("save", "-m", "일곱")
	W("set", "SPEC-s0002", "summary=둘")
	W("save", "-m", "둘")
	W("set", "SPEC-s0009", "summary=아홉")

	section := func(out string) []string {
		_, rest, ok := strings.Cut(out, "## 진행 중")
		if !ok {
			t.Fatalf("진행 중 없음:\n%s", out)
		}
		rest, _, _ = strings.Cut(rest, "\n\n")
		return strings.Split(strings.TrimSpace(rest), "\n")
	}
	check := func(out, head string, ids ...string) {
		t.Helper()
		got := section(out)
		if len(got) != len(ids)+1 || !strings.Contains(got[0], head) {
			t.Fatalf("%q %v 기대:\n%s", head, ids, out)
		}
		for i, id := range ids {
			if !strings.HasPrefix(got[i+1], "- SPEC-"+id+" [") || strings.Contains(got[i+1], "—") {
				t.Fatalf("%d번째는 %s 제목만이어야 함:\n%s", i+1, id, out)
			}
		}
	}
	out := W("context", "--budget", "450")
	check(out, "12개, 최근에 고친 5개만", "s0009", "s0002", "s0007", "s0012", "s0011")
	if !strings.Contains(out, "진행 중 7") || EstTokens(out) > 450 {
		t.Fatalf("생략 수·예산(%d):\n%s", EstTokens(out), out)
	}
	// 예산이 끝내 모자라도 3개는 남는다
	check(W("context", "--budget", "1"), "12개, 최근에 고친 3개만", "s0009", "s0002", "s0007")
	// 예산이 넉넉하면 예전처럼 요약까지 다 보인다
	if got := section(W("context", "--full")); len(got) != 12 || !strings.Contains(got[0], " — ") {
		t.Fatalf("--full: %v", got)
	}
}
