package app

// 사용자가 터미널에서 보는 프로젝트 목록 (project list, init). SPEC-cli-output.
// 파이프로 읽으면(AI 도구) 루트 INDEX와 같은 한 줄 형식 그대로다.

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// printProjects는 프로젝트를 정렬된 두 줄 묶음으로 보여 준다.
// 첫 줄: [번호] 키 이름 상태 문서·질문 수, 둘째 줄: 흐린 설명 (터미널 폭에 맞게 자름).
func printProjects(w io.Writer, p term.Painter, ps []wiki.ProjectInfo, numbered bool) {
	if len(ps) == 0 {
		fmt.Fprintln(w, p.Dim(T("(no projects)")))
		return
	}
	keyW, titleW, statW, numW := 0, 0, 0, 0
	for _, x := range ps {
		keyW = max(keyW, term.Width(x.Key))
		titleW = max(titleW, term.Width(x.Title))
		statW = max(statW, term.Width(x.Status))
	}
	lead := ""
	if numbered {
		numW = len(strconv.Itoa(len(ps)))
		lead = strings.Repeat(" ", numW+3)
	}
	// 이름이 너무 길면 줄이 감기므로 남는 폭 안에서 자른다.
	counts := func(x wiki.ProjectInfo) string {
		return fmt.Sprintf(T("docs %d · open questions %d"), x.Docs, x.OpenQuestions)
	}
	cw := 0
	for _, x := range ps {
		cw = max(cw, term.Width(counts(x)))
	}
	room := p.Width() - len(lead) - keyW - statW - cw - 6
	titleW = max(min(titleW, room), min(titleW, 8))
	for i, x := range ps {
		var b strings.Builder
		if numbered {
			b.WriteString(" " + p.Bold(fmt.Sprintf("%*d", numW, i+1)) + ") ")
		}
		b.WriteString(term.Pad(p.Key(x.Key), keyW) + "  ")
		b.WriteString(term.Pad(p.Bold(term.Truncate(x.Title, titleW)), titleW) + "  ")
		b.WriteString(term.Pad(p.Status(x.Status), statW) + "  ")
		b.WriteString(p.Dim(counts(x)))
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
		if s := strings.TrimSpace(x.Summary); s != "" {
			ind := lead + strings.Repeat(" ", keyW+2)
			fmt.Fprintln(w, ind+p.Dim(term.Truncate(s, p.Width()-term.Width(ind)-1)))
		}
	}
}
