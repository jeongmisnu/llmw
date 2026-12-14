package viewer

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// copyFixture는 테스트 위키를 임시 폴더로 복사한다 (저장 기록을 쓰므로 원본을 건드리지 않게).
func copyFixture(t *testing.T) string {
	t.Helper()
	src, _ := filepath.Abs("../wiki/testdata/fixture")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func commit(t *testing.T, root, msg string) {
	t.Helper()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ch, err := st.Changes()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Commit(ch, store.Save{Date: "2026-12-12 10:00", By: "AI", Message: msg}, nil); err != nil {
		t.Fatal(err)
	}
}

func edit(t *testing.T, root, rel, old, new string) {
	t.Helper()
	p := filepath.Join(root, rel)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), old) {
		t.Fatalf("%s: %q 없음", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVersions(t *testing.T) {
	root := copyFixture(t)
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	// 저장 전: 빈 목록
	if code, body := get(t, h, "GET", "/history"); code != 200 || !strings.Contains(body, "아직 저장 기록이 없어요") {
		t.Errorf("/history (빈 기록): %d", code)
	}
	commit(t, root, "처음 저장")
	edit(t, root, "decisions/ADR-0003.md", "summary: 새 결정", "summary: 고친 결정")
	commit(t, root, "ADR-0003 요약 고침")
	edit(t, root, "decisions/ADR-0003.md", "없는 링크", "아직 저장 안 한 줄")

	// 끝맺은 문서의 수정 이력
	wk, err := wiki.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	d := wk.Resolve("ADR-0003", wiki.Common)
	hist, _ := wk.LoadHistory(d)
	if err := hist.Append(&wiki.Entry{Date: "2026-12-12", Kind: wiki.KindTypo, Actor: "AI", State: wiki.StatePending, Note: "요약 오타"}); err != nil {
		t.Fatal(err)
	}
	if err := hist.Append(&wiki.Entry{Date: "2026-12-12", Kind: wiki.KindEdit, Actor: "AI", State: wiki.StateNone, Note: "결정 보강", Approved: "그렇게 바꿔"}); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		url  string
		code int
		want []string
	}{
		{"/history", 200, []string{"처음 저장", "ADR-0003 요약 고침", `href="/history/2"`, `href="/history/now"`}},
		{"/history?scope=myapp", 200, []string{"처음 저장"}},
		{"/history?scope=nope", 404, nil},
		{"/history/2", 200, []string{"저장 2", `<td class="mk">-</td><td class="tx">summary: 새 결정</td>`, `<tr class="add"><td class="ln"></td><td class="mk">&#43;</td><td class="tx">summary: 고친 결정</td>`, `href="/history/1"`, `href="/d/common/ADR-0003"`}},
		{"/history/1", 200, []string{"추가", `href="/history/2"`}},
		{"/history/now", 200, []string{"아직 저장 전이에요", "아직 저장 안 한 줄"}},
		{"/history/99", 404, nil},
		{"/history/abc", 404, nil},
		{"/d/common/ADR-0003", 200, []string{`href="/history?doc=common`, "변경 기록 2개", "수정 이력", "요약 오타", "확인 전", "<q>그렇게 바꿔</q>", "llmw revert ADR-0003 2"}},
		{"/history?doc=common:ADR-0003", 200, []string{"지금 (저장 전)", "llmw restore ADR-0003 --save 1", "아직 저장 안 한 줄", "끝맺은 문서예요"}},
		{"/history?doc=common:ADR-0003&from=1&to=2", 200, []string{"summary: 고친 결정"}},
		{"/history?doc=common:ADR-0003&at=1", 200, []string{"지금 내용이 아니에요", "없는 링크"}},
		{"/history?doc=common:ADR-0003&at=99", 404, nil},
		{"/history?doc=ADR-0003&from=x", 404, nil},
		{"/history?doc=myapp:ADR-0001", 200, []string{"llmw restore myapp:ADR-0001 --save 1"}},
		{"/history?doc=common:NOPE", 404, nil},
		{"/history/2?doc=common:ADR-0003", 200, []string{"summary: 고친 결정", "ADR-0003만 보고 있어요"}},
		{"/history/1?doc=myapp:ADR-0001", 200, []string{"myapp:ADR-0001만 보고 있어요"}},
		{"/history/1?doc=common:NOPE", 404, nil},
		{"/saves", 404, nil},
		{"/settings", 200, []string{"설정", "test", "저장 2개", "마지막 저장 뒤 바뀐 파일"}},
	}
	for _, c := range cases {
		code, body := get(t, h, "GET", c.url)
		if code != c.code {
			t.Errorf("%s: %d (기대 %d)", c.url, code, c.code)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: %q 없음", c.url, w)
			}
		}
	}
	for _, m := range []string{"POST", "PUT", "DELETE"} {
		for _, u := range []string{"/history", "/history/1", "/history?doc=common:ADR-0003", "/settings"} {
			if code, _ := get(t, h, m, u); code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s: %d, 405여야 함", m, u, code)
			}
		}
	}
	// 화면을 보는 것만으로 저장 기록이 늘지 않는다.
	st, _ := store.Open(root)
	if len(st.Saves) != 2 {
		t.Errorf("저장 수 %d, 2여야 함", len(st.Saves))
	}
}

