package wiki

// 작성 규칙 검사 (SPEC-llmw "작성 규칙"). 기계로 잴 수 있는 것만 경고한다:
// 섹션 누락·순서, 상대 시간어, 지시어, 모호한 말투, glossary의 쓰지 않는 말, 이유 없는 대안, HTML·이모지.
// 끝맺은 문서(ADR-0006)는 고치려면 허락이 필요하므로 strict일 때만 본다.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

// RulePrefix는 작성 규칙 경고의 머리. save를 멈추지 않는다.
const RulePrefix = "writing rule"

// 규칙이 찾는 낱말 목록. 위키 언어마다 다르다 (쉼표로 나눈 목록, content/<언어>/wiki.po).
const (
	relativeTimeWords = "the day before yesterday, yesterday, today, tomorrow, the day after tomorrow, recently, lately, these days, last week, this week, next week, last month, this month, next month, last year, this year, next year"
	deicticWords      = "the decision above, the above decision, as mentioned, as said before, as decided earlier, mentioned above, the decision below, the previous decision"
	vagueWords        = "if possible, ideally, preferably, where possible, probably, maybe, as appropriate"
)

var (
	fencedRE  = regexp.MustCompile("(?ms)^(```|~~~).*?^(```|~~~)[^\n]*$")
	codeRE    = regexp.MustCompile("`[^`\n]*`")
	quoteRE   = regexp.MustCompile(`"[^"\n]*"|“[^”\n]*”|'[^'\n]*'`)
	wikiRE    = regexp.MustCompile(`\[\[[^\]\n]*\]\]`)
	urlRE     = regexp.MustCompile(`https?://\S+`)
	htmlRE    = regexp.MustCompile(`</?[A-Za-z][A-Za-z0-9-]*(\s[^<>\n]*)?/?>`)
	commentRE = regexp.MustCompile(`<!--`)
	emojiRE   = regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}\x{1F000}-\x{1F2FF}]`)
)

// plainText는 규칙 검사에서 빼는 부분(코드, 인용, 링크, URL)을 공백으로 바꾼다. 줄 번호는 유지한다.
func plainText(body string) string {
	blank := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}
			return ' '
		}, s)
	}
	for _, re := range []*regexp.Regexp{fencedRE, codeRE, wikiRE, urlRE, quoteRE} {
		body = re.ReplaceAllStringFunc(body, blank)
	}
	return body
}

// kindOf는 폴더로 문서 종류를 정한다.
func kindOf(folder string) string {
	for k, v := range Kinds {
		if v.Folder == folder {
			return k
		}
	}
	return ""
}

// wildcardSection()은 템플릿에서 "아무 섹션이나 여러 개"를 뜻하는 자리다 (SPEC의 `## 내용`).
func wildcardSection() string { return C("Content") }

// sectionProblems는 템플릿 섹션과 비교한 문제들이다.
func sectionProblems(tmpl, have []string) []string {
	if len(tmpl) == 0 {
		return nil
	}
	var out []string
	wild := false
	known := map[string]bool{}
	for _, t := range tmpl {
		if t == wildcardSection() {
			wild = true
		}
		known[t] = true
	}
	pos := map[string]int{}
	for i, h := range have {
		if _, ok := pos[h]; !ok {
			pos[h] = i
		}
	}
	var missing []string
	for _, t := range tmpl {
		if t == wildcardSection() {
			continue
		}
		if _, ok := pos[t]; !ok {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		out = append(out, T("missing sections: ")+strings.Join(missing, ", "))
	}
	if !wild {
		var extra []string
		for _, h := range have {
			if !known[h] {
				extra = append(extra, h)
			}
		}
		if len(extra) > 0 {
			out = append(out, T("sections not in the template: ")+strings.Join(extra, ", "))
		}
	}
	last := -1
	for _, t := range tmpl {
		if p, ok := pos[t]; ok {
			if p < last {
				out = append(out, T("section order differs from the template"))
				break
			}
			last = p
		}
	}
	return out
}

// tableRows는 섹션 안 표의 데이터 줄(머리줄·구분줄 제외)을 칸으로 나눈다.
func tableRows(section string) (header []string, rows [][]string) {
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if header == nil {
			header = cells
			continue
		}
		if strings.Trim(strings.Join(cells, ""), "-: ") == "" {
			continue
		}
		rows = append(rows, cells)
	}
	return header, rows
}

// alternativeProblems는 이유 없는 버린 대안이다 (규칙 6).
func alternativeProblems(body string) []string {
	var out []string
	// ADR: `## 검토한 대안` 표의 둘째 칸
	if sec := Section(body, C("Alternatives considered")); sec != "" {
		_, rows := tableRows(sec)
		for _, r := range rows {
			if r[0] == "" && (len(r) < 2 || r[1] == "") {
				continue // 템플릿의 빈 줄
			}
			if len(r) < 2 || r[1] == "" || r[1] == "-" {
				out = append(out, T("alternative without a reason: ")+r[0])
			}
		}
	}
	// SPEC·PLAN: `## 하지 않기로 한 것` 목록 줄에 이유(`:`, `—`, `[[ID]]`)가 있어야 한다
	if sec := Section(body, C("Not doing")); sec != "" {
		for _, line := range strings.Split(sec, "\n") {
			t := strings.TrimSpace(line)
			if !strings.HasPrefix(t, "- ") || strings.TrimSpace(t[2:]) == "" {
				continue
			}
			if !strings.ContainsAny(t, ":—") && !strings.Contains(t, "[[") {
				out = append(out, T("alternative without a reason: ")+strings.TrimSpace(t[2:]))
			}
		}
	}
	return out
}

