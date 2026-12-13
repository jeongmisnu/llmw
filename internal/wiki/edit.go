package wiki

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/store"
)

// Kind는 `new`로 만드는 문서 종류.
type Kind struct {
	Name, Folder, Prefix string
	Mode                 string // num | name | date
}

var Kinds = map[string]Kind{
	"adr":  {"adr", "decisions", "ADR", "num"},
	"q":    {"q", "questions", "Q", "num"},
	"spec": {"spec", "specs", "SPEC", "name"},
	"plan": {"plan", "plans", "PLAN", "name"},
	"log":  {"log", "sessions", "LOG", "date"},
}

// Finished는 ADR-0006의 "끝맺은 문서" 상태다.
var Finished = map[string]bool{"confirmed": true, "done": true, "answered": true, "superseded": true}

// ListFields는 값이 목록인 머리말 필드.
var ListFields = map[string]bool{"decided_by": true, "related": true, "affects": true,
	"supersedes": true, "blocks": true, SkillField: true}

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidName은 SPEC/PLAN 이름·프로젝트 키 형식 (영문 소문자·숫자·하이픈).
func ValidName(s string) bool { return nameRE.MatchString(s) }

// Now는 테스트에서 바꿀 수 있는 현재 시각.
var Now = time.Now

func Today() string { return Now().Format("2006-01-02") }

// Template은 위키의 `<폴더>/_template.md`, 없으면 llmw에 내장된 위키 언어의 템플릿이다.
func Template(root, kind string) (string, error) {
	var p string
	if kind == "project" {
		p = filepath.Join(root, "projects", "_template", "PROJECT.md")
	} else {
		p = filepath.Join(root, Kinds[kind].Folder, "_template.md")
	}
	if root != "" {
		UseLanguage(root)
		if b, err := os.ReadFile(p); err == nil {
			return NormalizeNewlines(string(b)), nil
		}
	}
	return i18n.ContentFile("templates/" + kind + ".md")
}

// TemplateSections는 템플릿 본문의 `## ` 제목들이다.
func TemplateSections(tmpl string) []string {
	_, body := ParseFrontMatter(tmpl)
	return Headings(body)
}

// Headings는 본문의 `## ` 제목들.
func Headings(body string) []string {
	var out []string
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			out = append(out, strings.TrimSpace(line[3:]))
		}
	}
	return out
}

// NextID는 scripts/wiki.py의 next_id와 같다: 범위 폴더 바로 아래 문서들의 ID를 본다.
func NextID(scopeDir string, k Kind, name string) (string, error) {
	existing := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(scopeDir, k.Folder, "*.md"))
	for _, f := range files {
		if skip(filepath.Base(f)) {
			continue
		}
		if t, err := readText(f); err == nil {
			m, _ := ParseFrontMatter(t)
			existing[m.Get("id")] = true
		}
	}
	switch k.Mode {
	case "name":
		if !ValidName(name) {
			return "", errors.New(T("a name uses lowercase letters, digits and hyphens (e.g. auth, user-profile)"))
		}
		id := k.Prefix + "-" + name
		if existing[id] {
			return "", fmt.Errorf(T("%s already exists"), id)
		}
		return id, nil
	case "date":
		stem := k.Prefix + "-" + Now().Format("20060102")
		n := 1
		for existing[fmt.Sprintf("%s-%02d", stem, n)] {
			n++
		}
		return fmt.Sprintf("%s-%02d", stem, n), nil
	}
	re := regexp.MustCompile(`^` + k.Prefix + `-(\d+)$`)
	max := 0
	for id := range existing {
		if m := re.FindStringSubmatch(id); m != nil {
			if n, _ := strconv.Atoi(m[1]); n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("%s-%04d", k.Prefix, max+1), nil
}

// splitHead는 문서를 머리말 안쪽(text[3:end])과 나머지(text[end:])로 나눈다.
func splitHead(text string) (head, rest string, ok bool) {
	if !strings.HasPrefix(text, "---") {
		return "", "", false
	}
	end := strings.Index(text[3:], "\n---")
	if end == -1 {
		return "", "", false
	}
	end += 3
	return text[3:end], text[end:], true
}

func fieldRE(key string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(key) + `:\s*([^#]*?)(\s*#.*)?$`)
}

