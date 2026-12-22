// Package learn은 검색 사전의 후보를 모은다 (위키 SPEC-search-dictionary "빗나간 말 제안").
//
// find가 빗나간 뒤 연 문서를 빗나간 낱말과 짝지어 둔다. 사전에는 쓰지 않는다: 사용자가 뷰어(/dict)에서
// 더하거나 버린다. 기록은 이 컴퓨터의 <위키>/.llmw/dict-learn.log 에만 있고 저장 기록에 들어가지 않는다.
//
// 기록은 한 줄에 JSON 하나를 덧붙이기만 한다. find·show는 위키 쓰기 잠금을 잡지 않으므로 여러 AI가 함께 써도
// 줄이 섞이지 않게 하려는 것이다. 기록에 실패해도 검색은 그대로 된다.
package learn

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// File은 기록 파일 (위키 루트 기준).
const File = ".llmw/dict-learn.log"

const (
	window    = 10 * time.Minute    // 빗나간 검색과 문서 열기를 잇는 시간
	keepPairs = 90 * 24 * time.Hour // 확인하지 않은 짝을 두는 기간
	maxRefs   = 200                 // 검색 하나에 적는 결과 문서 수
	maxMissed = 2                   // 이보다 많은 낱말이 빗나갔으면 어느 말 탓인지 몰라 짝짓지 않는다
	maxTitle  = 6                   // 고를 수 있게 보이는 제목 낱말 수
)

// compactAt은 기록을 줄이는 크기 (테스트에서 바꾼다).
var compactAt int64 = 256 << 10

// Now는 시각 (테스트에서 바꾼다).
var Now = time.Now

const (
	opFind = "find" // 검색 하나와 그 결과 문서
	opOpen = "open" // 문서를 열어 앞의 검색들이 끝남
	opPair = "pair" // 빗나간 낱말과 연 문서
	opDrop = "drop" // 사용자가 버린 짝
)

type record struct {
	T     int64    `json:"t"`
	Op    string   `json:"op"`
	Key   string   `json:"k,omitempty"` // 누가 찾았나 (세션)
	Terms []string `json:"q,omitempty"` // find: 검색어
	Refs  []string `json:"r,omitempty"` // find: 결과 문서 (범위:ID)
	Word  string   `json:"w,omitempty"` // pair·drop: 빗나간 낱말
	Doc   string   `json:"d,omitempty"` // pair·drop: 범위:ID
	Use   []string `json:"u,omitempty"` // pair: 그 뒤에 찾아낸 말
}

func path(root string) string { return filepath.Join(root, filepath.FromSlash(File)) }

func read(root string) []record {
	b, err := store.ReadFile(path(root))
	if err != nil {
		return nil
	}
	var out []record
	for _, l := range bytes.Split(b, []byte("\n")) {
		var r record
		if len(l) > 0 && json.Unmarshal(l, &r) == nil { // 깨진 줄은 건너뛴다
			out = append(out, r)
		}
	}
	return out
}

func write(root string, rs ...record) error {
	var b bytes.Buffer
	for _, r := range rs {
		r.T = Now().Unix()
		l, err := json.Marshal(r)
		if err != nil {
			return err
		}
		b.Write(append(l, '\n'))
	}
	p := path(root)
	if err := store.Inside(root, p); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b.Bytes())
	st, serr := f.Stat()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && serr == nil && st.Size() > compactAt {
		compact(root)
	}
	return err
}

// compact는 끝난 검색과 오래된 짝을 지운다. 버린 짝은 다시 묻지 않게 남긴다.
func compact(root string) {
	now := Now()
	var b bytes.Buffer
	for _, r := range read(root) {
		age := now.Sub(time.Unix(r.T, 0))
		if (r.Op == opFind || r.Op == opOpen) && age > window || r.Op == opPair && age > keepPairs {
			continue
		}
		if l, err := json.Marshal(r); err == nil {
			b.Write(append(l, '\n'))
		}
	}
	_ = store.WriteFileIn(root, path(root), b.Bytes(), 0o600)
}

