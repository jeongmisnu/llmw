package viewer

// 설정 화면 (위키 SPEC-viewer-history 화면 6). 보기만 한다: llmw 버전과 위키 저장 상태를 보이고,
// 사용자가 "새 버전 확인"을 누를 때만 공개 저장소의 최신 커밋을 GitHub에서 읽는다.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/store"
)

// UpdateAPI는 새 버전을 확인하는 GitHub API 주소 (테스트에서 바꾼다). 위키 내용·경로는 보내지 않는다.
var UpdateAPI = "https://api.github.com/repos/jeongmisnu/llmw"

type updateCheck struct {
	Checked, Latest, Unknown bool
	Behind                   int
	Head, HeadDate, HeadMsg  string
	Error                    string
	// 릴리스 판끼리 견줬을 때 (Release가 참): 가장 새 릴리스의 태그·날짜·주소
	Release                 bool
	NewTag, NewDate, NewURL string
}

type settingsView struct {
	Version, Exe, Lang, Root string
	Saves, Unsaved           int
	LastSave                 *saveRow
	Update                   updateCheck
	Source                   string
	Release                  bool // 릴리스 판 (업데이트 안내를 릴리스 페이지로)
	ReleasesPage             string
}

// buildCommit은 버전 문자열에서 커밋 부분 (예: "c7455db-dirty" → "c7455db"). 커밋이 아니면 "".
func buildCommit(v string) string {
	v = strings.TrimSuffix(v, "-dirty")
	if i := strings.LastIndex(v, "-g"); i >= 0 { // git describe: v1.2-3-gabc1234
		v = v[i+2:]
	}
	if len(v) < 7 {
		return ""
	}
	for _, c := range v {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return ""
		}
	}
	return v
}

func getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "llmw")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// DevBranch는 개발 빌드를 견주는 브랜치. main은 릴리스와 같고, 개발 코드는 develop에 모인다 (위키 SPEC-llmw-branches).
const DevBranch = "develop"

// ReleasesPage는 사용자가 새 llmw를 받는 곳.
const ReleasesPage = "https://github.com/jeongmisnu/llmw/releases"

// checkUpdate는 새 llmw가 있는지 본다. 릴리스 판이면 GitHub 릴리스와 SemVer로 견주고
// (지금이 프리릴리스면 프리릴리스까지, 정식이면 정식만), 개발 빌드면 develop 최신 커밋과 견준다.
func checkUpdate(ctx context.Context, version string) updateCheck {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if mine, ok := releaseVersion(version); ok {
		return checkRelease(ctx, mine)
	}
	return checkCommit(ctx, version)
}

func checkRelease(ctx context.Context, mine semver) updateCheck {
	u := updateCheck{Checked: true, Release: true}
	var rels []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Published  string `json:"published_at"`
		URL        string `json:"html_url"`
	}
	if err := getJSON(ctx, UpdateAPI+"/releases?per_page=30", &rels); err != nil {
		u.Error = err.Error()
		return u
	}
	best, found := mine, false
	for _, r := range rels {
		v, ok := parseSemver(r.Tag)
		if !ok || r.Draft || (v.prerelease() && !mine.prerelease()) || !best.less(v) {
			continue
		}
		best, found = v, true
		u.NewTag, u.NewURL = r.Tag, r.URL
		u.NewDate = ""
		if len(r.Published) >= 10 {
			u.NewDate = r.Published[:10]
		}
	}
	u.Latest = !found
	if u.NewURL == "" {
		u.NewURL = ReleasesPage
	}
	return u
}

// checkCommit은 공개 저장소 main의 최신 커밋과 지금 버전(개발 빌드의 커밋)을 견준다.
func checkCommit(ctx context.Context, version string) updateCheck {
	u := updateCheck{Checked: true}
	var head struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Date string `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := getJSON(ctx, UpdateAPI+"/commits/"+DevBranch, &head); err != nil {
		u.Error = err.Error()
		return u
	}
	u.Head = head.SHA
	if len(u.Head) > 7 {
		u.Head = u.Head[:7]
	}
	u.HeadMsg, _, _ = strings.Cut(head.Commit.Message, "\n")
	if len(head.Commit.Author.Date) >= 10 {
		u.HeadDate = head.Commit.Author.Date[:10]
	}
	mine := buildCommit(version)
	if mine == "" {
		u.Unknown = true
		return u
	}
	if strings.HasPrefix(head.SHA, mine) {
		u.Latest = true
		return u
	}
	var cmp struct {
		Status  string `json:"status"`
		AheadBy int    `json:"ahead_by"`
	}
	if err := getJSON(ctx, UpdateAPI+"/compare/"+mine+"..."+DevBranch, &cmp); err != nil {
		u.Unknown = true // 공개 저장소에 없는 커밋 (직접 고친 빌드 등)
		return u
	}
	u.Behind = cmp.AheadBy
	u.Latest = cmp.AheadBy == 0
	return u
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	wk := s.load(w)
	if wk == nil {
		return
	}
	v := settingsView{Version: s.Version, Lang: i18n.Lang(), Root: s.Root, Source: "https://github.com/jeongmisnu/llmw", ReleasesPage: ReleasesPage}
	if _, ok := releaseVersion(s.Version); ok {
		v.Release = true
	}
	if exe, err := os.Executable(); err == nil {
		v.Exe = exe
	}
	if st, err := store.Open(s.Root); err == nil {
		v.Saves = len(st.Saves)
		if last := st.Last(); last != nil {
			row := saveRowOf(last)
			v.LastSave = &row
		}
		if ch, err := st.Changes(); err == nil {
			v.Unsaved = len(ch)
		}
	}
	if r.URL.Query().Get("check") == "1" {
		v.Update = checkUpdate(r.Context(), s.Version)
	}
	p := s.base(wk, T("settings"), "")
	p.Body = v
	s.render(w, "settings", p)
}
