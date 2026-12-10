package app

// help: 사용자용 도움말 (llmw help, llmw <명령> --help).
// AI용 요약은 guide가 맡고, 여기서는 설명과 예를 넉넉히 둔다. AI 경로(guide, context, 오류 메시지)의 출력은 늘리지 않는다.

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
)

var (
	//go:embed help/overview.txt
	helpOverview string
	//go:embed help/commands.txt
	helpCommandsText string

	helpCommands = parseHelp(helpCommandsText)
)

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

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "llmw %s — %s", Version, helpOverview)
}

// printCommandHelp는 명령 하나의 도움말. 설명이 없으면 사용법 한 줄로 대신한다.
func printCommandHelp(w io.Writer, c *command) {
	if h, ok := helpCommands[c.name]; ok {
		fmt.Fprint(w, h)
		return
	}
	fmt.Fprintf(w, "사용법: llmw %s\n  %s\n", c.usage, c.summary)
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
func unknownCommand(w io.Writer, name string) {
	fmt.Fprintf(w, "오류: 모르는 명령 %q.", name)
	if s := suggest(name); s != "" {
		fmt.Fprintf(w, " 혹시 `llmw %s`?", s)
	}
	fmt.Fprintln(w, " 목록은 `llmw --help`")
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
