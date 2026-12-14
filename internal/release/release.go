// Package release는 공개된 llmw 판(GitHub 릴리스)을 읽는다 (위키 SPEC-llmw-versions).
// llmw versions·llmw use와 뷰어 설정 화면의 "새 버전 확인"이 같은 목록을 쓴다.
// GitHub에는 판 목록과 파일만 묻는다. 위키 내용·경로는 보내지 않는다.
package release

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// API는 판 목록을 읽는 GitHub API 주소 (테스트에서 바꾼다).
var API = "https://api.github.com/repos/jeongmisnu/llmw"

// Page는 사용자가 판을 받는 곳.
const Page = "https://github.com/jeongmisnu/llmw/releases"

// MetaFile은 판마다 함께 올리는 정보 파일 (그 판이 읽고 쓰는 위키 형식).
const MetaFile = "llmw-meta.json"

// SumsFile은 판의 파일 확인값.
const SumsFile = "SHA256SUMS"

// Release는 공개된 판 하나.
type Release struct {
	Tag        string
	Version    Version
	Date       string // 2026-12-14
	URL        string // 릴리스 페이지
	Prerelease bool
	Assets     map[string]string // 파일 이름 → 내려받기 주소
}

// Meta는 llmw-meta.json의 내용.
type Meta struct {
	Tag         string `json:"tag"`
	WikiFormat  int    `json:"wiki_format"`  // 그 판이 아는 가장 높은 위키 형식
	FormatCheck bool   `json:"format_check"` // 더 새 형식의 위키를 바꾸지 않는 검사가 있는지
}

// oldMeta는 llmw-meta.json이 생기기 전 판. 그 판의 코드에서 읽은 값이다.
var oldMeta = map[string]Meta{
	"v0.1.0-beta.1": {Tag: "v0.1.0-beta.1", WikiFormat: 1, FormatCheck: false}, // 형식 검사 전
	"v0.1.0-beta.2": {Tag: "v0.1.0-beta.2", WikiFormat: 1, FormatCheck: true},
}

// KnownMeta는 llmw 안에 적어 둔 옛 판의 정보.
func KnownMeta(tag string) (Meta, bool) {
	m, ok := oldMeta[tag]
	return m, ok
}

// get은 u를 읽는다. 크기는 limit까지.
func get(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(u, API) {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	req.Header.Set("User-Agent", "llmw")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%s: larger than %d MB", u, limit>>20)
	}
	return b, nil
}

