// llmw: LLM 전용 위키 관리 프로그램 (SPEC-llmw, ADR-0007).
package main

import (
	"os"

	"github.com/jeongmisnu/llmw/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}