func TestCheckUpdate(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/commits/develop":
			w.Write([]byte(`{"sha":"abcdef1234567890","commit":{"message":"Add things\n\nbody","author":{"date":"2026-12-12T01:02:03Z"}}}`))
		case "/compare/1234567...develop":
			w.Write([]byte(`{"status":"ahead","ahead_by":3}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer gh.Close()
	old := UpdateAPI
	UpdateAPI = gh.URL
	defer func() { UpdateAPI = old }()

	if u := checkUpdate(context.Background(), "abcdef1"); !u.Latest {
		t.Errorf("같은 커밋: %+v", u)
	}
	if u := checkUpdate(context.Background(), "1234567-dirty"); u.Latest || u.Behind != 3 || u.Head != "abcdef1" || u.HeadMsg != "Add things" || u.HeadDate != "2026-12-12" {
		t.Errorf("뒤처진 커밋: %+v", u)
	}
	if u := checkUpdate(context.Background(), "fedcba9"); !u.Unknown {
		t.Errorf("모르는 커밋: %+v", u)
	}
	if u := checkUpdate(context.Background(), "0.0.1-dev"); !u.Unknown {
		t.Errorf("개발 빌드: %+v", u)
	}

	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, _ := New(root, "1234567")
	if code, body := get(t, s.Handler(), "GET", "/settings?check=1"); code != 200 || !strings.Contains(body, "새 llmw가 나왔어요 (2026-12-12). 지금 판에 없는 변경이 3개 있어요") || strings.Contains(body, "Add things") {
		t.Errorf("/settings?check=1 (뒤처진 판): %d", code)
	}
	// 개발·시험용 판: 커밋 해시·PR 제목 없이 무엇을 하면 되는지 안내한다.
	dev, _ := New(root, "0.0.1-test+pr14")
	if code, body := get(t, dev.Handler(), "GET", "/settings?check=1"); code != 200 || !strings.Contains(body, "개발·시험용 판이라") || strings.Contains(body, "abcdef1") || strings.Contains(body, "Add things") {
		t.Errorf("/settings?check=1 (시험용 판): %d", code)
	}
}

func TestBuildCommit(t *testing.T) {
	for in, want := range map[string]string{"c7455db": "c7455db", "c7455db-dirty": "c7455db", "v1.2-3-gabc1234": "abc1234", "0.0.1-dev": "", "test": ""} {
		if got := buildCommit(in); got != want {
			t.Errorf("%q → %q, 기대 %q", in, got, want)
		}
	}
}

// 릴리스 판은 GitHub 릴리스와 SemVer로 견준다 (SPEC-llmw-stable).
func TestCheckRelease(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`[
 {"tag_name":"v1.1.0-rc.1","prerelease":true,"published_at":"2027-02-01T00:00:00Z","html_url":"u-rc"},
 {"tag_name":"v1.0.0","published_at":"2027-01-01T00:00:00Z","html_url":"u-100"},
 {"tag_name":"v1.2.0","draft":true,"html_url":"u-draft"},
 {"tag_name":"v0.1.0-beta.2","prerelease":true,"published_at":"2026-12-20T00:00:00Z","html_url":"u-b2"},
 {"tag_name":"v0.1.0-beta.1","prerelease":true,"published_at":"2026-12-12T00:00:00Z","html_url":"u-b1"}]`))
	}))
	defer gh.Close()
	old := UpdateAPI
	UpdateAPI = gh.URL
	defer func() { UpdateAPI = old }()

	cases := []struct {
		mine, tag string // tag가 비면 최신
	}{
		{"0.1.0-beta.1", "v1.1.0-rc.1"}, // 프리릴리스 사용자는 프리릴리스도 본다
		{"1.0.0", ""},                   // 정식 사용자는 정식만, 초안은 보지 않는다
		{"0.9.0", "v1.0.0"},
		{"1.1.0-rc.1", ""},
		{"1.1.0-beta.3", "v1.1.0-rc.1"}, // beta < rc
	}
	for _, c := range cases {
		u := checkUpdate(context.Background(), c.mine)
		if !u.Release || u.Error != "" || u.Latest != (c.tag == "") || u.NewTag != c.tag {
			t.Errorf("%s: %+v", c.mine, u)
		}
	}
	if u := checkUpdate(context.Background(), "0.1.0-beta.1-4-gabc1234"); u.Release {
		t.Errorf("git describe 개발 빌드는 커밋으로 견준다: %+v", u)
	}
}

// 판을 고정하면 설정 화면은 새 판을 확인하지 않고 고정을 알린다 (SPEC-llmw-versions).
func TestSettingsPinned(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("고정했는데 GitHub에 물음: %s", r.URL.Path)
	}))
	defer gh.Close()
	old := UpdateAPI
	UpdateAPI = gh.URL
	defer func() { UpdateAPI = old }()
	root, _ := filepath.Abs("../wiki/testdata/fixture")
	s, _ := New(root, "0.1.0-beta.2")
	s.UserConfig = filepath.Join(t.TempDir(), "config")
	os.WriteFile(s.UserConfig, []byte("pin: v0.1.0-beta.2\n"), 0o644)
	code, body := get(t, s.Handler(), "GET", "/settings?check=1")
	if code != 200 || !strings.Contains(body, "v0.1.0-beta.2로 고정돼 있어") || !strings.Contains(body, "llmw use --unpin") || strings.Contains(body, "새 버전 확인</button>") {
		t.Errorf("고정된 설정 화면: %d", code)
	}
}
