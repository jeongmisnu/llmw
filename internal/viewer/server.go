// Package viewer는 사용자가 위키를 브라우저로 읽는 읽기 전용 웹 뷰어다 (ADR-0009).
// 위키 문서를 바꾸는 코드는 없다. 쓰는 곳은 테마 설정(themepage.go)과 검색 사전 후보 확인(dictpage.go) 둘뿐이다. 요청마다 위키를 다시 읽어 최신 내용을 보여준다.
package viewer

import (
	"embed"
	"fmt"
	"github.com/jeongmisnu/llmw/internal/approval"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/learn"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

//go:embed assets
var assets embed.FS

// Server는 위키 하나를 보여준다.
type Server struct {
	Root    string
	Version string
	// ThemeFlag는 serve --theme 값 (프리셋 이름). 비면 설정을 따른다.
	ThemeFlag string
	// UserConfig는 사용자 설정 파일 (theme 줄을 읽고, 테마 화면이 저장한다). 비면 읽지 않는다.
	UserConfig string
	// Local은 이 컴퓨터에서만 열린 뷰어인지 (serve가 정한다). 아니면 테마 화면이 저장하지 않는다.
	Local bool
	token string
	tmpl  *template.Template
}

// New는 뷰어를 만든다.
func New(root, version string) (*Server, error) {
	t, err := template.New("").Funcs(funcs).ParseFS(assets, "assets/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{Root: root, Version: version, UserConfig: i18n.ConfigFile(nil), token: newToken(), tmpl: t}, nil
}

// Handler는 라우팅된 http.Handler. 쓰기 메서드는 모두 405.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "assets")
	mux.HandleFunc("GET /static/theme.css", s.themeCSS)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /s/{key}", s.scope)
	mux.HandleFunc("GET /s/{key}/list/{group}", s.list)
	mux.HandleFunc("GET /d/{key}/{id}", s.doc)
	mux.HandleFunc("GET /search", s.search)
	mux.HandleFunc("GET /graph", s.graphPage)
	mux.HandleFunc("GET /theme", s.themePage)
	mux.HandleFunc("POST /theme", s.saveTheme)
	mux.HandleFunc("GET /dict", s.dictPage)
	mux.HandleFunc("POST /dict", s.saveDict)
	mux.HandleFunc("GET /raw/{path...}", s.raw)
	mux.HandleFunc("GET /history", s.history)
	mux.HandleFunc("GET /history/{n}", s.save)
	mux.HandleFunc("GET /settings", s.settings)
	mux.HandleFunc("GET /a/{path...}", s.image)
	return readOnly(mux)
}

// readOnly는 GET·HEAD 외의 요청을 막고 보안 헤더를 붙인다. 스크립트는 내장 파일만 있다.
// 예외는 둘: POST /theme은 사용자 설정 파일의 theme 줄만 쓰고 (themepage.go),
// POST /dict는 모인 후보를 검색 사전에 더하거나 버린다 (dictpage.go). 위키 문서는 어느 쪽도 바꾸지 않는다.
func readOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin") // no-referrer면 브라우저가 폼 POST의 Origin을 "null"로 보내 테마 저장이 거부된다
		h.Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !(r.Method == http.MethodPost && (r.URL.Path == "/theme" || r.URL.Path == "/dict")) {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, T("read-only viewer: only AI changes the wiki, through llmw"), http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- 화면 데이터 ----

type scopeNav struct {
	Key, Title, Status string
	Docs, Open         int
	Current            bool
}

type page struct {
	Title    string
	Version  string
	Root     string
	Nav      []scopeNav
	Query    string
	Warnings []string
	// ThemeWarnings는 테마 설정 문제 (잘못된 값, 낮은 대비, 읽을 수 없는 CSS 파일).
	ThemeWarnings []string
	// Unreviewed는 사용자가 아직 확인하지 않은 끝맺은 문서 변경, Asked는 AI의 허락 요청 (SPEC-approval-grants).
	// 뷰어는 보여 주기만 한다: 허락은 사용자의 터미널에서만 (뷰어 요청은 같은 컴퓨터의 AI도 보낼 수 있어서).
	Unreviewed []approval.Change
	Asked      []approval.Request
	Body       any
}

// linkRow는 연결된 문서 한 줄. Via는 어디서 가리키는지 (머리말 필드 이름 또는 "본문").
type linkRow struct {
	docRow
	Via    string
	Broken bool
}

// via는 src가 target을 어디서 가리키는지.
func via(wk *wiki.Wiki, src, target *wiki.Doc) string {
	var out []string
	for _, f := range wiki.RelationFields {
		for _, v := range src.Meta[f].Items() {
			if hit := wk.Resolve(v, src.Scope); hit == target {
				if l, ok := metaLabels[f]; ok {
					out = append(out, l())
				} else {
					out = append(out, f)
				}
				break
			}
		}
	}
	if body, err := wk.Body(src); err == nil {
		for _, m := range wikiRE.FindAllStringSubmatch(body, -1) {
			if wk.Resolve(m[1], src.Scope) == target {
				out = append(out, T("body"))
				break
			}
		}
	}
	return strings.Join(out, ", ")
}

func outgoing(wk *wiki.Wiki, d *wiki.Doc, here string) []linkRow {
	var out []linkRow
	seen := map[*wiki.Doc]bool{}
	for _, t := range d.Links {
		hit := wk.Resolve(t, d.Scope)
		if hit == nil {
			out = append(out, linkRow{docRow: docRow{Ref: t, ID: t}, Broken: true})
			continue
		}
		if hit == d || seen[hit] {
			continue
		}
		seen[hit] = true
		out = append(out, linkRow{docRow: rowOf(hit, here), Via: via(wk, d, hit)})
	}
	return out
}

func incoming(wk *wiki.Wiki, d *wiki.Doc, here string) []linkRow {
	var out []linkRow
	for _, src := range wk.Backlinks(d) {
		if src != d {
			out = append(out, linkRow{docRow: rowOf(src, here), Via: via(wk, src, d)})
		}
	}
	return out
}

type docRow struct {
	Ref, Href, ID, Title, Status, Summary, Kind string
	Date                                        string // updated 또는 date (YYYY-MM-DD)
}

// docDate는 문서의 마지막 날짜: updated가 있으면 그것, 없으면 date.
func docDate(d *wiki.Doc) string {
	if v := d.Meta.Get("updated"); v != "" {
		return v
	}
	return d.Meta.Get("date")
}

// recent는 날짜가 있는 문서를 최신순으로 n개 (세션 기록 제외).
func recent(ds []*wiki.Doc, here string, n int) []docRow {
	var with []*wiki.Doc
	for _, d := range ds {
		if d.Folder != "sessions" && docDate(d) != "" {
			with = append(with, d)
		}
	}
	sort.SliceStable(with, func(i, j int) bool {
		if a, b := docDate(with[i]), docDate(with[j]); a != b {
			return a > b
		}
		return nodeKey(with[i]) < nodeKey(with[j])
	})
	if len(with) > n {
		with = with[:n]
	}
	return rows(with, here)
}

type group struct {
	Name, Note string
	Rows       []docRow
	Collapsed  bool
	Slug       string // 전체 목록 주소의 마지막 칸 (list.go)
	Total      int    // 자르기 전 개수
	More       string // 잘렸으면 전체 목록 주소
}

type scopeView struct {
	Key, Title, Status, Summary string
	Project                     template.HTML // PROJECT.md 본문
	CodePath                    string
	Groups                      []group
	Projects                    []projectCard // common일 때만
	Attention                   []group       // common일 때만: 모든 범위의 열린 질문과 초안·제안 (사용자가 판단할 것)
	Recent                      []docRow      // 최근 바뀐 문서
	Stats                       []stat
	DictCandidates              int // common일 때만: 확인을 기다리는 검색 사전 후보
}

// stat은 첫 화면 숫자 한 칸.
type stat struct {
	Label, Href, Class string
	N                  int
}

type metaRow struct {
	Key   string
	Value template.HTML
}

type docView struct {
	Doc               docRow
	Scope             scopeNav
	Path              string
	Meta              []metaRow
	TOC               []Heading
	HTML              template.HTML
	Outgoing          []linkRow // 이 문서가 가리키는 문서
	Incoming          []linkRow // 이 문서를 가리키는 문서
	OutTotal, InTotal int       // 자르기 전 개수 (list.go)
	OutRest, InRest   []linkRow // listMax를 넘은 나머지: 그 자리에서 펼친다
	Banner            template.HTML
	History           string
	Changes           []historyRow // 끝맺은 문서의 수정 이력, 최신순
	Versions          int          // 이 문서가 바뀐 저장 수
	Graph             template.HTML
	GraphHref         string
}

type option struct {
	Value, Label string
	Selected     bool
}

type searchView struct {
	Query                 string
	Filtered              bool // 검색어나 필터가 하나라도 있음
	Terms                 []string
	Hits                  []searchHit
	Scopes, Kinds, Status []option
}

type graphView struct {
	SVG          template.HTML
	Nodes, Edges int
	Legend       []legendItem
	Scopes       []option
	Scope, Focus string
	FocusDoc     *docRow
	Depth        int
	Logs, Hidden bool
}

var funcs = template.FuncMap{
	"statusLabel": statusLabel,
	"t":           T,
	"docKey":      docKey,
	"lang":        i18n.Lang,
}

var statusNames = map[string]string{
	"confirmed": "confirmed", "draft": "draft", "proposed": "proposed", "open": "open", "answered": "answered",
	"done": "done", "superseded": "superseded", "deprecated": "deprecated", "active": "active", "paused": "paused",
}

func statusLabel(s string) string {
	if n, ok := statusNames[s]; ok {
		return T(n)
	}
	return s
}

var kindNames = map[string]string{"decisions": "ADR", "specs": "SPEC", "plans": "PLAN",
	"questions": "Q", "sessions": "LOG", "archive": "archive"}

// ---- 처리 ----

func (s *Server) load(w http.ResponseWriter) *wiki.Wiki {
	wk, err := wiki.Load(s.Root)
	if err != nil {
		http.Error(w, T("cannot read the wiki: ")+err.Error(), http.StatusInternalServerError)
		return nil
	}
	return wk
}

func (s *Server) render(w http.ResponseWriter, name string, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) base(wk *wiki.Wiki, title, current string) page {
	p := page{Title: title, Version: s.Version, Root: s.Root, Warnings: wk.Warnings}
	th := s.Theme()
	_, cssWarns := th.CSS()
	p.ThemeWarnings = append(th.Warnings, cssWarns...)
	p.Unreviewed, _ = approval.Unseen(s.Root)
	if st, err := approval.Load(s.Root); err == nil {
		p.Asked = st.Requests
	}
	for _, sc := range wk.Scopes {
		p.Nav = append(p.Nav, navOf(sc, current))
	}
	return p
}

func navOf(sc *wiki.Scope, current string) scopeNav {
	n := scopeNav{Key: sc.Key, Title: T("common"), Status: sc.Meta.Get("status"), Docs: len(sc.Docs),
		Open: len(sc.Group().OpenQuestions), Current: sc.Key == current}
	if sc.Key != wiki.Common {
		n.Title = sc.Meta.Get("title")
		if n.Title == "" {
			n.Title = sc.Key
		}
	}
	return n
}

func docHref(d *wiki.Doc) string {
	return "/d/" + url.PathEscape(d.Scope) + "/" + url.PathEscape(d.ID)
}

func rowOf(d *wiki.Doc, here string) docRow {
	return docRow{Ref: wiki.Ref(d, here), Href: docHref(d), ID: d.ID, Title: d.Title,
		Status: d.Status, Summary: d.Summary, Kind: T(kindNames[d.Folder]), Date: docDate(d)}
}

func rows(ds []*wiki.Doc, here string) []docRow {
	out := make([]docRow, 0, len(ds))
	for _, d := range ds {
		out = append(out, rowOf(d, here))
	}
	return out
}

func notFound(w http.ResponseWriter, what string) {
	http.Error(w, what+T(" not found"), http.StatusNotFound)
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	s.showScope(w, wiki.Common)
}

func (s *Server) scope(w http.ResponseWriter, r *http.Request) {
	s.showScope(w, r.PathValue("key"))
}

func (s *Server) showScope(w http.ResponseWriter, key string) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	sc := wk.Scope(key)
	if sc == nil {
		notFound(w, T("project ")+key)
		return
	}
	v := scopeView{Key: sc.Key, Title: T("common (applies to every project)")}
	if key == wiki.Common {
		var all []*wiki.Doc
		confirmed := 0
		for _, o := range wk.Scopes {
			if o.Key != wiki.Common {
				v.Projects = append(v.Projects, projectCard{navOf(o, ""), o.Meta.Get("summary")})
			}
			confirmed += len(o.Group().Confirmed)
			all = append(all, o.Docs...)
		}
		v.Attention = clip(attention(wk), wiki.Common)
		v.Recent = recent(all, wiki.Common, 8)
		v.DictCandidates = len(learn.Candidates(wk))
		v.Stats = []stat{
			{Label: T("open questions"), N: v.Attention[0].Total, Href: "#attention", Class: "st-open"},
			{Label: T("in progress"), N: v.Attention[1].Total, Href: "#attention", Class: "st-draft"},
			{Label: T("confirmed"), N: confirmed, Href: "/search?status=confirmed", Class: "st-confirmed"},
			{Label: T("projects"), N: len(v.Projects), Href: "#projects"},
		}
	} else {
		n := navOf(sc, key)
		v.Title, v.Status, v.Summary = n.Title, n.Status, sc.Meta.Get("summary")
		v.CodePath = sc.Meta.Get("code_path")
		if text, err := store.ReadFile(filepath.Join(sc.Dir, "PROJECT.md")); err == nil {
			_, body := wiki.ParseFrontMatter(wiki.NormalizeNewlines(string(text)))
			h, _ := Render(body, &linker{wk: wk, scope: key, dir: "projects/" + key})
			v.Project = template.HTML(h)
		}
	}
	if key != wiki.Common {
		v.Recent = recent(sc.Docs, key, 5)
	}
	v.Groups = clip(scopeGroups(sc, key), key)
	p := s.base(wk, v.Title, key)
	p.Body = v
	s.render(w, "scope", p)
}

type projectCard struct {
	scopeNav
	Summary string
}

func (s *Server) doc(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	key, id := r.PathValue("key"), r.PathValue("id")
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
	body, err := wk.Body(d)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lk := &linker{wk: wk, scope: key, dir: path.Dir(d.Path)}
	h, toc := Render(body, lk)
	v := docView{Doc: rowOf(d, key), Scope: navOf(sc, key), Path: d.Path, HTML: template.HTML(h),
		Outgoing: outgoing(wk, d, key), Incoming: incoming(wk, d, key)}
	v.OutTotal, v.InTotal = len(v.Outgoing), len(v.Incoming)
	v.Outgoing, v.OutRest = clipLinks(v.Outgoing)
	v.Incoming, v.InRest = clipLinks(v.Incoming)
	for _, t := range toc {
		if t.Level == 2 || t.Level == 3 {
			v.TOC = append(v.TOC, t)
		}
	}
	v.Meta = metaRows(d, lk)
	switch d.Status {
	case "superseded":
		v.Banner = template.HTML(T("This decision was superseded. ") + string(refsHTML(d.Meta["superseded_by"].Items(), lk)))
	case "deprecated":
		v.Banner = template.HTML(template.HTMLEscapeString(T("This document is deprecated.")))
	case "answered":
		v.Banner = template.HTML(T("answered: ") + string(refsHTML(d.Meta["answered_by"].Items(), lk)))
	}
	if g := buildGraph(wk, GraphOptions{Focus: nodeKey(d), Depth: 1, Logs: true, Hidden: true}); len(g.nodes) > 1 {
		v.Graph = g.svg(320, 260, key, true)
	}
	v.GraphHref = "/graph?focus=" + url.QueryEscape(nodeKey(d))
	hist := filepath.Join(sc.Dir, "history", d.ID+".md")
	if _, err := os.Stat(hist); err == nil {
		rel, _ := filepath.Rel(wk.Root, hist)
		v.History = "/raw/" + filepath.ToSlash(rel)
		v.Changes = historyRows(wk, d)
	}
	v.Versions = savedCount(s.Root, d.Path)
	p := s.base(wk, d.ID+" "+d.Title, key)
	p.Body = v
	s.render(w, "doc", p)
}

// metaLabels는 머리말 필드의 화면 이름. 모르는 필드는 키 그대로 보인다.
var metaLabels = map[string]func() string{
	"date":          func() string { return T("date") },
	"updated":       func() string { return T("updated") },
	"revision":      func() string { return T("revision") },
	"decided_by":    func() string { return T("decided by") },
	"related":       func() string { return T("related") },
	"affects":       func() string { return T("affects") },
	"supersedes":    func() string { return T("supersedes") },
	"superseded_by": func() string { return T("superseded by") },
	"blocks":        func() string { return T("blocks") },
	"answered_by":   func() string { return T("answered by") },
	"source":        func() string { return T("source") },
	"code_path":     func() string { return T("code path") },
}

// metaRows는 머리말을 보여줄 순서로. 관계 필드는 링크로 바꾼다.
func metaRows(d *wiki.Doc, lk *linker) []metaRow {
	skip := map[string]bool{"id": true, "title": true, "summary": true, "status": true}
	isRel := map[string]bool{}
	for _, f := range wiki.RelationFields {
		isRel[f] = true
	}
	keys := make([]string, 0, len(d.Meta))
	for k := range d.Meta {
		if !skip[k] && !d.Meta[k].Empty() {
			keys = append(keys, k)
		}
	}
	order := func(k string) int {
		for i, f := range append([]string{"date", "updated", "revision"}, wiki.RelationFields...) {
			if f == k {
				return i
			}
		}
		return 100
	}
	sort.SliceStable(keys, func(i, j int) bool {
		if order(keys[i]) != order(keys[j]) {
			return order(keys[i]) < order(keys[j])
		}
		return keys[i] < keys[j]
	})
	var out []metaRow
	for _, k := range keys {
		label := k
		if l, ok := metaLabels[k]; ok {
			label = l()
		}
		if isRel[k] {
			out = append(out, metaRow{label, refsHTML(d.Meta[k].Items(), lk)})
		} else {
			out = append(out, metaRow{label, template.HTML(template.HTMLEscapeString(d.Meta[k].String()))})
		}
	}
	return out
}

func refsHTML(ids []string, lk *linker) template.HTML {
	var parts []string
	for _, id := range ids {
		if href, title, ok := lk.WikiLink(id); ok {
			parts = append(parts, fmt.Sprintf(`<a class="wl" href="%s" title="%s">%s</a>`,
				template.HTMLEscapeString(href), template.HTMLEscapeString(title), template.HTMLEscapeString(id)))
		} else {
			parts = append(parts, `<span class="wl broken">`+template.HTMLEscapeString(id)+`</span>`)
		}
	}
	return template.HTML(strings.Join(parts, ", "))
}

func options(values []string, label func(string) string, cur string) []option {
	out := []option{{Value: "", Label: T("all"), Selected: cur == ""}}
	for _, v := range values {
		out = append(out, option{Value: v, Label: label(v), Selected: v == cur})
	}
	return out
}

func scopeKeys(wk *wiki.Wiki) []string {
	var keys []string
	for _, sc := range wk.Scopes {
		keys = append(keys, sc.Key)
	}
	return keys
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	q := r.URL.Query()
	o := SearchOptions{Query: strings.TrimSpace(q.Get("q")), Scope: q.Get("scope"), Kind: q.Get("kind"), Status: q.Get("status")}
	v := searchView{Query: o.Query, Terms: terms(o.Query)}
	v.Filtered = o.Query != "" || o.Scope != "" || o.Kind != "" || o.Status != ""
	v.Hits = search(wk, o)
	v.Scopes = options(scopeKeys(wk), func(k string) string { return k }, o.Scope)
	v.Kinds = options(wiki.Folders, func(k string) string { return T(kindNames[k]) }, o.Kind)
	statuses := make([]string, 0, len(wiki.Statuses))
	for st := range wiki.Statuses {
		statuses = append(statuses, st)
	}
	sort.Strings(statuses)
	v.Status = options(statuses, statusLabel, o.Status)
	p := s.base(wk, T("search: ")+o.Query, "")
	p.Query = o.Query
	p.Body = v
	s.render(w, "search", p)
}

func (s *Server) graphPage(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	q := r.URL.Query()
	o := GraphOptions{Scope: q.Get("scope"), Focus: q.Get("focus"), Logs: q.Get("logs") == "1", Hidden: q.Get("hidden") == "1", Depth: 2}
	if q.Get("depth") == "1" {
		o.Depth = 1
	} else if q.Get("depth") == "3" {
		o.Depth = 3
	}
	if o.Scope != "" && wk.Scope(o.Scope) == nil {
		notFound(w, T("project ")+o.Scope)
		return
	}
	v := graphView{Scope: o.Scope, Focus: o.Focus, Depth: o.Depth, Logs: o.Logs, Hidden: o.Hidden}
	if o.Focus != "" {
		key, id, _ := strings.Cut(o.Focus, ":")
		d := wk.Resolve(key+":"+id, key)
		if d == nil {
			notFound(w, o.Focus)
			return
		}
		row := rowOf(d, wiki.Common)
		v.FocusDoc = &row
	}
	g := buildGraph(wk, o)
	here := o.Scope
	if here == "" {
		here = wiki.Common
	}
	v.SVG = g.svg(1100, 720, here, false)
	v.Nodes, v.Edges, v.Legend = len(g.nodes), len(g.edges), g.legend()
	v.Scopes = options(scopeKeys(wk), func(k string) string { return k }, o.Scope)
	p := s.base(wk, T("document link graph"), o.Scope)
	p.Body = v
	s.render(w, "graph", p)
}

// raw는 위키 안의 마크다운 파일을 글자 그대로 보여준다 (이력 파일, 상대 링크용).
func (s *Server) raw(w http.ResponseWriter, r *http.Request) {
	rel := path.Clean("/" + r.PathValue("path"))[1:]
	if !strings.HasSuffix(rel, ".md") || rel == "" {
		notFound(w, rel)
		return
	}
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			notFound(w, rel)
			return
		}
	}
	full := filepath.Join(s.Root, filepath.FromSlash(rel))
	root, err1 := filepath.EvalSymlinks(s.Root)
	real, err2 := filepath.EvalSymlinks(full)
	if err1 != nil || err2 != nil || !strings.HasPrefix(real, root+string(filepath.Separator)) {
		notFound(w, rel)
		return
	}
	b, err := store.ReadFile(real)
	if err != nil {
		notFound(w, rel)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(b)
}

