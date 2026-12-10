package app

import (
	"fmt"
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
	if _, _, errOut := run("--lang", "en", "sycn"); !strings.Contains(errOut, "unknown command") || !strings.Contains(errOut, "llmw sync") {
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

// sync를 멈추는 경고는 어느 언어에서도 같은 것으로 알아본다.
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
