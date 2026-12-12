package viewer

import (
	"net/http"
	"net/url"
	"sort"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// listMax는 범위 화면에서 목록 묶음 하나에 보이는 최대 줄 수.
// 넘치면 "모두 보기"로 그 묶음만 담은 별도 화면(/s/{key}/list/{group})에 간다.
var listMax = 10

func listHref(key, slug string) string {
	return "/s/" + url.PathEscape(key) + "/list/" + slug
}

// clip은 묶음마다 전체 개수를 적고, listMax를 넘으면 앞부분만 남기고 전체 목록 주소를 단다.
func clip(gs []group, key string) []group {
	for i := range gs {
		g := &gs[i]
		g.Total = len(g.Rows)
		if g.Total > listMax {
			g.Rows = g.Rows[:listMax]
			g.More = listHref(key, g.Slug)
		}
	}
	return gs
}

// attention은 첫 화면의 "판단할 것": 모든 범위의 열린 질문과 초안·제안.
func attention(wk *wiki.Wiki) []group {
	var open, draft []*wiki.Doc
	for _, o := range wk.Scopes {
		og := o.Group()
		open = append(open, og.OpenQuestions...)
		draft = append(draft, og.InProgress...)
	}
	return []group{
		{Name: T("open questions"), Note: T("waiting for your answer"), Rows: rows(open, wiki.Common), Slug: "all-open"},
		{Name: T("in progress"), Note: T("draft, proposed"), Rows: rows(draft, wiki.Common), Slug: "all-progress"},
	}
}

// scopeGroups는 한 범위의 상태별 목록 묶음.
func scopeGroups(sc *wiki.Scope, key string) []group {
	g := sc.Group()
	gs := []group{
		{Name: T("confirmed"), Note: T("decisions not to redesign"), Rows: rows(g.Confirmed, key), Slug: "confirmed"},
		{Name: T("in progress"), Note: T("draft, proposed"), Rows: rows(g.InProgress, key), Slug: "progress"},
		{Name: T("open questions"), Rows: rows(g.OpenQuestions, key), Slug: "open"},
	}
	var logs, hidden []*wiki.Doc
	for _, d := range sc.Docs {
		switch {
		case d.Folder == "sessions":
			logs = append(logs, d)
		case wiki.HiddenStatus[d.Status] || d.Folder == "archive":
			hidden = append(hidden, d)
		}
	}
	sort.SliceStable(logs, func(i, j int) bool { return logs[i].ID > logs[j].ID })
	sort.SliceStable(hidden, func(i, j int) bool { return hidden[i].ID < hidden[j].ID })
	return append(gs,
		group{Name: T("session logs"), Note: T("newest first"), Rows: rows(logs, key), Collapsed: len(logs) > wiki.RecentLogs, Slug: "logs"},
		group{Name: T("superseded, deprecated, answered, archived"), Rows: rows(hidden, key), Collapsed: true, Slug: "hidden"})
}

type listView struct {
	Key, ScopeTitle, Back string
	Group                 group
}

// list는 목록 묶음 하나를 자르지 않고 모두 보여 준다.
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	key, slug := r.PathValue("key"), r.PathValue("group")
	sc := wk.Scope(key)
	if sc == nil {
		notFound(w, T("project ")+key)
		return
	}
	gs := scopeGroups(sc, key)
	if key == wiki.Common {
		gs = append(attention(wk), gs...)
	}
	for _, g := range gs {
		if g.Slug != slug {
			continue
		}
		g.Total = len(g.Rows)
		v := listView{Key: key, ScopeTitle: navOf(sc, key).Title, Back: "/s/" + url.PathEscape(key), Group: g}
		if key == wiki.Common {
			v.Back = "/"
		}
		p := s.base(wk, g.Name+" · "+v.ScopeTitle, key)
		p.Body = v
		s.render(w, "list", p)
		return
	}
	notFound(w, T("list ")+slug)
}

// clipLinks는 문서 화면 옆 연결 목록을 앞 listMax줄과 나머지로 나눈다.
// 나머지는 문서를 떠나지 않도록 그 자리에서 펼친다 (doc.html의 details).
func clipLinks(ls []linkRow) (shown, rest []linkRow) {
	if len(ls) > listMax {
		return ls[:listMax], ls[listMax:]
	}
	return ls, nil
}
