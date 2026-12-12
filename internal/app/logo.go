package app

import (
	"strings"

	"github.com/jeongmisnu/llmw/internal/term"
)

// logoLines는 메뉴 화면 위의 로고: 두 칸 책장 아이콘(ADR-0019 B안)과 llmw 글자. 터미널에서만 쓴다.
func logoLines(p term.Painter) []string {
	f := p.Dim // 책장 틀
	w := func(s string) string { return p.Bold(s) }
	a := p.Accent
	shelf := []string{
		f("╭─────────────╮"),
		f("│") + "  " + w("█") + " " + a("▄") + " " + w("█") + "      " + f("│"),
		f("│") + "  " + w("█") + " " + a("█") + " " + w("█") + "      " + f("│"),
		f("├─────────────┤"),
		f("│") + "   " + w("▄▄▄▄▄") + "   " + a("▄") + " " + f("│"),
		f("│") + "  " + w("▄▄▄▄▄▄▄") + "  " + a("█") + " " + f("│"),
		f("╰─────────────╯"),
	}
	word := []string{
		"",
		"██  ██",
		"██  ██  ██▀▀██▀▀██  ██  ██  ██",
		"██  ██  ██  ██  ██  ██  ██  ██",
		"▀▀  ▀▀  ▀▀  ▀▀  ▀▀  ▀▀▀▀▀▀▀▀▀▀",
		p.Dim(T("plans and decisions your AI remembers")),
		"",
	}
	out := make([]string, len(shelf))
	for i := range shelf {
		r := word[i]
		if i >= 1 && i <= 4 {
			r = p.Bold(r)
		}
		out[i] = " " + shelf[i] + "    " + r
	}
	return out
}

// logoFits는 큰 로고를 그릴 만큼 터미널이 큰지.
func logoFits(cols, rows int) bool { return cols >= 48 && (rows == 0 || rows >= 36) }

// rule은 화면 폭의 흐린 가로줄.
func rule(p term.Painter) string {
	return p.Dim(strings.Repeat("─", min(p.Width()-2, 60)))
}
