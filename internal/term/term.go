// Package term decides whether output goes to a user's terminal and, if so, adds color
// and fits text to the terminal width (SPEC-cli-output).
// Output that is piped or redirected, which is how AI tools read llmw, stays plain.
package term

import (
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Painter colors text for one writer. The zero value writes plain text.
type Painter struct {
	color bool
	tty   bool
	width int
}

// Getenv is replaced in tests.
var Getenv = os.Getenv

// For returns the painter for w. noColor is the --no-color option.
//   - color only when w is a terminal (or CLICOLOR_FORCE is set), and never with
//     --no-color, a non-empty NO_COLOR (no-color.org) or TERM=dumb
//   - on Windows, color only when the console accepts VT sequences
func For(w io.Writer, noColor bool) Painter {
	p := Painter{width: 80}
	f, ok := w.(*os.File)
	if ok {
		if cols, isTerm := terminal(f); isTerm {
			p.tty = true
			if cols > 0 {
				p.width = cols
			}
		}
	}
	if !p.tty {
		if n, err := strconv.Atoi(Getenv("COLUMNS")); err == nil && n > 0 {
			p.width = n
		}
	}
	switch {
	case noColor, Getenv("NO_COLOR") != "", Getenv("TERM") == "dumb":
	case forced():
		p.color = true
		if ok {
			enableVT(f)
		}
	case p.tty:
		p.color = enableVT(f)
	}
	return p
}

func forced() bool {
	v := Getenv("CLICOLOR_FORCE")
	return v != "" && v != "0"
}

// Terminal returns a painter for a terminal of the given width, for tests.
func Terminal(width int, color bool) Painter { return Painter{color: color, tty: true, width: width} }

// Color reports whether the painter adds color.
func (p Painter) Color() bool { return p.color }

// Rich reports whether the output is for a user at a terminal: color is on, or the writer is a terminal.
// Plain pipes and files get the old layout that AI tools and scripts read.
func (p Painter) Rich() bool { return p.color || p.tty }

// Width is the terminal width in columns (80 when unknown).
func (p Painter) Width() int { return p.width }

func (p Painter) wrap(code, s string) string {
	if !p.color || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p Painter) Bold(s string) string   { return p.wrap("1", s) }
func (p Painter) Dim(s string) string    { return p.wrap("2", s) }
func (p Painter) Red(s string) string    { return p.wrap("1;31", s) }
func (p Painter) Green(s string) string  { return p.wrap("32", s) }
func (p Painter) Yellow(s string) string { return p.wrap("33", s) }
func (p Painter) Cyan(s string) string   { return p.wrap("36", s) }
func (p Painter) Key(s string) string    { return p.wrap("1;36", s) }

// Accent is the orange of the llmw icon (24-bit where the terminal says it can, else the 256-color palette).
func (p Painter) Accent(s string) string {
	if c := Getenv("COLORTERM"); c == "truecolor" || c == "24bit" {
		return p.wrap("38;2;222;104;60", s)
	}
	return p.wrap("38;5;209", s)
}

// Reverse swaps foreground and background (the selected menu row).
func (p Painter) Reverse(s string) string { return p.wrap("7", s) }

// Status colors a document or project status: active and confirmed green, finished and
// archived states dim, the rest (draft, paused, ...) yellow.
func (p Painter) Status(s string) string {
	switch s {
	case "active", "confirmed", "done", "answered":
		return p.Green(s)
	case "archived", "deprecated", "superseded", "?":
		return p.Dim(s)
	}
	return p.Yellow(s)
}

// Label colors the part of a message before the first ": " (an "error:" prefix).
func (p Painter) Label(msg string, color func(string) string) string {
	if i := strings.Index(msg, ": "); i > 0 && i < 24 {
		return color(msg[:i+1]) + msg[i+1:]
	}
	return msg
}

// Width of s in terminal columns: wide East Asian characters count two, combining marks zero.
// Escape sequences are not counted.
func Width(s string) int {
	n := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if j := strings.IndexByte(s[i:], 'm'); j > 0 {
				i += j + 1
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n += runeWidth(r)
	}
	return n
}

func runeWidth(r rune) int {
	switch {
	case r == 0, unicode.Is(unicode.Mn, r), unicode.Is(unicode.Me, r), unicode.Is(unicode.Cf, r):
		return 0
	case r < 0x1100:
		return 1
	case r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0x303E, // CJK radicals, punctuation
		r >= 0x3041 && r <= 0x33FF, // kana, CJK symbols
		r >= 0x3400 && r <= 0x4DBF, // CJK ext A
		r >= 0x4E00 && r <= 0x9FFF, // CJK
		r >= 0xA960 && r <= 0xA97F, // Hangul Jamo ext A
		r >= 0xAC00 && r <= 0xD7A3, // Hangul syllables
		r >= 0xF900 && r <= 0xFAFF, // CJK compatibility
		r >= 0xFE30 && r <= 0xFE4F,
		r >= 0xFF00 && r <= 0xFF60, // fullwidth forms
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F, // emoji
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x20000 && r <= 0x3FFFD:
		return 2
	}
	return 1
}

// Truncate cuts plain text s to at most max columns, ending with "…" when cut.
func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if Width(s) <= max {
		return s
	}
	n := 0
	for i, r := range s {
		w := runeWidth(r)
		if n+w > max-1 {
			return strings.TrimRight(s[:i], " ") + "…"
		}
		n += w
	}
	return s
}

// Pad adds spaces after s up to n columns.
func Pad(s string, n int) string {
	if w := Width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}
