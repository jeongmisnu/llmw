package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checkClean은 링크·ID·이력 문제가 없는지 본다 (작성 규칙 경고는 무시).
func checkClean(t *testing.T, w, when string) {
	t.Helper()
	_, out, _ := run("--wiki", w, "check", "--strict")
	for _, bad := range []string{"없는 ID", "중복 ID", "이력 없는", "필수 필드"} {
		if strings.Contains(out, bad) {
			t.Fatalf("%s check: %s", when, out)
		}
	}
}

func readF(t *testing.T, parts ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMove(t *testing.T) {
	w := newWiki(t)
	if code, out, errw := run("--wiki", w, "project", "add", "bb", "비"); code != ExitOK {
		t.Fatalf("project add bb: %d %s %s", code, out, errw)
	}
	pb := filepath.Join(w, "projects", "bb", "PROJECT.md")
	os.WriteFile(pb, []byte(strings.Replace(readF(t, pb), "무엇을 만드는 프로젝트인지 한 줄", "둘째 프로젝트", 1)), 0o644)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	B := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "bb"}, args...)...)
	}

	// aa: ADR-0001(옮길 문서, 끝맺음), ADR-0002(그걸 가리키는 끝맺은 문서), Q-0001(가리키는 질문)
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "옮길 결정", "--summary", "a", "--body", "-")
	runIn(t, adrBody+"\n[[ADR-0001]] 참고\n", "--wiki", w, "-p", "aa", "new", "adr", "남는 결정", "--summary", "b", "--body", "-", "--meta", "related=[ADR-0001]")
	runIn(t, "## 질문\n[[ADR-0001]]과 [[ADR-0002]]\n", "--wiki", w, "-p", "aa", "new", "q", "질문", "--summary", "q", "--body", "-")
	A("set", "ADR-0001", "confirmed")
	A("set", "ADR-0002", "confirmed")
	// 옮길 문서가 같은 범위 문서를 가리킨다 (끝맺은 문서 내용 변경: 사용자가 터미널에서 허락)
	terminal(t, "agree")
	if code, out, errw := A("fix", "ADR-0001", "한다.", "한다. [[Q-0001]] 참고.", "--note", "링크", "--approved", "좋아"); code != ExitOK {
		t.Fatalf("fix: %d %s %s", code, out, errw)
	}
	// bb에는 이미 ADR-0001이 있다 → 다음 번호
	runIn(t, adrBody, "--wiki", w, "-p", "bb", "new", "adr", "비의 결정", "--summary", "c", "--body", "-")
	if code, out, errw := A("save", "-m", "준비"); code != ExitOK {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}

	// 허락 없으면 거부, 아무것도 안 바뀜
	terminal(t, "none")
	if code, _, errw := A("move", "ADR-0001", "--to", "bb"); code != ExitNeedsApproval || !strings.Contains(errw, "--approved") {
		t.Fatalf("허락 없이 옮김: %d %s", code, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001.md")); err != nil {
		t.Fatalf("거부했는데 파일이 없어짐: %v", err)
	}
	// --dry-run은 허락 없이 계획만
	code, out, errw := A("move", "ADR-0001", "--to", "bb", "--dry-run")
	if code != ExitOK || !strings.Contains(out, "aa:ADR-0001 → bb:ADR-0002") || !strings.Contains(out, "aa:ADR-0002, aa:Q-0001") {
		t.Fatalf("dry-run: %d %s %s", code, out, errw)
	}
	terminal(t, "agree")
	if code, out, errw := A("move", "ADR-0001", "--to", "bb", "--approved", "bb로 옮겨", "--note", "bb 일"); code != ExitOK {
		t.Fatalf("move: %d %s %s", code, out, errw)
	}

	moved := readF(t, w, "projects", "bb", "decisions", "ADR-0002.md")
	if !strings.Contains(moved, "id: ADR-0002") || !strings.Contains(moved, "[[aa:Q-0001]]") || !strings.Contains(moved, "revision: 3") {
		t.Fatalf("옮긴 문서: %s", moved)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001.md")); !os.IsNotExist(err) {
		t.Fatalf("옛 파일이 남음: %v", err)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "history", "ADR-0001.md")); !os.IsNotExist(err) {
		t.Fatalf("옛 이력이 남음: %v", err)
	}
	hist := readF(t, w, "projects", "bb", "history", "ADR-0002.md")
	if !strings.Contains(hist, "# 수정 이력: ADR-0002") || !strings.Contains(hist, "## 3 · ") || !strings.Contains(hist, "옮김") ||
		!strings.Contains(hist, "aa:ADR-0001에서 bb:ADR-0002로 옮김 — bb 일") || !strings.Contains(hist, `"bb로 옮겨"`) {
		t.Fatalf("이력: %s", hist)
	}
	q := readF(t, w, "projects", "aa", "questions", "Q-0001.md")
	if !strings.Contains(q, "[[bb:ADR-0002]]과 [[ADR-0002]]") {
		t.Fatalf("질문 참조 (aa:ADR-0002는 그대로여야): %s", q)
	}
	a2 := readF(t, w, "projects", "aa", "decisions", "ADR-0002.md")
	if !strings.Contains(a2, "related: [bb:ADR-0002]") || !strings.Contains(a2, "[[bb:ADR-0002]] 참고") {
		t.Fatalf("끝맺은 문서 참조: %s", a2)
	}
	if h := readF(t, w, "projects", "aa", "history", "ADR-0002.md"); !strings.Contains(h, "참조 고침") {
		t.Fatalf("끝맺은 문서 참조 고침이 이력에 없음: %s", h)
	}
	checkClean(t, w, "move 뒤")
	if code, out, errw := A("save", "-m", "옮김"); code != ExitOK {
		t.Fatalf("move 뒤 save: %d %s %s", code, out, errw)
	}
	if _, out, _ := B("ls"); !strings.Contains(out, "ADR-0002 옮길 결정") {
		t.Fatalf("bb INDEX: %s", out)
	}
	if _, out, _ := B("log", "ADR-0002"); !strings.Contains(out, "옮김") {
		t.Fatalf("log: %s", out)
	}

	// 되돌려 옮기기: ADR-0002는 aa에서 쓰고 있으니 --id 없으면 다음 번호, --id로 옛 번호
	if _, out, _ := B("move", "ADR-0002", "--to", "aa", "--dry-run"); !strings.Contains(out, "aa:ADR-0003") {
		t.Fatalf("되돌림 dry-run: %s", out)
	}
	if code, out, errw := B("move", "ADR-0002", "--to", "aa", "--id", "ADR-0001", "--approved", "원래대로"); code != ExitOK || !strings.Contains(out, "bb:ADR-0002 → aa:ADR-0001") {
		t.Fatalf("되돌림: %d %s %s", code, out, errw)
	}
	if q := readF(t, w, "projects", "aa", "questions", "Q-0001.md"); !strings.Contains(q, "[[ADR-0001]]과 [[ADR-0002]]") {
		t.Fatalf("되돌린 뒤 질문: %s", q)
	}
	if back := readF(t, w, "projects", "aa", "decisions", "ADR-0001.md"); !strings.Contains(back, "[[Q-0001]]") {
		t.Fatalf("되돌린 문서: %s", back)
	}
	checkClean(t, w, "되돌린 뒤")
}

