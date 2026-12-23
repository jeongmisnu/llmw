package app

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// 기존 테스트는 한국어 출력을 본다. 영어 출력은 i18n_test.go에서 따로 본다.
func TestMain(m *testing.M) {
	if os.Getenv("LLMW_FAKE") == "1" {
		// 훅 셸 테스트(hookshell_test.go)가 이 테스트 바이너리를 가짜 llmw로 부른다.
		in, _ := io.ReadAll(os.Stdin)
		fmt.Printf("ARGS[%s] STDIN[%s]", strings.Join(os.Args[1:], " "), strings.TrimSpace(string(in)))
		os.Exit(0)
	}
	if os.Getenv("LLMW_TEST_RUN") == "1" {
		// concurrent_test.go가 이 테스트 바이너리를 진짜 llmw 프로세스 여럿으로 동시에 돌린다.
		os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
	}
	os.Setenv("LLMW_LANG", "ko")
	os.Setenv("LLMW_DICT_LEARN", "0") // testdata 위키에 사전 후보 기록을 남기지 않는다 (learn_test.go만 켠다)
	// 시험이 이 컴퓨터의 실제 사용자 설정과 연결된 저장소 목록을 건드리지 않게 한다.
	conf, err := os.MkdirTemp("", "llmw-test-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", conf)
	code := m.Run()
	os.RemoveAll(conf)
	os.Exit(code)
}
