package locate

import (
	"os"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

// 기존 테스트는 한국어 출력을 본다.
func TestMain(m *testing.M) {
	i18n.Set("ko")
	os.Exit(m.Run())
}
