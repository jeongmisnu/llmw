package app

// prompt: 사용자가 말할 때마다 llmw가 먼저 위키를 찾아, 관련이 강한 문서의 ID와 한 줄 요약을 2~3개만 건넨다
// (위키 SPEC-prompt-hook). AI가 찾아볼 생각을 안 해서, 위키에 기획이 있는데도 "그건 안 된다"고 답하는 일을 막는다.
// 관련이 약하면 아무것도 넣지 않는다 ("머지해줘" 같은 말에는 조용하다). 입력을 막지 않는다.

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "prompt", usage: "prompt <what the user said> | prompt --hook",
		summary: "the related documents the input hook hands the AI for what the user said (nothing when the link is weak)", v1: true, run: cmdPrompt})
}

// promptHook은 사용자 입력 훅. Claude Code·Codex는 UserPromptSubmit, Gemini CLI는 BeforeAgent.
var promptHook = hookKind{
	marker: "prompt --hook",
	name:   "llmw-prompt",
	event: func(t hookTarget) string {
		if t.agent == "gemini" {
			return "BeforeAgent"
		}
		return "UserPromptSubmit"
	},
	match: func(hookTarget) string { return "" },
	args:  func(hookTarget) string { return "prompt --hook" },
}

// promptMax는 건네는 문서 수.
const promptMax = 3

// promptSummaryMax는 한 줄 요약을 자를 글자 수 (룬).
const promptSummaryMax = 90

func cmdPrompt(e *Env) int {
	fs := newFlags(e, "prompt")
	hook := fs.Bool("hook", false, "input hook: reads the hook JSON on stdin; never fails")
	plugin := fs.Bool("plugin", false, "hook of the llmw plugin: stay quiet when the repository has its own llmw hooks")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	if *hook {
		promptHookRun(e, *plugin)
		return ExitOK
	}
	text := strings.Join(args, " ")
	if strings.TrimSpace(text) == "" {
		fmt.Fprintln(e.Err, T("usage: llmw prompt <what the user said>"))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	if msg := promptContext(w, r.Key, text); msg != "" {
		fmt.Fprintln(e.Out, msg)
	} else {
		fmt.Fprintln(e.Out, T("(nothing: no document is closely related, so the hook stays quiet)"))
	}
	return ExitOK
}

// promptInput은 입력 훅 stdin JSON 중 쓰는 부분 (세 도구 모두 prompt).
type promptInput struct {
	Event  string `json:"hook_event_name"`
	Cwd    string `json:"cwd"`
	Prompt string `json:"prompt"`
}

func promptHookRun(e *Env, plugin bool) {
	var in promptInput
	raw, _ := io.ReadAll(io.LimitReader(stdin, 1<<20))
	_ = json.Unmarshal(raw, &in)
	if in.Event == "" {
		in.Event = "UserPromptSubmit"
	}
	quiet := func() {
		if in.Event == "BeforeAgent" { // Gemini는 stdout이 JSON이어야 한다
			fmt.Fprintln(e.Out, "{}")
		}
	}
	if plugin && pluginHookSkip(e) {
		quiet()
		return
	}
	if len(promptTerms(in.Prompt)) == 0 { // 위키를 읽기 전에 거른다
		quiet()
		return
	}
	if in.Cwd != "" && e.Global.Cwd == "" {
		e.Global.Cwd = in.Cwd
	}
	r, w, err := e.open()
	if err != nil {
		quiet()
		return
	}
	msg := promptContext(w, r.Key, in.Prompt)
	if msg == "" {
		quiet()
		return
	}
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": in.Event, "additionalContext": msg}})
	fmt.Fprintln(e.Out, string(b))
}

// promptContext는 말에 관련이 강한 문서를 찾아 맥락 글로 만든다. 없으면 "".
func promptContext(w *wiki.Wiki, here, text string) string {
	hits := promptRelated(w, here, text)
	if len(hits) == 0 {
		return ""
	}
	lines := []string{C("llmw wiki documents related to this (check with `llmw show <ID>` before saying something is not planned or cannot be done):")}
	for _, h := range hits {
		d := h.Doc
		sum := d.Summary
		if sum == "" {
			sum = d.Title
		} else if d.Title != "" {
			sum = d.Title + " — " + sum
		}
		lines = append(lines, fmt.Sprintf("- %s [%s] %s", wiki.Ref(d, here), d.Status, cutRunes(sum, promptSummaryMax)))
	}
	return strings.Join(lines, "\n")
}

// promptRelated는 말에서 낱말을 뽑아 엔진의 Related로 찾는다 (최대 promptMax개).
func promptRelated(w *wiki.Wiki, here, text string) []engine.RelatedHit {
	terms := promptTerms(text)
	if len(terms) == 0 {
		return nil
	}
	q := engine.Query{Terms: terms, Scopes: findScopes(w, here, false)}
	if !dictOff() {
		q.Synonyms = dict.Synonyms(scopeDicts(w, q.Scopes, here)...)
		q.Terms = dict.MergePhrases(q.Terms, q.Synonyms)
	}
	hits := searchEngine().Related(w, q)
	if len(hits) > promptMax {
		hits = hits[:promptMax]
	}
	return hits
}

func cutRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n])) + "…"
}

