package app

// guide: AI가 처음 보고 바로 쓰는 짧은 사용법. 사람용 설명서가 아니라 명령·규칙만 압축한다.

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

var (
	//go:embed guide/guide.md
	GuideText string
	//go:embed guide/rules.md
	RulesText string
	// WikiAgents는 `init --wiki`가 새 위키에 쓰는 진입 파일.
	//go:embed guide/AGENTS.md
	WikiAgents string
)

// kindStatus는 종류별 status 흐름.
var kindStatus = map[string]string{
	"adr":  "proposed → confirmed(사람이 정함) → superseded",
	"q":    "open → answered (llmw answer)",
	"spec": "draft → confirmed → deprecated",
	"plan": "draft → confirmed → deprecated",
	"log":  "done",
}

func init() {
	register(command{name: "guide", usage: "guide [adr|q|spec|plan|log|rules]", summary: "a short guide for AI (read once)", v1: true, run: cmdGuide})
}

func cmdGuide(e *Env) int {
	if len(e.Args) == 0 {
		fmt.Fprint(e.Out, GuideText)
		return ExitOK
	}
	topic := e.Args[0]
	if topic == "rules" {
		fmt.Fprint(e.Out, RulesText)
		return ExitOK
	}
	k, ok := wiki.Kinds[topic]
	if !ok {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("guide").usage))
		return ExitUsage
	}
	root := ""
	if r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Cwd: e.Global.Cwd}); err == nil {
		root = r.Root
	}
	tmpl, err := wiki.Template(root, k.Name)
	if err != nil {
		return e.fail(err)
	}
	_, body := wiki.ParseFrontMatter(tmpl)
	name := ""
	if k.Mode == "name" {
		name = " <이름>"
	}
	idForm := map[string]string{"num": k.Prefix + "-0001 번호 자동", "name": k.Prefix + "-<이름>", "date": k.Prefix + "-YYYYMMDD-NN 자동"}[k.Mode]
	fmt.Fprintf(e.Out, "# %s: %s/, ID %s. status: %s\n", k.Name, k.Folder, idForm, kindStatus[k.Name])
	fmt.Fprintf(e.Out, "llmw new %s%s \"제목\" --summary \"INDEX 한 줄\" [--meta related=ID,ID] --body - <<'EOF'\n%s\nEOF\n",
		k.Name, name, strings.TrimSpace(body))
	return ExitOK
}
