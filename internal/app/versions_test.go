package app

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/release"
)

// versionsWorld는 판 고르기 시험 환경: 예시 판 셋을 내놓는 가짜 GitHub, 임시 사용자 설정, 가짜 llmw 실행 파일.
// 실행 파일 내용은 "llmw 판 이름" 글자뿐인 예시 데이터다.
type versionsWorld struct {
	exe, cfg string
	ran      []string
}

func newVersionsWorld(t *testing.T, version string) *versionsWorld {
	t.Helper()
	asset := release.ThisAsset()
	bins := map[string]string{"v0.1.0-beta.1": "example llmw b1", "v0.1.0-beta.3": "example llmw b3", "v0.2.0": "example llmw 0.2.0"}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := srv.URL
		assets := func(tag string, meta bool) string {
			s := `{"name":"` + asset + `","browser_download_url":"` + u + `/dl/` + tag + `/bin"},{"name":"SHA256SUMS","browser_download_url":"` + u + `/dl/` + tag + `/sums"}`
			if meta {
				s += `,{"name":"llmw-meta.json","browser_download_url":"` + u + `/dl/` + tag + `/meta"}`
			}
			return "[" + s + "]"
		}
		switch {
		case r.URL.Path == "/releases":
			w.Write([]byte(`[
 {"tag_name":"v0.2.0","published_at":"2027-01-10T00:00:00Z","html_url":"r","assets":` + assets("v0.2.0", true) + `},
 {"tag_name":"v0.1.0-beta.3","prerelease":true,"published_at":"2026-12-20T00:00:00Z","html_url":"r","assets":` + assets("v0.1.0-beta.3", true) + `},
 {"tag_name":"v0.1.0-beta.2","prerelease":true,"published_at":"2026-12-14T00:00:00Z","html_url":"r","assets":[]},
 {"tag_name":"v0.1.0-beta.1","prerelease":true,"published_at":"2026-12-12T00:00:00Z","html_url":"r","assets":` + assets("v0.1.0-beta.1", false) + `}]`))
		case strings.HasPrefix(r.URL.Path, "/dl/"):
			parts := strings.Split(r.URL.Path, "/") // /dl/<tag>/<what>
			tag, what := parts[2], parts[3]
			switch what {
			case "bin":
				w.Write([]byte(bins[tag]))
			case "sums":
				s := sha256.Sum256([]byte(bins[tag]))
				w.Write([]byte(hex.EncodeToString(s[:]) + "  " + asset + "\n"))
			case "meta":
				f := "1"
				if tag == "v0.2.0" {
					f = "2" // 예시: 0.2.0은 위키 형식 2를 안다
				}
				w.Write([]byte(`{"tag":"` + tag + `","wiki_format":` + f + `,"format_check":true}`))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	oldAPI, oldVer, oldExe, oldRun, oldBI := release.API, Version, exePath, runNew, buildInfo
	t.Cleanup(func() { release.API, Version, exePath, runNew, buildInfo = oldAPI, oldVer, oldExe, oldRun, oldBI })
	release.API = srv.URL
	Version = version

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	w := &versionsWorld{exe: filepath.Join(dir, "bin", "llmw"), cfg: filepath.Join(dir, "config", "llmw", "config")}
	os.MkdirAll(filepath.Dir(w.exe), 0o755)
	os.WriteFile(w.exe, []byte("example llmw "+version), 0o755)
	exePath = func() (string, error) { return w.exe, nil }
	buildInfo = func() string { return "" }
	runNew = func(exe string, args ...string) string {
		w.ran = append(w.ran, strings.Join(args, " "))
		return "  wiki AGENTS.md: up to date\n"
	}
	return w
}

func (w *versionsWorld) binary(t *testing.T) string {
	b, err := os.ReadFile(w.exe)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exampleWiki(t *testing.T, format string) string {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".llmw"), 0o755)
	os.WriteFile(filepath.Join(root, ".llmw", "config"), []byte("format: "+format+"\n"), 0o644)
	return root
}

func TestVersionsList(t *testing.T) {
	newVersionsWorld(t, "v0.1.0-beta.2")
	wk := exampleWiki(t, "1")
	code, out, errw := run("--wiki", wk, "versions")
	if code != ExitOK || errw != "" {
		t.Fatalf("%d %q", code, errw)
	}
	for _, want := range []string{"지금 쓰는 llmw: 0.1.0-beta.2", "* v0.1.0-beta.2", "v0.2.0", "새 판", "정식", "베타",
		"이 위키와 맞음 (형식 검사 없음)", "llmw use --previous"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q 없음:\n%s", want, out)
		}
	}
	// 프리릴리스 사용자에게 가장 새 판은 0.2.0. 지금 판 줄에만 "지금 쓰는 판".
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "v0.2.0") && !strings.Contains(l, "새 판") {
			t.Errorf("0.2.0 줄: %q", l)
		}
		if strings.Contains(l, "v0.1.0-beta.3") && strings.Contains(l, "새 판") {
			t.Errorf("beta.3 줄: %q", l)
		}
	}
	// 위키 형식이 더 새로우면 그 판은 못 쓴다고 보인다.
	_, out, _ = run("--wiki", exampleWiki(t, "2"), "versions")
	if !strings.Contains(out, "이 위키를 바꿀 수 없음 (위키 형식 2가 더 새로움)") {
		t.Errorf("형식 2 위키:\n%s", out)
	}
}