func TestMoveToCommonAndNames(t *testing.T) {
	w := newWiki(t)
	A := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	runIn(t, "## 개요\n내용\n", "--wiki", w, "-p", "aa", "new", "spec", "auth", "인증", "--summary", "s", "--body", "-")
	runIn(t, "## 개요\n공용\n", "--wiki", w, "new", "spec", "auth", "공용 인증", "--summary", "c", "--body", "-")
	runIn(t, "## 질문\n[[SPEC-auth]]?\n", "--wiki", w, "-p", "aa", "new", "q", "질문", "--summary", "q", "--body", "-")
	// 이름형은 대상에 같은 이름이 있으면 --id를 요구
	if code, _, errw := A("move", "SPEC-auth", "--to", "common", "--approved", "응"); code != ExitFail || !strings.Contains(errw, "--id") {
		t.Fatalf("이름 충돌: %d %s", code, errw)
	}
	if code, _, errw := A("move", "SPEC-auth", "--to", "common", "--id", "ADR-0009", "--approved", "응"); code != ExitFail {
		t.Fatalf("종류 머리 바뀜: %d %s", code, errw)
	}
	if code, out, errw := A("move", "SPEC-auth", "--to", "common", "--id", "SPEC-auth-app", "--approved", "응"); code != ExitOK {
		t.Fatalf("move: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "specs", "auth-app.md")); err != nil {
		t.Fatalf("새 파일 이름: %v", err)
	}
	if q := readF(t, w, "projects", "aa", "questions", "Q-0001.md"); !strings.Contains(q, "[[common:SPEC-auth-app]]") {
		t.Fatalf("참조: %s", q)
	}
	checkClean(t, w, "common으로 옮긴 뒤")
	// 같은 범위로는 안 옮긴다, 없는 범위도
	if code, _, _ := A("move", "Q-0001", "--to", "aa", "--approved", "응"); code != ExitFail {
		t.Fatalf("같은 범위: %d", code)
	}
	if code, _, _ := A("move", "Q-0001", "--to", "zz", "--approved", "응"); code != ExitFail {
		t.Fatalf("없는 범위: %d", code)
	}
}

func TestMoveShadowedCommonRef(t *testing.T) {
	// 대상 범위 문서가 공용 ADR-0001을 맨 ID로 가리키는데, 옮겨 온 문서도 ADR-0001이 되면 common:을 붙인다
	w := newWiki(t)
	run("--wiki", w, "project", "add", "bb", "비")
	pb := filepath.Join(w, "projects", "bb", "PROJECT.md")
	os.WriteFile(pb, []byte(strings.Replace(readF(t, pb), "무엇을 만드는 프로젝트인지 한 줄", "둘째", 1)), 0o644)
	runIn(t, adrBody, "--wiki", w, "new", "adr", "공용 결정", "--summary", "c", "--body", "-")
	runIn(t, "## 질문\n[[ADR-0001]] 따름?\n", "--wiki", w, "-p", "bb", "new", "q", "비 질문", "--summary", "q", "--body", "-")
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "에이 결정", "--summary", "a", "--body", "-")
	if code, out, errw := run("--wiki", w, "-p", "aa", "move", "ADR-0001", "--to", "bb", "--approved", "응"); code != ExitOK {
		t.Fatalf("move: %d %s %s", code, out, errw)
	}
	if q := readF(t, w, "projects", "bb", "questions", "Q-0001.md"); !strings.Contains(q, "[[common:ADR-0001]]") {
		t.Fatalf("가려진 공용 참조: %s", q)
	}
}

