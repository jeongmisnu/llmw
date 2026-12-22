package viewer

// 테마 화면 (/theme): 지금 테마를 보여 주고, 고른 것을 사용자 설정 파일에 저장한다 (ADR-0017, ADR-0020).
// 위키 파일은 바꾸지 않고, theme 줄만 쓴다.
// 지킬 것: POST만, 이 컴퓨터(127.0.0.1·localhost·::1)에서 띄운 뷰어만, Host·Origin 확인, 띄울 때 만든 토큰.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"sort"
)

type themeChoice struct {
	Value, Label, Note string
	Selected           bool
}

type themeRow struct {
	Key, Value, From string
}

type themePage struct {
	Presets, Modes, Sizes, Densities []themeChoice
	Rows                             []themeRow
	Lines                            []string
	File                             string
	Token                            string
	CanSave                          bool
	Why                              string // 저장할 수 없는 이유
	Saved                            bool
	Error                            string
}

// newToken은 뷰어를 띄울 때 한 번 만드는 CSRF 토큰.
func newToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func presetNote(name string) string {
	switch name {
	case "default":
		return T("the usual look")
	case "paper":
		return T("warm background, serif text, more space between lines")
	case "contrast":
		return T("strong contrast for easier reading")
	case "compact":
		return T("smaller text and tighter lists for large wikis")
	}
	return ""
}

func fromLabel(s string) string {
	switch s {
	case FromUser:
		return T("your settings")
	case FromWiki:
		return T("wiki settings")
	case FromPreset:
		return T("preset")
	case FromFlag:
		return "--theme"
	}
	return T("default")
}

// canSave는 이 뷰어가 설정을 저장할 수 있는지, 아니면 그 이유.
func (s *Server) canSave() (bool, string) {
	switch {
	case !s.Local:
		return false, T("This viewer is open to other computers, so it cannot change settings. Use `llmw theme` in a terminal.")
	case s.UserConfig == "" || s.token == "":
		return false, T("No user settings file was found. Use `llmw theme` in a terminal.")
	}
	return true, ""
}

func (s *Server) themePage(w http.ResponseWriter, r *http.Request) {
	s.renderTheme(w, r, r.URL.Query().Get("saved") == "1", "", http.StatusOK)
}

func (s *Server) renderTheme(w http.ResponseWriter, r *http.Request, saved bool, errMsg string, code int) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	th := s.Theme()
	b := themePage{File: s.UserConfig, Token: s.token, Saved: saved, Error: errMsg}
	b.CanSave, b.Why = s.canSave()
	for _, n := range PresetNames {
		b.Presets = append(b.Presets, themeChoice{Value: n, Label: n, Note: presetNote(n), Selected: th.Preset == n})
	}
	mode := th.Values["mode"]
	if mode == "" {
		mode = "auto"
	}
	b.Modes = []themeChoice{
		{Value: "auto", Label: T("follow the system"), Selected: mode == "auto"},
		{Value: "light", Label: T("light"), Selected: mode == "light"},
		{Value: "dark", Label: T("dark"), Selected: mode == "dark"},
	}
	size := ""
	if th.Sources["font-size"] == FromUser || th.Sources["font-size"] == FromWiki {
		size = th.Values["font-size"]
	}
	b.Sizes = []themeChoice{{Value: "", Label: T("preset size"), Selected: size == ""}}
	for _, v := range []string{"13px", "14px", "15px", "16px", "17px", "18px", "20px"} {
		b.Sizes = append(b.Sizes, themeChoice{Value: v, Label: v, Selected: size == v})
	}
	density := ""
	if th.Sources["density"] == FromUser || th.Sources["density"] == FromWiki {
		density = th.Values["density"]
	}
	b.Densities = []themeChoice{
		{Value: "", Label: T("as the preset"), Selected: density == ""},
		{Value: "comfortable", Label: T("comfortable"), Selected: density == "comfortable"},
		{Value: "compact", Label: T("compact"), Selected: density == "compact"},
	}
	keys := make([]string, 0, len(th.Values))
	for k := range th.Values {
		if th.Sources[k] != FromPreset { // 프리셋 값은 프리셋 이름으로 충분하다
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.Rows = append(b.Rows, themeRow{Key: k, Value: th.Values[k], From: fromLabel(th.Sources[k])})
	}
	if th.CSSFile != "" {
		b.Rows = append(b.Rows, themeRow{Key: "css", Value: th.CSSFile, From: fromLabel(th.Sources["css"])})
	}
	b.Lines = th.ConfigLines()
	p := s.base(wk, T("theme"), "")
	p.Body = b
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := s.tmpl.ExecuteTemplate(w, "theme", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// sameMachine은 요청이 이 컴퓨터의 이 뷰어 화면에서 왔는지 본다 (다른 사이트, DNS 리바인딩 막기).
func sameMachine(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		return false
	}
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return false
		}
	}
	return r.Header.Get("Origin") == "http://"+r.Host
}

// ownForm은 이 뷰어 화면이 보낸 폼인지 보고 읽는다. 아니면 거부를 답하고 false.
func (s *Server) ownForm(w http.ResponseWriter, r *http.Request) bool {
	if !sameMachine(r) {
		http.Error(w, T("refused: the request did not come from this viewer"), http.StatusForbidden)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.PostForm.Get("token")), []byte(s.token)) != 1 {
		http.Error(w, T("refused: the page is out of date, reload it and try again"), http.StatusForbidden)
		return false
	}
	return true
}

func (s *Server) saveTheme(w http.ResponseWriter, r *http.Request) {
	if ok, why := s.canSave(); !ok {
		http.Error(w, why, http.StatusForbidden)
		return
	}
	if !s.ownForm(w, r) {
		return
	}
	change := map[string]string{
		"theme":     r.PostForm.Get("preset"),
		"mode":      r.PostForm.Get("mode"),
		"font-size": r.PostForm.Get("font-size"),
		"density":   r.PostForm.Get("density"),
	}
	if change["theme"] == "default" {
		change["theme"] = ""
	}
	if change["mode"] == "auto" {
		change["mode"] = ""
	}
	for k, v := range change {
		if v == "" {
			continue
		}
		if err := CheckThemeSetting(k, v); err != nil {
			s.renderTheme(w, r, false, err.Error(), http.StatusBadRequest)
			return
		}
	}
	if err := SaveThemeSettings(s.UserConfig, change, false); err != nil {
		s.renderTheme(w, r, false, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/theme?saved=1", http.StatusSeeOther)
}

// PresetNote is the one-line description of a preset (the terminal menu shows it too).
func PresetNote(name string) string { return presetNote(name) }