// image는 위키 안의 이미지 파일을 보낸다 (SPEC-doc-images). ?save=N이면 그 저장 때의 내용.
// 허용한 확장자, 점으로 시작하는 경로 조각 없음, 심볼릭 링크를 푼 실제 경로가 위키 안, 크기 한도 안일 때만.
func (s *Server) image(w http.ResponseWriter, r *http.Request) {
	rel := path.Clean("/" + r.PathValue("path"))[1:]
	ctype := store.ImageType(rel)
	if rel == "" || ctype == "" {
		notFound(w, rel)
		return
	}
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			notFound(w, rel)
			return
		}
	}
	var b []byte
	if q := r.URL.Query().Get("save"); q != "" {
		n, err := strconv.Atoi(q)
		st, err2 := store.Open(s.Root)
		if err != nil || err2 != nil {
			notFound(w, rel)
			return
		}
		h, ok := st.Tree(n)[rel]
		if !ok || n <= 0 || st.Get(n) == nil {
			notFound(w, rel)
			return
		}
		if b, err = st.Read(h); err != nil {
			notFound(w, rel)
			return
		}
	} else {
		full := filepath.Join(s.Root, filepath.FromSlash(rel))
		root, err1 := filepath.EvalSymlinks(s.Root)
		real, err2 := filepath.EvalSymlinks(full)
		if err1 != nil || err2 != nil || !strings.HasPrefix(real, root+string(filepath.Separator)) {
			notFound(w, rel)
			return
		}
		st, err := os.Stat(real)
		if err != nil || !st.Mode().IsRegular() || st.Size() > store.ImageMaxBytes(s.Root) {
			notFound(w, rel)
			return
		}
		if b, err = store.ReadFile(real); err != nil {
			notFound(w, rel)
			return
		}
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Write(b)
}

