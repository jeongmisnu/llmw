package wiki

import (
	"regexp"
	"strconv"
	"strings"
)

// 문서 안 항목 (위키 SPEC-item-status, ADR-0031).
//
// 항목은 마크다운 제목(# ~ ######) 하나다. 코드 블록 안의 # 줄은 제목이 아니다.
// 항목의 글 범위는 제목 줄부터 같거나 높은 단계의 다음 제목 바로 앞까지로, 하위 제목을 포함한다.
// 상태를 다는 제목에는 llmw가 제목 끝에 숨김 항목 ID를 붙인다: "## 비밀번호 {#i3}". 주소는 SPEC-login#i3.
// 상태는 문서가 아니라 범위 사전(.llmw/dict.json)에 ID별로 둔다.

// Heading은 문서 안 제목 하나 (= 항목 하나).
type Heading struct {
	Level  int    // 1~6
	Title  string // 숨김 ID를 뺀 제목
	ID     string // 숨김 항목 ID (i3). 없으면 ""
	Line   int    // 제목 줄 번호, 파일 기준 1부터 (머리말 포함)
	End    int    // 글 범위의 마지막 줄 번호 (하위 제목 포함)
	Parent int    // 바로 윗 제목의 Headings 안 자리. 없으면 -1
}

var (
	headingLineRE = regexp.MustCompile(`^ {0,3}(#{1,6})[ \t]+(.*?)[ \t]*$`)
	itemIDRE      = regexp.MustCompile(`[ \t]*\{#(i[0-9]+)\}[ \t]*$`)
	fenceLineRE   = regexp.MustCompile("^ {0,3}(```+|~~~+)")
)

// ItemStates는 항목 기획 상태 (SPEC-item-status "두 축").
var ItemStates = map[string]bool{"proposed": true, "confirmed": true, "superseded": true, "deprecated": true}

// FinishedItem은 끝맺은 항목 상태 (바꾸려면 사용자 허락이 있어야 함).
var FinishedItem = map[string]bool{"confirmed": true, "superseded": true, "deprecated": true}

// DocDefaultState는 사전에 상태가 없는 항목의 기본 상태 (ADR-0035): 문서 status에서 온다.
func DocDefaultState(status string) string {
	switch status {
	case "confirmed", "done", "answered":
		return "confirmed"
	case "superseded":
		return "superseded"
	case "deprecated":
		return "deprecated"
	}
	return "proposed"
}

// SplitItemID는 제목 글에서 끝의 숨김 ID를 떼어 낸다 ("비밀번호 {#i3}" → "비밀번호", "i3").
func SplitItemID(title string) (string, string) {
	if m := itemIDRE.FindStringSubmatchIndex(title); m != nil {
		return strings.TrimSpace(title[:m[0]]), title[m[2]:m[3]]
	}
	return strings.TrimSpace(title), ""
}

// StripItemID는 제목 글에서 숨김 ID만 뺀 것 (보여 주기용).
func StripItemID(title string) string {
	t, _ := SplitItemID(title)
	return t
}

// DocHeadings는 문서 전체 글(머리말 포함)의 제목 목록. 머리말 안과 코드 블록 안은 건너뛴다.
func DocHeadings(text string) []Heading {
	lines := strings.Split(NormalizeNewlines(text), "\n")
	start := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				start = i + 1
				break
			}
		}
	}
	var hs []Heading
	fence := ""
	for i := start; i < len(lines); i++ {
		l := lines[i]
		if m := fenceLineRE.FindStringSubmatch(l); m != nil {
			mark := m[1][:1]
			switch {
			case fence == "":
				fence = m[1]
			case mark == fence[:1] && len(m[1]) >= len(fence):
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		m := headingLineRE.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		raw := strings.TrimRight(strings.TrimRight(m[2], "#"), " \t")
		if raw == "" {
			raw = m[2]
		}
		title, id := SplitItemID(raw)
		hs = append(hs, Heading{Level: len(m[1]), Title: title, ID: id, Line: i + 1, Parent: -1})
	}
	last := len(lines)
	for last > 0 && strings.TrimSpace(lines[last-1]) == "" {
		last--
	}
	for i := range hs {
		hs[i].End = last
		for j := i + 1; j < len(hs); j++ {
			if hs[j].Level <= hs[i].Level {
				hs[i].End = hs[j].Line - 1
				break
			}
		}
		for j := i - 1; j >= 0; j-- {
			if hs[j].Level < hs[i].Level {
				hs[i].Parent = j
				break
			}
		}
	}
	return hs
}

// FindHeading은 항목 주소의 # 뒤(i3 또는 제목 글)로 제목을 찾는다. 없으면 -1.
// 제목 글이 여러 곳과 맞으면 -2.
func FindHeading(hs []Heading, ref string) int {
	ref = strings.TrimSpace(ref)
	for i, h := range hs {
		if h.ID != "" && h.ID == ref {
			return i
		}
	}
	found := -1
	for i, h := range hs {
		if strings.EqualFold(h.Title, ref) {
			if found >= 0 {
				return -2
			}
			found = i
		}
	}
	return found
}

// InnermostAt은 줄 번호 n을 담은 가장 안쪽 제목의 자리. 첫 제목 앞이면 -1.
func InnermostAt(hs []Heading, n int) int {
	at := -1
	for i, h := range hs {
		if h.Line <= n && n <= h.End {
			at = i // 뒤에 오는(더 안쪽) 제목이 이긴다
		}
	}
	return at
}

// NextItemID는 문서 안에서 아직 쓰지 않은 다음 ID. used는 사전에 있던 ID (지운 제목의 ID도 다시 쓰지 않는다).
func NextItemID(hs []Heading, used []string) string {
	max := 0
	see := func(id string) {
		if n, err := strconv.Atoi(strings.TrimPrefix(id, "i")); err == nil && n > max {
			max = n
		}
	}
	for _, h := range hs {
		see(h.ID)
	}
	for _, id := range used {
		see(id)
	}
	return "i" + strconv.Itoa(max+1)
}

// AddItemID는 문서 글 text의 line번째 줄(제목) 끝에 " {#id}"를 붙인 글을 돌려준다.
func AddItemID(text string, line int, id string) string {
	lines := strings.Split(text, "\n")
	if line < 1 || line > len(lines) {
		return text
	}
	l := strings.TrimRight(lines[line-1], " \t")
	lines[line-1] = l + " {#" + id + "}"
	return strings.Join(lines, "\n")
}
