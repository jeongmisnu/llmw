package app

// help: 사용자용 도움말 (llmw help, llmw <명령> --help).
// AI용 요약은 guide가 맡고, 여기서는 설명과 예를 넉넉히 둔다. AI 경로(guide, context, 오류 메시지)의 출력은 늘리지 않는다.

import (
	"embed"
	_ "embed"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/term"
)

//go:embed help
var helpFS embed.FS

// helpText는 언어별 도움말 (help/<언어>/overview.txt, commands.txt). 없는 언어·항목은 영어로.
type helpText struct {
	overview string
	commands map[string]string
}

var helpByLang = loadHelp()

func loadHelp() map[string]helpText {
	out := map[string]helpText{}
	dirs, _ := helpFS.ReadDir("help")
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		ov, _ := helpFS.ReadFile("help/" + d.Name() + "/overview.txt")
		cm, _ := helpFS.ReadFile("help/" + d.Name() + "/commands.txt")
		out[d.Name()] = helpText{overview: string(ov), commands: parseHelp(string(cm))}
	}
	return out
}

func helpOverview() string {
	if h := helpByLang[i18n.Lang()]; h.overview != "" {
		return h.overview
	}
	return helpByLang[i18n.Default].overview
}

// helpTopics는 명령이 아닌 도움말 항목.
var helpTopics = map[string]bool{"lang": true, "hooks": true}

// helpTopic은 명령이나 주제(lang 등) 하나의 도움말.
func helpTopic(name string) (string, bool) {
	if h, ok := helpByLang[i18n.Lang()].commands[name]; ok {
		return h, true
	}
	h, ok := helpByLang[i18n.Default].commands[name]
	return h, ok
}

// parseHelp는 "== 이름" 줄로 나눈 명령별 도움말을 읽는다.
func parseHelp(text string) map[string]string {
	m := map[string]string{}
	name := ""
	var b strings.Builder
	flush := func() {
		if name != "" {
			m[name] = strings.TrimSpace(b.String()) + "\n"
		}
		b.Reset()
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		if n, ok := strings.CutPrefix(line, "== "); ok {
			flush()
			name = strings.TrimSpace(n)
			continue
		}
		b.WriteString(line)
	}
	flush()
	return m
}

func printHelp(w io.Writer, noColor bool) {
	fmt.Fprint(w, paintHelp(term.For(w, noColor), fmt.Sprintf("llmw %s — %s", Version, helpOverview()), true))
}

// helpItem은 도움말의 들여쓴 줄 앞머리 (명령 이름, 옵션, 예시 명령): 두 칸 이상 띄기 전까지.
var helpItem = regexp.MustCompile(`^(  )(\S+(?: \S+)*?)(  +|$)`)

// paintHelp는 터미널일 때만 도움말에 색을 입힌다: 첫 줄과 묶음 제목은 굵게, 명령·옵션·예시는 청록.
// 파이프로 읽으면 글자 그대로다.
func paintHelp(p term.Painter, text string, overview bool) string {
	if !p.Color() {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		next := ""
		if i+1 < len(lines) {
			next = lines[i+1]
		}
		switch {
		case i == 0:
			if a, b, ok := strings.Cut(l, " — "); ok {
				lines[i] = p.Bold(a) + p.Dim(" — ") + b
			} else {
				lines[i] = p.Bold(l)
			}
		case l != "" && !strings.HasPrefix(l, " ") && (strings.HasSuffix(l, ":") || strings.HasPrefix(next, "  ")):
			if a, b, ok := strings.Cut(l, ": "); ok && !strings.HasSuffix(l, ":") {
				lines[i] = p.Bold(a+":") + " " + b // Usage: llmw ...
			} else {
				lines[i] = p.Bold(l)
			}
		default:
			m := helpItem.FindStringSubmatchIndex(l)
			if m == nil {
				continue
			}
			item := l[m[4]:m[5]]
			first, _, _ := strings.Cut(item, " ")
			if strings.HasPrefix(item, "-") || first == "llmw" || (overview && lookup(first) != nil) || (overview && helpTopics[first]) {
				lines[i] = l[:m[4]] + p.Cyan(item) + l[m[5]:]
			}
		}
	}
	return strings.Join(lines, "\n")
}

// printCommandHelp는 명령 하나의 도움말. 설명이 없으면 사용법 한 줄로 대신한다.
func printCommandHelp(w io.Writer, c *command, noColor bool) {
	if h, ok := helpTopic(c.name); ok {
		fmt.Fprint(w, paintHelp(term.For(w, noColor), h, false))
		return
	}
	fmt.Fprintf(w, T("usage: llmw %s\n  %s\n"), T(c.usage), T(c.summary))
}

// wantsHelp는 명령 인자에 -h나 --help가 있는지 본다 ("--" 뒤는 값이라 보지 않는다).
func wantsHelp(args []string) bool {
	for _, a := range args {
		switch a {
		case "--":
			return false
		case "-h", "--help", "-help":
			return true
		}
	}
	return false
}

func isHelpArg(a string) bool { return a == "-h" || a == "--help" || a == "-help" }

// unknownCommand는 모르는 명령 오류. 비슷한 명령이 있으면 함께 알려 준다.
func unknownCommand(w io.Writer, name string, noColor bool) {
	p := term.For(w, noColor)
	fmt.Fprint(w, p.Label(fmt.Sprintf(T("error: unknown command %q."), name), p.Red))
	if s := suggest(name); s != "" {
		fmt.Fprintf(w, T(" Did you mean `llmw %s`?"), s)
	}
	fmt.Fprintln(w, T(" See `llmw --help` for the list"))
}

// suggest는 편집 거리 2 이하로 가장 가까운 명령 이름.
func suggest(name string) string {
	best, bestD := "", 3
	for _, c := range commands {
		if d := editDistance(name, c.name); d < bestD {
			best, bestD = c.name, d
		}
	}
	return best
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
