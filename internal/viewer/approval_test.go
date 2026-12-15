package viewer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/approval"
)

// 뷰어는 확인 안 한 끝맺은 문서 변경과 허락 요청을 보여 주기만 한다 (허락 버튼 없음).
func TestApprovalBanners(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "decisions"), 0o755)
	os.WriteFile(filepath.Join(root, "decisions", "ADR-0001.md"), []byte("---\nid: ADR-0001\ntitle: 사과\nstatus: confirmed\n---\n"), 0o644)
	if err := approval.Record(root, approval.Change{Ref: "common:ADR-0001", Kind: "edit", By: "AI"}); err != nil {
		t.Fatal(err)
	}
	st := &approval.State{}
	st.Ask(approval.Request{Scope: "common", ID: "ADR-0001", What: "status change"})
	if err := st.Save(root); err != nil {
		t.Fatal(err)
	}
	s, err := New(root, "test")
	if err != nil {
		t.Fatal(err)
	}
	code, body := get(t, s.Handler(), "GET", "/")
	if code != 200 || !strings.Contains(body, "common:ADR-0001") || !strings.Contains(body, "llmw allow common:ADR-0001") || !strings.Contains(body, "llmw changes") {
		t.Fatalf("home: %d\n%s", code, body)
	}
	if strings.Contains(body, "/allow") {
		t.Error("viewer must not offer an allow request")
	}
}