// List는 공개된 판을 새것부터 돌려준다. 초안과 SemVer가 아닌 태그는 뺀다.
func List(ctx context.Context) ([]Release, error) {
	b, err := get(ctx, API+"/releases?per_page=100", 8<<20)
	if err != nil {
		return nil, err
	}
	var raw []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Published  string `json:"published_at"`
		URL        string `json:"html_url"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	var out []Release
	for _, r := range raw {
		v, ok := Parse(r.Tag)
		if !ok || r.Draft {
			continue
		}
		rel := Release{Tag: r.Tag, Version: v, URL: r.URL, Prerelease: r.Prerelease || v.Prerelease(), Assets: map[string]string{}}
		if len(r.Published) >= 10 {
			rel.Date = r.Published[:10]
		}
		for _, a := range r.Assets {
			rel.Assets[a.Name] = a.URL
		}
		out = append(out, rel)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[j].Version.Less(out[i].Version) })
	return out, nil
}

// Newest는 mine보다 새 판 중 가장 새것. 지금이 정식이면 정식 판만 본다 (프리릴리스 사용자는 프리릴리스도).
func Newest(rels []Release, mine Version) (Release, bool) {
	for _, r := range rels { // 새것부터
		if r.Version.Prerelease() && !mine.Prerelease() {
			continue
		}
		if mine.Less(r.Version) {
			return r, true
		}
		return Release{}, false
	}
	return Release{}, false
}

// Find는 태그(앞의 v는 있어도 없어도 된다)의 판.
func Find(rels []Release, tag string) (Release, bool) {
	want, ok := Parse(tag)
	if !ok {
		return Release{}, false
	}
	for _, r := range rels {
		if r.Version.String() == want.String() {
			return r, true
		}
	}
	return Release{}, false
}

// MetaOf는 판의 정보: llmw-meta.json이 있으면 그것, 없으면 llmw 안의 표. 모르면 false.
func MetaOf(ctx context.Context, r Release) (Meta, bool) {
	if u := r.Assets[MetaFile]; u != "" {
		if b, err := get(ctx, u, 1<<20); err == nil {
			var m Meta
			if json.Unmarshal(b, &m) == nil && m.WikiFormat > 0 {
				return m, true
			}
		}
	}
	return KnownMeta(r.Version.String())
}

// Metas는 여러 판의 정보를 한꺼번에 읽는다 (한 판에 최대 몇 초).
func Metas(ctx context.Context, rels []Release) []*Meta {
	out := make([]*Meta, len(rels))
	var wg sync.WaitGroup
	for i, r := range rels {
		wg.Add(1)
		go func(i int, r Release) {
			defer wg.Done()
			c, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			if m, ok := MetaOf(c, r); ok {
				out[i] = &m
			}
		}(i, r)
	}
	wg.Wait()
	return out
}

// AssetName은 이 컴퓨터용 실행 파일 이름 (llmw-darwin-arm64, llmw-windows-amd64.exe).
func AssetName(goos, goarch string) string {
	n := "llmw-" + goos + "-" + goarch
	if goos == "windows" {
		n += ".exe"
	}
	return n
}

// ThisAsset은 지금 컴퓨터용 파일 이름.
func ThisAsset() string { return AssetName(runtime.GOOS, runtime.GOARCH) }

// Download는 판에서 이 컴퓨터용 실행 파일을 받아 SHA256SUMS와 맞춰 본다.
func Download(ctx context.Context, r Release, name string) ([]byte, error) {
	bu, su := r.Assets[name], r.Assets[SumsFile]
	if bu == "" {
		return nil, fmt.Errorf("%s has no %s", r.Tag, name)
	}
	if su == "" {
		return nil, fmt.Errorf("%s has no %s, so the file cannot be checked", r.Tag, SumsFile)
	}
	sums, err := get(ctx, su, 1<<20)
	if err != nil {
		return nil, err
	}
	want := SumFor(string(sums), name)
	if want == "" {
		return nil, fmt.Errorf("%s does not list %s", SumsFile, name)
	}
	bin, err := get(ctx, bu, 200<<20)
	if err != nil {
		return nil, err
	}
	got := sha256.Sum256(bin)
	if hex.EncodeToString(got[:]) != want {
		return nil, fmt.Errorf("%s: the downloaded file does not match %s (nothing was changed)", name, SumsFile)
	}
	return bin, nil
}

// SumFor는 sha256sum 출력에서 name의 확인값.
func SumFor(sums, name string) string {
	sc := bufio.NewScanner(strings.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

// PinKey는 사용자 설정 파일에서 판 고정 줄의 키 (pin: v0.1.0-beta.2).
const PinKey = "pin"

// Pin은 사용자 설정 파일의 고정 판. 없으면 "".
func Pin(file string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.SplitN(line, "#", 2)[0], ":")
		if ok && strings.TrimSpace(k) == PinKey {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// SetPin은 사용자 설정 파일의 pin 줄을 tag로 바꾼다 (""이면 지운다). 다른 줄은 그대로 둔다.
func SetPin(file, tag string) error {
	if file == "" {
		return errors.New("no user settings file (set HOME or XDG_CONFIG_HOME)")
	}
	var lines []string
	mode := os.FileMode(0o644)
	if b, err := os.ReadFile(file); err == nil {
		if s := strings.TrimRight(string(b), "\n"); s != "" {
			lines = strings.Split(s, "\n")
		}
		if st, err := os.Stat(file); err == nil {
			mode = st.Mode().Perm()
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	var out []string
	done := false
	for _, l := range lines {
		k, _, ok := strings.Cut(strings.SplitN(l, "#", 2)[0], ":")
		if ok && strings.TrimSpace(k) == PinKey {
			if tag != "" && !done {
				out = append(out, PinKey+": "+tag)
				done = true
			}
			continue
		}
		out = append(out, l)
	}
	if tag != "" && !done {
		out = append(out, PinKey+": "+tag)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	text := strings.Join(out, "\n")
	if text != "" {
		text += "\n"
	}
	return os.WriteFile(file, []byte(text), mode)
}
