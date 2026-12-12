package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// find는 머리말 다음에 본문 줄을 찾고, 이름으로 정의된 항목 ID도 같은 말로 친다 (항목 색인).
func TestFindBodyLinesAndItemAliases(t *testing.T) {
	w := t.TempDir()
	if code, _, errw := run("--wiki", w, "project", "add", "aa", "에이"); code != ExitOK {
		t.Fatalf("project add: %s", errw)
	}
	body := "## 결정\n- 지성체: race.human 인간, race.dwarf 드워프\n\n## 각성\n- race.dwarf: awaken.mana\n- race.dwarf_king: 왕\n\n## 이유\n- 드워프 광산 이야기\n"
	if code, _, errw := runIn(t, body, "--wiki", w, "-p", "aa", "new", "adr", "종족", "--summary", "요약", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %s", errw)
	}
	code, out, _ := run("--wiki", w, "-p", "aa", "find", "드워프", "awaken")
	if code != ExitOK || !strings.Contains(out, "드워프 = race.dwarf)") || !strings.Contains(out, "[각성] - race.dwarf: awaken.mana") {
		t.Fatalf("항목 별칭: %q", out)
	}
	if strings.Contains(out, "dwarf_king") || strings.Contains(out, "광산") {
		t.Fatalf("다른 줄이 섞임: %q", out)
	}
	// 줄 번호는 머리말 포함 파일 기준
	_, p, _ := run("--wiki", w, "-p", "aa", "path", "ADR-0001")
	b, _ := os.ReadFile(filepath.Join(w, strings.TrimSpace(p)))
	lines := strings.Split(string(b), "\n")
	var n int
	for i, l := range lines {
		if l == "- race.dwarf: awaken.mana" {
			n = i + 1
		}
	}
	if !strings.Contains(out, "ADR-0001:"+strconv.Itoa(n)+" ") {
		t.Fatalf("줄 번호 %d 아님: %q", n, out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "--limit", "1", "드워프")
	if !strings.Contains(out, "--limit 0") {
		t.Fatalf("limit: %q", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "--meta", "광산")
	if strings.Contains(out, "광산 이야기") {
		t.Fatalf("--meta가 본문을 찾음: %q", out)
	}
}

// find는 현재 프로젝트와 공용만 찾고 (--all이면 모두), 따옴표 말을 낱말로 나누고, 문서별로 묶는다.
func TestFindScopeSplitAndGroups(t *testing.T) {
	w := t.TempDir()
	run("--wiki", w, "project", "add", "aa", "에이")
	run("--wiki", w, "project", "add", "bb", "비")
	var many strings.Builder
	many.WriteString("## 많음\n")
	for i := 0; i < 25; i++ {
		many.WriteString("- 바람 줄 하나\n")
	}
	runIn(t, many.String(), "--wiki", w, "-p", "aa", "new", "adr", "바람 많은 문서", "--summary", "요약", "--body", "-")
	runIn(t, "## 결정\n- 바람 시간 걸음은 1시간\n", "--wiki", w, "-p", "aa", "new", "adr", "날씨", "--summary", "요약", "--body", "-")
	runIn(t, "## 결정\n- 바람 다른 프로젝트\n", "--wiki", w, "-p", "bb", "new", "adr", "비 바람", "--summary", "요약", "--body", "-")

	_, out, _ := run("--wiki", w, "-p", "aa", "find", "바람 시간")
	if !strings.Contains(out, "ADR-0002:") || strings.Contains(out, "ADR-0001:") {
		t.Fatalf("따옴표 말 나누기: %q", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "바람")
	if strings.Contains(out, "bb:") {
		t.Fatalf("다른 프로젝트가 섞임: %q", out)
	}
	// 25줄 문서가 20줄을 다 차지하지 않고, 1줄짜리 문서도 보인다
	if strings.Count(out, "ADR-0001:") != 19 || !strings.Contains(out, "6줄 더 (ADR-0001)") || !strings.Contains(out, "ADR-0002:") {
		t.Fatalf("문서별 묶기: %q", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "--all", "바람")
	if !strings.Contains(out, "bb:ADR-0001") {
		t.Fatalf("--all: %q", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "find", "--limit", "0", "바람")
	if strings.Count(out, "ADR-0001:") != 25 {
		t.Fatalf("--limit 0: %q", out)
	}
}

// context: 여러 문서에 똑같이 붙은 자리 채움 대안은 빼고, 예산이 모자라면 공용 확정 결정을 한 줄로 접는다.
func TestContextBoilerplateAndCommonFold(t *testing.T) {
	w := newWiki(t)
	plan := "## 목표\n- 무엇\n\n## 하지 않기로 한 것\n- 따로 적지 않음: 본문에 있음\n"
	for i := 0; i < 3; i++ {
		runIn(t, plan, "--wiki", w, "-p", "aa", "new", "spec", "s"+strconv.Itoa(i), "설계 "+strconv.Itoa(i), "--body", "-")
	}
	runIn(t, "## 목표\n- 무엇\n\n## 하지 않기로 한 것\n- 진짜 버린 길: 느리다\n", "--wiki", w, "-p", "aa", "new", "spec", "real", "진짜", "--body", "-")
	for i := 0; i < 15; i++ {
		W := func(args ...string) { run(append([]string{"--wiki", w}, args...)...) }
		W("new", "adr", "공용 결정 "+strconv.Itoa(i), "--summary", strings.Repeat("공용 요약 ", 8))
		W("set", "ADR-"+pad4(i+1), "confirmed")
	}
	_, out, _ := run("--wiki", w, "-p", "aa", "context", "--full")
	if strings.Contains(out, "따로 적지 않음") || !strings.Contains(out, "진짜 버린 길") {
		t.Fatalf("자리 채움 대안: %s", out)
	}
	_, out, _ = run("--wiki", w, "-p", "aa", "context", "--budget", "300")
	if !strings.Contains(out, "공용: 확정 결정 15개 더") || strings.Contains(out, "common:ADR-0001") {
		t.Fatalf("공용 접기: %s", out)
	}
}

func pad4(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}
