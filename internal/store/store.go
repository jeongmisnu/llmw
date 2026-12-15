// Package store는 llmw가 git 없이 위키의 저장 기록을 남기는 곳이다 (git의 commit에 해당).
//
// <위키>/.llmw/saves/<번호>.md   저장 하나: 언제·누가·메시지·바뀐 파일과 내용 해시 (사용자가 읽는 글)
// <위키>/.llmw/objects/xx/<해시>  파일 내용 (gzip). 같은 내용은 한 번만 남는다.
//
// 저장 기록은 덧붙이기만 한다. 어떤 원격에도 보내지 않는다.
package store

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	Dir        = ".llmw"
	SavesDir   = "saves"
	ObjectsDir = "objects"
)

// Op는 파일 하나의 변화.
const (
	Added    = "A"
	Modified = "M"
	Deleted  = "D"
)

// File은 저장 하나에 든 파일 변화.
type File struct {
	Op   string
	Hash string // Deleted면 ""
	Path string // 위키 루트 기준, / 구분
}

// Save는 저장 기록 하나.
type Save struct {
	N        int
	Date     string
	By       string
	Message  string
	Source   string // 다른 곳에서 가져온 기록이면 그 출처 (예: "git 1a2b3c4")
	Approved string // 이미지를 바꾸거나 지운 저장이면 사용자의 허락 원문
	Files    []File
}

// Store는 위키 하나의 저장 기록.
type Store struct {
	Root  string
	Saves []*Save
}

// Now는 시각 (테스트에서 바꾼다).
var Now = time.Now

func (s *Store) dir(parts ...string) string {
	return filepath.Join(append([]string{s.Root, Dir}, parts...)...)
}

// Open은 저장 기록을 읽는다. 아직 저장이 없으면 빈 기록.
func Open(root string) (*Store, error) {
	s := &Store{Root: root}
	ents, err := os.ReadDir(s.dir(SavesDir))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, ".") {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(name, ".md"))
		if err != nil {
			continue
		}
		b, err := ReadFile(s.dir(SavesDir, name))
		if err != nil {
			return nil, err
		}
		sv, err := parseSave(string(b))
		if err != nil {
			return nil, fmt.Errorf("%s: %v", s.dir(SavesDir, name), err)
		}
		sv.N = n
		s.Saves = append(s.Saves, sv)
	}
	sort.Slice(s.Saves, func(i, j int) bool { return s.Saves[i].N < s.Saves[j].N })
	return s, nil
}

// Last는 마지막 저장 (없으면 nil).
func (s *Store) Last() *Save {
	if len(s.Saves) == 0 {
		return nil
	}
	return s.Saves[len(s.Saves)-1]
}

// Get은 번호로 저장을 찾는다.
func (s *Store) Get(n int) *Save {
	for _, sv := range s.Saves {
		if sv.N == n {
			return sv
		}
	}
	return nil
}

// Tree는 저장 n까지 반영한 파일 목록 (경로 → 해시). n <= 0 이면 마지막 저장까지.
func (s *Store) Tree(n int) map[string]string {
	t := map[string]string{}
	for _, sv := range s.Saves {
		if n > 0 && sv.N > n {
			break
		}
		for _, f := range sv.Files {
			if f.Op == Deleted {
				delete(t, f.Path)
			} else {
				t[f.Path] = f.Hash
			}
		}
	}
	return t
}

// Before는 저장 n 바로 앞의 파일 목록.
func (s *Store) Before(n int) map[string]string {
	t := map[string]string{}
	for _, sv := range s.Saves {
		if sv.N >= n {
			break
		}
		for _, f := range sv.Files {
			if f.Op == Deleted {
				delete(t, f.Path)
			} else {
				t[f.Path] = f.Hash
			}
		}
	}
	return t
}

// FirstSeen은 경로가 처음 저장된 저장 번호 (없으면 0).
func (s *Store) FirstSeen(path string) int {
	for _, sv := range s.Saves {
		for _, f := range sv.Files {
			if f.Path == path && f.Op == Added {
				return sv.N
			}
		}
	}
	return 0
}

// imageTypes는 위키 문서에 넣을 수 있는 이미지 형식 (확장자 → Content-Type). SVG는 스크립트를 담을 수 있어 뺀다.
var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
}

// ImageType은 경로가 지원하는 이미지면 그 Content-Type, 아니면 "". 확장자의 대소문자는 가리지 않는다.
func ImageType(rel string) string {
	return imageTypes[strings.ToLower(path.Ext(rel))]
}

