package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/dict"
)

const specBody = "## TL;DR\n- 로그인 방식\n\n## 내용\n\n### 비밀번호\n비밀번호로 로그인한다.\n\n#### 길이\n여덟 글자 이상이다.\n\n### 외부 계정\n외부 계정으로 로그인한다.\n\n### 세션 유지\n세션은 하루 동안 남는다.\n\n## 하지 않기로 한 것\n- 없음: 이유 없음\n"

func itemWiki(t *testing.T) (string, func(args ...string) (int, string, string)) {
	t.Helper()
	w := newWiki(t)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	if code, out, errw := runIn(t, specBody, "--wiki", w, "-p", "aa", "new", "spec", "login", "로그인", "--summary", "로그인 방식", "--body", "-"); code != ExitOK {
		t.Fatalf("new spec: %d %s %s", code, out, errw)
	}
	if code, out, errw := runIn(t, specBody, "--wiki", w, "-p", "aa", "new", "spec", "session", "세션", "--summary", "세션 유지 방식", "--body", "-"); code != ExitOK {
		t.Fatalf("new spec: %d %s %s", code, out, errw)
	}
	return w, A
}

func specText(t *testing.T, w, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(w, "projects", "aa", "specs", name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// 항목 확정은 사용자 허락이 있어야 하고, 허락이 있으면 제목에 숨김 ID를 붙이고 사전에 상태를 쓴다.
func TestItemConfirmNeedsPermission(t *testing.T) {
	w, A := itemWiki(t)
	if code, _, errw := A("set", "SPEC-login#비밀번호", "confirmed"); code != ExitNeedsApproval || !strings.Contains(errw, "llmw allow aa:SPEC-login") {
		t.Fatalf("confirm without permission: %d %q", code, errw)
	}
	if strings.Contains(specText(t, w, "login"), "{#i") {
		t.Fatal("refused change still wrote an item ID")
	}
	terminal(t, "agree")
	code, out, errw := A("set", "SPEC-login#비밀번호", "confirmed")
	if code != ExitOK || !strings.Contains(out, "SPEC-login#i1") {
		t.Fatalf("confirm: %d %q %q", code, out, errw)
	}
	if !strings.Contains(specText(t, w, "login"), "### 비밀번호 {#i1}\n") {
		t.Fatalf("no item ID in heading:\n%s", specText(t, w, "login"))
	}
	f, err := dict.Load(filepath.Join(w, "projects", "aa"))
	if err != nil || len(f.Items) != 1 || f.Items[0].Addr() != "SPEC-login#i1" || f.Items[0].State != "confirmed" || f.Items[0].Title != "비밀번호" {
		t.Fatalf("dictionary: %+v %v", f, err)
	}
	// 제안으로 두는 것은 허락 없이, 다음 ID를 쓴다
	terminal(t, "none")
	if code, out, errw := A("set", "SPEC-login#외부 계정", "proposed"); code != ExitOK || !strings.Contains(out, "#i2") {
		t.Fatalf("propose: %d %q %q", code, out, errw)
	}
	// 확정 항목을 되돌리는 것은 허락이 있어야 한다 (ID로도 가리킨다)
	if code, _, _ := A("set", "SPEC-login#i1", "proposed"); code != ExitNeedsApproval {
		t.Fatalf("unconfirm without permission: %d", code)
	}
	if code, _, errw := A("check"); code != ExitOK && code != ExitFail || strings.Contains(errw, "dictionary does not know") {
		t.Fatalf("check: %d %q", code, errw)
	}
}

// show: 항목 하나만, 상태 표, 전체에서 제목 끝 상태. find: 줄 꼬리표에 상태, --state로 거르기.
func TestItemShowAndFind(t *testing.T) {
	w, A := itemWiki(t)
	terminal(t, "agree")
	A("set", "SPEC-login#비밀번호", "confirmed")
	terminal(t, "none")
	A("set", "SPEC-login#외부 계정", "proposed")

	code, out, _ := A("show", "SPEC-login#i1")
	if code != ExitOK || !strings.Contains(out, "SPEC-login#i1") || !strings.Contains(out, "여덟 글자") || strings.Contains(out, "외부 계정") {
		t.Fatalf("show item: %d %q", code, out)
	}
	if _, out, _ := A("show", "SPEC-login#길이"); !strings.Contains(out, "여덟 글자") || !strings.Contains(out, "[확정]") {
		t.Fatalf("show inherited item: %q", out)
	}
	if _, out, _ := A("show", "SPEC-login"); !strings.Contains(out, "항목:") && !strings.Contains(out, "items:") || !strings.Contains(out, "--parts") {
		t.Fatalf("show summary line: %q", out)
	}
	if _, out, _ := A("show", "SPEC-login", "--full"); !strings.Contains(out, "### 비밀번호 {#i1} [확정]") || !strings.Contains(out, "### 외부 계정 {#i2} [제안]") {
		t.Fatalf("show --full: %q", out)
	}
	if _, out, _ := A("show", "SPEC-login", "--parts"); !strings.Contains(out, "#### - 길이 [확정]") {
		t.Fatalf("show --parts: %q", out)
	}
	if _, out, _ := A("find", "여덟"); !strings.Contains(out, "[길이 · 확정]") {
		t.Fatalf("find tag: %q", out)
	}
	if _, out, _ := A("find", "로그인한다", "--state", "proposed"); !strings.Contains(out, "외부 계정") || strings.Contains(out, "login.md:") && strings.Contains(out, "비밀번호로") {
		t.Fatalf("find --state: %q", out)
	}
	// 문서에 항목 상태가 없으면 출력은 지금과 같다
	if _, out, _ := A("find", "하루"); !strings.Contains(out, "SPEC-session:26 [세션 유지] 세션은") {
		t.Fatalf("plain doc got a state tag: %q", out)
	}
	_ = w
}

// 끝맺은 문서 안 제안 항목은 허락 없이 고치고, 제안 문서 안 확정 항목은 허락이 있어야 고친다.
func TestItemFixPermission(t *testing.T) {
	w, A := itemWiki(t)
	terminal(t, "agree")
	if code, _, errw := A("set", "SPEC-login#비밀번호", "confirmed"); code != ExitOK {
		t.Fatalf("confirm item: %q", errw)
	}
	terminal(t, "none")
	if code, _, _ := A("fix", "SPEC-login", "비밀번호로 로그인한다.", "비밀번호와 일회용 코드를 함께 받고 다섯 번 틀리면 잠근다.", "--note", "x"); code != ExitNeedsApproval {
		t.Fatalf("fix confirmed item in draft doc without permission: %d", code)
	}
	if code, out, errw := A("fix", "SPEC-login", "외부 계정으로 로그인한다.", "외부 계정과 휴대폰 인증으로 로그인한다.", "--note", "x"); code != ExitOK {
		t.Fatalf("fix proposed item: %d %q %q", code, out, errw)
	}

	// 확정 문서(session) 안에서 제안으로 둔 항목은 허락 없이 고친다
	terminal(t, "agree")
	if code, _, errw := A("set", "SPEC-session", "confirmed"); code != ExitOK {
		t.Fatalf("confirm doc: %q", errw)
	}
	if code, _, errw := A("set", "SPEC-session#세션 유지", "proposed"); code != ExitOK {
		t.Fatalf("propose item in confirmed doc: %q", errw)
	}
	terminal(t, "none")
	if code, out, errw := A("fix", "SPEC-session", "세션은 하루 동안 남는다.", "세션은 기기마다 따로 두고 일주일까지 남길 수 있다.", "--note", "새 제안"); code != ExitOK {
		t.Fatalf("fix proposed item in confirmed doc: %d %q %q", code, out, errw)
	}
	if code, _, _ := A("fix", "SPEC-session", "외부 계정으로 로그인한다.", "외부 계정 로그인은 하지 않고 이메일 링크로만 들어오게 한다.", "--note", "x"); code != ExitNeedsApproval {
		t.Fatalf("fix confirmed part of confirmed doc without permission: %d", code)
	}
	if code, out, _ := A("save"); code != ExitOK {
		t.Fatalf("save after item edits: %d %q", code, out)
	}
	_ = w
}

// 항목 대체: 가리킬 곳이 있어야 하고, show·find에 "대체 → 새 주소"가 보인다.
func TestItemSupersede(t *testing.T) {
	w, A := itemWiki(t)
	terminal(t, "agree")
	if code, out, errw := A("supersede", "SPEC-login#세션 유지", "SPEC-session#세션 유지"); code != ExitOK || !strings.Contains(out, "SPEC-session#세션 유지") {
		t.Fatalf("supersede item: %d %q %q", code, out, errw)
	}
	terminal(t, "none")
	if _, out, _ := A("find", "하루"); !strings.Contains(out, "→ SPEC-session#세션 유지]") {
		t.Fatalf("find superseded tag: %q", out)
	}
	if code, _, _ := A("set", "SPEC-login#외부 계정", "superseded"); code != ExitUsage && code != ExitFail {
		t.Fatalf("set superseded without target: %d", code)
	}
	// 숨김 ID를 손으로 지우면 check가 알린다
	p := filepath.Join(w, "projects", "aa", "specs", "login.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), " {#i1}", "", 1)), 0o644)
	if _, out, errw := A("check"); !strings.Contains(out+errw, "i1") {
		t.Fatalf("check missing heading: %q %q", out, errw)
	}
}
