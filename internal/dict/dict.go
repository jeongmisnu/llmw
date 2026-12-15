// Package dict는 범위마다 하나인 검색 사전이다 (위키 SPEC-search-dictionary).
//
// 사전은 <범위 폴더>/.llmw/dict.json 에 있고 llmw만 읽고 쓴다. 공통 사전은 위키 루트,
// 프로젝트 사전은 projects/<키>/ 아래다. 프로젝트 사전은 공통 사전을 물려받고,
// 같은 낱말이면 프로젝트 쪽이 이긴다.
//
// 사전에는 두 가지 줄이 있다.
//   - 낱말 줄: 문서에서 쓰는 말(term)과, 검색에 들어올 수 있는 같은 말(same), 그 말이 가리키는 항목 ID(items, `power.*`처럼 * 로 앞부분 맞추기)
//   - 항목 줄: 제목 끝 숨김 ID(SPEC-x#i3)별 제목·상태·대체한 곳·같은 말 (항목 상태 기능이 쓴다)
//
// 손으로 고치면 sum이 맞지 않아 llmw save가 멈춘다.
package dict

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

// RelPath는 범위 폴더 안에서 사전 파일의 자리.
const RelPath = ".llmw/dict.json"

// FormatVersion은 사전 파일 형식 번호.
const FormatVersion = 1

// Word는 낱말 줄.
type Word struct {
	Term  string   `json:"term"`
	Same  []string `json:"same,omitempty"`
	Items []string `json:"items,omitempty"`
}

// Item은 항목 줄 (제목 끝 숨김 ID 하나).
type Item struct {
	ID           string   `json:"id"`  // 문서 안 짧은 ID (i3). 같은 문서 안에서 다시 쓰지 않는다
	Doc          string   `json:"doc"` // 문서 ID (SPEC-weather). 전체 주소는 Doc + "#" + ID
	Title        string   `json:"title,omitempty"`
	State        string   `json:"state,omitempty"`         // proposed | confirmed | superseded | deprecated
	SupersededBy string   `json:"superseded_by,omitempty"` // SPEC-x#i2 또는 ADR ID
	Same         []string `json:"same,omitempty"`
}

// Addr는 항목의 전체 주소 (SPEC-weather#i3).
func (it Item) Addr() string { return it.Doc + "#" + it.ID }

// File은 사전 파일 하나.
type File struct {
	Version int    `json:"version"`
	Words   []Word `json:"words"`
	Items   []Item `json:"items"`
	Sum     string `json:"sum"`
}

// Path는 범위 폴더 dir의 사전 파일 경로.
func Path(dir string) string { return filepath.Join(dir, filepath.FromSlash(RelPath)) }

// ErrEdited는 사전 파일을 llmw 밖에서 고쳤을 때.
var ErrEdited = errors.New("dictionary was edited outside llmw")

// Load는 범위 폴더 dir의 사전을 읽는다. 파일이 없으면 빈 사전.
// 손으로 고친 파일(sum 불일치)이면 읽은 내용과 ErrEdited를 함께 돌려준다.
func Load(dir string) (*File, error) {
	b, err := os.ReadFile(Path(dir))
	if errors.Is(err, os.ErrNotExist) {
		return &File{Version: FormatVersion}, nil
	}
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", Path(dir), err)
	}
	if f.Sum != f.sum() {
		return &f, ErrEdited
	}
	return &f, nil
}

// Save는 정렬하고 sum을 매겨 저장한다.
func (f *File) Save(dir string) error {
	f.normalize()
	f.Version = FormatVersion
	f.Sum = f.sum()
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(Path(dir)), 0o755); err != nil {
		return err
	}
	return store.WriteFileIn(dir, Path(dir), append(b, '\n'), 0o644)
}

