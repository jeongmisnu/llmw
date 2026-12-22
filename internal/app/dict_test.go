package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 사전: dict add로 같은 말을 더하면 find가 그 말로도 찾고, 프로젝트 사전이 공용을 덮고,
// 손으로 고친 사전은 save가 멈춘다. 사전 파일은 저장 기록에 들어간다.
func TestDictionaryFindAndSave(t *testing.T) {
	w := newWiki(t)
	runIn(t, "## 결정\n- 날씨 주기는 1시간\n- 바람 반지름 3칸\n", "--wiki", w, "-p", "aa", "new", "adr", "날씨", "--summary", "요약", "--body", "-")
	_, out, _ := run("--wiki", w, "-p", "aa", "find", "날씨", "사이클")
	if strings.Contains(out, "1시간") {
		t.Fatalf("사전 없이 맞음: %q", out)
	}
	if code, out, errw := run("--wiki", w, "-p", "aa", "dict", "add", "주기", "사이클", "간격"); code != ExitOK || !strings.Contains(out, "주기 = 사이클, 간격") {
		t.Fatalf("dict add: %d %q %q", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", ".llmw", "dict.json")); err != nil {
		t.Fatalf("프로젝트 사전 파일: %v", err)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "날씨", "사이클")
	if !strings.Contains(out, "주기는 1시간") || !strings.Contains(out, "사이클 = 주기, 간격") {
		t.Fatalf("같은 말로 찾기: %q", out)
	}
	t.Setenv("LLMW_DICT_OFF", "1")
	if _, out, _ = run("--wiki", w, "-p", "aa", "find", "날씨", "사이클"); strings.Contains(out, "1시간") {
		t.Fatalf("LLMW_DICT_OFF: %q", out)
	}
	t.Setenv("LLMW_DICT_OFF", "")
	// 구: 이어진 낱말 둘이 사전 말이면 한 낱말
	run("--wiki", w, "-p", "aa", "dict", "add", "반지름", "바람 크기")
	if _, out, _ = run("--wiki", w, "-p", "aa", "find", "바람 크기"); !strings.Contains(out, "반지름 3칸") {
		t.Fatalf("구 묶기: %q", out)
	}
	// 공용 사전 + 프로젝트 사전, 같은 낱말은 프로젝트가 이긴다
	run("--wiki", w, "dict", "add", "사이클", "프레임")
	_, out, _ = run("--wiki", w, "-p", "aa", "dict")
	if !strings.Contains(out, "common: 사이클 = 프레임") || !strings.Contains(out, "aa: 주기 = 사이클, 간격") {
		t.Fatalf("dict 보기: %q", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "날씨", "사이클")
	if !strings.Contains(out, "1시간") || strings.Contains(out, "프레임") {
		t.Fatalf("프로젝트가 이김: %q", out)
	}
	// 저장 기록에 들어간다
	if _, out, _ = run("--wiki", w, "save", "-m", "사전"); !strings.Contains(out, "1") {
		t.Fatalf("save: %q", out)
	}
	if _, out, _ = run("--wiki", w, "save"); strings.Contains(out, "저장 2") {
		t.Fatalf("다시 save: %q", out)
	}
	// 손으로 고치면 save가 멈춘다
	p := filepath.Join(w, "projects", "aa", ".llmw", "dict.json")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "간격", "간격수", 1)), 0o644)
	if code, _, errw := run("--wiki", w, "save"); code == ExitOK || !strings.Contains(errw, "dict.json") {
		t.Fatalf("손으로 고친 사전: %d %q", code, errw)
	}
}

// 사전 작성 규칙 (위키 SPEC-dict-rules): 한 글자·작업 지시 말·흔한 말·같은 말 8개 넘음은 경고하고 넣지 않는다.
// --force면 넣는다. 넣은 뒤 그 같은 말로 1위인 문서를 보여 준다.
func TestDictAddRules(t *testing.T) {
	w := filepath.Join(t.TempDir(), "w")
	copyTree(t, filepath.Join("testdata", "bench", "wiki"), w)
	for _, c := range []struct{ same, want string }{
		{"방", "한 글자"},
		{"머지", "작업 지시"},
		{"테스트해", "작업 지시"},
		{"결재", "너무 흔합니다"},
	} {
		code, out, errw := run("--wiki", w, "-p", "sign", "dict", "add", "전결", c.same)
		if code != ExitFail || !strings.Contains(errw, c.want) || !strings.Contains(errw, "--force") || strings.Contains(out, "사전 (") {
			t.Errorf("%s: %d %q %q", c.same, code, out, errw)
		}
	}
	if code, out, errw := run("--wiki", w, "-p", "sign", "dict", "add", "전결", "결재", "--force"); code != ExitOK || !strings.Contains(out, "전결 = 결재") {
		t.Fatalf("--force: %d %q %q", code, out, errw)
	}
	// 같은 말 8개 넘음
	if code, _, errw := run("--wiki", w, "-p", "sign", "dict", "add", "상신", "가가", "나나", "다다", "라라", "마마", "바바", "사사", "아아", "자자"); code != ExitFail || !strings.Contains(errw, "8개를 넘습니다") {
		t.Fatalf("8개 넘음: %d %q", code, errw)
	}
	// 넣은 뒤 확인: 그 같은 말로 1위 문서
	if code, out, errw := run("--wiki", w, "-p", "cal", "dict", "add", "노쇼", "안 나타남"); code != ExitOK || !strings.Contains(out, "확인:") {
		t.Fatalf("확인 줄: %d %q %q", code, out, errw)
	}
	if _, out, _ := run("--wiki", w, "-p", "cal", "dict", "add", "체크인", "출석"); !strings.Contains(out, "1위로 나옵니다") && !strings.Contains(out, "건네는 문서가 없습니다") {
		t.Fatalf("확인 줄: %q", out)
	}
}
