package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSemverOrder(t *testing.T) {
	order := []string{"0.1.0-alpha", "0.1.0-beta.1", "0.1.0-beta.2", "0.1.0-beta.10", "0.1.0-rc.1", "0.1.0", "0.1.1", "1.0.0-beta.1", "1.0.0"}
	for i := 0; i+1 < len(order); i++ {
		a, _ := Parse(order[i])
		b, _ := Parse(order[i+1])
		if !a.Less(b) || b.Less(a) {
			t.Errorf("%s < %s", order[i], order[i+1])
		}
	}
	for _, bad := range []string{"0.0.1-dev-dirty", "abcdef1", "1.2", "1.2.3-4-gabc1234"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("%s parsed as a release", bad)
		}
	}
}

// fakeGitHub는 예시 판 셋을 내놓는 가짜 GitHub. 실행 파일은 글자 몇 개짜리 예시다.
func fakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()
	bin := []byte("example llmw binary")
	sum := sha256.Sum256(bin)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := srv.URL
		switch r.URL.Path {
		case "/releases":
			w.Write([]byte(`[
 {"tag_name":"v0.1.0-beta.1","prerelease":true,"published_at":"2026-12-12T00:00:00Z","html_url":"u1","assets":[]},
 {"tag_name":"v0.2.0","published_at":"2027-01-10T00:00:00Z","html_url":"u3","assets":[
   {"name":"llmw-linux-amd64","browser_download_url":"` + u + `/dl/bin"},
   {"name":"SHA256SUMS","browser_download_url":"` + u + `/dl/sums"},
   {"name":"llmw-meta.json","browser_download_url":"` + u + `/dl/meta"}]},
 {"tag_name":"nightly","html_url":"x"},
 {"tag_name":"v0.3.0","draft":true,"html_url":"d"},
 {"tag_name":"v0.1.0-beta.2","prerelease":true,"published_at":"2026-12-14T00:00:00Z","html_url":"u2","assets":[]}]`))
		case "/dl/bin":
			w.Write(bin)
		case "/dl/sums":
			w.Write([]byte(hex.EncodeToString(sum[:]) + "  llmw-linux-amd64\n0000  llmw-meta.json\n"))
		case "/dl/meta":
			w.Write([]byte(`{"tag":"v0.2.0","wiki_format":2,"format_check":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	old := API
	API = srv.URL
	t.Cleanup(func() { API = old; srv.Close() })
	return srv
}

func TestListNewestFind(t *testing.T) {
	fakeGitHub(t)
	ctx := context.Background()
	rels, err := List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var tags []string
	for _, r := range rels {
		tags = append(tags, r.Tag)
	}
	if strings.Join(tags, " ") != "v0.2.0 v0.1.0-beta.2 v0.1.0-beta.1" {
		t.Fatalf("목록 (새것부터, 초안·SemVer 아닌 태그 빼고): %v", tags)
	}
	if rels[0].Date != "2027-01-10" || rels[0].Prerelease || !rels[1].Prerelease {
		t.Errorf("날짜·베타: %+v", rels[:2])
	}
	b1, _ := Parse("0.1.0-beta.1")
	if r, ok := Newest(rels, b1); !ok || r.Tag != "v0.2.0" {
		t.Errorf("beta.1의 새 판: %v %v", r.Tag, ok)
	}
	v2, _ := Parse("0.2.0")
	if _, ok := Newest(rels, v2); ok {
		t.Errorf("최신인데 새 판이 있다고 함")
	}
	if r, ok := Find(rels, "0.1.0-beta.2"); !ok || r.Tag != "v0.1.0-beta.2" {
		t.Errorf("v 없이 찾기: %v", ok)
	}
	if _, ok := Find(rels, "v9.9.9"); ok {
		t.Errorf("없는 판을 찾음")
	}
	ms := Metas(ctx, rels)
	if ms[0] == nil || ms[0].WikiFormat != 2 || ms[1] == nil || !ms[1].FormatCheck || ms[2] == nil || ms[2].FormatCheck {
		t.Errorf("형식 정보 (파일, 옛 판 표): %+v %+v %+v", ms[0], ms[1], ms[2])
	}
	bin, err := Download(ctx, rels[0], "llmw-linux-amd64")
	if err != nil || string(bin) != "example llmw binary" {
		t.Errorf("받기: %q %v", bin, err)
	}
	if _, err := Download(ctx, rels[0], "llmw-windows-arm64.exe"); err == nil {
		t.Errorf("없는 파일을 받음")
	}
	bad := rels[0]
	bad.Assets = map[string]string{"llmw-meta.json": bad.Assets["llmw-meta.json"], "SHA256SUMS": bad.Assets["SHA256SUMS"]}
	bad.Assets["llmw-linux-amd64"] = rels[0].Assets["llmw-meta.json"] // 확인값이 다른 파일
	if _, err := Download(ctx, bad, "llmw-linux-amd64"); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Errorf("확인값이 다른데 받음: %v", err)
	}
}

func TestPin(t *testing.T) {
	f := filepath.Join(t.TempDir(), "llmw", "config")
	if Pin(f) != "" {
		t.Fatal("없는 파일")
	}
	if err := SetPin(f, "v0.1.0-beta.2"); err != nil || Pin(f) != "v0.1.0-beta.2" {
		t.Fatalf("고정: %v %q", err, Pin(f))
	}
	os.WriteFile(f, []byte("wiki: /tmp/w\npin: v0.1.0-beta.1  # 메모\ntheme: paper\n"), 0o600)
	os.Chmod(f, 0o600)
	if Pin(f) != "v0.1.0-beta.1" {
		t.Errorf("주석 붙은 줄: %q", Pin(f))
	}
	SetPin(f, "v0.2.0")
	b, _ := os.ReadFile(f)
	if string(b) != "wiki: /tmp/w\npin: v0.2.0\ntheme: paper\n" {
		t.Errorf("다른 줄은 그대로: %q", b)
	}
	if st, _ := os.Stat(f); runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 { // Windows에는 유닉스 권한이 없다
		t.Errorf("파일 권한 유지: %v", st.Mode())
	}
	SetPin(f, "")
	b, _ = os.ReadFile(f)
	if string(b) != "wiki: /tmp/w\ntheme: paper\n" || Pin(f) != "" {
		t.Errorf("풀기: %q", b)
	}
}

func TestAssetAndSums(t *testing.T) {
	if AssetName("windows", "arm64") != "llmw-windows-arm64.exe" || AssetName("darwin", "arm64") != "llmw-darwin-arm64" {
		t.Error("파일 이름")
	}
	if SumFor("AB  llmw-a\ncd *llmw-b\n", "llmw-b") != "cd" || SumFor("ab  llmw-a\n", "llmw-a") != "ab" || SumFor("", "x") != "" {
		t.Error("SHA256SUMS 읽기")
	}
	if v, _ := Parse("0.1.0-beta.2+x"); v.String() != "v0.1.0-beta.2" {
		t.Errorf("String: %s", v)
	}
}