// ImageExts는 지원하는 이미지 확장자 (정렬).
func ImageExts() []string {
	var out []string
	for k := range imageTypes {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// DefaultImageMaxMB는 이미지 하나의 기본 크기 한도 (MB). <위키>/.llmw/config의 `image_max_mb:`로 바꾼다.
const DefaultImageMaxMB = 5

// ImageMaxBytes는 root 위키의 이미지 하나 크기 한도 (바이트).
func ImageMaxBytes(root string) int64 {
	mb := int64(DefaultImageMaxMB)
	if b, err := ReadFile(filepath.Join(root, Dir, "config")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			k, v, ok := strings.Cut(strings.SplitN(line, "#", 2)[0], ":")
			if ok && strings.TrimSpace(k) == "image_max_mb" {
				if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && n > 0 {
					mb = n
				}
			}
		}
	}
	return mb << 20
}

// DictFile은 범위 폴더 안 검색 사전 (위키 SPEC-search-dictionary). .llmw 안이지만 저장 기록 대상이다.
const DictFile = ".llmw/dict.json"

// isDict는 공통(<위키>/.llmw/dict.json) 또는 프로젝트(projects/<키>/.llmw/dict.json) 사전인지.
func isDict(rel string) bool {
	if rel == DictFile {
		return true
	}
	p := strings.Split(rel, "/")
	return len(p) == 4 && p[0] == "projects" && !strings.HasPrefix(p[1], ".") && p[2]+"/"+p[3] == DictFile
}

// Tracked는 저장 대상 파일인지: .md 파일과 이미지, 검색 사전. 숨은 폴더(.git·.llmw 등)와 macOS `._` 파일 제외.
func Tracked(rel string) bool {
	if strings.ContainsAny(rel, "\r\n") {
		return false // 저장 파일은 한 줄에 경로 하나: 줄바꿈 든 이름은 기록할 수 없다
	}
	if isDict(rel) {
		return true
	}
	if !strings.HasSuffix(rel, ".md") && ImageType(rel) == "" {
		return false
	}
	for _, p := range strings.Split(rel, "/") {
		if strings.HasPrefix(p, ".") {
			return false
		}
	}
	return true
}

// Scan은 지금 위키 폴더의 저장 대상 파일과 그 내용 해시.
func (s *Store) Scan() (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(s.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == s.Root {
			return nil
		}
		rel, _ := filepath.Rel(s.Root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			// 숨은 폴더는 건너뛴다. 단 사전이 있는 .llmw (위키 루트, projects/<키>/) 는 dict.json만 본다
			if strings.HasPrefix(d.Name(), ".") && !isDict(rel+"/dict.json") {
				return filepath.SkipDir
			}
			if strings.HasSuffix("/"+filepath.ToSlash(filepath.Dir(rel)), "/.llmw") {
				return filepath.SkipDir // .llmw/saves·objects 등은 보지 않는다
			}
			return nil
		}
		if !d.Type().IsRegular() || !Tracked(rel) {
			return nil
		}
		b, err := ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = HashBytes(b)
		return nil
	})
	return out, err
}