// ---- 링크 ----

type linker struct {
	wk    *wiki.Wiki
	scope string
	dir   string // 문서 폴더, 위키 루트 기준
}

func (l *linker) WikiLink(target string) (string, string, bool) {
	d := l.wk.Resolve(target, l.scope)
	if d == nil {
		return "", "", false
	}
	return docHref(d), d.Title + " — " + d.Summary, true
}

func (l *linker) Image(target string) (string, bool, bool) {
	rel, remote, bad := wiki.ResolveImage(path.Join(l.dir, "_"), target)
	if remote || bad != "" || store.ImageType(rel) == "" {
		return "", remote, false
	}
	if st, err := os.Stat(filepath.Join(l.wk.Root, filepath.FromSlash(rel))); err != nil || !st.Mode().IsRegular() {
		return "", false, false
	}
	parts := strings.Split(rel, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return "/a/" + strings.Join(parts, "/"), false, true
}

func (l *linker) RelLink(target string) string {
	p, frag, _ := strings.Cut(target, "#")
	if p == "" {
		return "#" + frag
	}
	rel := path.Clean(path.Join(l.dir, p))
	if strings.HasPrefix(rel, "../") || rel == ".." {
		return ""
	}
	if d := l.wk.DocByPath(rel); d != nil {
		if frag != "" {
			return docHref(d) + "#" + frag
		}
		return docHref(d)
	}
	switch {
	case path.Base(rel) == "INDEX.md" || path.Base(rel) == "PROJECT.md":
		if dir := path.Dir(rel); dir == "." {
			return "/"
		} else if strings.HasPrefix(dir, "projects/") && strings.Count(dir, "/") == 1 {
			return "/s/" + url.PathEscape(strings.TrimPrefix(dir, "projects/"))
		}
	case strings.HasSuffix(rel, ".md"):
		return "/raw/" + rel
	}
	return ""
}

// Theme은 지금 설정으로 만든 테마. 요청마다 설정을 다시 읽어 새로고침하면 반영된다.
func (s *Server) Theme() *Theme {
	return LoadTheme(ThemeConfig{Flag: s.ThemeFlag, UserConfig: s.UserConfig, WikiRoot: s.Root})
}

func (s *Server) themeCSS(w http.ResponseWriter, r *http.Request) {
	css, _ := s.Theme().CSS()
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	fmt.Fprint(w, css)
}
