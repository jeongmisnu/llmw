package viewer

import (
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 위키 문서는 평문 마크다운만 쓴다 (SPEC-llmw 작성 규칙 10). 그래서 표준 라이브러리만으로
// 제목·문단·목록·표·코드·인용·구분선과 인라인 강조·코드·링크·[[ID]]만 처리한다.
// 원문의 HTML은 그대로 글자로 보인다 (모두 이스케이프).

// Linker는 [[ID]]와 상대 링크를 뷰어 주소로 바꾼다.
type Linker interface {
	// WikiLink는 `ID` 또는 `키:ID`의 주소와 제목. 없으면 ok=false.
	WikiLink(target string) (href, title string, ok bool)
	// RelLink는 문서 기준 상대 경로의 주소. 바꿀 수 없으면 빈 문자열.
	RelLink(target string) string
	// Image는 문서 기준 이미지 경로의 주소. 바깥 주소면 remote, 위키에 없거나 쓸 수 없으면 ok=false.
	Image(target string) (src string, remote, ok bool)
}

// Heading은 목차용 제목.
type Heading struct {
	Level int
	Text  string
	ID    string
}

type renderer struct {
	link     Linker
	headings []Heading
	ids      map[string]int
}

// Render는 마크다운을 HTML로 바꾸고 목차를 돌려준다.
func Render(src string, link Linker) (string, []Heading) {
	r := &renderer{link: link, ids: map[string]int{}}
	src = strings.ReplaceAll(src, "\t", "    ")
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var b strings.Builder
	r.blocks(&b, lines, false)
	return b.String(), r.headings
}

var (
	headingRE = regexp.MustCompile(`^ {0,3}(#{1,6})\s+(.*?)\s*#*\s*$`)
	hrRE      = regexp.MustCompile(`^ {0,3}([-*_])(\s*[-*_]){2,}\s*$`)
	fenceRE   = regexp.MustCompile("^( {0,3})(```+|~~~+)\\s*([^`\\s]*)")
	listRE    = regexp.MustCompile(`^( *)([-*+]|\d{1,9}[.)])( +|$)(.*)$`)
	tableSep  = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
	quoteRE   = regexp.MustCompile(`^ {0,3}> ?(.*)$`)
	taskRE    = regexp.MustCompile(`^\[([ xX])\]\s+`)
)

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func indentOf(s string) int { return len(s) - len(strings.TrimLeft(s, " ")) }

// startsBlock는 문단을 끊는 줄인지.
func startsBlock(line string) bool {
	return headingRE.MatchString(line) || hrRE.MatchString(line) || fenceRE.MatchString(line) ||
		quoteRE.MatchString(line) || listRE.MatchString(line)
}

func (r *renderer) blocks(b *strings.Builder, lines []string, tight bool) {
	for i := 0; i < len(lines); {
		line := lines[i]
		switch {
		case blank(line):
			i++
		case fenceRE.MatchString(line):
			m := fenceRE.FindStringSubmatch(line)
			fence, lang := m[2], m[3]
			var code []string
			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimLeft(lines[i], " "), fence) {
				code = append(code, lines[i])
				i++
			}
			i++ // 닫는 펜스
			class := ""
			if lang != "" {
				class = fmt.Sprintf(` class="lang-%s"`, html.EscapeString(lang))
			}
			fmt.Fprintf(b, "<pre><code%s>%s</code></pre>\n", class, html.EscapeString(strings.Join(code, "\n")))
		case headingRE.MatchString(line):
			m := headingRE.FindStringSubmatch(line)
			level, text := len(m[1]), m[2]
			text, item := wiki.SplitItemID(text) // 숨김 항목 ID {#i3}는 보여 주지 않고 앵커로 쓴다 (ADR-0031)
			id := r.anchor(text)
			if item != "" {
				id = item
			}
			r.headings = append(r.headings, Heading{Level: level, Text: plain(text), ID: id})
			fmt.Fprintf(b, "<h%d id=\"%s\">%s</h%d>\n", level, id, r.inline(text), level)
			i++
		case hrRE.MatchString(line):
			b.WriteString("<hr>\n")
			i++
		case quoteRE.MatchString(line):
			var inner []string
			for i < len(lines) && !blank(lines[i]) {
				if m := quoteRE.FindStringSubmatch(lines[i]); m != nil {
					inner = append(inner, m[1])
				} else {
					inner = append(inner, lines[i]) // 게으른 이어짐
				}
				i++
			}
			b.WriteString("<blockquote>\n")
			r.blocks(b, inner, false)
			b.WriteString("</blockquote>\n")
		case strings.Contains(line, "|") && i+1 < len(lines) && tableSep.MatchString(lines[i+1]) && strings.Contains(lines[i+1], "-"):
			i = r.table(b, lines, i)
		case listRE.MatchString(line):
			i = r.list(b, lines, i)
		default:
			var para []string
			for i < len(lines) && !blank(lines[i]) && (len(para) == 0 || !startsBlock(lines[i])) {
				para = append(para, strings.TrimSpace(lines[i]))
				i++
			}
			text := r.inline(strings.Join(para, "\n"))
			if tight {
				b.WriteString(text + "\n")
			} else {
				b.WriteString("<p>" + text + "</p>\n")
			}
		}
	}
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	// `\|`는 칸 나눔이 아니다.
	var cells []string
	var cur strings.Builder
	inCode := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case c == '`':
			inCode = !inCode
			cur.WriteByte(c)
		case c == '|' && !inCode:
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

func (r *renderer) table(b *strings.Builder, lines []string, i int) int {
	head := splitRow(lines[i])
	var aligns []string
	for _, c := range splitRow(lines[i+1]) {
		switch {
		case strings.HasPrefix(c, ":") && strings.HasSuffix(c, ":"):
			aligns = append(aligns, "center")
		case strings.HasSuffix(c, ":"):
			aligns = append(aligns, "right")
		default:
			aligns = append(aligns, "")
		}
	}
	cell := func(tag string, n int, text string) {
		style := ""
		if n < len(aligns) && aligns[n] != "" {
			style = fmt.Sprintf(` class="a-%s"`, aligns[n])
		}
		fmt.Fprintf(b, "<%s%s>%s</%s>", tag, style, r.inline(text), tag)
	}
	b.WriteString("<div class=\"table\"><table>\n<thead><tr>")
	for n, c := range head {
		cell("th", n, c)
	}
	b.WriteString("</tr></thead>\n<tbody>\n")
	i += 2
	for i < len(lines) && !blank(lines[i]) && strings.Contains(lines[i], "|") {
		b.WriteString("<tr>")
		row := splitRow(lines[i])
		for n := range head {
			text := ""
			if n < len(row) {
				text = row[n]
			}
			cell("td", n, text)
		}
		b.WriteString("</tr>\n")
		i++
	}
	b.WriteString("</tbody></table></div>\n")
	return i
}

// list는 같은 들여쓰기의 목록 하나를 그린다. 항목 안의 더 깊은 줄은 재귀로 그린다.
func (r *renderer) list(b *strings.Builder, lines []string, i int) int {
	first := listRE.FindStringSubmatch(lines[i])
	base := len(first[1])
	ordered := first[2][0] >= '0' && first[2][0] <= '9'
	tag := "ul"
	if ordered {
		tag = "ol"
		start := strings.TrimRight(first[2], ".)")
		if start != "1" {
			fmt.Fprintf(b, "<ol start=\"%s\">\n", start)
		} else {
			b.WriteString("<ol>\n")
		}
	} else {
		b.WriteString("<ul>\n")
	}
	type item struct {
		lines []string
		loose bool
	}
	var items []item
	tight := true
	for i < len(lines) {
		m := listRE.FindStringSubmatch(lines[i])
		if m == nil || len(m[1]) != base || (m[2][0] >= '0' && m[2][0] <= '9') != ordered {
			break
		}
		content := len(m[1]) + len(m[2]) + len(m[3])
		if m[3] == "" {
			content++
		}
		it := item{lines: []string{m[4]}}
		i++
	body:
		for i < len(lines) {
			l := lines[i]
			if blank(l) {
				// 빈 줄 뒤에 들여쓴 줄이 이어지면 같은 항목.
				j := i
				for j < len(lines) && blank(lines[j]) {
					j++
				}
				if j < len(lines) && indentOf(lines[j]) >= content {
					it.lines = append(it.lines, "")
					it.loose = true
					i = j
					continue
				}
				if j < len(lines) {
					if m2 := listRE.FindStringSubmatch(lines[j]); m2 != nil && len(m2[1]) == base && (m2[2][0] >= '0' && m2[2][0] <= '9') == ordered {
						tight = false
					}
				}
				i = j
				break body
			}
			if indentOf(l) >= content {
				it.lines = append(it.lines, l[min(content, indentOf(l)):])
			} else if listRE.MatchString(l) || startsBlock(l) {
				if indentOf(l) > base {
					it.lines = append(it.lines, strings.TrimLeft(l, " "))
				} else {
					break body
				}
			} else {
				it.lines = append(it.lines, strings.TrimSpace(l)) // 게으른 이어짐
			}
			i++
		}
		items = append(items, it)
		if i < len(lines) && blank(lines[i]) {
			break
		}
	}
	for _, it := range items {
		b.WriteString("<li>")
		if m := taskRE.FindStringSubmatch(it.lines[0]); m != nil && !ordered {
			checked := ""
			if m[1] != " " {
				checked = " checked"
			}
			fmt.Fprintf(b, `<input type="checkbox" disabled%s> `, checked)
			it.lines[0] = it.lines[0][len(m[0]):]
		}
		r.blocks(b, it.lines, tight && !it.loose)
		b.WriteString("</li>\n")
	}
	fmt.Fprintf(b, "</%s>\n", tag)
	return i
}

// anchor는 제목의 문서 안 앵커. 한글은 그대로 둔다.
func (r *renderer) anchor(text string) string {
	var sb strings.Builder
	for _, c := range strings.ToLower(plain(text)) {
		switch {
		case c == ' ' || c == '-':
			sb.WriteRune('-')
		case c == '_' || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c > 127:
			sb.WriteRune(c)
		}
	}
	id := sb.String()
	if id == "" {
		id = "section"
	}
	r.ids[id]++
	if n := r.ids[id]; n > 1 {
		id = fmt.Sprintf("%s-%d", id, n-1)
	}
	return html.EscapeString(id)
}

var plainRE = regexp.MustCompile("[*_`]|\\[\\[|\\]\\]")

// plain은 목차에 쓸 글자 (강조 기호를 뺀다).
func plain(text string) string { return plainRE.ReplaceAllString(text, "") }

var (
	codeSpanRE = regexp.MustCompile("(`+)(.+?)(`+)")
	wikiRE     = regexp.MustCompile(`\[\[((?:[\p{L}\p{N}_-]+:)?[A-Za-z]+-[\p{L}\p{N}_-]+)\]\]`)
	imageRE    = regexp.MustCompile(`!\[([^\[\]\n]*)\]\(([^()\s]+)(?:\s+"[^"]*")?\)`)
	mdLinkRE   = regexp.MustCompile(`\[([^\[\]]+)\]\(([^()\s]+)(?:\s+"[^"]*")?\)`)
	autoRE     = regexp.MustCompile(`https?://[^\s<>"')\]]+`)
	boldRE     = regexp.MustCompile(`\*\*([^*\n]+?)\*\*|__([^_\n]+?)__`)
	italicRE   = regexp.MustCompile(`(^|[^\p{L}\p{N}*])\*([^*\s][^*\n]*?)\*|(^|[^\p{L}\p{N}_])_([^_\s][^_\n]*?)_([^\p{L}\p{N}_]|$)`)
	strikeRE   = regexp.MustCompile(`~~([^~\n]+)~~`)
)

// inline은 한 블록의 글자를 HTML로. 코드·링크를 먼저 자리표시자로 빼서 강조 처리와 섞이지 않게 한다.
func (r *renderer) inline(src string) string {
	var slots []string
	hold := func(h string) string {
		slots = append(slots, h)
		return fmt.Sprintf("\x00%d\x00", len(slots)-1)
	}
	src = codeSpanRE.ReplaceAllStringFunc(src, func(m string) string {
		p := codeSpanRE.FindStringSubmatch(m)
		if len(p[1]) != len(p[3]) {
			return m
		}
		return hold("<code>" + html.EscapeString(strings.TrimSpace(p[2])) + "</code>")
	})
	src = wikiRE.ReplaceAllStringFunc(src, func(m string) string {
		target := m[2 : len(m)-2]
		if href, title, ok := r.link.WikiLink(target); ok {
			return hold(fmt.Sprintf(`<a class="wl" href="%s" title="%s">%s</a>`,
				html.EscapeString(href), html.EscapeString(title), html.EscapeString(target)))
		}
		return hold(fmt.Sprintf(`<span class="wl broken" title="%s">%s</span>`, html.EscapeString(T("missing document")), html.EscapeString(target)))
	})
	src = imageRE.ReplaceAllStringFunc(src, func(m string) string {
		p := imageRE.FindStringSubmatch(m)
		alt, target := strings.TrimSpace(p[1]), p[2]
		src, remote, ok := r.link.Image(target)
		label := alt
		if label == "" {
			label = target
		}
		switch {
		case remote: // 바깥 이미지는 불러오지 않고 링크로만 (CSP img-src 'self')
			return hold(fmt.Sprintf(`<a class="img-out" href="%s" target="_blank" rel="noopener noreferrer" title="%s">%s</a>`,
				html.EscapeString(target), html.EscapeString(T("outside image, not loaded")), html.EscapeString(label)))
		case !ok:
			return hold(fmt.Sprintf(`<span class="img-missing" title="%s">%s <code>%s</code></span>`,
				html.EscapeString(T("missing image")), html.EscapeString(alt), html.EscapeString(target)))
		}
		e := html.EscapeString(src)
		return hold(fmt.Sprintf(`<a class="img" href="%s" target="_blank"><img src="%s" alt="%s" loading="lazy"></a>`, e, e, html.EscapeString(alt)))
	})
	src = mdLinkRE.ReplaceAllStringFunc(src, func(m string) string {
		p := mdLinkRE.FindStringSubmatch(m)
		text, target := p[1], p[2]
		href, ext := r.href(target)
		if href == "" {
			return hold(html.EscapeString(text))
		}
		attr := ""
		if ext {
			attr = ` target="_blank" rel="noopener noreferrer"`
		}
		return hold(fmt.Sprintf(`<a href="%s"%s>%s</a>`, html.EscapeString(href), attr, r.emph(html.EscapeString(text))))
	})
	src = autoRE.ReplaceAllStringFunc(src, func(m string) string {
		trail := ""
		for strings.HasSuffix(m, ".") || strings.HasSuffix(m, ",") {
			trail = m[len(m)-1:] + trail
			m = m[:len(m)-1]
		}
		e := html.EscapeString(m)
		return hold(fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer">%s</a>`, e, e)) + trail
	})
	out := r.emph(html.EscapeString(src))
	for n := len(slots) - 1; n >= 0; n-- {
		out = strings.ReplaceAll(out, fmt.Sprintf("\x00%d\x00", n), slots[n])
	}
	return out
}

func (r *renderer) emph(s string) string {
	s = boldRE.ReplaceAllStringFunc(s, func(m string) string {
		p := boldRE.FindStringSubmatch(m)
		return "<strong>" + p[1] + p[2] + "</strong>"
	})
	s = strikeRE.ReplaceAllString(s, "<del>$1</del>")
	s = italicRE.ReplaceAllStringFunc(s, func(m string) string {
		p := italicRE.FindStringSubmatch(m)
		if p[2] != "" {
			return p[1] + "<em>" + p[2] + "</em>"
		}
		return p[3] + "<em>" + p[4] + "</em>" + p[5]
	})
	return s
}

// href는 링크 대상을 뷰어 주소로. 바깥 주소는 http(s)만 허용한다.
func (r *renderer) href(target string) (string, bool) {
	low := strings.ToLower(target)
	switch {
	case strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://"):
		return target, true
	case strings.HasPrefix(target, "#"):
		return target, false
	case strings.Contains(low, ":"):
		return "", false // javascript:, file: 등
	}
	return r.link.RelLink(target), false
}