func docRef(d *wiki.Doc) string { return d.Scope + ":" + d.ID }

// Found는 검색 하나를 적는다. docs는 결과에 나온 문서.
func Found(w *wiki.Wiki, key string, terms []string, docs []*wiki.Doc) {
	r := record{Op: opFind, Key: key, Terms: terms}
	seen := map[string]bool{}
	for _, d := range docs {
		if ref := docRef(d); !seen[ref] && len(r.Refs) < maxRefs {
			seen[ref] = true
			r.Refs = append(r.Refs, ref)
		}
	}
	_ = write(w.Root, r)
}

// Opened는 문서를 열었을 때, 같은 세션이 방금 한 검색 중 이 문서를 못 찾은 것의 빗나간 낱말을 짝짓는다.
func Opened(w *wiki.Wiki, key string, d *wiki.Doc) {
	now := Now()
	var finds []record
	for _, r := range read(w.Root) {
		if r.Key != key || now.Sub(time.Unix(r.T, 0)) > window {
			continue
		}
		switch r.Op {
		case opFind:
			finds = append(finds, r)
		case opOpen:
			finds = nil
		}
	}
	if len(finds) == 0 {
		return
	}
	text, err := docText(w, d)
	if err != nil {
		return
	}
	ref := docRef(d)
	head := strings.ToLower(d.ID + " " + d.Title + " " + d.Summary)
	var out []record
	for i, f := range finds {
		if has(f.Refs, ref) || sentence(f.Terms) {
			continue
		}
		var missed []string
		inHead := false
		for _, t := range f.Terms {
			if covered(text, t) {
				inHead = inHead || covered(head, t)
			} else if t = noun(t); usable(t) && !has(missed, t) {
				missed = append(missed, t)
			}
		}
		if len(missed) == 0 || len(missed) > maxMissed {
			continue
		}
		// 결과가 있던 검색은 그것만으로 빗나갔다고 볼 수 없다. 다른 검색어가 이 문서 제목·요약에 있을 때만 본다.
		if len(f.Refs) > 0 && !inHead {
			continue
		}
		use := replacement(f, finds[i+1:], ref, text)
		for _, m := range missed {
			out = append(out, record{Op: opPair, Word: m, Doc: ref, Use: use})
		}
	}
	_ = write(w.Root, append(out, record{Op: opOpen, Key: key})...)
}

// replacement는 빗나간 검색 뒤에 이 문서를 찾아낸 검색에서 바꿔 쓴 말.
// 두 검색에 같은 말이 있거나(날씨 사이클 → 날씨 주기) 한 낱말 검색일 때만 바꿔 쓴 것으로 본다.
func replacement(miss record, later []record, ref, text string) []string {
	for i := len(later) - 1; i >= 0; i-- {
		g := later[i]
		if !has(g.Refs, ref) {
			continue
		}
		shared := len(miss.Terms) == 1 && len(g.Terms) == 1
		var use []string
		for _, t := range g.Terms {
			if has(miss.Terms, t) {
				shared = true
			} else if usable(t) && strings.Contains(text, t) {
				use = append(use, t)
			}
		}
		if shared && len(use) <= maxMissed {
			return use
		}
		return nil
	}
	return nil
}

