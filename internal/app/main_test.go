package app

import (
	"os"
	"testing"
)

// 기존 테스트는 한국어 출력을 본다. 영어 출력은 i18n_test.go에서 따로 본다.
func TestMain(m *testing.M) {
	os.Setenv("LLMW_LANG", "ko")
	os.Exit(m.Run())
}
