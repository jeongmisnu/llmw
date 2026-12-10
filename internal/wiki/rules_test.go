package wiki

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

func TestSectionProblems(t *testing.T) {
	tmpl := []string{"결정", "이유", "검토한 대안", "다시 볼 조건"}
	if p := sectionProblems(tmpl, tmpl); len(p) != 0 {
		t.Fatalf("같은데 문제: %v", p)
	}
	p := strings.Join(sectionProblems(tmpl, []string{"이유", "결정", "메모"}), " / ")
	for _, want := range []string{"섹션 없음: 검토한 대안, 다시 볼 조건", "템플릿에 없는 섹션: 메모", "순서"} {
		if !strings.Contains(p, want) {
			t.Fatalf("%q 없음: %s", want, p)
		}
	}
	spec := []string{"TL;DR", "내용", "하지 않기로 한 것"}
	if p := sectionProblems(spec, []string{"TL;DR", "명령", "sync", "하지 않기로 한 것"}); len(p) != 0 {
		t.Fatalf("내용 자리는 아무 섹션이나: %v", p)
	}
}

func TestPlainTextSkipsQuotesAndCode(t *testing.T) {
	body := "2026-12-08 민뚜: \"최근에 정한 것\"\n`가능하면` [[ADR-0001]]\n```\n어제\n```\n오늘 정함"
	f := findWords(plainText(body), CList(relativeTimeWords))
	if _, ok := f["최근"]; ok {
		t.Fatal("인용 안의 말을 셈")
	}
	if _, ok := f["어제"]; ok {
		t.Fatal("코드 블록 안의 말을 셈")
	}
	if f["오늘"] != 6 {
		t.Fatalf("오늘 줄 번호: %v", f)
	}
	if len(findWords(plainText(body), CList(vagueWords))) != 0 {
		t.Fatal("코드 표기 안의 말을 셈")
	}
}

func TestRuleWarnings(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(text), 0o644)
	}
	write("glossary.md", "| 용어 | 뜻 | 쓰지 않는 말 |\n| --- | --- | --- |\n| ADR | 결정 | 결정문, 회의록 |\n")
	write("decisions/ADR-0001.md", "---\nid: ADR-0001\ntitle: t\nstatus: proposed\nsummary: s\n---\n\n## 결정\n최근 위 결정을 웬만하면 따른다. 결정문 <b>굵게</b>\n\n## 이유\n- x\n\n## 검토한 대안\n| 대안 | 버린 이유 |\n| --- | --- |\n| 다른 길 |  |\n|  |  |\n\n## 다시 볼 조건\n- 없음\n")
	write("decisions/ADR-0002.md", "---\nid: ADR-0002\ntitle: t\nstatus: confirmed\nsummary: s\n---\n\n## 결정\n최근\n")
	write("specs/a.md", "---\nid: SPEC-a\ntitle: t\nstatus: draft\nsummary: s\n---\n\n## TL;DR\n- x\n\n## 하지 않기로 한 것\n- 이유 없음\n- 이유 있음: 느림\n- 링크: [[ADR-0001]]\n")
	w, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(w.RuleWarnings(false), "\n")
	for _, want := range []string{`상대 시간어 "최근"(9줄)`, `지시어 "위 결정"`, `모호한 말투 "웬만하면"`,
		`"결정문"(9줄)→ADR`, "이유 없는 대안: 다른 길", "HTML 태그", "specs/a.md: 작성 규칙: 이유 없는 대안: 이유 없음"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q 없음:\n%s", want, got)
		}
	}
	if strings.Contains(got, "ADR-0002") || strings.Contains(got, "이유 있음") || strings.Contains(got, "링크") {
		t.Errorf("빼야 할 것이 들어감:\n%s", got)
	}
	if strict := strings.Join(w.RuleWarnings(true), "\n"); !strings.Contains(strict, "ADR-0002") {
		t.Errorf("strict인데 끝맺은 문서를 안 봄:\n%s", strict)
	}
}

// 영어 위키: 낱말 경계와 대소문자 무시.
func TestEnglishRuleWords(t *testing.T) {
	defer i18n.SetContent("ko")
	i18n.SetContent("en")
	f := findWords("Yesterday we decided.\nThe todays list\nas mentioned", CList(relativeTimeWords))
	if f["yesterday"] != 1 {
		t.Fatalf("yesterday: %v", f)
	}
	if _, ok := f["today"]; ok {
		t.Fatalf("matched inside a word: %v", f)
	}
	if len(findWords("as mentioned", CList(deicticWords))) != 1 {
		t.Fatal("deictic")
	}
}