func TestMoveImages(t *testing.T) {
	w := newWiki(t)
	run("--wiki", w, "project", "add", "bb", "비")
	pb := filepath.Join(w, "projects", "bb", "PROJECT.md")
	os.WriteFile(pb, []byte(strings.Replace(readF(t, pb), "무엇을 만드는 프로젝트인지 한 줄", "둘째", 1)), 0o644)
	A := func(args ...string) (int, string, string) { return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...) }
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "그림 결정", "--summary", "a", "--body", "-")
	runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "다른 결정", "--summary", "b", "--body", "-")
	runIn(t, adrBody, "--wiki", w, "-p", "bb", "new", "adr", "비 결정", "--summary", "c", "--body", "-")
	png := []byte("\x89PNG\r\n\x1a\n pic \r\n")
	src := filepath.Join(t.TempDir(), "pic.png")
	os.WriteFile(src, png, 0o644)
	if code, out, errw := A("attach", "ADR-0001", src, "--alt", "x"); code != ExitOK {
		t.Fatalf("attach: %d %s %s", code, out, errw)
	}
	src2 := filepath.Join(t.TempDir(), "shared.png")
	os.WriteFile(src2, png, 0o644)
	if code, out, errw := A("attach", "ADR-0001", src2, "--alt", "y"); code != ExitOK {
		t.Fatalf("attach 2: %d %s %s", code, out, errw)
	}
	// ADR-0002도 두 번째 그림을 쓴다 → 옮길 때 복사
	A("fix", "ADR-0002", "한다.", "한다.\n\n![y](../assets/ADR-0001-shared.png)", "--note", "그림")
	if code, out, errw := A("save", "-m", "그림"); code != ExitOK {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
	code, out, errw := A("move", "ADR-0001", "--to", "bb", "--approved", "옮겨")
	if code != ExitOK || !strings.Contains(out, "이미지 옮김: projects/aa/assets/ADR-0001-pic.png → projects/bb/assets/ADR-0002-pic.png") ||
		!strings.Contains(out, "이미지 복사 (다른 문서도 씀): projects/aa/assets/ADR-0001-shared.png → projects/bb/assets/ADR-0002-shared.png") ||
		!strings.Contains(out, `llmw save --approved "옮겨"`) {
		t.Fatalf("move: %d %s %s", code, out, errw)
	}
	moved := readF(t, w, "projects", "bb", "decisions", "ADR-0002.md")
	if !strings.Contains(moved, "(../assets/ADR-0002-pic.png)") || !strings.Contains(moved, "(../assets/ADR-0002-shared.png)") {
		t.Fatalf("그림 참조: %s", moved)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "assets", "ADR-0001-pic.png")); !os.IsNotExist(err) {
		t.Fatalf("옮긴 그림이 남음: %v", err)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "assets", "ADR-0001-shared.png")); err != nil {
		t.Fatalf("같이 쓰는 그림이 없어짐: %v", err)
	}
	checkClean(t, w, "그림 옮긴 뒤")
	if _, out, _ := A("check", "--strict"); strings.Contains(out, "이미지 파일 없음") {
		t.Fatalf("그림 없음 경고: %s", out)
	}
	if code, _, _ := A("save", "-m", "옮김"); code != ExitNeedsApproval {
		t.Fatalf("허락 없이 그림 옮김 저장: %d", code)
	}
	if code, out, errw := A("save", "-m", "옮김", "--approved", "옮겨"); code != ExitOK {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
}
