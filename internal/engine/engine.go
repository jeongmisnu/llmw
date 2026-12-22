// Package engine는 llmw 앞단과 뒤에 붙는 엔진 사이의 약속이다 (위키 SPEC-llmw-engines).
//
// 앞단(app, viewer, mcp)은 명령·범위·출력 형식을 맡고, 엔진은 검색처럼 무거워질 수 있는 일을 맡는다.
// 엔진은 결과를 데이터로만 돌려준다. 글자로 찍는 건 앞단만 하므로 어떤 엔진을 붙여도 출력 형식이 같다.
package engine

import (
	"sort"
	"sync"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

// Query는 앞단이 엔진에 넘기는 검색 조건이다.
type Query struct {
	Terms  []string      // 앞단이 나눈 소문자 낱말. 모두 맞아야 한다 (AND)
	Scopes []*wiki.Scope // 앞단이 정한 범위
	Kind   string        // 폴더 이름 (decisions, specs, ...). 비면 모두
	Status string        // 비면 모두
	// Synonyms는 앞단이 범위 사전에서 읽은 같은 말 (SPEC-search-dictionary). 낱말 → 넓혀 찾을 말.
	// `*`로 끝나는 말은 항목 ID 앞부분 맞추기 (power.* → power.fire). 엔진은 낱말 대신 이 말 중 하나가 있어도 맞은 것으로 본다.
	Synonyms map[string][]string
	// Rank는 시험 중인 순위 방식 (쉼표로 여럿: mix, heading, near, title, state). 비면 기본 방식.
	// 지원하지 않는 엔진은 무시해도 된다. 비교 시험(위키 SPEC-search-bench)용이라 아직 설정으로 고르지 않는다.
	Rank string
}

// Line은 본문에서 찾은 한 줄.
type Line struct {
	N       int    // 머리말을 포함한 파일 기준 줄 번호 (1부터)
	Score   int    // 줄 안에서 맞은 낱말 수
	Heading string // 이 줄 위의 가장 가까운 제목. 줄 자체가 제목이면 비어 있다
	Text    string // 앞뒤 공백을 뺀 줄
}

// DocLines는 한 문서에서 찾은 줄들. Lines는 점수 높은 순 (같으면 줄 순서).
type DocLines struct {
	Doc   *wiki.Doc
	Best  int
	Lines []Line
}

// DocHit은 문서 단위 검색 결과. Fields는 맞은 곳의 키: "ID", "title", "summary", "front matter", "body".
type DocHit struct {
	Doc    *wiki.Doc
	Score  int
	Fields []string
}

// Searcher는 검색 엔진.
type Searcher interface {
	// Name은 엔진 이름 (설정과 llmw engine 목록에 쓰는 이름).
	Name() string
	// Meta는 ID·제목·요약에 낱말이 모두 든 문서를 범위·문서 순서대로 돌려준다.
	Meta(w *wiki.Wiki, q Query) []*wiki.Doc
	// Lines는 본문에서 낱말이 맞는 줄을 문서별로 묶어 돌려준다. 문서는 Best 높은 순.
	// aliases는 낱말마다 그 말을 이름으로 쓰는 항목 ID (넓혀 찾은 말).
	Lines(w *wiki.Wiki, q Query) (aliases map[string][]string, docs []DocLines)
	// Docs는 문서 단위 순위 (뷰어 검색). 낱말이 없으면 거르기 조건에 맞는 문서를 모두 돌려준다.
	Docs(w *wiki.Wiki, q Query) []DocHit
	// Related는 사용자 말(입력 훅)과 관련이 강한 문서만 점수 높은 순으로 돌려준다 (위키 SPEC-prompt-hook).
	// q.Terms는 앞단이 말에서 뽑은 낱말이고, 모두 맞을 필요는 없다 (OR). 관련이 약하면 빈 목록이다:
	// 잘못 건네는 것이 안 건네는 것보다 나쁘다.
	Related(w *wiki.Wiki, q Query) []RelatedHit
}

// RelatedHit은 Related의 결과 하나. Terms는 문서에서 맞은 낱말 (말에 나온 순서).
type RelatedHit struct {
	Doc   *wiki.Doc
	Score float64
	Terms []string
}

// DefaultName은 따로 고르지 않았을 때 쓰는 엔진.
const DefaultName = "builtin"

var (
	mu       sync.RWMutex
	searches = map[string]Searcher{}
)

// Register는 엔진을 등록한다. 같은 이름이면 나중 것이 이긴다.
func Register(s Searcher) {
	mu.Lock()
	defer mu.Unlock()
	searches[s.Name()] = s
}

// Get은 이름으로 엔진을 찾는다.
func Get(name string) (Searcher, bool) {
	mu.RLock()
	defer mu.RUnlock()
	s, ok := searches[name]
	return s, ok
}

// Default는 기본 엔진. 등록되지 않았으면 nil.
func Default() Searcher {
	s, _ := Get(DefaultName)
	return s
}

// Names는 등록된 엔진 이름을 가나다순으로 돌려준다.
func Names() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(searches))
	for n := range searches {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
