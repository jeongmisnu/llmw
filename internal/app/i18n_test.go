package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

var hangul = regexp.MustCompile(`\p{Hangul}`)

// 영어 출력: 도움말·오류에 한국어가 섞이지 않는다.
func TestEnglishOutput(t *testing.T) {
	code, out, _ := run("--lang", "en", "help")
	if code != ExitOK || !strings.Contains(out, "llmw help <command>") || hangul.MatchString(out) {
		t.Fatalf("help en: %d %q", code, out)
	}
	for _, c := range commands {
		_, out, _ := run("--lang", "en", "help", c.name)
		if hangul.MatchString(out) {
			t.Errorf("help %s has Korean: %q", c.name, out)
		}
	}
	if _, _, errOut := run("--lang", "en", "sabe"); !strings.Contains(errOut, "unknown command") || !strings.Contains(errOut, "llmw save") {
		t.Errorf("unknown en: %q", errOut)
	}
	if _, _, errOut := run("--lang=ko", "sycn"); !strings.Contains(errOut, "모르는 명령") {
		t.Errorf("unknown ko: %q", errOut)
	}
	if code, out, _ := run("--lang", "en", "help", "lang"); code != ExitOK || !strings.HasPrefix(out, "llmw --lang") {
		t.Errorf("help lang: %d %q", code, out)
	}
	if _, out, _ := run("--lang", "en", "where", "--wiki", "../../example"); !strings.Contains(out, "language: en (--lang)") {
		t.Errorf("where: %q", out)
	}
}

// save를 멈추는 경고는 어느 언어에서도 같은 것으로 알아본다.
func TestBlockingInEveryLanguage(t *testing.T) {
	defer i18n.Set("ko")
	for _, lang := range i18n.Languages() {
		i18n.Set(lang)
		for _, w := range []string{
			fmt.Sprintf(T("%s: points to a missing ID → %s"), "a.md", "ADR-9"),
			fmt.Sprintf(T("%s: missing required fields [%s]"), "a.md", "id"),
			fmt.Sprintf(T("%s: duplicate ID %s (%s)"), "a.md", "ADR-1", "b.md"),
			fmt.Sprintf(T("%s: cannot read the history file (%v)"), "a.md", "x"),
		} {
			if !blocking(w) {
				t.Errorf("%s: not blocking: %q", lang, w)
			}
		}
		if blocking(fmt.Sprintf("%s: %s: %s", "a.md", T("writing rule"), T("emoji (plain Markdown only)"))) {
			t.Errorf("%s: a writing rule warning must not block", lang)
		}
	}
}

