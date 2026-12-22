package app

// keep: 대화 중 저장할 것을 후보로만 모으고, 사용자가 고른 것만 문서로 만든다 (위키 SPEC-keep-candidates).
// 후보는 위키 문서가 아니다: 범위 폴더의 .llmw/keep.jsonl에 한 줄씩 덧붙이고, save·INDEX·find에 들어가지 않는다.
// 훅은 사용자가 입력할 때 돌며, 낱말 규칙(keepwords.go)으로 뽑은 문장을 적는다. 규칙이 놓친 것은 대화를
// 이해하는 AI가 더하도록, 마칠 때와 입력 keepNudgeEvery번마다 한 번 알린다.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "keep", usage: "keep | keep add \"user's words\" [--kind decision|preference|correction] [--note meaning] | keep note <n> \"meaning\" | keep ok <n>... --approved \"user's words\" | keep done <n> <ID> | keep drop <n>...|all",
		summary: "candidates from the conversation: decisions, preferences and corrections the user picks from at the end", v1: true, run: cmdKeep})
}

// keepHook은 사용자 입력 훅.
var keepHook = hookKind{
	marker: "keep --hook",
	name:   "llmw-keep",
	event: func(t hookTarget) string {
		if t.agent == "gemini" {
			return "BeforeAgent"
		}
		return "UserPromptSubmit"
	},
	match: func(hookTarget) string { return "" },
	args:  func(hookTarget) string { return "keep --hook" },
}

// keepNudgeEvery: 한 세션에서 입력 이만큼마다 한 번, 규칙이 놓친 것을 더하라고 AI에게 알린다.
const keepNudgeEvery = 10

const keepFile = ".llmw/keep.jsonl"

// keepLine은 keep.jsonl 한 줄. op: add(더함), note(뜻 적음), close(닫음).
type keepLine struct {
	Op      string `json:"op"`
	Date    string `json:"date"`
	Kind    string `json:"kind,omitempty"`
	Words   string `json:"words,omitempty"`
	Session string `json:"session,omitempty"`
	N       int    `json:"n,omitempty"`
	Note    string `json:"note,omitempty"`
	How     string `json:"how,omitempty"` // ok, done, drop
	Doc     string `json:"doc,omitempty"`
}

// keepItem은 후보 하나. 번호는 파일에서 더한 순서라 여러 훅이 동시에 덧붙여도 겹치지 않는다.
type keepItem struct {
	N                       int
	Date, Kind, Words, Note string
	closed                  bool
}

func keepPath(root, key string) string {
	return filepath.Join(wiki.ScopeDir(root, key), filepath.FromSlash(keepFile))
}

// readKeep은 후보 전부 (닫은 것 포함, 번호순). 읽을 수 없는 줄은 건너뛴다.
func readKeep(root, key string) ([]*keepItem, error) {
	b, err := store.ReadFile(keepPath(root, key))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*keepItem
	for _, raw := range bytes.Split(b, []byte("\n")) {
		var l keepLine
		if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &l) != nil {
			continue
		}
		if l.Op == "add" {
			out = append(out, &keepItem{N: len(out) + 1, Date: l.Date, Kind: l.Kind, Words: l.Words, Note: l.Note})
			continue
		}
		if l.N < 1 || l.N > len(out) {
			continue
		}
		switch it := out[l.N-1]; l.Op {
		case "note":
			it.Note = l.Note
		case "close":
			it.closed = true
		}
	}
	return out, nil
}

func pendingKeep(items []*keepItem) []*keepItem {
	var out []*keepItem
	for _, it := range items {
		if !it.closed {
			out = append(out, it)
		}
	}
	return out
}

// appendKeep은 줄들을 한 번의 쓰기로 덧붙인다. 사용자의 말이라 다른 계정은 읽지 못하게 만든다.
func appendKeep(root, key string, lines ...keepLine) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, l := range lines {
		if l.Date == "" {
			l.Date = wiki.Today()
		}
		if err := enc.Encode(l); err != nil {
			return err
		}
	}
	p := keepPath(root, key)
	if err := store.Inside(root, p); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(buf.Bytes()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func sameWords(a, b string) bool {
	norm := func(s string) string {
		return strings.ToLower(strings.Trim(strings.Join(strings.Fields(s), " "), " .!。！~"))
	}
	return norm(a) == norm(b)
}

func findKeep(items []*keepItem, words string) *keepItem {
	for _, it := range items {
		if sameWords(it.Words, words) {
			return it
		}
	}
	return nil
}

// kindLabel은 위키 언어의 종류 이름.
func (it *keepItem) kindLabel() string {
	switch it.Kind {
	case keepPreference:
		return C("preference")
	case keepCorrection:
		return C("correction")
	}
	return C("decision")
}

func (it *keepItem) line() string {
	s := fmt.Sprintf("%d. [%s] \"%s\"", it.N, it.kindLabel(), it.Words)
	if it.Note != "" {
		s += " → " + it.Note
	}
	return s
}

// keepOff는 위키 설정 .llmw/config에 keep: off가 있는지.
func keepOff(root string) bool {
	f, err := os.Open(filepath.Join(root, ".llmw", "config"))
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.SplitN(sc.Text(), "#", 2)[0], ":")
		if ok && strings.TrimSpace(k) == "keep" {
			return strings.EqualFold(strings.TrimSpace(v), "off")
		}
	}
	return false
}

