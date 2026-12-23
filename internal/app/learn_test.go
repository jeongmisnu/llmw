package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jeongmisnu/llmw/internal/learn"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// learnWiki는 날씨·로그인 문서가 있는 예시 위키. 후보 모으기를 켠다.
func learnWiki(t *testing.T) (string, func(args ...string) string) {
	t.Helper()
	w := newWiki(t)
	runIn(t, "## 결정\n- 날씨 주기는 1시간\n", "--wiki", w, "-p", "aa", "new", "adr", "날씨 바꾸기", "--summary", "날씨가 바뀌는 때", "--body", "-")
	runIn(t, "## 결정\n- 비밀번호는 열 글자\n", "--wiki", w, "-p", "aa", "new", "adr", "로그인", "--summary", "들어오는 법", "--body", "-")
	t.Setenv("LLMW_DICT_LEARN", "1")
	return w, func(args ...string) string {
		t.Helper()
		_, out, errw := run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
		return out + errw
	}
}

func candidates(t *testing.T, root string) []learn.Candidate {
	t.Helper()
	w, err := wiki.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return learn.Candidates(w)
}

// 빗나간 뒤 다른 말로 찾아 열면, 빗나간 말·연 문서·찾아낸 말이 후보가 되고, 더하면 그 말로도 찾는다.
func TestLearnPairsMissWithOpenedDoc(t *testing.T) {
	root, do := learnWiki(t)
	do("find", "날씨", "사이클")
	do("find", "날씨", "주기")
	do("show", "ADR-0001")
	cs := candidates(t, root)
	if len(cs) != 1 || cs[0].Word != "사이클" || cs[0].Ref() != "aa:ADR-0001" || cs[0].Used != 1 || cs[0].Terms[0] != "주기" {
		t.Fatalf("후보: %+v", cs)
	}
	if out := do("dict", "candidates"); !strings.Contains(out, "사이클 → ADR-0001") || !strings.Contains(out, "찾아낸 말: 주기") {
		t.Fatalf("dict candidates: %q", out)
	}
	// 사용자가 확인하기 전에는 사전에 없다
	if _, err := os.Stat(filepath.Join(root, "projects", "aa", ".llmw", "dict.json")); err == nil {
		t.Fatal("확인 전에 사전에 들어감")
	}
	w, _ := wiki.Load(root)
	if err := learn.Accept(w, "사이클", "aa:ADR-0001", "아무말"); err == nil {
		t.Fatal("후보에 없는 말을 받아 줌")
	}
	if err := learn.Accept(w, "사이클", "aa:ADR-0001", "주기"); err != nil {
		t.Fatal(err)
	}
	if out := do("find", "날씨", "사이클"); !strings.Contains(out, "주기는 1시간") {
		t.Fatalf("더한 뒤 find: %q", out)
	}
	if cs := candidates(t, root); len(cs) != 0 {
		t.Fatalf("더한 뒤에도 후보: %+v", cs)
	}
}

// 다른 말을 못 찾고 문서를 바로 열면 문서 자체와 짝짓고, 더하면 그 문서만 찾는다.
func TestLearnPointsToDoc(t *testing.T) {
	root, do := learnWiki(t)
	do("find", "계정")
	do("show", "ADR-0002")
	cs := candidates(t, root)
	if len(cs) != 1 || cs[0].Used != 0 || cs[0].Ref() != "aa:ADR-0002" {
		t.Fatalf("후보: %+v", cs)
	}
	w, _ := wiki.Load(root)
	if err := learn.Accept(w, "계정", "aa:ADR-0002", ""); err != nil {
		t.Fatal(err)
	}
	// 번호가 같은 공용 문서는 나오지 않아야 한다
	runIn(t, "## 결정\n- 하나\n", "--wiki", root, "new", "adr", "공용 하나", "--summary", "하나", "--body", "-")
	runIn(t, "## 결정\n- 둘\n", "--wiki", root, "new", "adr", "공용 둘", "--summary", "둘", "--body", "-")
	if out := do("find", "계정"); !strings.Contains(out, "ADR-0002 [") || strings.Contains(out, "common:ADR-0002") || strings.Contains(out, "날씨") {
		t.Fatalf("find: %q", out)
	}
	if out := do("find", "계정", "비밀번호"); !strings.Contains(out, "열 글자") {
		t.Fatalf("본문 줄: %q", out)
	}
	t.Setenv("LLMW_FIND_RANK", "mix,heading")
	if out := do("find", "계정", "비밀번호"); !strings.Contains(out, "열 글자") {
		t.Fatalf("mix 본문 줄: %q", out)
	}
}

