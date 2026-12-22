package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func keepHookOut(t *testing.T, w, event, session, prompt string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"hook_event_name": event, "session_id": session, "prompt": prompt})
	f := filepath.Join(t.TempDir(), "in.json")
	os.WriteFile(f, b, 0o644)
	fh, _ := os.Open(f)
	defer fh.Close()
	old := stdin
	stdin = fh
	defer func() { stdin = old }()
	code, out, errw := run("--wiki", w, "-p", "aa", "keep", "--hook")
	if code != ExitOK || errw != "" {
		t.Fatalf("hook: %d %q", code, errw)
	}
	return out
}

func TestKeepFlow(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	w := newWiki(t)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	say := func(p string) string { return keepHookOut(t, w, "UserPromptSubmit", "s1", p) }

	for _, quiet := range []string{"머지해줘", "", "/clear", "그걸로 할까?", "비밀번호는 hunter2로 하자", "```\n앞으로는 항상 이렇게 하자\n```", "> 그걸로 하자", "<task-note>그걸로 하자</task-note>"} {
		if out := say(quiet); out != "" {
			t.Errorf("%q: %q", quiet, out)
		}
	}
	out := say("화면 잘 봤어. 그걸로 하자. 앞으로는 표로 정리해줘")
	if !strings.Contains(out, `"hookEventName":"UserPromptSubmit"`) || !strings.Contains(out, "1. [결정]") || !strings.Contains(out, "2. [취향]") || strings.Contains(out, "잘 봤어") {
		t.Fatalf("hook: %q", out)
	}
	if out := say("그걸로 하자!"); out != "" {
		t.Errorf("같은 말을 두 번 담음: %q", out)
	}
	W("keep", "note", "1", "로그인은 이메일만 쓴다")
	if code, out, _ := W("keep", "add", "아니 그 화면 말고", "--kind", "correction"); code != ExitOK || !strings.HasPrefix(out, "+ 3. [바로잡음]") {
		t.Fatalf("add: %q", out)
	}
	if code, _, _ := W("keep", "add", "api key: abc"); code != ExitFail {
		t.Error("키처럼 보이는 말을 담음")
	}
	if code, out, _ := W("context"); code != ExitOK || !strings.Contains(out, "후보 3개") {
		t.Errorf("context: %q", out)
	}
	if _, out, _ := W("status"); !strings.Contains(out, "후보 3개") {
		t.Errorf("status: %q", out)
	}
	if out := say("오늘은 여기까지 하자"); !strings.Contains(out, "로그인은 이메일만 쓴다") || !strings.Contains(out, "3. [바로잡음]") {
		t.Fatalf("wrap: %q", out)
	}
	// 고르기 전에는 문서도, 저장할 변경도 없다
	if _, out, _ := W("ls"); strings.Contains(out, "ADR-0001") {
		t.Fatalf("ls: %q", out)
	}
	if code, _, errw := W("keep", "ok", "1"); code != ExitFail || !strings.Contains(errw, "--approved") {
		t.Fatalf("허락 없는 ok: %q", errw)
	}
	if code, _, _ := W("keep", "ok", "1", "9", "--approved", "저장해"); code != ExitFail {
		t.Fatal("없는 번호 통과")
	}
	W("keep", "add", "2번으로")
	if code, _, errw := W("keep", "ok", "1", "4", "--approved", "저장해"); code != ExitFail || !strings.Contains(errw, "keep note 4") {
		t.Fatalf("뜻 모르는 후보: %q", errw)
	}
	W("keep", "drop", "4")
	if code, out, errw := W("keep", "ok", "1", "--approved", "1번 저장해"); code != ExitOK || !strings.Contains(out, "+ aa:ADR-0001") {
		t.Fatalf("ok: %q %q", out, errw)
	}
	b, _ := os.ReadFile(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001.md"))
	for _, x := range []string{"title: 로그인은 이메일만 쓴다", "status: confirmed", "\"그걸로 하자.\"", "\"1번 저장해\""} {
		if !strings.Contains(string(b), x) {
			t.Errorf("ADR에 %q 없음:\n%s", x, b)
		}
	}
	if code, out, _ := W("keep", "done", "3", "ADR-0001"); code != ExitOK || !strings.Contains(out, "3 → ADR-0001") {
		t.Errorf("done: %q", out)
	}
	if code, _, _ := W("keep", "done", "2", "ADR-0099"); code != ExitFail {
		t.Error("없는 문서로 done 통과")
	}
	if code, out, _ := W("keep", "drop", "all"); code != ExitOK || !strings.Contains(out, "1개") {
		t.Errorf("drop: %q", out)
	}
	if _, out, _ := W("keep"); out != "후보 없음\n" {
		t.Errorf("list: %q", out)
	}
	if code, out, errw := W("check"); code != ExitOK {
		t.Errorf("check: %q %q", out, errw)
	}
	if code, out, errw := W("save", "-m", "x"); code != ExitOK || strings.Contains(out, "keep.jsonl") {
		t.Errorf("save: %q %q", out, errw)
	}
}

func TestKeepHookEdges(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	w := newWiki(t)
	if out := keepHookOut(t, w, "BeforeAgent", "g", "머지해줘"); out != "{}\n" {
		t.Errorf("gemini: %q", out)
	}
	if out := keepHookOut(t, w, "BeforeAgent", "g", "그걸로 하자"); !strings.Contains(out, `"hookEventName":"BeforeAgent"`) {
		t.Errorf("gemini: %q", out)
	}
	nudges := 0
	for i := 0; i < 2*keepNudgeEvery; i++ {
		if keepHookOut(t, w, "UserPromptSubmit", "n", "응") != "" {
			nudges++
		}
	}
	if nudges != 2 {
		t.Errorf("알림 %d번", nudges)
	}
	// 연결 안 된 폴더에서는 적지 않는다
	t.Setenv("LLMW_ROOT", w)
	e := &Env{Global: Global{Cwd: t.TempDir()}}
	if out := keepHookText(e, "u", "초록색으로 하자"); out != "" {
		t.Errorf("연결 안 됨: %q", out)
	}
	if b, _ := os.ReadFile(keepPath(w, "common")); len(b) > 0 {
		t.Errorf("연결 안 된 곳에서 적음: %q", b)
	}
	cfg := filepath.Join(w, ".llmw", "config")
	b, _ := os.ReadFile(cfg)
	os.WriteFile(cfg, append(b, "\nkeep: off\n"...), 0o644)
	if out := keepHookOut(t, w, "UserPromptSubmit", "o", "두 번째 안으로 하자"); out != "" {
		t.Errorf("keep: off: %q", out)
	}
}

// 여러 세션의 훅이 동시에 덧붙여도 줄이 섞이거나 번호가 겹치지 않는다.
func TestKeepConcurrentAppend(t *testing.T) {
	w := newWiki(t)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := appendKeep(w, "aa", keepLine{Op: "add", Kind: keepDecision, Words: fmt.Sprintf("%d번 색으로 하자", i)}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	items, err := readKeep(w, "aa")
	if err != nil || len(items) != 40 {
		t.Fatalf("%d %v", len(items), err)
	}
}
