package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsMemoryFile(t *testing.T) {
	for p, want := range map[string]bool{
		"CLAUDE.md":           true,
		"/repo/sub/claude.md": true,
		"GEMINI.md":           true,
		"AGENTS.md":           true,
		"AGENTS.override.md":  true,
		"CLAUDE.local.md":     true,
		"/home/u/.claude/projects/-x/memory/MEMORY.md": true,
		"/home/u/.claude/projects/-x/memory/notes.md":  true,
		`C:\Users\u\.claude\projects\x\memory\a.md`:    filepath.Separator == '\\',
		"README.md":           false,
		"docs/memory/plan.md": false,
		"/repo/src/main.go":   false,
		"":                    false,
	} {
		if got := IsMemoryFile(p); got != want {
			t.Errorf("IsMemoryFile(%q) = %v", p, got)
		}
	}
}

func memoryHookOut(t *testing.T, w, input string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "in.json")
	os.WriteFile(f, []byte(input), 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	code, out, errw := run("--wiki", w, "-p", "aa", "memory", "--hook")
	if code != ExitOK || errw != "" {
		t.Fatalf("hook: %d %q", code, errw)
	}
	return out
}

func TestMemoryHook(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	js := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	claude := js(filepath.Join(repo, "CLAUDE.md"))
	want := `{"hookSpecificOutput":{"additionalContext":"CLAUDE.md은(는) AI 메모리 파일이다.`
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","tool_name":"Write","tool_input":{"file_path":`+claude+`,"content":"x"}}`); !strings.HasPrefix(out, want) ||
		!strings.Contains(out, `"hookEventName":"PreToolUse"`) || !strings.Contains(out, "llmw note") {
		t.Fatalf("Write CLAUDE.md: %q", out)
	}
	// 매번 알린다
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","session_id":"s","tool_name":"Edit","tool_input":{"file_path":`+claude+`}}`); !strings.HasPrefix(out, want) {
		t.Fatalf("again: %q", out)
	}
	// Claude 메모리 폴더 (상대 경로는 cwd 기준)
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","cwd":`+js(repo)+`,"tool_name":"Write","tool_input":{"file_path":".claude/projects/x/memory/notes.md"}}`); !strings.Contains(out, "notes.md은(는)") {
		t.Fatalf("memory folder: %q", out)
	}
	// 메모리가 아닌 파일은 조용히
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","tool_name":"Write","tool_input":{"file_path":`+js(filepath.Join(repo, "main.go"))+`}}`); out != "" {
		t.Fatalf("main.go: %q", out)
	}
	// 위키 폴더 안의 AGENTS.md는 llmw가 관리하므로 알리지 않는다
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","tool_name":"Edit","tool_input":{"file_path":`+js(filepath.Join(w, "AGENTS.md"))+`}}`); out != "" {
		t.Fatalf("wiki AGENTS.md: %q", out)
	}
	// Codex apply_patch
	patch := "*** Begin Patch\n*** Update File: AGENTS.md\n@@\n+- 결정\n*** End Patch\n"
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","cwd":`+js(repo)+`,"tool_name":"apply_patch","tool_input":{"input":`+js(patch)+`}}`); !strings.Contains(out, "AGENTS.md은(는)") {
		t.Fatalf("apply_patch: %q", out)
	}
	// Codex Bash: 쓰기만 본다
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","cwd":`+js(repo)+`,"tool_name":"Bash","tool_input":{"command":"echo '- 결정' >> CLAUDE.md"}}`); !strings.Contains(out, "CLAUDE.md은(는)") {
		t.Fatalf("bash >>: %q", out)
	}
	if out := memoryHookOut(t, w, `{"hook_event_name":"PreToolUse","cwd":`+js(repo)+`,"tool_name":"Bash","tool_input":{"command":"cat CLAUDE.md 2>/dev/null"}}`); out != "" {
		t.Fatalf("bash read: %q", out)
	}
	// Gemini AfterTool: 할 일이 없어도 JSON
	if out := memoryHookOut(t, w, `{"hook_event_name":"AfterTool","tool_name":"write_file","tool_input":{"file_path":"/tmp/x.go"}}`); out != "{}\n" {
		t.Fatalf("gemini empty: %q", out)
	}
	if out := memoryHookOut(t, w, `{"hook_event_name":"AfterTool","tool_name":"write_file","tool_input":{"file_path":`+js(filepath.Join(repo, "GEMINI.md"))+`}}`); !strings.Contains(out, `"hookEventName":"AfterTool"`) {
		t.Fatalf("gemini: %q", out)
	}
	// 깨진 입력도 조용히
	if out := memoryHookOut(t, w, `not json`); out != "" {
		t.Fatalf("bad input: %q", out)
	}
	if code, out, _ := run("--wiki", w, "memory"); code != ExitOK || !strings.Contains(out, "MEMORY.md") || !strings.Contains(out, "작업 방법") {
		t.Fatalf("memory: %q", out)
	}
}

func TestNote(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	code, out, errw := W("note", "로컬 저장소는 SQLite", "파일 하나, 서버 없음.")
	if code != ExitOK || !strings.Contains(out, "+ aa:ADR-0001") || !strings.Contains(out, "초안") || strings.Contains(out, "summary") {
		t.Fatalf("note: %d %q %q", code, out, errw)
	}
	b, _ := os.ReadFile(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001.md"))
	s := string(b)
	for _, x := range []string{"title: 로컬 저장소는 SQLite", "status: proposed", "summary: 로컬 저장소는 SQLite", "## 결정\n파일 하나, 서버 없음.\n\n## 이유"} {
		if !strings.Contains(s, x) {
			t.Fatalf("ADR에 %q 없음:\n%s", x, s)
		}
	}
	if strings.Contains(s, "한두 문장.") {
		t.Fatalf("첫 섹션 자리글 남음:\n%s", s)
	}
	// 첫 인자의 첫 줄이 제목, 나머지가 본문. --q는 질문
	if code, out, _ := W("note", "--q", "오프라인 지원?\n사용자 요청이 있었다"); code != ExitOK || !strings.Contains(out, "+ aa:Q-0001") {
		t.Fatalf("note --q: %q", out)
	}
	b, _ = os.ReadFile(filepath.Join(w, "projects", "aa", "questions", "Q-0001.md"))
	if !strings.Contains(string(b), "title: 오프라인 지원?") || !strings.Contains(string(b), "## 질문\n사용자 요청이 있었다\n\n## 선택지") || !strings.Contains(string(b), "status: open") {
		t.Fatalf("Q:\n%s", b)
	}
	// stdin 본문, --log
	if code, out, _ := runIn(t, "- 한 일: 메모\n", "--wiki", w, "-p", "aa", "note", "--log", "오늘 정리", "-"); code != ExitOK || !strings.Contains(out, "LOG-") {
		t.Fatalf("note --log: %q", out)
	}
	// 제목만
	if code, out, _ := W("note", "본문 없는 결정"); code != ExitOK || !strings.Contains(out, "ADR-0002") {
		t.Fatalf("note title only: %q", out)
	}
	if code, _, _ := W("note"); code != ExitUsage {
		t.Fatal("인자 없는 note 통과")
	}
	if code, _, _ := W("note", "a", "--q", "--log"); code != ExitUsage {
		t.Fatal("--q --log 함께 통과")
	}
	if code, out, _ := W("check"); code != ExitOK {
		t.Fatalf("check: %q", out)
	}
}
