package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/engine"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func rankWiki(t *testing.T, docs map[string]string) *wiki.Wiki {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".llmw"), 0o755)
	os.WriteFile(filepath.Join(root, ".llmw", "config"), []byte("lang: ko\n"), 0o644)
	for p, body := range docs {
		full := filepath.Join(root, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(body), 0o644)
	}
	w, err := wiki.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func spec(id, status, body string) string {
	return "---\nid: " + id + "\ntitle: " + id + "\nstatus: " + status + "\nsummary: 요약\n---\n\n" + body
}

func texts(docs []engine.DocLines) string {
	var b strings.Builder
	for _, d := range docs {
		for _, l := range d.Lines {
			b.WriteString(d.Doc.ID + ":" + l.Text + "\n")
		}
	}
	return b.String()
}

func TestRankModes(t *testing.T) {
	w := rankWiki(t, map[string]string{
		"specs/SPEC-a.md": spec("SPEC-a", "confirmed", "## 사과 보관\n- 냉장 온도는 4도\n- 사과는 빨강\n\n### 옛 방식 (대체됨)\n- 사과 냉장 온도는 0도\n"),
		"specs/SPEC-b.md": spec("SPEC-b", "superseded", "## 메모\n- 사과 냉장 온도는 2도\n"),
	})
	q := engine.Query{Terms: []string{"사과", "온도"}, Scopes: w.Scopes}

	// 기본: 낱말이 모두 든 줄만
	_, docs := Engine{}.Lines(w, q)
	if got := texts(docs); strings.Contains(got, "4도") {
		t.Fatalf("기본에서 절 제목으로 맞음: %q", got)
	}
	// heading: 절 제목 "사과 보관"이 사과를 덮는다
	q.Rank = RankHeading
	_, docs = Engine{}.Lines(w, q)
	if got := texts(docs); !strings.Contains(got, "4도") {
		t.Fatalf("heading: %q", got)
	}
	// state: 대체 문서·대체됨 절의 줄이 아래로
	q.Rank = RankHeading + "," + RankState
	_, docs = Engine{}.Lines(w, q)
	if got := texts(docs); !strings.HasPrefix(got, "SPEC-a:- 냉장 온도는 4도") {
		t.Fatalf("state 순서: %q", got)
	}
	// mix: 다 맞는 줄이 없으면 일부만 맞은 줄을 rankPartialMax줄까지
	q = engine.Query{Terms: []string{"사과", "없는말"}, Scopes: w.Scopes}
	if _, docs = (Engine{}).Lines(w, q); len(docs) != 0 {
		t.Fatalf("기본은 AND: %q", texts(docs))
	}
	// mix: 낱말 하나만 맞은 줄은 내놓지 않는다 (답이 없는 말에 조용하게)
	q.Rank = RankMix
	if _, docs = (Engine{}).Lines(w, q); len(docs) != 0 {
		t.Fatalf("mix 하나만 맞음: %q", texts(docs))
	}
	// mix: 다 맞는 줄이 없으면 낱말을 60% 넘게 덮은 줄을 rankPartialMax줄까지
	q = engine.Query{Terms: []string{"사과", "빨강", "없는말"}, Scopes: w.Scopes, Rank: RankMix}
	_, docs = Engine{}.Lines(w, q)
	n := strings.Count(texts(docs), "\n")
	if n == 0 || n > rankPartialMax {
		t.Fatalf("mix 일부 맞음 %d줄: %q", n, texts(docs))
	}
	// mix: 다 맞는 줄이 있으면 그것만
	q = engine.Query{Terms: []string{"사과", "빨강"}, Scopes: w.Scopes, Rank: RankMix}
	_, docs = Engine{}.Lines(w, q)
	if got := texts(docs); got != "SPEC-a:- 사과는 빨강\n" {
		t.Fatalf("mix 다 맞는 줄만: %q", got)
	}
}

func TestNearness(t *testing.T) {
	far := nearness("사과 ... 아주 긴 말이 사이에 많이 있고 그다음 온도", []string{"사과", "온도"}, nil, nil)
	close := nearness("사과 온도", []string{"사과", "온도"}, nil, nil)
	if !(close > far) || close > 1 {
		t.Fatalf("가까움: close %.2f far %.2f", close, far)
	}
}