func TestVersionsOffline(t *testing.T) {
	newVersionsWorld(t, "v0.1.0-beta.2")
	release.API = "http://127.0.0.1:1" // 닿지 않는 주소
	code, out, _ := run("versions")
	if code != ExitOK || !strings.Contains(out, "0.1.0-beta.2") || !strings.Contains(out, "판 목록을 못 읽었어요") {
		t.Errorf("네트워크 없음: %d\n%s", code, out)
	}
}

func TestVersionsPinned(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.2")
	release.SetPin(w.cfg, "v0.1.0-beta.2")
	_, out, _ := run("versions")
	if !strings.Contains(out, "v0.1.0-beta.2로 고정") || strings.Contains(out, "읽음  새 판") {
		t.Errorf("고정하면 새 판을 알리지 않는다:\n%s", out)
	}
}

func TestVersionsMeta(t *testing.T) {
	newVersionsWorld(t, "v0.1.0-beta.3")
	_, out, _ := run("versions", "--meta")
	if !strings.Contains(out, `"tag": "v0.1.0-beta.3"`) || !strings.Contains(out, `"wiki_format": 1`) || !strings.Contains(out, `"format_check": true`) {
		t.Errorf("--meta: %s", out)
	}
}

func TestUseAndPrevious(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.2")
	wk := exampleWiki(t, "1")
	code, out, errw := run("--wiki", wk, "use", "0.1.0-beta.3")
	if code != ExitOK || w.binary(t) != "example llmw b3" {
		t.Fatalf("use beta.3: %d %q\n%s", code, errw, out)
	}
	if !strings.Contains(out, "v0.1.0-beta.3") || !strings.Contains(out, "llmw use --previous") || len(w.ran) != 1 || !strings.HasSuffix(w.ran[0], "upgrade --dry-run") {
		t.Errorf("바꾼 뒤 안내·upgrade --dry-run: %v\n%s", w.ran, out)
	}
	prev := filepath.Join(filepath.Dir(w.cfg), "previous")
	if b, _ := os.ReadFile(filepath.Join(prev, filepath.Base(previousExe()))); string(b) != "example llmw v0.1.0-beta.2" {
		t.Errorf("바로 전 판을 남김: %q", b)
	}
	if _, out, _ := run("versions"); !strings.Contains(out, "남겨 둔 바로 전 판: 0.1.0-beta.2") {
		t.Errorf("versions가 바로 전 판을 보임:\n%s", out)
	}

	// 되돌리기: 남겨 둔 것과 맞바꾼다. (지금 실행 중인 판은 beta.3이 된 것으로 본다)
	Version = "v0.1.0-beta.3"
	code, out, errw = run("--wiki", wk, "use", "--previous")
	if code != ExitOK || w.binary(t) != "example llmw v0.1.0-beta.2" {
		t.Fatalf("--previous: %d %q\n%s", code, errw, out)
	}
	if !strings.Contains(out, "손댄 글") {
		t.Errorf("옛 판으로 내리면 안내 글 설명:\n%s", out)
	}
	if b, _ := os.ReadFile(filepath.Join(prev, filepath.Base(previousExe()))); string(b) != "example llmw b3" {
		t.Errorf("맞바꾸기: %q", b)
	}
}

