package app

// guide: AI가 처음 보고 바로 쓰는 짧은 사용법. 사용자용 설명서가 아니라 명령·규칙만 압축한다.

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// guide의 글은 위키 언어를 따른다 (internal/i18n/content/<언어>/guide.md, rules.md).

// kindStatus는 종류별 status 흐름.
var kindStatus = map[string]string{
	"adr":  "proposed → confirmed (decided by the user) → superseded",
	"q":    "open → answered (llmw answer)",
	"spec": "draft → confirmed → deprecated",
	"plan": "draft → confirmed → deprecated",
	"log":  "done",
}

func init() {
	register(command{name: "guide", usage: "guide [adr|q|spec|plan|log|rules|dict] | guide --skill", summary: "a short guide for AI (read once)", v1: true, run: cmdGuide})
}

func cmdGuide(e *Env) int {
	root := ""
	if r, err := locate.Find(locate.Options{Wiki: e.Global.Wiki, Cwd: e.Global.Cwd}); err == nil {
		root = r.Root
		wiki.UseLanguage(root)
	}
	if len(e.Args) == 1 && e.Args[0] == "--skill" {
		fmt.Fprint(e.Out, SkillFile())
		return ExitOK
	}
	if len(e.Args) == 0 || e.Args[0] == "rules" || e.Args[0] == "dict" {
		name := "guide.md"
		if len(e.Args) > 0 {
			name = e.Args[0] + ".md"
		}
		text, err := i18n.ContentFile(name)
		if err != nil {
			return e.fail(err)
		}
		fmt.Fprint(e.Out, text)
		return ExitOK
	}
	topic := e.Args[0]
	k, ok := wiki.Kinds[topic]
	if !ok {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("guide").usage))
		return ExitUsage
	}
	tmpl, err := wiki.Template(root, k.Name)
	if err != nil {
		return e.fail(err)
	}
	_, body := wiki.ParseFrontMatter(tmpl)
	name := ""
	if k.Mode == "name" {
		name = " <" + C("name") + ">"
	}
	idForm := map[string]string{"num": k.Prefix + "-0001 " + C("numbered automatically"), "name": k.Prefix + "-<" + C("name") + ">", "date": k.Prefix + "-YYYYMMDD-NN " + C("automatic")}[k.Mode]
	fmt.Fprintf(e.Out, "# %s: %s/, ID %s. status: %s\n", k.Name, k.Folder, idForm, C(kindStatus[k.Name]))
	fmt.Fprintf(e.Out, "llmw new %s%s \"%s\" --summary \"%s\" [--meta related=ID,ID] --body - <<'EOF'\n%s\nEOF\n",
		k.Name, name, C("title"), C("one line for INDEX"), strings.TrimSpace(body))
	return ExitOK
}
