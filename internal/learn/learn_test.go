package learn

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 기록이 커지면 끝난 검색과 오래된 짝만 지우고, 버린 짝은 남긴다. 깨진 줄은 건너뛴다.
func TestCompact(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".llmw"), 0o755)
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	Now = func() time.Time { return at }
	defer func() { Now = time.Now }()
	old := compactAt
	defer func() { compactAt = old }()
	write(root, record{Op: opFind, Key: "a", Terms: []string{"x"}}, record{Op: opPair, Word: "옛말", Doc: "common:ADR-0001"}, record{Op: opDrop, Word: "버림", Doc: "common:ADR-0001"})
	f, _ := os.OpenFile(path(root), os.O_APPEND|os.O_WRONLY, 0o600)
	f.WriteString("{깨진 줄\n")
	f.Close()
	at = at.Add(keepPairs + time.Hour)
	compactAt = 1
	write(root, record{Op: opPair, Word: "새말", Doc: "common:ADR-0001"}, record{Op: opFind, Key: "a", Terms: []string{"y"}})
	rs := read(root)
	if len(rs) != 3 || rs[0].Op != opDrop || rs[1].Word != "새말" || rs[2].Op != opFind {
		t.Fatalf("%+v", rs)
	}
}
