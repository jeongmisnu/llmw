package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 직접 만든 예시 말로 놓친 수와 잘못 담은 수를 잰다. tune·check·fresh는 규칙을 만들고 고칠 때 본 말,
// final은 규칙을 다 고친 뒤 처음 잰 말이다. 처음 보는 말의 성적은 final이다. 규칙을 고치면 새 말을 만들어 잰다.
// 실제 대화는 쓰지 않는다. 숫자는 go test -run KeepMeasure -v 로 본다.
func TestKeepMeasure(t *testing.T) {
	for _, set := range []struct {
		file                string
		maxMissed, maxWrong int
	}{{"tune.tsv", 0, 0}, {"check.tsv", 0, 0}, {"fresh.tsv", 5, 0}, {"final.tsv", 13, 0}} {
		b, err := os.ReadFile(filepath.Join("testdata", "keep", set.file))
		if err != nil {
			t.Fatal(err)
		}
		var want, quiet, missed, wrong, otherKind int
		for _, l := range strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n") {
			kind, say, ok := strings.Cut(l, "\t")
			if !ok {
				t.Fatalf("%s: %q", set.file, l)
			}
			got := ""
			for _, s := range keepSentences(say) {
				if k := keepKind(s); k != "" {
					got = k
				}
			}
			if kind == "-" {
				quiet++
				if got != "" {
					wrong++
					t.Logf("%s: 잘못 담음 (%s): %s", set.file, got, say)
				}
				continue
			}
			want++
			if got == "" {
				missed++
				t.Logf("%s: 놓침 (%s): %s", set.file, kind, say)
			} else if got != kind {
				otherKind++
				t.Logf("%s: 종류 다름 (%s → %s): %s", set.file, kind, got, say)
			}
		}
		t.Logf("%s: 담을 말 %d개 중 놓침 %d (종류 다름 %d), 조용해야 할 말 %d개 중 잘못 담음 %d", set.file, want, missed, otherKind, quiet, wrong)
		if missed > set.maxMissed || wrong > set.maxWrong {
			t.Errorf("%s: 놓침 %d (한도 %d), 잘못 담음 %d (한도 %d)", set.file, missed, set.maxMissed, wrong, set.maxWrong)
		}
	}
}
