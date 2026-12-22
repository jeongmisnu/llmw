package dict

// 사용자 말과 사전 말을 다루는 낱말 규칙 (위키 SPEC-prompt-hook, SPEC-dict-rules).
// 입력 훅(app), 사전 더하기(app dict add), 후보 모으기·뷰어가 같은 규칙을 쓴다.

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// koreanEndings는 낱말 끝에서 떼는 조사·어미 (긴 것 먼저). 떼고 남은 말이 두 글자 이상일 때만 뗀다.
var koreanEndings = []string{
	"해주세요", "해줄래", "해줘요", "할까요", "합니다", "했는데", "하려면", "되나요", "되는지", "됐는데",
	"에서는", "에서도", "으로는", "에게서", "이라고", "이라는",
	"해줘", "해봐", "하자", "할까", "해요", "했어", "하면", "하는", "한다", "하고", "해서", "되면", "되나", "되는", "됐어", "돼요",
	"에서", "에게", "한테", "으로", "까지", "부터", "처럼", "보다", "이랑", "라고", "라는", "인데", "이야", "이면",
	"은", "는", "이", "가", "을", "를", "에", "의", "도", "만", "로", "와", "과", "랑", "요", "해", "돼",
}

// StripEnding은 낱말 끝의 조사·어미를 뗀다 ("회의실은" → "회의실", "머지해줘" → "머지").
func StripEnding(t string) string {
	for _, end := range koreanEndings {
		if base, ok := strings.CutSuffix(t, end); ok && utf8.RuneCountInString(base) >= 2 {
			return base
		}
	}
	return t
}

// stop은 무엇을 묻든 나오는 말 (대화·요청 말투)과 작업 지시 말("머지해줘", "테스트 돌려 봐").
// 관련을 말해 주지 못해 뺀다. 작업 지시 말도 다른 낱말과 함께면 그 낱말로 찾는다.
var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`
어떻게 어떤 무슨 무엇 뭐야 뭐지 뭘까 왜 언제 어디 어디서 누가 누구 얼마나 몇
이거 그거 저거 이것 그것 저것 여기 거기 이런 그런 저런 이렇게 그렇게
그리고 근데 그런데 그래서 그러면 그럼 하지만 또는 혹시 만약 아니면
지금 이제 아까 나중 먼저 다시 계속 바로 같이 이번 다음 오늘 내일 어제
우리 저희 너희 그냥 정말 진짜 너무 아주 많이 조금 거의 모두 전부 다른
있어 없어 있는 없는 있나 없나 있을까 됩니다 그래 그래요 좋아 좋네 고마워 감사 알았어 알겠어 맞아 아니 응 네
수 것 거 게 걸 건 데 때 중 등 및 좀 한번 방법 부분 정도 기능 가능 내용 관련 문제 경우 사용
머지 커밋 푸시 리베이스 빌드 테스트 돌려 돌리 실행 고쳐 고치 수정 확인 진행 올려 리뷰 정리 계속해
merge commit push rebase build test tests run fix check review
the and for are but not you your with this that what when where which who why how can could would should
please let lets make does did have has was were will just also into from about then than them they our its
`) {
		stop[w] = true
	}
}

// IsStop은 작업 지시·말투 낱말인지 (소문자로 넘긴다).
func IsStop(w string) bool { return stop[w] }

// WordStartIn은 t가 s에서 낱말 첫머리에서 시작하는 자리에 있는지 ("머지"는 "나머지"에 없다).
// 한국어는 낱말 뒤에 조사·어미가 붙으므로 끝은 보지 않는다.
func WordStartIn(s, t string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], t)
		if j < 0 {
			return false
		}
		a := i + j
		if a == 0 {
			return true
		}
		r, _ := utf8.DecodeLastRuneInString(s[:a])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return true
		}
		i = a + 1
	}
}

// SameMax는 한 용어의 같은 말 수 상한 (규칙 6). 넘으면 용어를 나눠야 한다.
const SameMax = 8

// 규칙 위반 종류.
const (
	ProblemShort  = "short"  // 한 글자 말
	ProblemStop   = "stop"   // 작업 지시·말투 낱말
	ProblemCommon = "common" // 범위 문서 절반 넘게 나오는 흔한 말
	ProblemMany   = "many"   // 한 용어에 같은 말 SameMax개 넘음
)

// Problem은 같은 말 하나가 걸린 규칙. Common이면 N/Total은 그 말이 든 문서 수/전체 문서 수.
type Problem struct {
	Kind     string
	Word     string
	N, Total int
}

// Check는 같은 말이 사전 작성 규칙 4·6번에 걸리는지 본다 (위키 SPEC-dict-rules).
// docs는 범위 문서 글(소문자, 제목·요약·본문), have는 그 용어에 이미 있는 같은 말 수.
func Check(docs []string, term string, have int, same []string) []Problem {
	var out []Problem
	for _, s := range same {
		low := strings.ToLower(strings.TrimSpace(s))
		switch {
		case low == "":
			continue
		case utf8.RuneCountInString(low) < 2:
			out = append(out, Problem{Kind: ProblemShort, Word: s})
		case stop[low] || stop[StripEnding(low)]:
			out = append(out, Problem{Kind: ProblemStop, Word: s})
		default:
			n := 0
			for _, t := range docs {
				if WordStartIn(t, low) {
					n++
				}
			}
			if len(docs) >= 4 && n*2 > len(docs) {
				out = append(out, Problem{Kind: ProblemCommon, Word: s, N: n, Total: len(docs)})
			}
		}
	}
	if have+len(same) > SameMax {
		out = append(out, Problem{Kind: ProblemMany, Word: term})
	}
	return out
}