// HashBytes는 내용의 sha256 (16진수 64자).
func HashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Diff는 old → cur 로 가는 파일 변화 (경로 순).
func Diff(old, cur map[string]string) []File {
	var out []File
	for p, h := range cur {
		if oh, ok := old[p]; !ok {
			out = append(out, File{Added, h, p})
		} else if oh != h {
			out = append(out, File{Modified, h, p})
		}
	}
	for p := range old {
		if _, ok := cur[p]; !ok {
			out = append(out, File{Deleted, "", p})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// Changes는 마지막 저장 뒤 바뀐 파일.
func (s *Store) Changes() ([]File, error) {
	cur, err := s.Scan()
	if err != nil {
		return nil, err
	}
	return Diff(s.Tree(0), cur), nil
}

// ValidHash는 hash가 sha256 16진수 64자(소문자)인지.
func ValidHash(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	for _, c := range hash {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (s *Store) objectPath(hash string) string {
	return s.dir(ObjectsDir, hash[:2], hash[2:])
}

// Put은 내용을 objects에 넣고 해시를 돌려준다.
func (s *Store) Put(b []byte) (string, error) {
	h := HashBytes(b)
	p := s.objectPath(h)
	if _, err := os.Stat(p); err == nil {
		return h, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return h, WriteFileIn(s.Root, p, buf.Bytes(), 0o644) // 같은 내용을 두 llmw가 동시에 넣어도 임시 파일이 겹치지 않는다
}

// Read는 해시의 내용을 읽는다.
func (s *Store) Read(hash string) ([]byte, error) {
	if !ValidHash(hash) { // 조작된 저장 파일의 해시가 objects 밖 경로를 가리키지 않게
		return nil, fmt.Errorf("bad hash %q", hash)
	}
	f, err := os.Open(s.objectPath(hash))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}

// Commit은 바뀐 파일을 저장 기록 하나로 남긴다. 바뀐 게 없으면 nil.
// read는 경로의 지금 내용을 준다 (nil이면 위키 폴더에서 읽는다).
func (s *Store) Commit(files []File, meta Save, read func(path string) ([]byte, error)) (*Save, error) {
	if len(files) == 0 {
		return nil, nil
	}
	if read == nil {
		read = func(p string) ([]byte, error) { return ReadFile(filepath.Join(s.Root, filepath.FromSlash(p))) }
	}
	// 값마다 한 줄로: 줄바꿈이 든 값(--by 등)이 `- 이름: 값` 줄이나 파일 줄로 읽히지 않게
	sv := &Save{Date: oneLine(meta.Date), By: oneLine(meta.By), Message: oneLine(meta.Message), Source: oneLine(meta.Source), Approved: meta.Approved}
	if sv.Date == "" {
		sv.Date = Now().Format("2006-01-02 15:04")
	}
	for _, f := range files {
		if f.Op != Deleted {
			b, err := read(f.Path)
			if err != nil {
				return nil, err
			}
			h, err := s.Put(b)
			if err != nil {
				return nil, err
			}
			f.Hash = h
		}
		sv.Files = append(sv.Files, f)
	}
	if err := os.MkdirAll(s.dir(SavesDir), 0o755); err != nil {
		return nil, err
	}
	n := 1
	if last := s.Last(); last != nil {
		n = last.N + 1
	}
	text := []byte(sv.render())
	for ; ; n++ {
		// 임시 파일에 다 쓴 뒤 붙인다: 쓰다 꺼지거나 디스크가 차도 반쯤 쓴 저장 파일이 남지 않고,
		// 잠금 없이 읽는 쪽(뷰어 등)도 빈 파일이나 반쪽 파일을 보지 않는다.
		err := CreateFile(s.dir(SavesDir, fmt.Sprintf("%06d.md", n)), text, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue // 다른 llmw가 같은 번호를 먼저 썼다
		}
		if err != nil {
			return nil, err
		}
		break
	}
	sv.N = n
	s.Saves = append(s.Saves, sv)
	return sv, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// 저장 파일 형식. 머리 줄과 `- 이름: 값` 줄, 빈 줄 뒤에 `<op> <hash|-> <path>` 줄.
func (sv *Save) render() string {
	var b strings.Builder
	b.WriteString("# llmw save\n\n")
	fmt.Fprintf(&b, "- date: %s\n", sv.Date)
	fmt.Fprintf(&b, "- by: %s\n", sv.By)
	fmt.Fprintf(&b, "- message: %s\n", sv.Message)
	if sv.Source != "" {
		fmt.Fprintf(&b, "- source: %s\n", sv.Source)
	}
	if sv.Approved != "" {
		fmt.Fprintf(&b, "- approved: %s\n", oneLine(sv.Approved))
	}
	b.WriteString("\n")
	for _, f := range sv.Files {
		h := f.Hash
		if h == "" {
			h = "-"
		}
		fmt.Fprintf(&b, "%s %s %s\n", f.Op, h, f.Path)
	}
	return b.String()
}

func parseSave(text string) (*Save, error) {
	sv := &Save{}
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "- "):
			k, v, _ := strings.Cut(line[2:], ": ")
			switch k {
			case "date":
				sv.Date = v
			case "by":
				sv.By = v
			case "message":
				sv.Message = v
			case "source":
				sv.Source = v
			case "approved":
				sv.Approved = v
			}
		default:
			parts := strings.SplitN(line, " ", 3)
			if len(parts) != 3 || (parts[0] != Added && parts[0] != Modified && parts[0] != Deleted) {
				return nil, fmt.Errorf("bad line %q", line)
			}
			h := parts[1]
			if h == "-" {
				h = ""
			} else if !ValidHash(h) {
				return nil, fmt.Errorf("bad hash in line %q", line)
			}
			sv.Files = append(sv.Files, File{parts[0], h, parts[2]})
		}
	}
	return sv, sc.Err()
}

// SourceGuard는 위키가 llmw 소스 폴더 안에 있으면 오류를 돌려준다.
// 공개 llmw 저장소에 개인 기록이 섞이지 않게 한다.
func SourceGuard(root string) error {
	dir, _ := filepath.Abs(root)
	for {
		b, err := ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(strings.TrimSpace(string(b)), "module github.com/jeongmisnu/llmw") {
			return fmt.Errorf("%s", dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
