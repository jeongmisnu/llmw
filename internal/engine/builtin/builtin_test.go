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

// loadExample은 테스트 안에서 작은 예시 위키를 만들어 읽는다 (저장소의 파일에 기대지 않는다).
func loadExample(t *testing.T) *wiki.Wiki {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		".llmw/config": "lang: ko\n",
		"projects/demo/PROJECT.md": "---\ntitle: 예시\nstatus: active\nsummary: 테스트용 예시 프로젝트\n---\n\n## TL;DR\n- 테스트용\n",
		"projects/demo/decisions/ADR-0001.md": "---\nid: ADR-0001\ntitle: 공유는 링크로 한다\nstatus: confirmed\nsummary: 파일 대신 링크로 공유\nrevision: 1\n---\n\n## 결정\n공유는 링크로 한다.\n\n## 이유\n- 링크는 짧다\n",
		"projects/demo/questions/Q-0001.md": "---\nid: Q-0001\ntitle: 링크 만료 기간\nstatus: open\nsummary: 링크를 며칠 뒤 만료할지\n---\n\n## 질문\n링크를 며칠 뒤 만료할까?\n",
	}
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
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
