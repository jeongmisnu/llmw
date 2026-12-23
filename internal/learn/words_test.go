package learn

import (
	"strings"
	"testing"
)

const wordsDoc = "adr-0001 과일 창고 ---\nstatus: confirmed\nupdated: 2026-01-01\n---\n\n## 결정\n" +
	"- 과일 창고를 매일 연다. `lock` 파일은 두지 않는다\n- 창고에서 사과를 꺼낸다\n- 조직도와 회의\n- 조직도: 나무\n\n---\n상자\n\n---\n"

func TestDocWords(t *testing.T) {
	for word, want := range map[string]string{
		"과일 보관소": "과일",    // 글자가 겹치는 말 먼저
		"저장소":    "창고",    // 겹치는 말이 없으면 자주 나온 말
		"조직 구조":  "조직도",   // 낱말의 끝 글자를 조사로 떼지 않는다
		"풋사과":    "사과",    // 조사를 뗀 말
		"과일창고방":  "과일 창고", // 두 낱말 이름
		"상자곽":    "상자",    // 본문의 가로줄 사이도 본다
	} {
		if ws := docWords(word, wordsDoc); len(ws) == 0 || ws[0] != want {
			t.Errorf("%s: %q, 바라는 첫 낱말 %q", word, ws, want)
		}
	}
	all := "|" + strings.Join(docWords("아무말", wordsDoc), "|") + "|"
	for _, bad := range []string{"confirmed", "updated", "lock", "adr-0001", "연다", "창고를", "창고에서"} {
		if strings.Contains(all, "|"+bad+"|") {
			t.Errorf("%q가 낱말로 나옴: %s", bad, all)
		}
	}
	if ws := docWords("아무말", ""); len(ws) != 0 {
		t.Errorf("빈 글: %q", ws)
	}
}
