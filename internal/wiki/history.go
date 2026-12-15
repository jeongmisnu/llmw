package wiki

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/store"
)

// 수정 이력 (ADR-0006, SPEC-llmw "수정 이력"): <범위>/history/<ID>.md, 덧붙이기만 한다.

// 종류와 확인 상태는 코드 안에서 영어 이름으로 다루고, 파일에는 위키 언어로 쓴다 (C).
// 읽을 때는 어느 언어로 쓴 것이든 알아본다 (canonical).
const (
	KindFinish = "finish" // 끝맺은 상태가 됨 (기준점)
	KindStatus = "status"
	KindTypo   = "wording"
	KindEdit   = "content"
	KindRevert = "revert"
	KindMove   = "move" // 다른 범위로 옮김 (llmw move)

	StatePending = "pending"
	StateAcked   = "acked"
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
	Grant                    string // 끝맺은 문서: 쓴 허락 (SPEC-approval-grants). 비면 허락 없이 (표기 수정)
	Before                   string // 끝맺은 문서: 바꾸기 전 문서 전체의 스냅샷 해시 (.llmw/objects)
}

// History는 문서 하나의 수정 이력.
type History struct {
	ID, Path string // Path: 절대 경로
	Root     string // 위키 루트: 링크를 따라 위키 밖에 쓰지 않게 (비면 검사 안 함)
	Entries  []*Entry
}

// HistoryPath는 문서의 이력 파일 경로.
func (w *Wiki) HistoryPath(d *Doc) string {
	return filepath.Join(ScopeDir(w.Root, d.Scope), "history", d.ID+".md")
}

// LoadHistory는 이력을 읽는다. 파일이 없으면 빈 이력.
func (w *Wiki) LoadHistory(d *Doc) (*History, error) {
	h := &History{ID: d.ID, Path: w.HistoryPath(d), Root: w.Root}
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
	fmt.Fprintf(&b, C("# Change history: %s\n\n> Written by llmw. Undo: `llmw revert %s <number>`, acknowledge: `llmw ack %s <number>`\n"), h.ID, h.ID, h.ID)
	for _, e := range h.Entries {
		b.WriteString("\n")
		b.WriteString(e.render())
	}
	if h.Root != "" {
		return store.WriteFileIn(h.Root, h.Path, []byte(b.String()), 0o644)
	}
	return store.WriteFile(h.Path, []byte(b.String()), 0o644)
}

func (e *Entry) render() string {
	var b strings.Builder
	// 누가(--by)는 머리 줄 한 칸이라 줄바꿈과 칸 구분 " · "를 넣지 않는다
	actor := oneLine(strings.ReplaceAll(e.Actor, "·", "-"))
	fmt.Fprintf(&b, "## %d · %s · %s · %s · %s\n", e.N, e.Date, C(e.Kind), actor, stateText(e.State))
	if e.Note != "" {
		fmt.Fprintf(&b, "- %s: %s\n", C("reason"), oneLine(e.Note))
	}
	if e.Approved != "" {
		fmt.Fprintf(&b, "- %s: %s\n", C("approved"), strconv.Quote(e.Approved))
	}
	if e.Target > 0 {
		fmt.Fprintf(&b, "- %s: %d\n", C("reverted entry"), e.Target)
	}
	for _, f := range e.Fields {
		old := "-"
		if f.HadOld {
			old = strconv.Quote(f.Old)
		}
		fmt.Fprintf(&b, "- set: %s %s → %s\n", f.Key, old, strconv.Quote(f.New))
	}
	if e.HasText {
		fmt.Fprintf(&b, "%s %s\n%s\n%s\n%s %s\n%s\n%s\n", fence, C("old"), e.Old, fence, fence, C("new"), e.New, fence)
	}
	if e.Grant != "" {
		fmt.Fprintf(&b, "- grant: %s\n", oneLine(e.Grant))
	}
	if e.Before != "" {
		fmt.Fprintf(&b, "- before: %s\n", e.Before)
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
			cur = &Entry{N: n, Date: parts[1], Kind: canonical(parts[2], kinds), Actor: parts[3], State: canonical(parts[4], states)}
			out = append(out, cur)
		case cur == nil:
		case labeled(l, "reason") != nil:
			cur.Note = *labeled(l, "reason")
		case labeled(l, "approved") != nil:
			cur.Approved, _ = strconv.Unquote(*labeled(l, "approved"))
		case labeled(l, "reverted entry") != nil:
			cur.Target, _ = strconv.Atoi(*labeled(l, "reverted entry"))
		case strings.HasPrefix(l, "- grant: "):
			cur.Grant = strings.TrimPrefix(l, "- grant: ")
		case strings.HasPrefix(l, "- before: "):
			cur.Before = strings.TrimPrefix(l, "- before: ")
		case strings.HasPrefix(l, "- hash: "):
			cur.Hash = strings.TrimPrefix(l, "- hash: ")
		case strings.HasPrefix(l, "- set: "):
			f, err := parseField(strings.TrimPrefix(l, "- set: "))
			if err != nil {
				return nil, fmt.Errorf(T("bad history set line %q: %v"), l, err)
			}
			cur.Fields = append(cur.Fields, f)
		case fenceOf(l, "old") || fenceOf(l, "new"):
			var block []string
			isOld := fenceOf(l, "old")
			for i++; i < len(lines) && lines[i] != fence; i++ {
				block = append(block, lines[i])
			}
			if isOld {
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

// HistoryWarnings는 끝맺은 문서가 마지막 이력 뒤에 llmw 밖에서 바뀌었는지 본다 (save를 멈추는 오류).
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

var (
	kinds  = []string{KindFinish, KindStatus, KindTypo, KindEdit, KindRevert, KindMove}
	states = []string{StatePending, StateAcked}
)

// canonical은 어느 위키 언어로 쓴 종류·상태든 영어 이름으로 바꾼다. 모르는 값은 그대로.
func canonical(s string, names []string) string {
	for _, n := range names {
		for _, v := range i18n.CAll(n) {
			if s == v {
				return n
			}
		}
	}
	return s
}

func stateText(s string) string {
	if s == StateNone {
		return s
	}
	return C(s)
}

// labeled는 `- <이름>: 값` 줄의 값. 이름은 어느 위키 언어든 된다. 아니면 nil.
func labeled(line, name string) *string {
	for _, v := range i18n.CAll(name) {
		if rest, ok := strings.CutPrefix(line, "- "+v+": "); ok {
			return &rest
		}
	}
	return nil
}

func fenceOf(line, name string) bool {
	for _, v := range i18n.CAll(name) {
		if line == fence+" "+v {
			return true
		}
	}
	return false
}
