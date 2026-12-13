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
