package wiki

import (
	"strings"
	"unicode"
)

// Value는 머리말 값 하나. `key: a`는 문자열, `key: [a, b]`는 목록이다.
type Value struct {
	Str    string
	List   []string
	IsList bool
}

// Empty는 scripts/wiki.py의 `not meta.get(f)`와 같다: 빈 문자열·빈 목록이면 참.
func (v Value) Empty() bool {
	if v.IsList {
		return len(v.List) == 0
	}
	return v.Str == ""
}

// Items는 값을 목록으로 돌려준다 (wiki.py의 as_list).
func (v Value) Items() []string {
	if v.IsList {
		return v.List
	}
	if v.Str == "" {
		return nil
	}
	return []string{v.Str}
}

// String은 화면에 쓸 문자열. 목록은 쉼표로 잇는다.
func (v Value) String() string {
	if v.IsList {
		return strings.Join(v.List, ", ")
	}
	return v.Str
}

// Meta는 문서 머리말. 키 순서는 보존하지 않는다.
type Meta map[string]Value

// Get은 문자열 값을 돌려준다. 없으면 빈 문자열.
func (m Meta) Get(key string) string { return m[key].String() }

// Has는 키가 있는지 (값이 비어도 참).
func (m Meta) Has(key string) bool { _, ok := m[key]; return ok }

// NormalizeNewlines는 Python의 universal newline 읽기와 같게 줄바꿈을 \n으로 맞춘다.
func NormalizeNewlines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

// ParseFrontMatter는 scripts/wiki.py의 parse_front_matter를 그대로 옮긴 간단한 파서다.
// `---`로 시작하지 않거나 닫는 `\n---`가 없으면 빈 머리말과 원문을 돌려준다.
func ParseFrontMatter(text string) (Meta, string) {
	meta := Meta{}
	if !strings.HasPrefix(text, "---") {
		return meta, text
	}
	end := strings.Index(text[3:], "\n---")
	if end == -1 {
		return meta, text
	}
	end += 3
	for _, line := range strings.Split(text[3:end], "\n") {
		line = strings.TrimRightFunc(line, unicode.IsSpace)
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value, _, quoted := splitValue(value)
		if quoted {
			meta[key] = Value{Str: value}
		} else if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
			inner := ""
			if len(value) >= 2 {
				inner = value[1 : len(value)-1]
			}
			items := []string{}
			for _, v := range strings.Split(inner, ",") {
				if v = strings.TrimSpace(v); v != "" {
					items = append(items, v)
				}
			}
			meta[key] = Value{List: items, IsList: true}
		} else {
			meta[key] = Value{Str: value}
		}
	}
	return meta, text[end+4:]
}