func has(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func docText(w *wiki.Wiki, d *wiki.Doc) (string, error) {
	t, err := w.ReadDoc(d)
	return strings.ToLower(d.ID + " " + d.Title + " " + t), err
}

var particles = []string{"에서", "으로", "까지", "부터", "이야", "은", "는", "이", "가", "을", "를", "의", "에", "로", "와", "과", "도", "만", "야"}

// covered는 낱말이 글에 있는지. "주기를"처럼 조사만 다른 말은 있는 것으로 본다 (사전에 넣을 일이 아니다).
func covered(text, t string) bool {
	if strings.Contains(text, t) {
		return true
	}
	for _, p := range particles {
		if s, ok := strings.CutSuffix(t, p); ok && len([]rune(s)) >= 2 && strings.Contains(text, s) {
			return true
		}
	}
	return false
}

// talkWords는 물음·부탁 문장에 드는 말. 이런 검색은 낱말이 아니라 문장이라, 못 찾은 말을 사전에 넣을 일이 아니다.
var talkWords = map[string]bool{}

func init() {
	for _, t := range strings.Fields(`누가 누구 뭐 뭐가 뭐야 뭘 무엇 무엇을 왜 언제 어디 어디서 어디에 어떻게 어떤 어느 얼마 얼마나 몇
		돼 되나 되나요 되는지 될까 싶어 싶은데 해줘 알려줘 찾아줘 하나요 있나 있어 없어 인가 이야
		how what why when where who which does did can should`) {
		talkWords[t] = true
	}
}

func sentence(terms []string) bool {
	for _, t := range terms {
		if talkWords[strings.TrimRight(t, "?!.")] {
			return true
		}
	}
	return false
}

// noun은 낱말에서 이름 뒤에만 붙는 조사를 뗀다 (채팅방에서 → 채팅방). 한 글자 조사는 이름의 끝 글자와 헷갈려
// "에"만 뗀다. "잡는"처럼 꾸미는 말이면 빈 말.
func noun(t string) string {
	for _, p := range []string{"에서는", "에서도", "에서", "에게", "에는", "에도", "으로", "까지", "부터", "에"} {
		if s, ok := strings.CutSuffix(t, p); ok {
			return s
		}
	}
	if strings.HasSuffix(t, "는") {
		return ""
	}
	return t
}

var docIDRE = regexp.MustCompile(`^(?:[a-z0-9_-]+:)?(?:adr|q|log|spec|plan)-`)

// usable은 사전에 넣을 만한 낱말인지: 두 글자 이상이고 글자가 있고, 문서 ID나 경로가 아니다.
func usable(t string) bool {
	n := len([]rune(t))
	if n < 2 || n > 40 || docIDRE.MatchString(t) || strings.ContainsAny(t, "/\\*#") {
		return false
	}
	letter := false
	for _, r := range t {
		if unicode.IsControl(r) {
			return false
		}
		letter = letter || unicode.IsLetter(r)
	}
	return letter
}

// Candidate는 사용자가 확인할 짝 하나: Word로 찾았지만 못 찾고 Doc을 열었다.
type Candidate struct {
	Word  string
	Doc   *wiki.Doc
	Count int
	Last  time.Time
	// Terms는 Word와 같은 말로 고를 수 있는, 문서에 쓴 말. 앞의 Used개는 AI가 실제로 바꿔 써서 찾은 말, 나머지는 제목 낱말.
	Terms []string
	Used  int
}

// Ref는 후보 문서의 범위:ID.
func (c Candidate) Ref() string { return docRef(c.Doc) }

// Candidates는 확인을 기다리는 후보: 많이 나온 것, 최근 것부터. 버린 짝과 이미 사전으로 찾을 수 있는 짝은 빠진다.
func Candidates(w *wiki.Wiki) []Candidate {
	type pair struct{ word, doc string }
	dropped := map[pair]bool{}
	byPair := map[pair]*Candidate{}
	for _, r := range read(w.Root) {
		k := pair{r.Word, r.Doc}
		switch r.Op {
		case opDrop:
			dropped[k] = true
		case opPair:
			c := byPair[k]
			if c == nil {
				scope, _, _ := strings.Cut(r.Doc, ":")
				d := w.Resolve(r.Doc, scope)
				if d == nil || !usable(r.Word) {
					continue // 그새 옮겼거나 지운 문서
				}
				c = &Candidate{Word: r.Word, Doc: d}
				byPair[k] = c
			}
			c.Count++
			c.Last = time.Unix(r.T, 0)
			for _, u := range r.Use {
				if !has(c.Terms, u) {
					c.Terms = append(c.Terms, u)
				}
			}
		}
	}
	syns := map[string]map[string][]string{}
	var out []Candidate
	for k, c := range byPair {
		if dropped[k] {
			continue
		}
		text, err := docText(w, c.Doc)
		if err != nil {
			continue
		}
		syn, ok := syns[c.Doc.Scope]
		if !ok {
			syn = scopeSynonyms(w, c.Doc.Scope)
			syns[c.Doc.Scope] = syn
		}
		if known(syn[c.Word], strings.ToLower(k.doc), text) || covered(text, c.Word) {
			continue
		}
		c.Used = len(c.Terms)
		for _, t := range titleWords(c.Doc.Title) {
			if len(c.Terms)-c.Used < maxTitle && !has(c.Terms, t) {
				c.Terms = append(c.Terms, t)
			}
		}
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case a.Count != b.Count:
			return a.Count > b.Count
		case !a.Last.Equal(b.Last):
			return a.Last.After(b.Last)
		case a.Word != b.Word:
			return a.Word < b.Word
		}
		return a.Ref() < b.Ref()
	})
	return out
}

