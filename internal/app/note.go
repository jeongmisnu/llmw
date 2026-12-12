package app

// note: 메모를 적듯 쉽게 위키에 초안을 남긴다. 제목 한 줄 + 본문 → 초안 문서 (기본 ADR proposed).
// AI가 자기 메모리 대신 위키에 쓰게 하려면 위키에 쓰는 일이 메모리만큼 쉬워야 한다.

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "note", usage: "note \"title\" [\"body\" | -] [--q | --log] [--summary line]",
		summary: "quick capture: a draft decision (or --q question, --log session note) from a title and body", v1: true, run: cmdNote})
}

func cmdNote(e *Env) int {
	fs := newFlags(e, "note")
	asQ := fs.Bool("q", false, "make an open question instead of a decision")
	asLog := fs.Bool("log", false, "make a session note instead of a decision")
	summary := fs.String("summary", "", "one-line summary (default: the title)")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) < 1 || len(args) > 2 || (*asQ && *asLog) {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("note").usage))
		return ExitUsage
	}
	kind := "adr"
	switch {
	case *asQ:
		kind = "q"
	case *asLog:
		kind = "log"
	}
	// 첫 인자에 줄바꿈이 있으면 첫 줄이 제목, 나머지가 본문.
	title, body, _ := strings.Cut(wiki.NormalizeNewlines(args[0]), "\n")
	title = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(title), "#"))
	if len(args) == 2 {
		b := args[1]
		if b == "-" {
			raw, err := io.ReadAll(os.Stdin)
			if err != nil {
				return e.fail(err)
			}
			b = string(raw)
		}
		body = strings.TrimSpace(strings.TrimSpace(body) + "\n\n" + wiki.NormalizeNewlines(b))
	}
	body = strings.TrimSpace(body)
	if title == "" {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("note").usage))
		return ExitUsage
	}
	if *summary == "" {
		*summary = title
	}
	newArgs := []string{kind, title, "--summary", *summary}
	if body != "" {
		r, _, err := e.open()
		if err != nil {
			return e.fail(err)
		}
		tmpl, err := wiki.Template(r.Root, kind)
		if err != nil {
			return e.fail(err)
		}
		_, tbody := wiki.ParseFrontMatter(tmpl)
		newArgs = append(newArgs, "--body", fillFirstSection(tbody, body))
	}
	e2 := *e
	e2.Args = newArgs
	code := cmdNew(&e2)
	if code == ExitOK {
		fmt.Fprintf(e.Out, T("  draft: fill the other sections later (llmw guide %s). Only the user confirms it (llmw set). Then llmw save\n"), kind)
	}
	return code
}

// fillFirstSection은 템플릿 본문의 첫 `## ` 섹션 내용을 text로 바꾸고 나머지 섹션은 그대로 둔다.
// 섹션이 없는 템플릿(log)은 text가 본문 전체다.
func fillFirstSection(tbody, text string) string {
	lines := strings.Split(strings.TrimLeft(tbody, "\n"), "\n")
	first := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "## ") {
			first = i
			break
		}
	}
	if first < 0 {
		return text + "\n"
	}
	next := len(lines)
	for i := first + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			next = i
			break
		}
	}
	out := append([]string{}, lines[:first+1]...)
	out = append(out, text, "")
	out = append(out, lines[next:]...)
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}
