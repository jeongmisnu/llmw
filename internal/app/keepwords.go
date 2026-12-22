package app

// keep의 문장 고르기: 사용자의 말에서 결정·취향·바로잡은 말로 보이는 문장을 낱말 규칙만으로 고른다.
// AI 모델을 부르지 않으므로 놓치거나 잘못 담을 수 있다. 담긴 것은 후보일 뿐이고 사용자가 고른 것만 문서가 된다.
// 놓친 수와 잘못 담은 수는 testdata/keep의 직접 만든 예시 말로 잰다 (keep_test.go).

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// 후보 종류.
const (
	keepDecision   = "decision"
	keepPreference = "preference"
	keepCorrection = "correction"
)

const (
	keepMaxPrompt   = 3000 // 이보다 긴 입력은 붙여 넣은 글로 보고 담지 않는다 (글자)
	keepMaxSentence = 200  // 이보다 긴 문장은 담지 않는다
	keepMaxPerInput = 3
)

var (
	keepFenceRE = regexp.MustCompile("(?s)```.*?(?:```|$)")
	keepTagRE   = regexp.MustCompile(`(?s)<([A-Za-z][\w-]*)[^>]*>.*?</([A-Za-z][\w-]*)>`)
	keepSplitRE = regexp.MustCompile(`[.!?。？！]+(?:\s+|$)|\n+`)

	// 물음은 아직 정한 말이 아니다.
	keepQuestionRE = regexp.MustCompile(`(?i)[?？]|(?:[^니]까|까요|습니까|나요|가요|은가|는가|는지|을지|[^라으]니|냐|거지|어때|뭐야)$|(?:뭐|무엇|왜|어떻게|어떤|어느|언제|몇|며칠|어디)(?:\s|가|를|야|예)|^(?:what|why|how|when|where|which|who|should|can|could|would|is|are|do|does|did)\b`)

	// 비밀번호·키처럼 보이는 글은 어디에도 적지 않는다.
	keepSecretRE = regexp.MustCompile(`(?i)비밀번호|비번|암호는|password|passwd|passphrase|secret|api[ _-]?key|api ?키|access ?key|토큰은|token\s*(?:is|[:=])|bearer\s|-----BEGIN|\b(?:sk|pk|ghp|gho|xox[abp]|AKIA)[-_A-Za-z0-9]{10,}|[A-Za-z0-9+/_-]{32,}`)

	// 작업 지시: "머지하자"는 정한 내용이 아니라 지금 할 일이다.
	keepActionRE = regexp.MustCompile(`(?i)(?:머지|커밋|푸시|푸쉬|배포|릴리스|시작|계속|진행|확인|테스트|실행|다시|이어서|해\s?보|살펴\s?보|알아\s?보|봐\s?보|이제 다음 거)\s*(?:하|보)?(?:자|할게|갈게)$|^(?:(?:이제|그럼|자|같이|한번)\s*)*(?:하자|가자|보자|해보자)$|다음 (?:거|것|일|단계)\s*(?:로\s*)?(?:하|가|넘어가)자$|\bto (?:see|check|find)\b|^let'?s (?:see|continue|start|try|run|check|look|test|merge|commit|push|deploy|begin|do (?:it|this|that)|go(?: ahead)?$)`)

	keepCorrectionRE = regexp.MustCompile(`(?i)^(?:아니(?:야|요|에요|지)?(?:[\s,]|$))|(?:이|가|게|건|뜻이|말이) ?아니(?:라|고)|(?:틀렸|잘못 (?:이해|알|봤|들|말))|(?:\S+) 말고 .*(?:야|이야|예요|이에요|라고|거야)$|^그거 아니|^(?:내 말은|내가 말한 (?:건|거|게))|^반대로\s|^no,|^actually\b|^not (?:that|this) one\b|\byou (?:mixed up|misunderstood|got .* wrong)\b|\bi meant\b|\bthat'?s (?:wrong|not right|not what|incorrect)|,\s*not (?:the |a )?\S+(?: \S+)?$`)
	keepNotCorrRE    = regexp.MustCompile(`(?i)^(?:아니면|no,? (?:problem|worries|thanks))`)

	keepPreferenceRE = regexp.MustCompile(`(?i)^앞으로(?:는|도)?\s|지\s?(?:마|말)(?:$|[\s,]|라|아|고|자|세요|줘)|(?:항상|매번|늘|언제나|무조건)\s.*(?:줘|해|하자|써|적어|한다|세요|둬|넣어)$|(?:줘|해|써)[\s,]+(?:항상|매번)$|(?:싫어|싫다|싫은데|별로야|별로다|좋겠어|좋겠다|좋겠는데|선호해|선호한다)|(?:게|걸|을|를) (?:더 )?(?:좋아(?:해|한다)|좋더라)|먼저 물어보고|(?:짧게|길게|간단히|자세히) (?:써|말해|답해)|보다(?:는)?\s.*(?:좋아|나아|낫다|좋다)$|^from now on\b|^(?:please )?(?:always|never)\b|^(?:please )?(?:don'?t|do not) (?:ever |use|add|show|write|ask|change|delete|push|touch|make|put)|^(?:keep (?:replies|answers|it|messages)|stop \w+ing)\b|\bi(?:'d| would)? (?:prefer|rather|like it when|hate|don'?t like)\b`)

	keepDecisionRE = regexp.MustCompile(`(?i)(?:으로|로|걸로)\s*(?:하자|가자|할게|갈게|하겠|정하자|결정|확정|정했|정한다|해줘|해 줘|부탁|미루자|바꾸자|줄이자|통일)|기로\s*(?:했|하자|한다|함|정했|결정)|걸로$|^(?:(?:그럼|응|네|음)[ ,]*)?(?:\d+|[A-Z])\s?(?:번|안)(?:으로|로)?$|추천대로|(?:게|편이|쪽이) (?:낫겠|좋겠)(?:다|어|네)$|(?:은|는|도) (?:필요 ?없|안 ?(?:쓴|넣는|한)다)(?:어|다)?$|만\s(?:넣는|쓴|한|받는|둔)다$|만 (?:쓰|넣|두|받)자(?:\s|$)|(?:결정했|정했어|정했다|확정이야|확정했|확정$|채택)|(?:은|는|을|를|만|에서|까지|까지만|만)\s.*(?:빼|없애|넣|두|쓰|받|하|나누|합치|막|줄이|늘리|바꾸|만들|지우|남기|숨기|보이|미루|정하|고정하|유지하)자$|\S+(?:빼|없애|줄이|늘리|합치|나누|미루)자$|\blet'?s (?:go with|use|keep|drop|make|put|remove|pick|stick|call|move|limit|skip|only)\b|\b(?:option|plan) \w+ it is\b|^(?:ok(?:ay)?,? |yes,? )?go with\b|\bwe(?:'ll| will|'re| are) (?:use|going with|go with|keep|drop|using)\b|\b(?:i|we)(?:'ve| have)? (?:decided|settled|agreed)\b`)

	// 앞뒤 맥락 없이는 무엇을 정했는지 모르는 말. 뜻을 적기 전에는 문서로 만들지 않는다.
	keepVagueRE = regexp.MustCompile(`(?i)(?:^|\s)(?:그걸|그거|그게|그건|그렇게|이걸|이거|이게|이건|이렇게|저걸|저거|그 |이 |저 )|추천대로|^(?:\S+\s)?(?:\d+|[A-Z]|첫|두|세|네|첫 ?번째|두 ?번째|세 ?번째)\s?(?:번째 )?(?:번|안)(?:으로|로|\s|$)|\b(?:that|this|it|one)\b|\b(?:option|plan) \w+\b`)

	keepWrapRE = regexp.MustCompile(`(?i)마무리(?:하자|해|할|$)|오늘은\s*(?:여기까지|이만|그만)|여기까지(?:\s*(?:하자|할게|할래|만|야|$))|세션\s*(?:끝|종료|닫)|이만\s*(?:끝|마치|할게)|정리하고\s*끝|\bwrap(?:ping)? (?:it |this )?up\b|\bthat'?s (?:all|it) for (?:today|now)\b|\b(?:done|enough) for today\b|\bcall it a day\b|\blet'?s stop here\b`)
)