// scopeSynonyms는 범위에서 찾을 때 쓰는 사전 (공용 + 그 프로젝트).
func scopeSynonyms(w *wiki.Wiki, key string) map[string][]string {
	var files []*dict.File
	for _, k := range []string{wiki.Common, key} {
		if s := w.Scope(k); s != nil && (k != key || key != wiki.Common || len(files) == 0) {
			if f, _ := dict.Load(s.Dir); f != nil {
				files = append(files, f)
			}
		}
	}
	return dict.Synonyms(files...)
}

// known은 같은 말 중 하나로 이미 그 문서에 닿는지.
func known(syn []string, ref, text string) bool {
	for _, x := range syn {
		if x == ref || strings.Contains(text, strings.TrimSuffix(x, "*")) {
			return true
		}
	}
	return false
}

func titleWords(title string) []string {
	var out []string
	for _, t := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_'
	}) {
		if usable(t) && !has(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// ErrGone은 후보가 이미 처리됐거나 없을 때.
var ErrGone = errors.New("no such candidate")

func find(w *wiki.Wiki, word, ref string) (*Candidate, error) {
	for _, c := range Candidates(w) {
		if c.Word == word && c.Ref() == ref {
			return &c, nil
		}
	}
	return nil, ErrGone
}

// Accept는 후보를 문서가 있는 범위의 사전에 더한다. term이 비면 그 낱말로 이 문서를 바로 찾게 하고,
// 아니면 term(후보의 Terms 중 하나)과 같은 말로 더한다. 부르는 쪽이 위키 쓰기 잠금을 잡는다.
func Accept(w *wiki.Wiki, word, ref, term string) error {
	c, err := find(w, word, ref)
	if err != nil {
		return err
	}
	s := w.Scope(c.Doc.Scope)
	f, err := dict.Load(s.Dir)
	if err != nil {
		return err
	}
	if term == "" {
		_, err = f.Add(word, nil, []string{ref})
	} else if has(c.Terms, term) {
		_, err = f.Add(term, []string{word}, nil)
	} else {
		err = ErrGone
	}
	if err != nil {
		return err
	}
	return f.Save(s.Dir)
}

// Drop은 후보를 버린다. 같은 짝은 다시 후보가 되지 않는다. 부르는 쪽이 위키 쓰기 잠금을 잡는다.
func Drop(w *wiki.Wiki, word, ref string) error {
	if _, err := find(w, word, ref); err != nil {
		return err
	}
	return write(w.Root, record{Op: opDrop, Word: word, Doc: ref})
}
