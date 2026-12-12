package viewer

// 저장 기록·버전 화면 (위키 SPEC-viewer-history). 모두 읽기만 한다: .llmw/saves와 objects를 읽고, 위키를 바꾸지 않는다.

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

const (
	savesPerPage = 50
	diffMaxLines = 2000
)

// diffLine은 변경 화면의 한 줄. Kind: "hunk", "ctx", "del", "add".
type diffLine struct {
	Kind, Mark, Text string
	Line             int
}

// fileDiff는 파일 하나의 변경.
type fileDiff struct {
	Op, OpLabel, Path, Anchor string
	Doc                       *docRow
	Lines                     []diffLine
	Added, Removed, Hidden    int  // Hidden: 너무 길어 보이지 않은 줄 수
	Generated                 bool // INDEX.md: 접어 둔다
}

type saveRow struct {
	N                    int
	Href, Date, By, Msg  string
	Source               string
	Added, Changed, Gone int
}

type savesView struct {
	Rows               []saveRow
	Total, Unsaved     int
	Scope              string
	Scopes             []option
	Page, Pages        int
	PrevHref, NextHref string
}

type saveView struct {
	Only               *docRow // 한 문서만 볼 때
	Now                bool
	Save               saveRow
	Files              []fileDiff
	PrevHref, NextHref string
}

type versionRow struct {
	N                    int // 0 = 지금(저장 전)
	Label, Date, By, Msg string
	SaveHref, AtHref     string
	Op                   string
	Added, Removed       int
	Restore              string // AI에게 건넬 되돌리기 명령
}

type versionsView struct {
	Self           string // 이 화면 주소 (/history?doc=...)
	Doc            docRow
	Scope          scopeNav
	Path           string
	Rows           []versionRow
	From, To       []option
	Diff           *fileDiff
	FromN, ToLabel string
	At             *versionRow
	AtHTML         template.HTML
	Finished       bool
}

func opLabel(op string) string {
	switch op {
	case store.Added:
		return T("added")
	case store.Deleted:
		return T("deleted")
	}
	return T("changed")
}

// makeDiff는 old → cur 변경을 화면 줄로 바꾼다.
func makeDiff(old, cur string) ([]diffLine, int, int, int) {
	var out []diffLine
	added, removed, hidden := 0, 0, 0
	ln := 0
	for _, l := range strings.Split(strings.TrimSuffix(store.LineDiff(old, cur, 3), "\n"), "\n") {
		if l == "" {
			continue
		}
		var d diffLine
		switch l[0] {
		case '@':
			n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(l, "@@")))
			ln = n
			d = diffLine{Kind: "hunk", Line: n}
		case '-':
			removed++
			d = diffLine{Kind: "del", Mark: "-", Text: l[1:], Line: ln}
			ln++
		case '+':
			added++
			d = diffLine{Kind: "add", Mark: "+", Text: l[1:]}
		default:
			d = diffLine{Kind: "ctx", Mark: " ", Text: l[1:], Line: ln}
			ln++
		}
		if len(out) >= diffMaxLines {
			if d.Kind != "hunk" {
				hidden++
			}
			continue
		}
		out = append(out, d)
	}
	return out, added, removed, hidden
}

func (s *Server) openStore(w http.ResponseWriter) *store.Store {
	st, err := store.Open(s.Root)
	if err != nil {
		http.Error(w, T("cannot read the save records: ")+err.Error(), http.StatusInternalServerError)
		return nil
	}
	return st
}

func readHash(st *store.Store, h string) (string, error) {
	if h == "" {
		return "", nil
	}
	b, err := st.Read(h)
	return wiki.NormalizeNewlines(string(b)), err
}

// readNow는 위키 폴더의 지금 내용. 경로는 저장 기록이나 문서 목록에서 온 것만 쓴다.
func (s *Server) readNow(p string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p)))
	if err != nil {
		return "", false
	}
	return wiki.NormalizeNewlines(string(b)), true
}

func saveRowOf(sv *store.Save) saveRow {
	r := saveRow{N: sv.N, Href: "/history/" + strconv.Itoa(sv.N), Date: sv.Date, By: sv.By, Msg: sv.Message, Source: sv.Source}
	for _, f := range sv.Files {
		switch f.Op {
		case store.Added:
			r.Added++
		case store.Deleted:
			r.Gone++
		default:
			r.Changed++
		}
	}
	return r
}

