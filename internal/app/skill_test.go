package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// skillWiki는 프로젝트 aa에 스킬 ID ui·rv를 등록하고, ADR-0001(확정)에 skill: ui를 단다.
func skillWiki(t *testing.T) (string, func(...string) (int, string, string)) {
	t.Helper()
	w := newWiki(t)
	myapp := filepath.Join(w, "projects", "aa", "PROJECT.md")
	b, _ := os.ReadFile(myapp)
	os.WriteFile(myapp, []byte(strings.Replace(string(b), "---\n", "---\nskill.ui: frontend-design\nskill.rv: [code-review, security-review]\n", 1)), 0o644)
	cfg := filepath.Join(w, ".llmw", "config")
	c, _ := os.ReadFile(cfg)
	os.WriteFile(cfg, append(c, []byte("skill.rv: common-review\nskill.doc: docs\n")...), 0o644)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	body := "## 결정\n한다.\n\n## 이유\n- 근거\n\n## 검토한 대안\n| 대안 | 버린 이유 |\n| --- | --- |\n| 다른 길 | 느리다 |\n\n## 다시 볼 조건\n- 없음\n"
	if code, out, errw := runIn(t, body, "--wiki", w, "-p", "aa", "new", "adr", "화면 결정", "--summary", "요약", "--slug", "ui", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %d %q %q", code, out, errw)
	}
	if code, out, errw := W("set", "ADR-0001", "confirmed"); code != ExitOK {
		t.Fatalf("set: %q %q", out, errw)
	}
	// 끝맺은 문서에 스킬을 다는 것은 허락 없이 된다 (표기 수정처럼)
	if code, out, errw := W("set", "ADR-0001", "skill=ui"); code != ExitOK {
		t.Fatalf("set skill: %d %q %q", code, out, errw)
	}
	return w, W
}

func TestSkillOutputs(t *testing.T) {
	w, W := skillWiki(t)
	if code, out, _ := W("skill"); code != ExitOK || !strings.Contains(out, "- ui → frontend-design · 1") ||
		!strings.Contains(out, "- rv → code-review, security-review · 0") || !strings.Contains(out, "- doc → docs") {
		t.Fatalf("skill: %q", out)
	}
	if _, out, _ := W("skill", "ADR-0001"); out != "ADR-0001: frontend-design\n" {
		t.Fatalf("skill ADR-0001: %q", out)
	}
	if _, out, _ := W("skill", filepath.Join(w, "projects", "aa", "decisions", "ADR-0001-ui.md")); out != "ADR-0001: frontend-design\n" {
		t.Fatalf("skill <path>: %q", out)
	}
	if _, out, _ := W("context"); !strings.Contains(out, "요약 (skill: frontend-design)") || !strings.Contains(out, "스킬 X를 불러온다") {
		t.Fatalf("context: %q", out)
	}
	if _, out, _ := W("show", "ADR-0001"); !strings.Contains(out, "→ 스킬: frontend-design") {
		t.Fatalf("show: %q", out)
	}
	if _, out, _ := W("find", "화면"); !strings.Contains(out, "(skill: frontend-design)") {
		t.Fatalf("find: %q", out)
	}
	if code, out, _ := W("set", "ADR-0001", "skill+=nope"); code != ExitOK {
		t.Fatalf("skill+=: %q", out)
	}
	if code, out, _ := W("check"); code != ExitFail || !strings.Contains(out, "등록 안 된 스킬 ID nope") {
		t.Fatalf("check: %d %q", code, out)
	}
}

func TestSkillContextOnlyWhenUsed(t *testing.T) {
	w := newWiki(t)
	if _, out, _ := run("--wiki", w, "-p", "aa", "context"); strings.Contains(out, "skill") || strings.Contains(out, "스킬") {
		t.Fatalf("스킬 없는 위키에 스킬 원칙: %q", out)
	}
}

func hookRun(t *testing.T, w, input string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "in.json")
	os.WriteFile(f, []byte(input), 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	code, out, errw := run("--wiki", w, "-p", "aa", "skill", "--hook")
	if code != ExitOK || errw != "" {
		t.Fatalf("hook: %d %q", code, errw)
	}
	return out
}

func TestSkillHook(t *testing.T) {
	w, _ := skillWiki(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp) // Windows
	t.Setenv("TEMP", tmp)
	docb, _ := json.Marshal(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001-ui.md")) // Windows 경로의 \도 JSON 글자로
	doc := string(docb)
	want := `{"hookSpecificOutput":{"additionalContext":"ADR-0001: 이 문서는 스킬 frontend-design 사용`
	if out := hookRun(t, w, `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Read","tool_input":{"file_path":`+doc+`}}`); !strings.HasPrefix(out, want) ||
		!strings.Contains(out, `"hookEventName":"PreToolUse"`) {
		t.Fatalf("Read: %q", out)
	}
	// 같은 세션에서 같은 문서는 다시 알리지 않는다
	if out := hookRun(t, w, `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Read","tool_input":{"file_path":`+doc+`}}`); out != "" {
		t.Fatalf("again: %q", out)
	}
	// llmw 명령의 ID (Codex·Claude Bash)
	if out := hookRun(t, w, `{"hook_event_name":"PreToolUse","session_id":"s2","tool_name":"Bash","tool_input":{"command":"llmw fix ADR-0001 \"a\" \"b\""}}`); !strings.HasPrefix(out, want) {
		t.Fatalf("Bash llmw: %q", out)
	}
	// llmw가 아닌 명령의 ID 같은 말은 무시
	if out := hookRun(t, w, `{"hook_event_name":"PreToolUse","session_id":"s3","tool_name":"Bash","tool_input":{"command":"echo ADR-0001"}}`); out != "" {
		t.Fatalf("echo: %q", out)
	}
	// Gemini AfterTool: 할 일이 없어도 JSON
	if out := hookRun(t, w, `{"hook_event_name":"AfterTool","session_id":"s4","tool_name":"read_file","tool_input":{"absolute_path":"/tmp/x.go"}}`); out != "{}\n" {
		t.Fatalf("gemini empty: %q", out)
	}
	if out := hookRun(t, w, `{"hook_event_name":"AfterTool","session_id":"s4","tool_name":"read_file","tool_input":{"absolute_path":`+doc+`}}`); !strings.Contains(out, `"hookEventName":"AfterTool"`) {
		t.Fatalf("gemini: %q", out)
	}
	// 깨진 입력도 조용히
	if out := hookRun(t, w, `not json`); out != "" {
		t.Fatalf("bad input: %q", out)
	}
}