func TestUseRefuses(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.2")
	before := w.binary(t)
	// 위키 형식 2는 beta.3(형식 1)이 바꿀 수 없다.
	if code, _, errw := run("--wiki", exampleWiki(t, "2"), "use", "v0.1.0-beta.3"); code != ExitFail || !strings.Contains(errw, "형식 2") {
		t.Errorf("새 형식 위키: %d %q", code, errw)
	}
	// 형식 검사가 없는 beta.1은 --yes가 있어야 한다.
	wk := exampleWiki(t, "1")
	if code, _, errw := run("--wiki", wk, "use", "v0.1.0-beta.1"); code != ExitFail || !strings.Contains(errw, "--yes") {
		t.Errorf("beta.1: %d %q", code, errw)
	}
	// 없는 판, 판이 아닌 글자, 되돌릴 판 없음.
	if code, _, errw := run("use", "v9.9.9"); code != ExitFail || !strings.Contains(errw, "llmw versions") {
		t.Errorf("없는 판: %d %q", code, errw)
	}
	if code, _, _ := run("use", "latest"); code != ExitUsage {
		t.Errorf("판이 아님: %d", code)
	}
	if code, _, _ := run("use"); code != ExitUsage {
		t.Errorf("인자 없음: %d", code)
	}
	if code, _, errw := run("use", "--previous"); code != ExitFail || !strings.Contains(errw, "남겨 둔") {
		t.Errorf("되돌릴 판 없음: %d %q", code, errw)
	}
	if w.binary(t) != before {
		t.Fatalf("거절했는데 실행 파일이 바뀜")
	}
	// 고정하면 --force 없이는 다른 판으로 바꾸지 않는다.
	release.SetPin(w.cfg, "v0.1.0-beta.2")
	if code, _, errw := run("--wiki", wk, "use", "v0.1.0-beta.3"); code != ExitFail || !strings.Contains(errw, "--force") || w.binary(t) != before {
		t.Errorf("고정: %d %q", code, errw)
	}
	if code, _, _ := run("--wiki", wk, "use", "v0.1.0-beta.3", "--force"); code != ExitOK || w.binary(t) != "example llmw b3" {
		t.Errorf("--force: %d", code)
	}
	if code, out, _ := run("use", "--unpin"); code != ExitOK || release.Pin(w.cfg) != "" || !strings.Contains(out, "고정을 풀었") {
		t.Errorf("--unpin: %d %q", code, out)
	}
}

// llmw use가 없는 옛 판으로 내리면 되돌아오는 복사 명령을 알린다.
func TestUseToOldVersion(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.3")
	code, out, _ := run("--wiki", exampleWiki(t, "1"), "use", "v0.1.0-beta.1", "--yes")
	if code != ExitOK || w.binary(t) != "example llmw b1" || !strings.Contains(out, "`llmw use`가 없으니") || !strings.Contains(out, previousExe()) {
		t.Errorf("beta.1로 내리기: %d\n%s", code, out)
	}
}

func TestUsePin(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.2")
	if code, out, _ := run("--wiki", exampleWiki(t, "1"), "use", "v0.1.0-beta.3", "--pin"); code != ExitOK || release.Pin(w.cfg) != "v0.1.0-beta.3" || !strings.Contains(out, "고정") {
		t.Errorf("--pin: %d %q", code, out)
	}
	// 이미 쓰는 판이면 받지 않고 고정만.
	if code, out, _ := run("use", "v0.1.0-beta.2", "--pin", "--force"); code != ExitOK || !strings.Contains(out, "이미") || release.Pin(w.cfg) != "v0.1.0-beta.2" {
		t.Errorf("같은 판 고정: %d %q", code, out)
	}
}

func TestUsePackageManagers(t *testing.T) {
	w := newVersionsWorld(t, "v0.1.0-beta.2")
	cellar := filepath.Join(filepath.Dir(w.exe), "Cellar", "llmw", "0.1.0-beta.2", "bin", "llmw")
	os.MkdirAll(filepath.Dir(cellar), 0o755)
	os.WriteFile(cellar, []byte("example"), 0o755)
	exePath = func() (string, error) { return cellar, nil }
	if code, out, _ := run("use", "v0.1.0-beta.3"); code != ExitFail || !strings.Contains(out, "Homebrew") || !strings.Contains(out, "brew pin llmw") {
		t.Errorf("Homebrew: %d %q", code, out)
	}
	if b, _ := os.ReadFile(cellar); string(b) != "example" {
		t.Error("Homebrew 설치본을 바꿈")
	}

	gobin := filepath.Join(t.TempDir(), "gobin")
	os.MkdirAll(gobin, 0o755)
	t.Setenv("GOBIN", gobin)
	goexe := filepath.Join(gobin, "llmw")
	os.WriteFile(goexe, []byte("example"), 0o755)
	exePath = func() (string, error) { return goexe, nil }
	Version = "0.0.1-dev"
	buildInfo = func() string { return "v0.1.0-beta.2" }
	if code, out, _ := run("use", "v0.1.0-beta.3"); code != ExitFail || !strings.Contains(out, "go install github.com/jeongmisnu/llmw/cmd/llmw@v0.1.0-beta.3") {
		t.Errorf("go install: %d %q", code, out)
	}
	if b, _ := os.ReadFile(goexe); string(b) != "example" {
		t.Error("go install 설치본을 바꿈")
	}
}

func TestUseNotOverMCP(t *testing.T) {
	if !mcpUserOnly["use"] {
		t.Error("llmw use는 MCP에서 막아야 함")
	}
}
