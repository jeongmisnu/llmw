package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func promptHookOut(t *testing.T, input string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "in.json")
	os.WriteFile(f, []byte(input), 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	code, out, errw := run("--wiki", filepath.Join("testdata", "bench", "wiki"), "-p", "cal", "prompt", "--hook")
	if code != ExitOK || errw != "" {
		t.Fatalf("hook: %d %q", code, errw)
	}
	return out
}

func TestPromptHook(t *testing.T) {
	js := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	// 관련이 강하면 ID와 한 줄 요약을 건넨다 (Claude Code·Codex)
	out := promptHookOut(t, `{"hook_event_name":"UserPromptSubmit","prompt":`+js("회의실 예약 최대 몇 시간이야?")+`}`)
	var got struct {
		H struct {
			Event string `json:"hookEventName"`
			Ctx   string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.H.Event != "UserPromptSubmit" ||
		!strings.Contains(got.H.Ctx, "- SPEC-cal-rooms [") || !strings.Contains(got.H.Ctx, "llmw show") {
		t.Fatalf("관련 문서: %q", out)
	}
	if n := strings.Count(got.H.Ctx, "\n- "); n > promptMax {
		t.Fatalf("문서 %d개", n)
	}
	// 관련이 약하면 조용하다. Claude·Codex는 빈 출력, Gemini(BeforeAgent)는 {}
	if out := promptHookOut(t, `{"hook_event_name":"UserPromptSubmit","prompt":"머지해줘"}`); out != "" {
		t.Fatalf("머지해줘: %q", out)
	}
	if out := promptHookOut(t, `{"hook_event_name":"BeforeAgent","prompt":"테스트 다시 돌려 봐"}`); strings.TrimSpace(out) != "{}" {
		t.Fatalf("Gemini 조용: %q", out)
	}
	if out := promptHookOut(t, `{"hook_event_name":"BeforeAgent","prompt":"회의실 예약 최대"}`); !strings.Contains(out, `"hookEventName":"BeforeAgent"`) {
		t.Fatalf("Gemini: %q", out)
	}
	// 망가진 입력에도 실패하지 않는다
	if out := promptHookOut(t, `not json`); out != "" {
		t.Fatalf("망가진 입력: %q", out)
	}
}

func TestPromptTerms(t *testing.T) {
	for in, want := range map[string][]string{
		"회의실은 어떻게 예약해줘?":       {"회의실", "예약"},
		"머지해줘":                 {"머지"},
		"고마워 좋아":               nil,
		"ADR-0003 다시 봐 줘":      {"adr-0003"},
		"please fix the login": {"fix", "login"},
	} {
		if got := promptTerms(in); !reflect.DeepEqual(got, want) {
			t.Errorf("promptTerms(%q) = %q, want %q", in, got, want)
		}
	}
}
