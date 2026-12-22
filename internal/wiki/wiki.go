// Package wiki는 위키 폴더를 읽어 문서·링크·INDEX를 다룬다.
// 동작 명세는 scripts/wiki.py이고, 같은 위키에서 같은 INDEX.md를 내야 한다 (index_compare_test.go).
package wiki

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/store"
)

const Common = "common"

var (
	Folders        = []string{"decisions", "specs", "plans", "questions", "sessions", "archive"}
	Required       = []string{"id", "title", "status", "summary"}
	RelationFields = []string{"decided_by", "related", "affects", "supersedes",
		"superseded_by", "blocks", "answered_by", "source"}
	HiddenStatus = map[string]bool{"superseded": true, "deprecated": true, "answered": true}
	Statuses     = map[string]bool{"draft": true, "proposed": true, "confirmed": true, "deprecated": true,
		"superseded": true, "open": true, "answered": true, "done": true}
	// Python의 \w는 유니코드 글자·숫자를 포함하므로 같은 뜻으로 옮긴다.
	linkRE = regexp.MustCompile(`\[\[((?:[\p{L}\p{N}_-]+:)?[A-Za-z]+-[\p{L}\p{N}_-]+)\]\]`)
)

// Doc는 문서 하나.
type Doc struct {
	ID, Title, Status, Summary string
	Path                       string // 위키 루트 기준, / 구분
	Folder, Scope              string
	Meta                       Meta
	Links                      []string // 정렬, 중복 없음
	Images                     []ImageRef
}

// LastDate는 문서의 마지막 날짜(YYYY-MM-DD): updated가 있으면 그것, 없으면 date. 날짜 꼴이 아니면 "".
func (d *Doc) LastDate() string {
	for _, k := range []string{"updated", "date"} {
		v := d.Meta.Get(k)
		if _, err := time.Parse("2006-01-02", v); err == nil {
			return v
		}
	}
	return ""
}

// Scope는 공용(common) 또는 프로젝트 하나.
type Scope struct {
	Key  string
	Dir  string
	Meta Meta // PROJECT.md 머리말 (common은 비어 있음)
	Docs []*Doc
	byID map[string]*Doc
}

type ref struct{ scope, id string }

// Wiki는 읽어 들인 위키 전체.
type Wiki struct {
	Root      string
	Scopes    []*Scope // common 먼저, 그다음 프로젝트 키 순서
	Warnings  []string
	byKey     map[string]*Scope
	backlinks map[ref][]ref
	commonReg map[string][]string // .llmw/config의 스킬 등록 (skills.go)
}

func skip(name string) bool { return strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") }

func readText(path string) (string, error) {
	b, err := store.ReadFile(path)
	if err != nil {
		return "", err
	}
	return NormalizeNewlines(string(b)), nil
}

// Load는 root의 위키를 읽는다. 문서 문제는 오류가 아니라 Warnings에 쌓인다.
func Load(root string) (*Wiki, error) {
	UseLanguage(root)
	w := &Wiki{Root: root, byKey: map[string]*Scope{}, backlinks: map[ref][]ref{}}
	w.addScope(&Scope{Key: Common, Dir: root, Meta: Meta{}})
	entries, err := os.ReadDir(filepath.Join(root, "projects"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	names := []string{}
	for _, e := range entries {
		if e.IsDir() && !skip(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		dir := filepath.Join(root, "projects", name)
		text, err := readText(filepath.Join(dir, "PROJECT.md"))
		if err != nil {
			w.warn(T("projects/%s: no PROJECT.md (skipped)"), name)
			continue
		}
		meta, _ := ParseFrontMatter(text)
		if isPlaceholder(meta.Get("summary")) {
			w.warn(T("projects/%s/PROJECT.md: summary is still the template"), name)
		}
		w.addScope(&Scope{Key: name, Dir: dir, Meta: meta})
	}
	for _, s := range w.Scopes {
		if err := w.loadDocs(s); err != nil {
			return nil, err
		}
	}
	w.linkAll()
	w.checkImages()
	return w, nil
}

func (w *Wiki) warn(format string, a ...any) {
	w.Warnings = append(w.Warnings, fmt.Sprintf(format, a...))
}

func (w *Wiki) addScope(s *Scope) {
	s.byID = map[string]*Doc{}
	w.Scopes = append(w.Scopes, s)
	w.byKey[s.Key] = s
}

// Doc은 범위 안에서 ID로 문서를 찾는다.
func (s *Scope) Doc(id string) *Doc { return s.byID[id] }

// Scope는 키로 범위를 찾는다.
func (w *Wiki) Scope(key string) *Scope { return w.byKey[key] }

// mdFiles는 Python의 sorted(dir.rglob("*.md"))처럼 경로 조각 순서로 정렬한 파일 목록이다.
func mdFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, p)
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool {
		a := strings.Split(filepath.ToSlash(files[i]), "/")
		b := strings.Split(filepath.ToSlash(files[j]), "/")
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return len(a) < len(b)
	})
	return files, err
}

func (w *Wiki) loadDocs(s *Scope) error {
	for _, folder := range Folders {
		fdir := filepath.Join(s.Dir, folder)
		if st, err := os.Stat(fdir); err != nil || !st.IsDir() {
			continue
		}
		files, err := mdFiles(fdir)
		if err != nil {
			return err
		}
		for _, path := range files {
			if skip(filepath.Base(path)) {
				continue
			}
			text, err := readText(path)
			if err != nil {
				return err
			}
			meta, body := ParseFrontMatter(text)
			rel, _ := filepath.Rel(w.Root, path)
			rel = filepath.ToSlash(rel)
			var missing []string
			for _, f := range Required {
				if meta[f].Empty() {
					missing = append(missing, "'"+f+"'")
				}
			}
			if len(missing) > 0 {
				w.warn(T("%s: missing required fields [%s]"), rel, strings.Join(missing, ", "))
				continue
			}
			id := meta.Get("id")
			if isPlaceholder(meta.Get("summary")) {
				w.warn(T("%s: summary is still the template (write a one-line summary)"), rel)
			}
			for _, f := range []string{"title", "summary"} {
				if raw, c, _ := fieldComment(text, f); c != "" {
					w.warn(T("%s: %s is cut at ' #' (the rest is read as a comment) → llmw set %s %s=\"%s %s\""), rel, f, id, f, UnquoteValue(raw), c)
				}
			}
			if prev, ok := s.byID[id]; ok {
				w.warn(T("%s: duplicate ID %s (%s)"), rel, id, prev.Path)
				continue
			}
			links := map[string]bool{}
			for _, m := range linkRE.FindAllStringSubmatch(body, -1) {
				links[m[1]] = true
			}
			for _, f := range RelationFields {
				for _, v := range meta[f].Items() {
					links[v] = true
				}
			}
			doc := &Doc{ID: id, Title: meta.Get("title"), Status: meta.Get("status"),
				Summary: meta.Get("summary"), Path: rel, Folder: folder, Scope: s.Key, Meta: meta}
			doc.Images = ImageRefs(body, rel, strings.Count(text[:len(text)-len(body)], "\n"))
			for l := range links {
				doc.Links = append(doc.Links, l)
			}
			sort.Strings(doc.Links)
			s.Docs = append(s.Docs, doc)
			s.byID[id] = doc
		}
	}
	return nil
}

func (w *Wiki) linkAll() {
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			for _, target := range d.Links {
				if hit := w.Resolve(target, s.Key); hit != nil {
					r := ref{hit.Scope, hit.ID}
					w.backlinks[r] = append(w.backlinks[r], ref{s.Key, d.ID})
				} else {
					w.warn(T("%s: points to a missing ID → %s"), d.Path, target)
				}
			}
		}
	}
}