// 후보가 되면 안 되는 것.
func TestLearnStaysQuiet(t *testing.T) {
	for name, steps := range map[string][][]string{
		"찾은 문서를 열었다":      {{"find", "날씨"}, {"show", "ADR-0001"}},
		"조사만 다르다":         {{"find", "주기를"}, {"show", "ADR-0001"}},
		"결과가 있었고 상관없는 문서": {{"find", "비밀번호"}, {"show", "ADR-0001"}},
		"문서 ID로 찾았다":      {{"find", "ADR-0009"}, {"show", "ADR-0001"}},
		"낱말이 너무 많이 빗나갔다":  {{"find", "하나둘", "셋넷", "다섯여섯"}, {"show", "ADR-0001"}},
		"문장으로 물었다":        {{"find", "계정", "어떻게", "만들어"}, {"show", "ADR-0002"}},
		"검색 없이 열었다":       {{"show", "ADR-0001"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, do := learnWiki(t)
			for _, s := range steps {
				do(s...)
			}
			if cs := candidates(t, root); len(cs) != 0 {
				t.Fatalf("후보: %+v", cs)
			}
		})
	}
}

// 첫 번째로 연 문서만 짝짓고, 10분이 지난 검색과 다른 세션의 검색은 잇지 않는다.
func TestLearnWindow(t *testing.T) {
	root, do := learnWiki(t)
	do("find", "계정")
	do("show", "ADR-0002")
	do("show", "ADR-0001")
	if cs := candidates(t, root); len(cs) != 1 || cs[0].Ref() != "aa:ADR-0002" {
		t.Fatalf("첫 문서만: %+v", cs)
	}
	do("find", "공기")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "other")
	do("show", "ADR-0001")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	learn.Now = func() time.Time { return time.Now().Add(11 * time.Minute) }
	defer func() { learn.Now = time.Now }()
	do("show", "ADR-0001")
	if cs := candidates(t, root); len(cs) != 1 {
		t.Fatalf("다른 세션·지난 검색: %+v", cs)
	}
}

// 버린 짝은 다시 나오지 않는다. 기록은 저장 기록에 들어가지 않고, 끄면 쓰지 않는다.
func TestLearnDropAndOff(t *testing.T) {
	root, do := learnWiki(t)
	do("find", "계정")
	do("show", "ADR-0002")
	w, _ := wiki.Load(root)
	if err := learn.Drop(w, "계정", "aa:ADR-0002"); err != nil {
		t.Fatal(err)
	}
	do("find", "계정")
	do("show", "ADR-0002")
	if cs := candidates(t, root); len(cs) != 0 {
		t.Fatalf("버렸는데 다시: %+v", cs)
	}
	do("save", "-m", "저장")
	saves, _ := filepath.Glob(filepath.Join(root, ".llmw", "saves", "*"))
	if len(saves) == 0 {
		t.Fatal("저장 기록이 없음")
	}
	for _, p := range saves {
		if b, _ := os.ReadFile(p); strings.Contains(string(b), "dict-learn") {
			t.Fatal("후보 기록이 저장 기록에 들어감")
		}
	}
	log := filepath.Join(root, filepath.FromSlash(learn.File))
	before, _ := os.ReadFile(log)
	do("savings")
	t.Setenv("LLMW_DICT_LEARN", "0")
	do("find", "공기")
	if after, _ := os.ReadFile(log); string(after) != string(before) {
		t.Fatal("savings나 꺼진 상태에서 기록이 늘어남")
	}
}