// hookConnected는 훅이 일할 곳인지: 연결된 저장소이거나 위키 폴더 안이거나 --wiki로 정했을 때.
func hookConnected(e *Env, r *locate.Result) bool {
	return r.Link != nil || r.RootFrom == T("above the current folder: ")+locate.MarkerDir+"/" || e.Global.Wiki != ""
}

func cmdKeep(e *Env) int {
	usage := func() int {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("keep").usage))
		return ExitUsage
	}
	fs := newFlags(e, "keep")
	hook := fs.Bool("hook", false, "AI tool hook: reads the user's prompt JSON on stdin; never fails")
	plugin := fs.Bool("plugin", false, "hook of the llmw plugin: stay quiet when the repository has its own llmw hooks")
	kind := fs.String("kind", keepDecision, "decision, preference or correction")
	note := fs.String("note", "", "the meaning in one line")
	approved := fs.String("approved", "", "the user's exact words that picked the candidates")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	if *hook {
		if !(*plugin && pluginHookSkip(e)) {
			keepHookRun(e)
		}
		return ExitOK
	}
	if len(args) > 0 {
		if err := formatGuard("keep "+args[0], e); err != nil { // 목록 보기만 읽기다
			return e.fail(err)
		}
		e.lock = &wikiLock{}
		defer func() { e.lock.held.Unlock() }()
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	items, err := readKeep(r.Root, r.Key)
	if err != nil {
		return e.fail(err)
	}
	if len(args) == 0 {
		pend := pendingKeep(items)
		if len(pend) == 0 {
			fmt.Fprintln(e.Out, T("no candidates"))
			return ExitOK
		}
		for _, it := range pend {
			fmt.Fprintln(e.Out, it.line())
		}
		fmt.Fprintln(e.Out, T("The user picks: llmw keep ok <n>... --approved \"user's words\" (confirmed decision) · keep done <n> <ID> (already written there) · keep drop <n>...|all"))
		return ExitOK
	}
	verb, args := args[0], args[1:]
	switch verb {
	case "add":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" || (*kind != keepDecision && *kind != keepPreference && *kind != keepCorrection) {
			return usage()
		}
		words := strings.Join(strings.Fields(args[0]), " ")
		if keepSecretRE.MatchString(words) {
			return e.fail(errors.New(T("this looks like a password or key, so it was not kept")))
		}
		if it := findKeep(pendingKeep(items), words); it != nil {
			fmt.Fprintf(e.Out, T("already a candidate: %s\n"), it.line())
			return ExitOK
		}
		if err := appendKeep(r.Root, r.Key, keepLine{Op: "add", Kind: *kind, Words: words, Note: strings.TrimSpace(*note)}); err != nil {
			return e.fail(err)
		}
		if items, err = readKeep(r.Root, r.Key); err != nil {
			return e.fail(err)
		}
		if it := findKeep(pendingKeep(items), words); it != nil {
			fmt.Fprintln(e.Out, "+ "+it.line())
		}
		return ExitOK
	case "note":
		if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
			return usage()
		}
		its, err := pickKeep(items, args[:1])
		if err != nil {
			return e.fail(err)
		}
		its[0].Note = strings.Join(strings.Fields(args[1]), " ")
		if err := appendKeep(r.Root, r.Key, keepLine{Op: "note", N: its[0].N, Note: its[0].Note}); err != nil {
			return e.fail(err)
		}
		fmt.Fprintln(e.Out, its[0].line())
		return ExitOK
	case "drop":
		if len(args) == 0 {
			return usage()
		}
		its := pendingKeep(items)
		if len(args) != 1 || args[0] != "all" {
			if its, err = pickKeep(items, args); err != nil {
				return e.fail(err)
			}
		}
		var lines []keepLine
		for _, it := range its {
			lines = append(lines, keepLine{Op: "close", N: it.N, How: "drop"})
		}
		if len(lines) > 0 {
			if err := appendKeep(r.Root, r.Key, lines...); err != nil {
				return e.fail(err)
			}
		}
		fmt.Fprintf(e.Out, T("dropped %d candidate(s)\n"), len(lines))
		return ExitOK
	case "done":
		if len(args) != 2 {
			return usage()
		}
		its, err := pickKeep(items, args[:1])
		if err != nil {
			return e.fail(err)
		}
		d := w.Resolve(args[1], r.Key)
		if d == nil {
			return e.fail(fmt.Errorf(T("%s not found (scope: %s). Search with llmw find"), args[1], r.Key))
		}
		ref := wiki.Ref(d, r.Key)
		if err := appendKeep(r.Root, r.Key, keepLine{Op: "close", N: its[0].N, How: "done", Doc: ref}); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, "%d → %s\n", its[0].N, ref)
		return ExitOK
	case "ok":
		if len(args) == 0 {
			return usage()
		}
		if strings.TrimSpace(*approved) == "" {
			return e.fail(errors.New(T("only the user picks: show the list, then pass their words with --approved")))
		}
		its, err := pickKeep(items, args)
		if err != nil {
			return e.fail(err)
		}
		return keepConfirm(e, r, its, strings.Join(strings.Fields(*approved), " "))
	}
	return usage()
}

