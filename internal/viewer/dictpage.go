package viewer

// 검색 사전 화면 (/dict): 빗나간 검색에서 모은 후보를 사용자가 더하거나 버리고, 지금 사전을 본다.
// 사전에 없던 말을 마음대로 적는 칸은 없다: 모인 후보에서 고르기만 한다 (뷰어는 에디터가 아니다).
// 테마 화면과 같은 조건(POST, 이 컴퓨터, Host·Origin, 토큰)에서만 쓰고, 위키 문서는 바꾸지 않는다.

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/learn"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

type dictCandidate struct {
	Word, Ref string // 폼에 넣는 값 (Ref는 늘 범위:ID)
	Doc       docRow
	Count     int
	Used      string // AI가 바꿔 써서 찾은 말
	Terms     []string
}

type dictRow struct {
	Term, Same, Items string
}

type dictScope struct {
	Key  string
	Rows []dictRow
}

type dictPageView struct {
	Candidates []dictCandidate
	Scopes     []dictScope
	Token      string
	CanSave    bool
	Why        string // 저장할 수 없는 이유
	Done       string // add | drop
	Word       string // 방금 처리한 낱말
	Error      string
}

func (s *Server) canSaveDict() (bool, string) {
	switch {
	case !s.Local || s.token == "":
		return false, T("This viewer is open to other computers, so it cannot change the dictionary. Open it on this computer only.")
	case wiki.TooNew(s.Root) > 0:
		return false, T("This wiki was written by a newer llmw. Update llmw to change the dictionary.")
	}
	return true, ""
}

func (s *Server) dictPage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	s.renderDict(w, dictPageView{Done: q.Get("done"), Word: q.Get("word")}, http.StatusOK)
}

func (s *Server) renderDict(w http.ResponseWriter, v dictPageView, code int) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	v.Token = s.token
	v.CanSave, v.Why = s.canSaveDict()
	for _, c := range learn.Candidates(wk) {
		v.Candidates = append(v.Candidates, dictCandidate{Word: c.Word, Ref: c.Ref(), Doc: rowOf(c.Doc, wiki.Common),
			Count: c.Count, Used: strings.Join(c.Terms[:c.Used], ", "), Terms: c.Terms})
	}
	for _, sc := range wk.Scopes {
		f, _ := dict.Load(sc.Dir)
		if f == nil || len(f.Words) == 0 {
			continue
		}
		ds := dictScope{Key: sc.Key}
		for _, x := range f.Words {
			ds.Rows = append(ds.Rows, dictRow{x.Term, strings.Join(x.Same, ", "), strings.Join(x.Items, ", ")})
		}
		v.Scopes = append(v.Scopes, ds)
	}
	p := s.base(wk, T("search dictionary"), "")
	p.Body = v
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := s.tmpl.ExecuteTemplate(w, "dict", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) saveDict(w http.ResponseWriter, r *http.Request) {
	if ok, why := s.canSaveDict(); !ok {
		http.Error(w, why, http.StatusForbidden)
		return
	}
	if !s.ownForm(w, r) {
		return
	}
	act, word, ref := r.PostForm.Get("act"), r.PostForm.Get("word"), r.PostForm.Get("doc")
	if act != "add" && act != "drop" {
		http.Error(w, "act: add | drop", http.StatusBadRequest)
		return
	}
	if err := s.applyDict(act, word, ref, r.PostForm.Get("as")); err != nil {
		msg, code := err.Error(), http.StatusInternalServerError
		switch {
		case errors.Is(err, learn.ErrGone):
			msg, code = T("That candidate is no longer there. The list below is up to date."), http.StatusConflict
		case errors.Is(err, dict.ErrEdited):
			msg, code = T("The dictionary file was edited outside llmw, so nothing was added. Ask AI to run llmw check."), http.StatusConflict
		case errors.Is(err, store.ErrBusy):
			msg, code = T("Another llmw is writing to this wiki. Try again in a moment."), http.StatusServiceUnavailable
		}
		s.renderDict(w, dictPageView{Error: msg}, code)
		return
	}
	http.Redirect(w, r, "/dict?done="+act+"&word="+url.QueryEscape(word), http.StatusSeeOther)
}

func (s *Server) applyDict(act, word, ref, term string) error {
	l, err := store.LockWiki(s.Root, nil)
	if err != nil {
		return err
	}
	defer l.Unlock()
	wk, err := wiki.Load(s.Root)
	if err != nil {
		return err
	}
	if act == "drop" {
		return learn.Drop(wk, word, ref)
	}
	return learn.Accept(wk, word, ref, term)
}
