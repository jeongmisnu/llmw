package app

// 위키 형식 검사 (위키 SPEC-llmw-stable "위키 형식 번호"): 이 llmw보다 새 형식의 위키는 읽기만 한다.

import (
	"fmt"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// readOnlyCommands는 위키 파일을 바꾸지 않는 명령. 이 밖의 명령은 새 형식 위키에서 멈춘다.
var readOnlyCommands = map[string]bool{
	"where": true, "check": true, "ls": true, "find": true, "show": true, "path": true,
	"log": true, "context": true, "status": true, "guide": true, "diff": true, "serve": true,
	"versions": true, "use": true, // llmw 실행 파일만 바꾼다. 새 형식 위키에서도 llmw를 바꿀 수 있어야 한다
	"mcp": true, // 서버 자체는 읽기. 도구 호출은 Run을 거쳐 명령마다 검사한다
}

// formatGuard는 위키를 바꾸는 명령 앞에서, 찾은 위키가 이 llmw보다 새 형식이면 오류를 돌려준다.
// 위키를 찾지 못하면 아무것도 하지 않는다 (명령이 스스로 알린다).
func formatGuard(name string, e *Env) error {
	if readOnlyCommands[name] {
		return nil
	}
	r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Project: e.Global.Project, Cwd: e.Global.Cwd})
	if err != nil || r == nil {
		return nil
	}
	if n := wiki.TooNew(r.Root); n > 0 {
		return fmt.Errorf(T("this wiki uses file format %d, written by a newer llmw. This llmw (%s) knows format %d, so it only reads this wiki. Update llmw, then run the command again"),
			n, versionString(), wiki.KnownFormat)
	}
	return nil
}
