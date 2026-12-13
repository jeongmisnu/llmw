package wiki

// 위키 형식 번호 (위키 SPEC-llmw-stable "위키 형식 번호").
// <위키>/.llmw/config의 `format: N`. 없으면 1. 위키 파일 형식을 바꾸는 llmw는 이 번호를 올리고,
// 그보다 옛 llmw는 그 위키를 읽기만 하고 고쳐 쓰지 않는다. 다른 컴퓨터나 AI 도구에 남은 옛 llmw가
// 모르는 형식을 망가뜨리지 않게 하려는 것이다.

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// KnownFormat은 이 llmw가 읽고 쓸 수 있는 가장 높은 위키 형식.
const KnownFormat = 1

// Format은 위키 형식 번호. config가 없거나 `format:`이 없거나 읽을 수 없으면 1.
func Format(root string) int {
	f, err := os.Open(filepath.Join(root, ".llmw", "config"))
	if err != nil {
		return 1
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if !ok || strings.TrimSpace(k) != "format" {
			continue
		}
		v, _, _ = splitValue(v)
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
		return 1
	}
	return 1
}

// TooNew는 위키가 이 llmw보다 새 형식이면 그 형식 번호를, 아니면 0을 돌려준다.
func TooNew(root string) int {
	if n := Format(root); n > KnownFormat {
		return n
	}
	return 0
}
