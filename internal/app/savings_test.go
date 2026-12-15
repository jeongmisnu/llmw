package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// savings는 위키가 작으면 재지 않고, 문서가 쌓이면 같은 위키에서 늘 같은 비교표를 낸다. 파일은 바꾸지 않는다.
func TestSavings(t *testing.T) {
	w := t.TempDir()
	if code, _, errw := run("--wiki", w, "project", "add", "aa", "에이"); code != ExitOK {
		t.Fatalf("project add: %s", errw)
	}
	_, out, _ := run("--wiki", w, "-p", "aa", "--lang", "en", "savings")
	if !strings.Contains(out, "Not enough text") {
		t.Fatalf("빈 위키: %q", out)
	}
	topics := []string{"weather", "rivers", "mining", "trade", "farming", "magic", "music", "ships"}
	for i, tp := range topics {
		var b strings.Builder
		fmt.Fprintf(&b, "## %s\n", tp)
		for j := 0; j < 6; j++ {
			// z<i><j>는 이 문서와 다음 문서(앞 문서 번호로)에 나오는 말: 두 문서에 나오는 낱말이 질문이 된다.
			fmt.Fprintf(&b, "- the %s rule links z%d%d with z%d%d and keeps every season stable\n", tp, i, j, (i+len(topics)-1)%len(topics), j)
		}
		if code, _, errw := runIn(t, b.String(), "--wiki", w, "-p", "aa", "new", "spec", tp, tp, "--summary", tp, "--body", "-"); code != ExitOK {
			t.Fatalf("new: %s", errw)
		}
	}
	before := savingsSnapshot(t, w)
	code, out, errw := run("--wiki", w, "-p", "aa", "--lang", "en", "savings", "-n", "6", "--verbose")
	if code != ExitOK || !strings.Contains(out, "6 questions from aa + common") || !strings.Contains(out, "Tokens read:") || !strings.Contains(out, "answer line reached") {
		t.Fatalf("savings: %d %q %q", code, out, errw)
	}
	_, again, _ := run("--wiki", w, "-p", "aa", "--lang", "en", "savings", "-n", "6", "--verbose")
	if again != out {
		t.Fatalf("결과가 매번 다름:\n%s\n---\n%s", out, again)
	}
	if after := savingsSnapshot(t, w); after != before {
		t.Fatalf("savings가 파일을 바꿈")
	}
	// --docs: 다른 폴더와 비교
	docs := t.TempDir()
	os.WriteFile(filepath.Join(docs, "notes.md"), []byte("the weather rule links rivers with mining\n"), 0o644)
	if _, out, _ = run("--wiki", w, "-p", "aa", "--lang", "en", "savings", "-n", "6", "--docs", docs); !strings.Contains(out, "Compared with: "+docs) {
		t.Fatalf("--docs: %q", out)
	}
	if code, _, _ = run("--wiki", w, "-p", "aa", "savings", "--docs", t.TempDir()); code == ExitOK {
		t.Fatalf("빈 --docs가 통과함")
	}
}

func savingsSnapshot(t *testing.T, root string) string {
	var b strings.Builder
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			c, _ := os.ReadFile(p)
			fmt.Fprintf(&b, "%s %d %x\n", p, len(c), c)
		}
		return nil
	})
	return b.String()
}