// Resolve는 `ID` 또는 `키:ID`를 찾는다. 키가 없으면 scope → common 순서.
func (w *Wiki) Resolve(target, scope string) *Doc {
	if s, id, ok := strings.Cut(target, ":"); ok {
		if sc := w.byKey[s]; sc != nil {
			return sc.byID[id]
		}
		return nil
	}
	for _, key := range []string{scope, Common} {
		if sc := w.byKey[key]; sc != nil {
			if d := sc.byID[target]; d != nil {
				return d
			}
		}
	}
	return nil
}

// Ref는 here 범위에서 doc을 가리키는 표기 (같은 범위면 ID, 아니면 키:ID).
func Ref(d *Doc, here string) string {
	if d.Scope == here {
		return d.ID
	}
	return d.Scope + ":" + d.ID
}

// DocCount는 모든 범위의 문서 수.
func (w *Wiki) DocCount() int {
	n := 0
	for _, s := range w.Scopes {
		n += len(s.Docs)
	}
	return n
}

// Backlinks는 d를 가리키는 문서들이다 (범위·ID 순서).
func (w *Wiki) Backlinks(d *Doc) []*Doc {
	var out []*Doc
	seen := map[ref]bool{}
	for _, r := range w.backlinks[ref{d.Scope, d.ID}] {
		if seen[r] {
			continue
		}
		seen[r] = true
		if sc := w.byKey[r.scope]; sc != nil {
			if src := sc.byID[r.id]; src != nil {
				out = append(out, src)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Scope != out[j].Scope {
			return out[i].Scope < out[j].Scope
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Body는 문서 파일에서 머리말을 뺀 본문이다.
func (w *Wiki) Body(d *Doc) (string, error) {
	text, err := readText(filepath.Join(w.Root, filepath.FromSlash(d.Path)))
	if err != nil {
		return "", err
	}
	_, body := ParseFrontMatter(text)
	return body, nil
}

// DocByPath는 위키 루트 기준 경로(/ 구분)로 문서를 찾는다.
func (w *Wiki) DocByPath(rel string) *Doc {
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			if d.Path == rel {
				return d
			}
		}
	}
	return nil
}

// placeholders는 템플릿의 summary 자리 글 (영어 원문). 위키 언어와 상관없이 모든 언어로 알아본다.
var placeholders = []string{"one-line summary for the index", "one-line summary", "what the project builds, in one line"}

func isPlaceholder(s string) bool {
	for _, p := range placeholders {
		for _, v := range i18n.CAll(p) {
			if s == v {
				return true
			}
		}
	}
	return false
}

// Language는 위키의 언어: <위키>/.llmw/config의 `lang:`. 없으면 i18n.LegacyContent (언어 설정 전에 만든 위키는 한국어).
func Language(root string) string {
	if l := i18n.Normalize(i18n.ConfigLang(filepath.Join(root, ".llmw", "config"))); l != "" {
		return l
	}
	return i18n.LegacyContent
}

// UseLanguage는 위키에 쓰고 AI가 읽는 글의 언어를 root 위키의 언어로 정한다. 모르는 언어면 영어.
func UseLanguage(root string) {
	if root == "" {
		return
	}
	if !i18n.SetContent(Language(root)) {
		i18n.SetContent(i18n.Default)
	}
}