// LoadGlossary는 쓰지 않는 말 → 대신 쓸 용어.
func LoadGlossary(root string) map[string]string {
	out := map[string]string{}
	b, err := store.ReadFile(filepath.Join(root, "glossary.md"))
	if err != nil {
		return out
	}
	header, rows := tableRows(NormalizeNewlines(string(b)))
	col := -1
	for i, h := range header {
		if strings.Contains(h, C("not to use")) {
			col = i
		}
	}
	if col < 0 {
		return out
	}
	for _, r := range rows {
		if col >= len(r) || len(r) == 0 {
			continue
		}
		for _, bad := range strings.Split(r[col], ",") {
			if bad = strings.TrimSpace(bad); bad != "" && bad != "-" {
				out[bad] = r[0]
			}
		}
	}
	return out
}

// findWords는 text에서 words가 처음 나오는 줄 번호(1부터 + offset)를 찾는다.
func findWords(text string, words []string, offset ...int) map[string]int {
	off := 0
	if len(offset) > 0 {
		off = offset[0]
	}
	out := map[string]int{}
	for n, line := range strings.Split(text, "\n") {
		for _, w := range words {
			if _, seen := out[w]; !seen && containsWord(line, w) {
				out[w] = n + 1 + off
			}
		}
	}
	return out
}

var asciiWord = regexp.MustCompile(`^[A-Za-z][A-Za-z ']*$`)

// containsWord는 영어 같은 낱말이면 낱말 경계·대소문자 무시로, 그 밖(한국어 등)은 글자 그대로 찾는다.
func containsWord(line, w string) bool {
	if asciiWord.MatchString(w) {
		return regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\b`).MatchString(line)
	}
	return strings.Contains(line, w)
}

func wordList(found map[string]int, words []string) string {
	var parts []string
	for _, w := range words {
		if n, ok := found[w]; ok {
			parts = append(parts, fmt.Sprintf(T("%q(line %d)"), w, n))
		}
	}
	return strings.Join(parts, ", ")
}

// RuleWarnings는 작성 규칙 경고다. strict가 아니면 끝맺은 문서·보관 문서는 건너뛴다.
func (w *Wiki) RuleWarnings(strict bool) []string {
	glossary := LoadGlossary(w.Root)
	badWords := SortedKeys(glossary)
	tmplCache := map[string][]string{}
	var out []string
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			if d.Folder == "archive" || HiddenStatus[d.Status] {
				continue
			}
			if !strict && Finished[d.Status] {
				continue
			}
			text, err := w.ReadDoc(d)
			if err != nil {
				continue
			}
			_, body := ParseFrontMatter(text)
			off := strings.Count(text[:len(text)-len(body)], "\n") // 본문 줄 번호 → 파일 줄 번호
			var probs []string
			kind := kindOf(d.Folder)
			if kind != "" && kind != "log" {
				if _, ok := tmplCache[kind]; !ok {
					t, _ := Template(w.Root, kind)
					tmplCache[kind] = TemplateSections(t)
				}
				probs = append(probs, sectionProblems(tmplCache[kind], Headings(body))...)
			}
			plain := plainText(body)
			if f := findWords(plain, CList(relativeTimeWords), off); len(f) > 0 {
				probs = append(probs, T("relative time words ")+wordList(f, CList(relativeTimeWords))+T(" → use absolute dates"))
			}
			if f := findWords(plain, CList(deicticWords), off); len(f) > 0 {
				probs = append(probs, T("pointing words ")+wordList(f, CList(deicticWords))+" → [[ID]]")
			}
			if f := findWords(plain, CList(vagueWords), off); len(f) > 0 {
				probs = append(probs, T("vague wording ")+wordList(f, CList(vagueWords))+T(" → state it as do / do not / prefer"))
			}
			if f := findWords(plain, badWords, off); len(f) > 0 {
				var parts []string
				for _, b := range badWords {
					if n, ok := f[b]; ok {
						parts = append(parts, fmt.Sprintf(T("%q(line %d)→%s"), b, n, glossary[b]))
					}
				}
				probs = append(probs, T("words the glossary says not to use: ")+strings.Join(parts, ", "))
			}
			probs = append(probs, alternativeProblems(body)...)
			if htmlRE.MatchString(plain) || commentRE.MatchString(plain) {
				probs = append(probs, T("HTML tags (plain Markdown only)"))
			}
			if emojiRE.MatchString(plain) {
				probs = append(probs, T("emoji (plain Markdown only)"))
			}
			for _, p := range probs {
				out = append(out, fmt.Sprintf("%s: %s: %s", d.Path, T(RulePrefix), p))
			}
		}
	}
	return out
}
