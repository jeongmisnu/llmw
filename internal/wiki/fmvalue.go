package wiki

// 머리말 한 줄의 값과 주석 나누기 (위키 SPEC-llmw-stable "머리말 ` #`").
// YAML처럼 `#`은 줄 맨 앞이나 공백 뒤에 올 때만 주석이다. `"`로 시작하는 값은 닫는 따옴표까지가 값이라
// 그 안의 ` #`도 값이다. llmw는 값에 ` #`이 있거나 값이 `"`·`#`로 시작하면 `"..."`로 감싸 쓴다.

import "strings"

// splitValue는 `key:` 뒤의 글을 값과 주석으로 나눈다. quoted면 값은 따옴표를 푼 것이다.
func splitValue(s string) (value, comment string, quoted bool) {
	t := strings.TrimLeft(s, " \t")
	if strings.HasPrefix(t, `"`) {
		var b strings.Builder
		for i := 1; i < len(t); i++ {
			c := t[i]
			if c == '\\' && i+1 < len(t) {
				i++
				b.WriteByte(t[i])
				continue
			}
			if c == '"' {
				return b.String(), strings.TrimSpace(t[i+1:]), true
			}
			b.WriteByte(c)
		}
		// 닫는 따옴표가 없으면 따옴표 없는 값으로 읽는다
	}
	for i := 0; i < len(t); i++ {
		if t[i] == '#' && (i == 0 || t[i-1] == ' ' || t[i-1] == '\t') {
			return strings.TrimRight(t[:i], " \t"), t[i:], false
		}
	}
	return strings.TrimRight(t, " \t"), "", false
}

// cutField는 머리말 줄이 key 필드면 적힌 값(따옴표 포함, 주석 제외)과 주석을 돌려준다.
func cutField(line, key string) (raw, comment string, ok bool) {
	rest, found := strings.CutPrefix(line, key+":")
	if !found {
		return "", "", false
	}
	v, c, quoted := splitValue(rest)
	raw = v
	if quoted {
		raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), c))
	}
	return raw, c, true
}

// QuoteValue는 머리말에 쓸 값: 그대로 쓰면 잘리거나 달리 읽히는 값만 `"..."`로 감싼다.
func QuoteValue(v string) string {
	if !strings.Contains(v, " #") && !strings.Contains(v, "\t#") &&
		!strings.HasPrefix(v, `"`) && !strings.HasPrefix(v, "#") {
		return v
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(v) + `"`
}

// UnquoteValue는 RawField 값에서 감싼 따옴표를 푼다. 따옴표가 없으면 그대로.
func UnquoteValue(raw string) string {
	if v, _, quoted := splitValue(raw); quoted {
		return v
	}
	return raw
}

// fieldComment는 머리말 key 필드의 값과 그 뒤 주석. title·summary는 템플릿에 주석이 없으므로,
// 주석이 있으면 ` #`에서 잘린 값이다 (옛 llmw가 따옴표 없이 쓴 값).
func fieldComment(text, key string) (raw, comment string, ok bool) {
	head, _, found := splitHead(text)
	if !found {
		return "", "", false
	}
	for _, line := range strings.Split(head, "\n") {
		if raw, c, ok := cutField(line, key); ok {
			return raw, c, true
		}
	}
	return "", "", false
}