// inScope는 경로가 범위 key에 드는지.
func inScope(p, key string) bool {
	if key == wiki.Common {
		return !strings.HasPrefix(p, "projects/")
	}
	return strings.HasPrefix(p, "projects/"+key+"/")
}

// history는 변경 기록 화면 하나: 문서를 고르면(?doc=<범위>:<ID>) 그 문서의 버전만, 아니면 위키 전체의 저장.
func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if doc := q.Get("doc"); doc != "" {
		key, id, ok := strings.Cut(doc, ":")
		if !ok {
			key, id = wiki.Common, doc
		}
		s.versions(w, r, key, id)
		return
	}
	wk := s.load(w)
	if wk == nil {
		return
	}
	st := s.openStore(w)
	if st == nil {
		return
	}
	v := savesView{Scope: q.Get("scope"), Page: 1}
	if v.Scope != "" && wk.Scope(v.Scope) == nil {
		notFound(w, T("project ")+v.Scope)
		return
	}
	if ch, err := st.Changes(); err == nil {
		v.Unsaved = len(ch)
	}
	var list []*store.Save
	for i := len(st.Saves) - 1; i >= 0; i-- {
		sv := st.Saves[i]
		if v.Scope != "" {
			hit := false
			for _, f := range sv.Files {
				if inScope(f.Path, v.Scope) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		list = append(list, sv)
	}
	v.Total = len(list)
	v.Pages = (len(list) + savesPerPage - 1) / savesPerPage
	if p, err := strconv.Atoi(q.Get("page")); err == nil && p > 1 {
		v.Page = p
	}
	if v.Page > v.Pages && v.Pages > 0 {
		v.Page = v.Pages
	}
	pageHref := func(n int) string {
		u := url.Values{}
		if v.Scope != "" {
			u.Set("scope", v.Scope)
		}
		if n > 1 {
			u.Set("page", strconv.Itoa(n))
		}
		if len(u) == 0 {
			return "/history"
		}
		return "/history?" + u.Encode()
	}
	if v.Page > 1 {
		v.PrevHref = pageHref(v.Page - 1)
	}
	if v.Page < v.Pages {
		v.NextHref = pageHref(v.Page + 1)
	}
	lo := (v.Page - 1) * savesPerPage
	for i := lo; i < len(list) && i < lo+savesPerPage; i++ {
		v.Rows = append(v.Rows, saveRowOf(list[i]))
	}
	v.Scopes = options(scopeKeys(wk), func(k string) string { return k }, v.Scope)
	p := s.base(wk, T("history"), v.Scope)
	p.Body = v
	s.render(w, "saves", p)
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	st := s.openStore(w)
	if st == nil {
		return
	}
	arg := r.PathValue("n")
	v := saveView{}
	only := ""
	if doc := r.URL.Query().Get("doc"); doc != "" {
		key, id, ok := strings.Cut(doc, ":")
		if !ok {
			key, id = wiki.Common, doc
		}
		d := wk.Resolve(key+":"+id, key)
		if d == nil {
			notFound(w, doc)
			return
		}
		row := rowOf(d, wiki.Common)
		v.Only, only = &row, d.Path
	}
	link := func(n string) string {
		if v.Only != nil {
			return "/history/" + n + "?doc=" + url.QueryEscape(docKey(*v.Only))
		}
		return "/history/" + n
	}
	var files []store.File
	var before map[string]string
	read := func(f store.File) (string, error) { return readHash(st, f.Hash) }
	if arg == "now" {
		v.Now = true
		ch, err := st.Changes()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		files, before = ch, st.Tree(0)
		read = func(f store.File) (string, error) {
			if f.Op == store.Deleted {
				return "", nil
			}
			t, _ := s.readNow(f.Path)
			return t, nil
		}
		if last := st.Last(); last != nil {
			v.PrevHref = link(strconv.Itoa(last.N))
		}
	} else {
		n, err := strconv.Atoi(arg)
		sv := st.Get(n)
		if err != nil || sv == nil {
			notFound(w, T("save ")+arg)
			return
		}
		v.Save = saveRowOf(sv)
		files, before = sv.Files, st.Before(n)
		for i, o := range st.Saves {
			if o.N == n {
				if i > 0 {
					v.PrevHref = link(strconv.Itoa(st.Saves[i-1].N))
				}
				if i < len(st.Saves)-1 {
					v.NextHref = link(strconv.Itoa(st.Saves[i+1].N))
				} else {
					v.NextHref = link("now")
				}
			}
		}
	}
	for i, f := range files {
		if only != "" && f.Path != only {
			continue
		}
		old, err := readHash(st, before[f.Path])
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cur, err := read(f)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fd := fileDiff{Op: f.Op, OpLabel: opLabel(f.Op), Path: f.Path, Anchor: "f" + strconv.Itoa(i+1),
			Generated: filepath.Base(f.Path) == "INDEX.md"}
		fd.Lines, fd.Added, fd.Removed, fd.Hidden = makeDiff(old, cur)
		if d := wk.DocByPath(f.Path); d != nil {
			row := rowOf(d, wiki.Common)
			fd.Doc = &row
		}
		v.Files = append(v.Files, fd)
	}
	title := T("unsaved changes")
	if !v.Now {
		title = fmt.Sprintf(T("save %d"), v.Save.N)
	}
	p := s.base(wk, title, "")
	p.Body = v
	s.render(w, "save", p)
}

// docVersions는 문서 경로가 바뀐 저장 (오래된 것부터).
func docVersions(st *store.Store, p string) []*store.Save {
	var out []*store.Save
	for _, sv := range st.Saves {
		for _, f := range sv.Files {
			if f.Path == p {
				out = append(out, sv)
				break
			}
		}
	}
	return out
}

func fileOf(sv *store.Save, p string) store.File {
	for _, f := range sv.Files {
		if f.Path == p {
			return f
		}
	}
	return store.File{}
}

func (s *Server) versions(w http.ResponseWriter, r *http.Request, key, id string) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	sc := wk.Scope(key)
	if sc == nil {
		notFound(w, T("project ")+key)
		return
	}
	d := wk.Resolve(key+":"+id, key)
	if d == nil {
		notFound(w, key+":"+id)
		return
	}
	st := s.openStore(w)
	if st == nil {
		return
	}
	ref := wiki.Ref(d, wiki.Common)
	self := "/history?doc=" + url.QueryEscape(d.Scope+":"+d.ID)
	v := versionsView{Self: self, Doc: rowOf(d, key), Scope: navOf(sc, key), Path: d.Path, Finished: wiki.Finished[d.Status]}
	vs := docVersions(st, d.Path)
	nowText, _ := s.readNow(d.Path)
	lastHash := st.Tree(0)[d.Path]
	unsaved := lastHash == "" || store.HashBytes([]byte(nowText)) != lastHash
	if lastHash != "" && unsaved {
		// 줄 끝만 다른 경우는 바뀐 것으로 보지 않는다.
		if old, err := readHash(st, lastHash); err == nil && old == nowText {
			unsaved = false
		}
	}
	// 각 버전의 내용 (해시), 오래된 것부터.
	hashes := map[int]string{}
	prev := ""
	var rows []versionRow
	for _, sv := range vs {
		f := fileOf(sv, d.Path)
		hashes[sv.N] = f.Hash
		row := versionRow{N: sv.N, Label: fmt.Sprintf(T("save %d"), sv.N), Date: sv.Date, By: sv.By, Msg: sv.Message,
			SaveHref: "/history/" + strconv.Itoa(sv.N) + "?doc=" + url.QueryEscape(d.Scope+":"+d.ID), Op: opLabel(f.Op)}
		if f.Op != store.Deleted {
			row.AtHref = self + "&at=" + strconv.Itoa(sv.N)
			row.Restore = fmt.Sprintf("llmw restore %s --save %d", ref, sv.N)
		}
		oldT, _ := readHash(st, prev)
		newT, _ := readHash(st, f.Hash)
		_, row.Added, row.Removed, _ = makeDiff(oldT, newT)
		prev = f.Hash
		rows = append(rows, row)
	}
	if unsaved {
		row := versionRow{Label: T("now (not saved)"), Op: T("changed"), SaveHref: "/history/now?doc=" + url.QueryEscape(d.Scope+":"+d.ID)}
		oldT, _ := readHash(st, prev)
		_, row.Added, row.Removed, _ = makeDiff(oldT, nowText)
		rows = append(rows, row)
	}
	for i := len(rows) - 1; i >= 0; i-- {
		v.Rows = append(v.Rows, rows[i])
	}
	q := r.URL.Query()
	text := func(n int) string { // 0 = 지금
		if n == 0 {
			return nowText
		}
		t, _ := readHash(st, hashes[n])
		return t
	}
	valid := func(n int) bool {
		if n == 0 {
			return unsaved
		}
		_, ok := hashes[n]
		return ok
	}
	if at := q.Get("at"); at != "" {
		n, err := strconv.Atoi(at)
		if err != nil || n == 0 || !valid(n) || hashes[n] == "" {
			notFound(w, T("save ")+at)
			return
		}
		for i := range v.Rows {
			if v.Rows[i].N == n {
				v.At = &v.Rows[i]
			}
		}
		_, body := wiki.ParseFrontMatter(text(n))
		h, _ := Render(body, &linker{wk: wk, scope: key, dir: filepath.ToSlash(filepath.Dir(d.Path))})
		v.AtHTML = template.HTML(h)
	}
	// 비교: 기본은 바로 앞 버전 ↔ 가장 새 버전.
	parse := func(s string, def int) (int, bool) {
		if s == "" {
			return def, true
		}
		if s == "now" {
			return 0, unsaved
		}
		n, err := strconv.Atoi(s)
		return n, err == nil && n > 0 && valid(n)
	}
	defTo, defFrom := -1, -1
	if len(rows) > 0 {
		defTo = rows[len(rows)-1].N
	}
	if len(rows) > 1 {
		defFrom = rows[len(rows)-2].N
	}
	from, ok1 := parse(q.Get("from"), defFrom)
	to, ok2 := parse(q.Get("to"), defTo)
	if !ok1 || !ok2 {
		notFound(w, T("version"))
		return
	}
	opts := func(cur int) []option {
		var out []option
		for _, row := range v.Rows {
			val := strconv.Itoa(row.N)
			if row.N == 0 {
				val = "now"
			}
			out = append(out, option{Value: val, Label: row.Label + " · " + row.Date, Selected: row.N == cur})
		}
		return out
	}
	v.From, v.To = opts(from), opts(to)
	if from >= 0 && to >= 0 && len(rows) > 1 && v.At == nil {
		oldT, newT := text(from), text(to)
		fd := fileDiff{Path: d.Path}
		fd.Lines, fd.Added, fd.Removed, fd.Hidden = makeDiff(oldT, newT)
		v.Diff = &fd
	}
	p := s.base(wk, d.ID+" "+T("history"), key)
	p.Body = v
	s.render(w, "versions", p)
}

