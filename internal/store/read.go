package store

import (
	"os"
	"time"
)

// ReadFile은 os.ReadFile과 같다. 다만 Windows에서는 다른 llmw가 그 파일을 막 바꿔치기(rename)하는 순간
// 열기가 잠깐 거부될 수 있어, 그런 오류면 짧게 몇 번 다시 읽는다 (SPEC-llmw-concurrency).
func ReadFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	for i := 0; err != nil && i < 40 && transientReadError(err); i++ {
		time.Sleep(25 * time.Millisecond)
		b, err = os.ReadFile(path)
	}
	return b, err
}
