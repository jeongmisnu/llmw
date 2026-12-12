package wiki

// 문서 속 이미지 (SPEC-doc-images): `![대체 글](../assets/<ID>-<이름>.png)`.
// 경로는 문서 파일 기준 상대 경로이고 늘 `/`로 쓴다. 이미지는 범위마다 assets/ 폴더에 둔다.

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

// AssetsDir는 범위마다 이미지를 두는 폴더 이름.
const AssetsDir = "assets"

// ImageRE는 마크다운 이미지 문법. 제목("...")은 받아 두지만 쓰지 않는다.
var ImageRE = regexp.MustCompile(`!\[([^\[\]\n]*)\]\(([^()\s]+)(?:\s+"[^"\n]*")?\)`)

// ImageRef는 문서 본문의 이미지 참조 하나.
type ImageRef struct {
	Alt    string
	Target string // 문서에 쓴 그대로
	Path   string // 위키 루트 기준 경로 (/ 구분). 위키 안 파일이 아니면 ""
	Line   int    // 문서 파일의 줄 번호
	Remote bool   // http(s):// 주소
	Bad    string // 경로 문제 (영어 원문 메시지, 없으면 "")
}

// 경로 문제 (T로 번역해 보여 준다).
const (
	imgOutside = "image path leaves the wiki"
	imgScheme  = "image path must be a relative path inside the wiki (no file:, data: or absolute paths)"
)

// ImageRefs는 본문의 이미지 참조들이다. 코드 블록과 코드 안의 것은 뺀다.
// docPath는 문서의 위키 기준 경로, off는 본문 앞(머리말)의 줄 수.
func ImageRefs(body, docPath string, off int) []ImageRef {
	plain := body
	for _, re := range []*regexp.Regexp{fencedRE, codeRE} {
		plain = re.ReplaceAllStringFunc(plain, func(s string) string {
			return strings.Map(func(r rune) rune {
				if r == '\n' {
					return r
				}
				return ' '
			}, s)
		})
	}
	var out []ImageRef
	for _, m := range ImageRE.FindAllStringSubmatchIndex(plain, -1) {
		ref := ImageRef{Alt: strings.TrimSpace(plain[m[2]:m[3]]), Target: plain[m[4]:m[5]],
			Line: off + strings.Count(plain[:m[0]], "\n") + 1}
		ref.Path, ref.Remote, ref.Bad = ResolveImage(docPath, ref.Target)
		out = append(out, ref)
	}
	return out
}

// ResolveImage는 문서 docPath에서 쓴 이미지 대상을 위키 기준 경로로 푼다.
// 바깥 주소면 remote, 쓸 수 없는 경로면 bad에 영어 원문 메시지.
func ResolveImage(docPath, target string) (rel string, remote bool, bad string) {
	p, _, _ := strings.Cut(target, "#")
	p, _, _ = strings.Cut(p, "?")
	low := strings.ToLower(p)
	switch {
	case strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://"):
		return "", true, ""
	case strings.Contains(p, ":") || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) || p == "":
		return "", false, imgScheme
	}
	if u, err := url.PathUnescape(p); err == nil { // 마크다운에서 빈칸은 %20으로 쓴다
		p = u
	}
	p = strings.ReplaceAll(p, `\`, "/") // check가 따로 경고한다
	rel = path.Clean(path.Join(path.Dir(docPath), p))
	if rel == ".." || strings.HasPrefix(rel, "../") || rel == "." {
		return "", false, imgOutside
	}
	return rel, false, ""
}

// ImageFiles는 위키의 이미지 파일들 (위키 기준 경로, 정렬). 숨은 폴더와 `_`·`.` 파일은 뺀다.
func ImageFiles(root string) []string {
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !d.Type().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if store.ImageType(rel) != "" {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// ImageUsers는 위키 기준 이미지 경로 → 그 이미지를 쓰는 문서들.
func (w *Wiki) ImageUsers() map[string][]*Doc {
	m := map[string][]*Doc{}
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			seen := map[string]bool{}
			for _, im := range d.Images {
				if im.Path != "" && !seen[im.Path] {
					seen[im.Path] = true
					m[im.Path] = append(m[im.Path], d)
				}
			}
		}
	}
	return m
}

// checkImages는 Load가 부른다. 이미지 참조의 오류와 경고를 Warnings에 더한다.
// 오류(없는 파일·위키 밖 경로·형식·크기)는 save를 멈춘다 (app.blockingWarnings).
func (w *Wiki) checkImages() {
	max := store.ImageMaxBytes(w.Root)
	files := ImageFiles(w.Root)
	have := map[string]bool{}
	lower := map[string][]string{}
	for _, f := range files {
		have[f] = true
		lower[strings.ToLower(f)] = append(lower[strings.ToLower(f)], f)
	}
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			for _, im := range d.Images {
				at := func(format string, a ...any) {
					w.warn("%s:%d: "+format, append([]any{d.Path, im.Line}, a...)...)
				}
				switch {
				case im.Remote:
					at(T("outside image is not loaded (keep images in the wiki) → %s"), im.Target)
					continue
				case im.Bad != "":
					at("%s → %s", T(im.Bad), im.Target)
					continue
				}
				if strings.Contains(im.Target, `\`) {
					at(T("image path uses \\ (write / on every system) → %s"), strings.ReplaceAll(im.Target, `\`, "/"))
				}
				if store.ImageType(im.Path) == "" {
					at(T("unsupported image format (use %s) → %s"), strings.Join(store.ImageExts(), " "), im.Target)
					continue
				}
				if !have[im.Path] {
					if c := lower[strings.ToLower(im.Path)]; len(c) > 0 {
						at(T("image file is missing → %s (letter case differs from %s)"), im.Target, c[0])
					} else {
						at(T("image file is missing → %s"), im.Target)
					}
					continue
				}
				if st, err := os.Stat(filepath.Join(w.Root, filepath.FromSlash(im.Path))); err == nil && st.Size() > max {
					at(T("image is over the size limit (%d MB, image_max_mb in .llmw/config) → %s"), max>>20, im.Target)
				}
				if im.Alt == "" {
					at(T("image has no alt text (say what the picture shows) → %s"), im.Target)
				}
			}
		}
	}
	var clash []string
	for _, c := range lower {
		if len(c) > 1 {
			clash = append(clash, strings.Join(c, ", "))
		}
	}
	sort.Strings(clash)
	for _, c := range clash {
		w.warn(T("image names differ only in letter case (one file on Windows and macOS): %s"), c)
	}
}

// UnusedImages는 어떤 문서도 쓰지 않는 이미지 파일 경고 (check --strict).
func (w *Wiki) UnusedImages() []string {
	users := w.ImageUsers()
	var out []string
	for _, f := range ImageFiles(w.Root) {
		if len(users[f]) == 0 {
			out = append(out, f+": "+T("image not used by any document"))
		}
	}
	return out
}