func (f *File) sum() string {
	c := *f
	c.Sum = ""
	b, _ := json.Marshal(struct {
		W []Word
		I []Item
	}{c.Words, c.Items})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

func (f *File) normalize() {
	for i := range f.Words {
		f.Words[i].Same = uniq(f.Words[i].Same)
		f.Words[i].Items = uniq(f.Words[i].Items)
	}
	for i := range f.Items {
		f.Items[i].Same = uniq(f.Items[i].Same)
	}
	sort.SliceStable(f.Words, func(a, b int) bool { return f.Words[a].Term < f.Words[b].Term })
	sort.SliceStable(f.Items, func(a, b int) bool {
		if f.Items[a].Doc != f.Items[b].Doc {
			return f.Items[a].Doc < f.Items[b].Doc
		}
		return idNum(f.Items[a].ID) < idNum(f.Items[b].ID)
	})
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		x = strings.TrimSpace(x)
		if x == "" || seen[strings.ToLower(x)] {
			continue
		}
		seen[strings.ToLower(x)] = true
		out = append(out, x)
	}
	return out
}

// Add는 낱말 term에 같은 말 same과 항목 ID items를 더한다. 없던 낱말이면 새 줄.
// term이 항목 ID(SPEC-x#i3)면 그 항목 줄의 같은 말에 더한다. 더한 것이 있으면 true.
func (f *File) Add(term string, same, items []string) (bool, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return false, errors.New("empty term")
	}
	if strings.Contains(term, "#") {
		for i := range f.Items {
			if f.Items[i].Addr() == term {
				n := len(uniq(f.Items[i].Same))
				f.Items[i].Same = uniq(append(f.Items[i].Same, same...))
				return len(f.Items[i].Same) > n, nil
			}
		}
		return false, fmt.Errorf("no item %s in this dictionary", term)
	}
	for i := range f.Words {
		if strings.EqualFold(f.Words[i].Term, term) {
			w := &f.Words[i]
			n := len(uniq(w.Same)) + len(uniq(w.Items))
			w.Same = uniq(append(w.Same, same...))
			w.Items = uniq(append(w.Items, items...))
			return len(w.Same)+len(w.Items) > n, nil
		}
	}
	f.Words = append(f.Words, Word{Term: term, Same: uniq(same), Items: uniq(items)})
	return true, nil
}

// Synonyms는 검색어(소문자)마다 넓혀 찾을 말을 돌려준다. 앞 사전이 먼저(공통), 뒤 사전(프로젝트)이 같은 낱말을 덮는다.
// 낱말 줄: term·same 어느 것으로 찾아도 term·same·items 모두로 넓힌다 (자기 자신 빼고).
// 항목 줄: 같은 말로 찾으면 항목 제목으로 넓힌다.
// `*`로 끝나는 말은 항목 ID 앞부분 맞추기다 (power.* → power.fire).
func Synonyms(files ...*File) map[string][]string {
	out := map[string][]string{}
	for _, f := range files {
		if f == nil {
			continue
		}
		layer := map[string][]string{}
		for _, w := range f.Words {
			group := append([]string{w.Term}, w.Same...)
			for _, k := range group {
				k = strings.ToLower(k)
				var ex []string
				for _, g := range group {
					if strings.ToLower(g) != k {
						ex = append(ex, strings.ToLower(g))
					}
				}
				ex = append(ex, lower(w.Items)...)
				layer[k] = append(layer[k], ex...)
			}
		}
		for _, it := range f.Items {
			if it.Title == "" {
				continue
			}
			for _, s := range it.Same {
				k := strings.ToLower(s)
				layer[k] = append(layer[k], strings.ToLower(it.Title))
			}
		}
		for k, v := range layer {
			out[k] = uniq(v) // 같은 낱말이면 뒤(프로젝트) 사전이 이긴다
		}
	}
	return out
}

func lower(xs []string) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = strings.ToLower(x)
	}
	return out
}

// MergePhrases는 이어진 낱말 두세 개가 사전의 말(구)과 같으면 한 낱말로 묶는다 ("바람 크기").
func MergePhrases(terms []string, syn map[string][]string) []string {
	var out []string
	for i := 0; i < len(terms); {
		merged := false
		for n := 3; n >= 2; n-- {
			if i+n > len(terms) {
				continue
			}
			p := strings.Join(terms[i:i+n], " ")
			if _, ok := syn[p]; ok {
				out = append(out, p)
				i += n
				merged = true
				break
			}
		}
		if !merged {
			out = append(out, terms[i])
			i++
		}
	}
	return out
}

// idNum은 "i12" → 12 (정렬용). 모양이 다르면 0.
func idNum(id string) int {
	n := 0
	for _, c := range strings.TrimPrefix(id, "i") {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
