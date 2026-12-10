package wiki

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 수정 이력 (ADR-0006, SPEC-llmw "수정 이력"): <범위>/history/<ID>.md, 덧붙이기만 한다.

const (
	KindFinish = "끝맺음" // 끝맺은 상태가 됨 (기준점)
	KindStatus = "상태"
	KindTypo   = "표기"
	KindEdit   = "내용"
	KindRevert = "되돌림"

	StatePending = "확인 대기"
	StateAcked   = "확인됨"
	StateNone    = "-"

	fence = "~~~~"
)

// FieldChange는 머리말 필드 하나의 변경.
type FieldChange struct {
	Key, Old, New string
	HadOld        bool
}

// Entry는 이력 항목 하나.
type Entry struct {
	N                        int
	Date, Kind, Actor, State string
	Note, Approved           string
	Fields                   []FieldChange // set
	Old, New                 string        // fix
	HasText                  bool
	Target                   int // revert 대상 번호
	Hash                     string
}

// History는 문서 하나의 수정 이력.
type History struct {
	ID, Path string // Path: 절대 경로
	Entries  []*Entry
}

// HistoryPath는 문서의 이력 파일 경로.
func (w *Wiki) HistoryPath(d *Doc) string {
	return filepath.Join(ScopeDir(w.Root, d.Scope), "history", d.ID+".md")
}

// LoadHistory는 이력을 읽는다. 파일이 없으면 빈 이력.
func (w *Wiki) LoadHistory(d *Doc) (*History, error) {
	h := &History{ID: d.ID, Path: w.HistoryPath(d)}
	text, err := readText(h.Path)
	if os.IsNotExist(err) {
		return h, nil
	}
	if err != nil {
		return nil, err
	}
	h.Entries, err = parseEntries(text)
	return h, err
}

// Last는 마지막 항목 (없으면 nil).
func (h *History) Last() *Entry {
	if len(h.Entries) == 0 {
		return nil
	}
	return h.Entries[len(h.Entries)-1]
}

// Get은 번호로 항목을 찾는다.
func (h *History) Get(n int) *Entry {
	for _, e := range h.Entries {
		if e.N == n {
			return e
		}
	}
	return nil
}

// Pending은 확인 대기 항목 수.
func (h *History) Pending() int {
	n := 0
	for _, e := range h.Entries {
		if e.State == StatePending {
			n++
		}
	}
	return n
}

// Append는 항목에 번호를 붙여 덧붙인다.
func (h *History) Append(e *Entry) error {
	e.N = len(h.Entries) + 1
	if last := h.Last(); last != nil && last.N >= e.N {
		e.N = last.N + 1
	}
	h.Entries = append(h.Entries, e)
	return h.Save()
}

