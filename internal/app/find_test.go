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
