package app

// log: 결정 이력 (SPEC-llmw). 문서의 작성 날짜와 수정 이력(history/<ID>.md)을 날짜순으로 모은다.
//   llmw log            범위(+공용)의 결정·상태 변화, 최신 먼저
//   llmw log <ID>       한 문서의 계보(대체 사슬), 이력, 이 문서를 다룬 세션·문서

import (
	"fmt"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

type logEvent struct {
	date, ref, what string
	order           int // 같은 날짜 안의 순서 (이력 번호)
}

func sortEvents(ev []logEvent) {
	sort.SliceStable(ev, func(i, j int) bool {
		if ev[i].date != ev[j].date {
			return ev[i].date > ev[j].date
		}
		if ev[i].ref != ev[j].ref {
			return ev[i].ref < ev[j].ref
		}
		return ev[i].order > ev[j].order
	})
}

// docDate는 문서가 처음 정해진 날짜: date, 없으면 LOG ID의 날짜.
func docDate(d *wiki.Doc) string {
	if v := d.Meta.Get("date"); v != "" && !strings.HasPrefix(v, "YYYY") {
		return v
	}
	if strings.HasPrefix(d.ID, "LOG-") && len(d.ID) >= 12 {
		s := d.ID[4:12]
		return s[:4] + "-" + s[4:6] + "-" + s[6:]
	}
	return ""
}

// entryText는 이력 항목 한 줄 설명.
func entryText(e *wiki.Entry) string {
	var parts []string
	for _, f := range e.Fields {
		old := f.Old
		if !f.HadOld || old == "" {
			old = "-"
		}
		if old == f.New {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s→%s", f.Key, old, f.New))
	}
	if e.Target > 0 {
		parts = append(parts, fmt.Sprintf(T("reverted %d"), e.Target))
	}
	if e.HasText && len(e.Fields) == 0 && e.Target == 0 {
		parts = append(parts, T("body"))
	}
	text := T(e.Kind)
	if len(parts) > 0 {
		text += ": " + strings.Join(parts, ", ")
	}
	if e.Note != "" {
		text += " — " + e.Note
	}
	if e.Approved != "" {
		text += T(" (approved)")
	}
	if e.State == wiki.StatePending {
		text += T(" [pending]")
	}
	return text
}

func historyEvents(w *wiki.Wiki, d *wiki.Doc, ref string) []logEvent {
	h, err := w.LoadHistory(d)
	if err != nil {
		return []logEvent{{ref: ref, what: T("cannot read the history file: ") + err.Error()}}
	}
	var out []logEvent
	for _, e := range h.Entries {
		out = append(out, logEvent{date: e.Date, ref: ref, what: entryText(e), order: e.N})
	}
	return out
}

func cmdLog(e *Env) int {
	fs := newFlags(e, "log")
	n := fs.Int("n", 30, "lines to show (0 = all)")
	all := fs.Bool("all", false, "every scope")
	sessions := fs.Bool("sessions", false, "include session LOGs")
	saves := fs.Bool("saves", false, "list saves (llmw save), newest first")
	args, err := parse(fs, e.Args)
	if err != nil || len(args) > 1 {
		fmt.Fprintln(e.Err, T("usage: llmw log [<ID>] [-n 30] [--all] [--sessions] [--saves]"))
		return ExitUsage
	}
	if *saves {
		return logSaves(e, *n)
	}
	if len(args) == 1 {
		e.Args = args
		return logDoc(e, args[0])
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	var ev []logEvent
	for _, s := range w.Scopes {
		if !*all && s.Key != r.Key && s.Key != wiki.Common {
			continue
		}
		for _, d := range s.Docs {
			ref := wiki.Ref(d, r.Key)
			isLog := d.Folder == "sessions"
			if isLog && !*sessions {
				continue
			}
			if date := docDate(d); date != "" {
				what := fmt.Sprintf(T("recorded [%s] %s"), d.Status, d.Title)
				if isLog {
					what = T("session — ") + d.Summary
				}
				ev = append(ev, logEvent{date: date, ref: ref, what: what})
			}
			if !isLog {
				ev = append(ev, historyEvents(w, d, ref)...)
			}
		}
	}
	sortEvents(ev)
	if len(ev) == 0 {
		fmt.Fprintln(e.Out, T("no records"))
		return ExitOK
	}
	shown := ev
	if *n > 0 && len(ev) > *n {
		shown = ev[:*n]
	}
	for _, x := range shown {
		fmt.Fprintf(e.Out, "%s %s %s\n", orDash(x.date), x.ref, x.what)
	}
	if len(shown) < len(ev) {
		fmt.Fprintf(e.Out, T("(%d line(s) left out — -n 0 shows all)\n"), len(ev)-len(shown))
	}
	return ExitOK
}

func orDash(s string) string {
	if s == "" {
		return "----------"
	}
	return s
}

// chain은 대체 사슬: 가장 옛 결정부터 지금 유효한 결정까지.
func chain(w *wiki.Wiki, d *wiki.Doc) []*wiki.Doc {
	seen := map[*wiki.Doc]bool{d: true}
	back := []*wiki.Doc{}
	cur := d
	for {
		var prev *wiki.Doc
		for _, id := range cur.Meta["supersedes"].Items() {
			if p := w.Resolve(id, cur.Scope); p != nil && !seen[p] {
				prev = p
				break
			}
		}
		if prev == nil {
			break
		}
		seen[prev] = true
		back = append([]*wiki.Doc{prev}, back...)
		cur = prev
	}
	out := append(back, d)
	cur = d
	for {
		next := w.Resolve(cur.Meta.Get("superseded_by"), cur.Scope)
		if cur.Meta.Get("superseded_by") == "" || next == nil || seen[next] {
			break
		}
		seen[next] = true
		out = append(out, next)
		cur = next
	}
	return out
}

func logDoc(e *Env, id string) int {
	r, w, d, code := e.docArg(id)
	if d == nil {
		return code
	}
	here := r.Key
	fmt.Fprintf(e.Out, "%s [%s] %s — %s\n", wiki.Ref(d, here), d.Status, d.Title, d.Summary)
	if c := chain(w, d); len(c) > 1 {
		var parts []string
		for _, x := range c {
			parts = append(parts, fmt.Sprintf("%s(%s)", wiki.Ref(x, here), x.Status))
		}
		fmt.Fprintln(e.Out, T("lineage: ")+strings.Join(parts, " → "))
	}
	if a := d.Meta.Get("answered_by"); a != "" {
		fmt.Fprintln(e.Out, T("answer: ")+a)
	}

	var ev []logEvent
	ref := wiki.Ref(d, here)
	if date := docDate(d); date != "" {
		ev = append(ev, logEvent{date: date, ref: ref, what: T("recorded")})
	}
	ev = append(ev, historyEvents(w, d, ref)...)
	var related []string
	for _, b := range w.Backlinks(d) {
		bref := wiki.Ref(b, here)
		if b.Folder == "sessions" {
			ev = append(ev, logEvent{date: docDate(b), ref: bref, what: T("session — ") + b.Summary})
			continue
		}
		related = append(related, bref+"("+b.Status+")")
	}
	sortEvents(ev)
	fmt.Fprintln(e.Out)
	for _, x := range ev {
		fmt.Fprintf(e.Out, "%s %s %s\n", orDash(x.date), x.ref, x.what)
	}
	if len(related) > 0 {
		fmt.Fprintln(e.Out, T("\ndocuments that point here: ")+strings.Join(related, ", "))
	}
	return ExitOK
}

// logSaves는 저장 기록을 최근 것부터 보여 준다.
func logSaves(e *Env, n int) int {
	r, _, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := openStore(r.Root)
	if err != nil {
		return e.fail(err)
	}
	if st.Last() == nil {
		fmt.Fprintln(e.Out, T("nothing saved yet (llmw save)"))
		return ExitOK
	}
	shown := 0
	for i := len(st.Saves) - 1; i >= 0; i-- {
		if n > 0 && shown == n {
			fmt.Fprintf(e.Out, T("… %d more omitted (-n 0 shows all)\n"), i+1)
			break
		}
		sv := st.Saves[i]
		src := ""
		if sv.Source != "" {
			src = " [" + sv.Source + "]"
		}
		fmt.Fprintf(e.Out, T("save %d · %s · %s · %s (%d file(s))%s\n"), sv.N, sv.Date, sv.By, sv.Message, len(sv.Files), src)
		shown++
	}
	return ExitOK
}