// RawField는 머리말에 적힌 그대로의 값(주석 제외)과 필드가 있는지를 돌려준다.
func RawField(text, key string) (string, bool) {
	head, _, ok := splitHead(text)
	if !ok {
		return "", false
	}
	re := fieldRE(key)
	for _, line := range strings.Split(head, "\n") {
		if m := re.FindStringSubmatch(line); m != nil {
			return m[1], true
		}
	}
	return "", false
}

// Update는 머리말 필드 하나의 새 값. 순서를 지키려고 목록으로 쓴다.
type Update struct{ Key, Value string }

// FormatList는 머리말 목록 표기 `[a, b]`.
func FormatList(items []string) string { return "[" + strings.Join(items, ", ") + "]" }

// SetFields는 scripts/wiki.py의 set_fields와 같다: 값을 바꾸고 주석 위치를 맞추며, 없는 필드는 머리말 끝에 넣는다.
func SetFields(text string, updates []Update) (string, error) {
	head, rest, ok := splitHead(text)
	if !ok {
		return "", errors.New(T("no front matter"))
	}
	lines := strings.Split(head, "\n")
	for _, u := range updates {
		re := fieldRE(u.Key)
		kv := u.Key + ": " + u.Value
		found := false
		for n, line := range lines {
			m := re.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			comment := strings.TrimSpace(m[2])
			lines[n] = strings.TrimRight(kv, " \t")
			if comment != "" {
				pad := 26 - utf8.RuneCountInString(kv)
				if pad < 1 {
					pad = 1
				}
				lines[n] += strings.Repeat(" ", pad) + comment
			}
			found = true
			break
		}
		if !found {
			at := len(lines)
			if at > 0 && lines[at-1] == "" {
				at--
			}
			lines = append(lines[:at], append([]string{kv}, lines[at:]...)...)
		}
	}
	return "---" + strings.Join(lines, "\n") + rest, nil
}

// ReplaceBody는 머리말은 두고 본문을 바꾼다.
func ReplaceBody(text, body string) (string, error) {
	head, _, ok := splitHead(text)
	if !ok {
		return "", errors.New(T("no front matter"))
	}
	return "---" + head + "\n---\n\n" + strings.TrimSpace(body) + "\n", nil
}

// AddToList는 목록 값 raw(`[a, b]` 또는 `a`)에 items를 중복 없이 더한다.
func AddToList(raw string, items ...string) string {
	cur := Meta{}
	cur["v"] = parseValue(strings.TrimSpace(raw))
	list := append([]string(nil), cur["v"].Items()...)
	have := map[string]bool{}
	for _, v := range list {
		have[v] = true
	}
	for _, it := range items {
		if it != "" && !have[it] {
			list = append(list, it)
			have[it] = true
		}
	}
	return FormatList(list)
}

func parseValue(v string) Value {
	m, _ := ParseFrontMatter("---\nv: " + v + "\n---\n")
	return m["v"]
}

// Hash는 파일 내용의 짧은 지문 (수정 이력과 본문이 같은지 비교).
func Hash(text string) string {
	s := sha256.Sum256([]byte(NormalizeNewlines(text)))
	return hex.EncodeToString(s[:])[:12]
}

// ScopeDir는 키의 폴더.
func ScopeDir(root, key string) string {
	if key == Common {
		return root
	}
	return filepath.Join(root, "projects", key)
}

// ReadDoc은 문서 파일 전체.
func (w *Wiki) ReadDoc(d *Doc) (string, error) {
	return readText(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
}

// WriteDoc은 문서 파일을 쓴다.
func (w *Wiki) WriteDoc(d *Doc, text string) error {
	return store.WriteFile(filepath.Join(w.Root, filepath.FromSlash(d.Path)), []byte(text), 0o644)
}

// Section은 본문에서 `## name` 섹션의 내용(제목 제외)을 돌려준다.
func Section(body, name string) string {
	lines := strings.Split(body, "\n")
	var out []string
	in := false
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			if in {
				break
			}
			in = strings.TrimSpace(l[3:]) == name
			continue
		}
		if in {
			out = append(out, l)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// SortedKeys는 맵 키를 정렬해 돌려준다.
func SortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