// Save는 이력 파일을 다시 쓴다.
func (h *History) Save() error {
	if err := os.MkdirAll(filepath.Dir(h.Path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 수정 이력: %s\n\n> llmw가 쓴다. 되돌리기: `llmw revert %s <번호>`, 확인: `llmw ack %s <번호>`\n", h.ID, h.ID, h.ID)
	for _, e := range h.Entries {
		b.WriteString("\n")
		b.WriteString(e.render())
	}
	return os.WriteFile(h.Path, []byte(b.String()), 0o644)
}

func (e *Entry) render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %d · %s · %s · %s · %s\n", e.N, e.Date, e.Kind, e.Actor, e.State)
	if e.Note != "" {
		fmt.Fprintf(&b, "- 이유: %s\n", oneLine(e.Note))
	}
	if e.Approved != "" {
		fmt.Fprintf(&b, "- 허락: %s\n", strconv.Quote(e.Approved))
	}
	if e.Target > 0 {
		fmt.Fprintf(&b, "- 되돌린 항목: %d\n", e.Target)
	}
	for _, f := range e.Fields {
		old := "-"
		if f.HadOld {
			old = strconv.Quote(f.Old)
		}
		fmt.Fprintf(&b, "- set: %s %s → %s\n", f.Key, old, strconv.Quote(f.New))
	}
	if e.HasText {
		fmt.Fprintf(&b, "%s 옛\n%s\n%s\n%s 새\n%s\n%s\n", fence, e.Old, fence, fence, e.New, fence)
	}
	fmt.Fprintf(&b, "- hash: %s\n", e.Hash)
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func parseEntries(text string) ([]*Entry, error) {
	var out []*Entry
	var cur *Entry
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "## "):
			parts := strings.Split(l[3:], " · ")
			if len(parts) != 5 {
				return nil, fmt.Errorf(T("bad history entry header: %q"), l)
			}
			n, err := strconv.Atoi(parts[0])
			if err != nil {
				return nil, fmt.Errorf(T("bad history entry number: %q"), l)
			}
			cur = &Entry{N: n, Date: parts[1], Kind: parts[2], Actor: parts[3], State: parts[4]}
			out = append(out, cur)
		case cur == nil:
		case strings.HasPrefix(l, "- 이유: "):
			cur.Note = strings.TrimPrefix(l, "- 이유: ")
		case strings.HasPrefix(l, "- 허락: "):
			cur.Approved, _ = strconv.Unquote(strings.TrimPrefix(l, "- 허락: "))
		case strings.HasPrefix(l, "- 되돌린 항목: "):
			cur.Target, _ = strconv.Atoi(strings.TrimPrefix(l, "- 되돌린 항목: "))
		case strings.HasPrefix(l, "- hash: "):
			cur.Hash = strings.TrimPrefix(l, "- hash: ")
		case strings.HasPrefix(l, "- set: "):
			f, err := parseField(strings.TrimPrefix(l, "- set: "))
			if err != nil {
				return nil, fmt.Errorf(T("bad history set line %q: %v"), l, err)
			}
			cur.Fields = append(cur.Fields, f)
		case l == fence+" 옛" || l == fence+" 새":
			var block []string
			for i++; i < len(lines) && lines[i] != fence; i++ {
				block = append(block, lines[i])
			}
			if l == fence+" 옛" {
				cur.Old = strings.Join(block, "\n")
			} else {
				cur.New = strings.Join(block, "\n")
			}
			cur.HasText = true
		}
	}
	return out, nil
}

func parseField(s string) (FieldChange, error) {
	var f FieldChange
	key, rest, ok := strings.Cut(s, " ")
	if !ok {
		return f, errors.New(T("no key"))
	}
	f.Key = key
	if strings.HasPrefix(rest, "- → ") {
		rest = strings.TrimPrefix(rest, "- → ")
	} else {
		q, err := strconv.QuotedPrefix(rest)
		if err != nil {
			return f, err
		}
		f.Old, _ = strconv.Unquote(q)
		f.HadOld = true
		rest = strings.TrimPrefix(rest[len(q):], " → ")
	}
	v, err := strconv.Unquote(rest)
	f.New = v
	return f, err
}

// HistoryWarnings는 끝맺은 문서가 마지막 이력 뒤에 llmw 밖에서 바뀌었는지 본다 (sync를 멈추는 오류).
func (w *Wiki) HistoryWarnings() []string {
	var out []string
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			if !Finished[d.Status] {
				continue
			}
			h, err := w.LoadHistory(d)
			if err != nil {
				out = append(out, fmt.Sprintf(T("%s: cannot read the history file (%v)"), d.Path, err))
				continue
			}
			last := h.Last()
			if last == nil {
				continue
			}
			text, err := w.ReadDoc(d)
			if err == nil && Hash(text) != last.Hash {
				out = append(out, fmt.Sprintf(T("%s: change without history (a finished document. If the change was approved: `llmw history %s --record \"reason\" --approved \"user's words\"`)"), d.Path, Ref(d, Common)))
			}
		}
	}
	return out
}

// PendingAcks는 범위별 확인 대기 표기 수정 (문서 ID → 개수).
func (w *Wiki) PendingAcks(scope *Scope) map[string]int {
	out := map[string]int{}
	for _, d := range scope.Docs {
		if h, err := w.LoadHistory(d); err == nil && h.Pending() > 0 {
			out[d.ID] = h.Pending()
		}
	}
	return out
}