// pickKeep은 번호들("1", "1,3", "#2")로 아직 닫지 않은 후보를 찾는다. 하나라도 없으면 아무것도 하지 않게 오류.
func pickKeep(items []*keepItem, args []string) ([]*keepItem, error) {
	var out []*keepItem
	seen := map[int]bool{}
	for _, a := range args {
		for _, s := range strings.Split(a, ",") {
			if s = strings.TrimPrefix(strings.TrimSpace(s), "#"); s == "" {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > len(items) || items[n-1].closed {
				return nil, fmt.Errorf(T("no open candidate %s. See llmw keep"), s)
			}
			if !seen[n] {
				seen[n] = true
				out = append(out, items[n-1])
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf(T("no open candidate %s. See llmw keep"), strings.Join(args, " "))
	}
	return out, nil
}

// keepConfirm은 고른 후보마다 확정 ADR을 만들고 닫는다. 정한 말만 적고 이유·대안은 지어내지 않는다.
func keepConfirm(e *Env, r *locate.Result, its []*keepItem, approved string) int {
	tmpl, err := wiki.Template(r.Root, "adr")
	if err != nil {
		return e.fail(fmt.Errorf(T("no template: %v"), err))
	}
	sec := append(wiki.TemplateSections(tmpl), "Decision", "Reasons") // 앞의 둘이 결정·이유 (위키 언어)
	for _, it := range its {                                          // 하나라도 뜻을 모르면 아무것도 만들지 않는다
		if it.Note == "" && keepVagueRE.MatchString(it.Words) {
			return e.fail(fmt.Errorf(T("candidate %d is unclear without context. First: llmw keep note %d \"meaning\""), it.N, it.N))
		}
	}
	for _, it := range its {
		id, err := wiki.NextID(wiki.ScopeDir(r.Root, r.Key), wiki.Kinds["adr"], "")
		if err != nil {
			return e.fail(err)
		}
		title := it.Note
		if title == "" {
			title = it.Words
		}
		body := fmt.Sprintf("## %s\n%s\n\n%s: \"%s\"\n\n## %s\n- %s\n", sec[0], title,
			fmt.Sprintf(C("%s, the user"), it.Date), it.Words,
			sec[1], fmt.Sprintf(C("The user picked it from the candidates of the conversation (%s): \"%s\""), wiki.Today(), approved))
		e2 := *e
		e2.Args = []string{"adr", "--summary", title, "--meta", "status=confirmed", "--body", body, "--", title}
		if code := cmdNew(&e2); code != ExitOK {
			return code
		}
		if err := appendKeep(r.Root, r.Key, keepLine{Op: "close", N: it.N, How: "ok", Doc: id}); err != nil {
			return e.fail(err)
		}
	}
	fmt.Fprintln(e.Out, T("  confirmed. Then llmw save"))
	return ExitOK
}

// keepPendingNote는 지난 대화에서 남은 후보를 세션 시작에 알리는 한 줄. 없으면 "".
func keepPendingNote(r *locate.Result) string {
	items, err := readKeep(r.Root, r.Key)
	if err != nil || keepOff(r.Root) {
		return ""
	}
	n := len(pendingKeep(items))
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(C("- %d candidate(s) from earlier conversations are waiting for the user to pick: show them with `llmw keep` when the user has a moment"), n)
}

// keepHookRun은 사용자가 입력할 때 돈다. 무엇이 잘못돼도 조용히 끝난다 (입력을 막지 않음).
func keepHookRun(e *Env) {
	var in struct {
		Event   string `json:"hook_event_name"`
		Session string `json:"session_id"`
		Prompt  string `json:"prompt"`
	}
	raw, _ := io.ReadAll(io.LimitReader(stdin, 4<<20))
	_ = json.Unmarshal(raw, &in)
	if in.Event == "" {
		in.Event = "UserPromptSubmit"
	}
	msg := keepHookText(e, in.Session, in.Prompt)
	if msg == "" {
		if in.Event != "UserPromptSubmit" { // Gemini는 stdout이 JSON이어야 한다
			fmt.Fprintln(e.Out, "{}")
		}
		return
	}
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": in.Event, "additionalContext": msg}})
	fmt.Fprintln(e.Out, string(b))
}

func keepHookText(e *Env, session, prompt string) string {
	if strings.TrimSpace(prompt) == "" {
		return ""
	}
	// 쓰기 잠금을 기다리거나 위키 전체를 읽지 않는다: 입력마다 돌기 때문.
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil || !hookConnected(e, r) || !locate.KeyExists(r.Root, r.Key) || wiki.TooNew(r.Root) > 0 || keepOff(r.Root) {
		return ""
	}
	wiki.UseLanguage(r.Root)
	items, err := readKeep(r.Root, r.Key)
	if err != nil {
		return ""
	}
	wrap := keepWrapUp(prompt)
	var add []keepLine
	for _, s := range keepSentences(prompt) {
		if wrap {
			break // "여기까지 하자"는 저장할 결정이 아니다
		}
		k := keepKind(s)
		if k == "" || len(add) >= keepMaxPerInput || findKeep(pendingKeep(items), s) != nil {
			continue
		}
		s = strings.Join(strings.Fields(s), " ")
		dup := false
		for _, a := range add {
			dup = dup || sameWords(a.Words, s)
		}
		if !dup {
			add = append(add, keepLine{Op: "add", Kind: k, Words: s, Session: session})
		}
	}
	if len(add) > 0 {
		if appendKeep(r.Root, r.Key, add...) != nil {
			return ""
		}
		if items, err = readKeep(r.Root, r.Key); err != nil {
			return ""
		}
	}
	pend := pendingKeep(items)
	count := keepCount(session)
	if wrap {
		var b strings.Builder
		b.WriteString(C("The user is wrapping up. First add decisions, preferences and corrections from this conversation that are missing below (`llmw keep add \"user's words\" --kind decision|preference|correction --note \"meaning\"`). Then show the numbered list and ask once which to save. Picked: `llmw keep ok <n>... --approved \"user's words\"`, or write it into the right document and `llmw keep done <n> <ID>`. The rest: `llmw keep drop`."))
		for _, it := range pend {
			b.WriteString("\n" + it.line())
		}
		return b.String()
	}
	if len(add) > 0 {
		var got []string
		for _, a := range add {
			if it := findKeep(pend, a.Words); it != nil {
				got = append(got, it.line())
			}
		}
		return fmt.Sprintf(C("llmw kept as a candidate, not yet in the wiki: %s. If the words are unclear without context, add the meaning: `llmw keep note <n> \"meaning\"`. Do not ask the user about it now."), strings.Join(got, " / "))
	}
	if count > 0 && count%keepNudgeEvery == 0 {
		return C("If the user decided, preferred or corrected something in this conversation that is not in the wiki yet, keep it as a candidate: `llmw keep add \"user's words\" --kind decision|preference|correction --note \"meaning\"`. If there is nothing, do nothing.")
	}
	return ""
}

// keepCount는 이 세션의 몇 번째 입력인지 센다 (임시 폴더의 작은 파일). 셀 수 없으면 0.
func keepCount(session string) int {
	if session == "" {
		return 0
	}
	sum := sha256.Sum256([]byte(session))
	p := filepath.Join(os.TempDir(), "llmw-keep", hex.EncodeToString(sum[:8]))
	b, _ := os.ReadFile(p)
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	n++
	if os.MkdirAll(filepath.Dir(p), 0o700) != nil || os.WriteFile(p, []byte(strconv.Itoa(n)), 0o600) != nil {
		return 0
	}
	return n
}
