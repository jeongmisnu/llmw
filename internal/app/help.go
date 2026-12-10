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