// ---- 수정 이력 (끝맺은 문서, ADR-0006) ----

type historyRow struct {
	N                        int
	Date, Kind, Actor, Note  string
	Fields, Approved, Revert string
	Pending                  bool
}

func historyRows(wk *wiki.Wiki, d *wiki.Doc) []historyRow {
	h, err := wk.LoadHistory(d)
	if err != nil {
		return nil
	}
	ref := wiki.Ref(d, wiki.Common)
	var out []historyRow
	for i := len(h.Entries) - 1; i >= 0; i-- {
		e := h.Entries[i]
		row := historyRow{N: e.N, Date: e.Date, Kind: T(e.Kind), Actor: e.Actor, Note: e.Note, Approved: e.Approved,
			Pending: e.State == wiki.StatePending}
		var fs []string
		for _, f := range e.Fields {
			old := f.Old
			if !f.HadOld {
				old = "-"
			}
			fs = append(fs, fmt.Sprintf("%s: %s → %s", f.Key, old, f.New))
		}
		row.Fields = strings.Join(fs, "; ")
		if e.Kind != wiki.KindFinish {
			row.Revert = fmt.Sprintf("llmw revert %s %d", ref, e.N)
		}
		out = append(out, row)
	}
	return out
}

// savedCount는 저장 기록에서 문서 경로가 바뀐 저장 수.
func savedCount(root, p string) int {
	st, err := store.Open(root)
	if err != nil {
		return 0
	}
	return len(docVersions(st, p))
}

// docKey는 문서 행의 <범위>:<ID> (공용도 common:을 붙인다).
func docKey(r docRow) string {
	if strings.Contains(r.Ref, ":") {
		return r.Ref
	}
	return wiki.Common + ":" + r.Ref
}