// 영어 위키: init --wiki가 lang: en을 적고, 템플릿·이력·INDEX·context·guide·작성 규칙이 영어로 돈다.
func TestEnglishWiki(t *testing.T) {
	defer i18n.SetContent(i18n.LegacyContent)
	dir := t.TempDir()
	if code, out, errw := run("--lang", "en", "init", "--wiki", dir); code != ExitOK && code != ExitFail {
		t.Fatalf("init: %d %s %s", code, out, errw)
	}
	if cfg, _ := os.ReadFile(filepath.Join(dir, ".llmw", "config")); !strings.Contains(string(cfg), "\nlang: en\n") {
		t.Fatalf("config: %q", cfg)
	}
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--lang", "en", "--wiki", dir, "-p", "aa"}, args...)...)
	}
	if code, _, errw := W("project", "add", "aa", "A"); code != ExitOK {
		t.Fatalf("project add: %s", errw)
	}
	body := "## Decision\nWe do it.\n\n## Reasons\n- fast\n\n## Alternatives considered\n| Alternative | Why rejected |\n| --- | --- |\n| Other way | slow |\n| Third way | |\n\n## Revisit when\n- none\n"
	if code, out, errw := runIn(t, body, "--lang", "en", "--wiki", dir, "-p", "aa", "new", "adr", "First", "--summary", "s", "--body", "-"); code != ExitOK || hangul.MatchString(out+errw) {
		t.Fatalf("new: %d %q %q", code, out, errw)
	}
	if code, out, _ := W("check"); code != ExitFail || !strings.Contains(out, "alternative without a reason: Third way") {
		t.Fatalf("check: %d %q", code, out)
	}
	W("set", "ADR-0001", "confirmed")
	W("fix", "ADR-0001", "We do it.", "We do it!", "--note", "typo")
	h, _ := os.ReadFile(filepath.Join(dir, "projects", "aa", "history", "ADR-0001.md"))
	for _, want := range []string{"# Change history: ADR-0001", "· wording · AI · pending", "- reason: typo", "~~~~ old"} {
		if !strings.Contains(string(h), want) {
			t.Errorf("history lacks %q:\n%s", want, h)
		}
	}
	if code, out, _ := W("history", "ADR-0001"); code != ExitOK || !strings.Contains(out, "2 ") || !strings.Contains(out, "[pending] — typo") {
		t.Fatalf("history: %d %q", code, out)
	}
	if code, out, _ := W("ack", "ADR-0001", "all"); code != ExitOK || !strings.Contains(out, "1 acknowledged") {
		t.Fatalf("ack: %d %q", code, out)
	}
	_, ctx, _ := W("context")
	for _, want := range []string{"## confirmed decisions (do not redesign)", "## not doing (do not propose again)", "Other way — slow", "about "} {
		if !strings.Contains(ctx, want) {
			t.Errorf("context lacks %q:\n%s", want, ctx)
		}
	}
	idx, _ := os.ReadFile(filepath.Join(dir, "projects", "aa", "INDEX.md"))
	if hangul.MatchString(ctx) || hangul.MatchString(string(idx)) {
		t.Errorf("Korean in an English wiki:\n%s\n%s", ctx, idx)
	}
	// UI 언어가 한국어여도 위키 글은 위키 언어(영어)를 따른다.
	if _, out, _ := run("--lang", "ko", "--wiki", dir, "guide"); !strings.HasPrefix(out, "# llmw usage (summary for AI)") {
		t.Errorf("guide in an English wiki: %q", out)
	}
}

// 이력 파일은 쓴 언어와 상관없이 읽는다 (한국어 위키를 영어 llmw가, 그 반대도).
func TestHistoryAnyLanguage(t *testing.T) {
	defer i18n.SetContent(i18n.LegacyContent)
	w := newWiki(t) // lang 없는 위키 = 한국어
	body := "## 결정\n한다.\n\n## 이유\n- 근거\n\n## 검토한 대안\n| 대안 | 버린 이유 |\n| --- | --- |\n| 다른 길 | 느리다 |\n\n## 다시 볼 조건\n- 없음\n"
	runIn(t, body, "--wiki", w, "-p", "aa", "new", "adr", "결정", "--summary", "요약", "--body", "-")
	run("--wiki", w, "-p", "aa", "set", "ADR-0001", "confirmed")
	run("--wiki", w, "-p", "aa", "fix", "ADR-0001", "한다.", "한다!", "--note", "오탈자")
	cfg := filepath.Join(w, ".llmw", "config")
	b, _ := os.ReadFile(cfg)
	os.WriteFile(cfg, append(b, []byte("lang: en\n")...), 0o644) // 이제 영어 위키
	if code, out, _ := run("--lang", "en", "--wiki", w, "-p", "aa", "history", "ADR-0001"); code != ExitOK || !strings.Contains(out, "wording") || !strings.Contains(out, "[pending] — 오탈자") {
		t.Fatalf("history: %d %q", code, out)
	}
	if code, out, errw := run("--lang", "en", "--wiki", w, "-p", "aa", "revert", "ADR-0001", "2"); code != ExitOK {
		t.Fatalf("revert: %d %q %q", code, out, errw)
	}
	if code, out, _ := run("--lang", "en", "--wiki", w, "check"); strings.Contains(out, "change without history") {
		t.Fatalf("check: %d %q", code, out)
	}
}
