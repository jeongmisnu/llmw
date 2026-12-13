package builtin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 가져다 쓰면 기본 엔진으로 등록된다.
func TestRegisteredAsDefault(t *testing.T) {
	if d := engine.Default(); d == nil || d.Name() != "builtin" {
		t.Fatalf("기본 엔진: %v", d)
	}
}

func loadExample(t *testing.T) *wiki.Wiki {
	t.Helper()
	root, _ := filepath.Abs(filepath.Join("..", "..", "..", "example-ko"))
	if _, err := os.Stat(root); err != nil {
		t.Skip("example-ko 없음")
	}
	w, err := wiki.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// 엔진은 데이터만 돌려준다: 줄 번호·제목·자르지 않은 줄.
func TestLinesReturnData(t *testing.T) {
	w := loadExample(t)
	_, docs := Engine{}.Lines(w, engine.Query{Terms: []string{"링크"}, Scopes: w.Scopes})
	if len(docs) == 0 {
		t.Fatal("결과 없음")
	}
	for _, dl := range docs {
		for i, l := range dl.Lines {
			if l.N < 1 || l.Score < 1 || l.Text == "" {
				t.Fatalf("줄 자료가 빔: %+v", l)
			}
			if i > 0 && dl.Lines[i-1].Score < l.Score {
				t.Fatalf("점수 순서 아님: %+v", dl.Lines)
			}
			if l.Text[0] == '#' && l.Heading != "" {
				t.Fatalf("제목 줄에 제목이 붙음: %+v", l)
			}
		}
	}
}

// Docs: 모든 낱말이 있어야 하고, 낱말이 없으면 거르기에 맞는 문서를 모두.
func TestDocs(t *testing.T) {
	w := loadExample(t)
	if hits := (Engine{}).Docs(w, engine.Query{Terms: []string{"링크", "없는낱말"}, Scopes: w.Scopes}); len(hits) != 0 {
		t.Fatalf("AND 아님: %d", len(hits))
	}
	hits := Engine{}.Docs(w, engine.Query{Kind: "decisions", Scopes: w.Scopes})
	if len(hits) == 0 {
		t.Fatal("거르기만 한 결과 없음")
	}
	for _, h := range hits {
		if h.Doc.Folder != "decisions" || h.Score != 0 {
			t.Fatalf("거르기: %+v", h)
		}
	}
	for _, h := range (Engine{}).Docs(w, engine.Query{Terms: []string{"adr-0001"}, Scopes: w.Scopes}) {
		if len(h.Fields) == 0 {
			t.Fatalf("맞은 곳 없음: %+v", h)
		}
	}
}