// promptWordRE는 말을 낱말로 나눈다. 문서 ID(ADR-0003, talk:SPEC-x)와 항목 ID(fruit.apple)는 한 낱말로 둔다.
var promptWordRE = regexp.MustCompile(`(?:[\p{L}\p{N}_]+:)?[\p{L}\p{N}_]+(?:[.\-][\p{L}\p{N}_]+)*`)

// promptTerms는 사용자 말에서 찾을 낱말을 뽑는다: 소문자로, 조사·어미를 떼고, 흔한 말과 짧은 말을 뺀다.
func promptTerms(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, raw := range promptWordRE.FindAllString(strings.ToLower(text), -1) {
		t := stripKoreanEnding(raw)
		if promptStop[t] || promptStop[raw] || tooShort(t) {
			continue
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

// tooShort: 한글은 한 글자, 영문·숫자는 두 글자까지는 무엇에나 맞아 뺀다.
func tooShort(t string) bool {
	n := utf8.RuneCountInString(t)
	if n == 0 {
		return true
	}
	for _, r := range t {
		if unicode.Is(unicode.Hangul, r) {
			return n < 2
		}
	}
	return n < 3
}

// koreanEndings는 낱말 끝에서 떼는 조사·어미 (긴 것 먼저). 떼고 남은 말이 두 글자 이상일 때만 뗀다.
var koreanEndings = []string{
	"해주세요", "해줄래", "해줘요", "할까요", "합니다", "했는데", "하려면", "되나요", "되는지", "됐는데",
	"에서는", "에서도", "으로는", "에게서", "이라고", "이라는",
	"해줘", "해봐", "하자", "할까", "해요", "했어", "하면", "하는", "한다", "하고", "해서", "되면", "되나", "되는", "됐어", "돼요",
	"에서", "에게", "한테", "으로", "까지", "부터", "처럼", "보다", "이랑", "라고", "라는", "인데", "이야", "이면",
	"은", "는", "이", "가", "을", "를", "에", "의", "도", "만", "로", "와", "과", "랑", "요", "해", "돼",
}

func stripKoreanEnding(t string) string {
	for _, end := range koreanEndings {
		if base, ok := strings.CutSuffix(t, end); ok && utf8.RuneCountInString(base) >= 2 {
			return base
		}
	}
	return t
}

// promptStop은 무엇을 묻든 나오는 말 (대화·요청 말투)과 작업 지시 말("머지해줘", "테스트 돌려 봐").
// 관련을 말해 주지 못해 뺀다. 작업 지시 말도 다른 낱말과 함께면 그 낱말로 찾는다.
var promptStop = map[string]bool{}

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
		promptStop[w] = true
	}
}