// keepSentences는 입력에서 사용자가 직접 쓴 문장만 뽑는다: 코드 블록, 인용 줄(>), 태그로 싼 글은 뺀다.
func keepSentences(prompt string) []string {
	p := strings.TrimSpace(strings.ReplaceAll(prompt, "\r\n", "\n"))
	if p == "" || strings.HasPrefix(p, "/") || utf8.RuneCountInString(p) > keepMaxPrompt {
		return nil
	}
	p = keepTagRE.ReplaceAllString(keepFenceRE.ReplaceAllString(p, "\n"), "\n")
	var lines []string
	for _, l := range strings.Split(p, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, ">") {
			lines = append(lines, l)
		}
	}
	p = strings.Join(lines, "\n")
	var out []string
	from := 0
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	for _, m := range keepSplitRE.FindAllStringIndex(p, -1) {
		add(p[from:m[1]])
		from = m[1]
	}
	add(p[from:])
	return out
}

// keepKind는 문장의 종류. 후보가 아니면 "".
func keepKind(s string) string {
	if utf8.RuneCountInString(s) > keepMaxSentence || keepSecretRE.MatchString(s) {
		return ""
	}
	bare := strings.TrimRight(s, " .!。！~ㅋㅎ")
	switch {
	case keepQuestionRE.MatchString(bare):
		return ""
	case keepCorrectionRE.MatchString(bare) && !keepNotCorrRE.MatchString(bare):
		return keepCorrection
	case keepPreferenceRE.MatchString(bare):
		return keepPreference
	case keepDecisionRE.MatchString(bare) && !keepActionRE.MatchString(bare):
		return keepDecision
	}
	return ""
}

// keepWrapUp은 사용자가 세션을 마치려는 짧은 말인지.
func keepWrapUp(prompt string) bool {
	p := strings.TrimSpace(prompt)
	return utf8.RuneCountInString(p) <= 60 && !strings.ContainsAny(p, "?？") && keepWrapRE.MatchString(p)
}
