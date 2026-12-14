package app

// skill: 문서별 스킬 (wiki/skills.go). 등록 보기, 문서의 스킬 보기, 도구 사용 전 훅.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "skill", usage: "skill [<ID|path>...] [--hook]",
		summary: "skills registered for the scope, or the skills of documents (--hook: reminder before a tool reads or edits a document)", v1: true, run: cmdSkill})
}

func cmdSkill(e *Env) int {
	fs := newFlags(e, "skill")
	hook := fs.Bool("hook", false, "tool hook: reads the tool call JSON on stdin; never fails")
	plugin := fs.Bool("plugin", false, "hook of the llmw plugin: stay quiet when the repository has its own llmw hooks")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	if *hook && *plugin && pluginHookSkip(e) {
		return ExitOK
	}
	if *hook {
		skillHookRun(e)
		return ExitOK
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	if len(args) == 0 {
		reg := w.Skills(r.Key)
		uses := map[string]int{}
		for _, s := range w.Scopes {
			if s.Key != r.Key && s.Key != wiki.Common {
				continue
			}
			for _, d := range s.Docs {
				for _, id := range d.Meta[wiki.SkillField].Items() {
					uses[id]++
				}
			}
		}
		if len(reg) == 0 {
			fmt.Fprintf(e.Out, T("scope %s: no skills registered. Add skill.<ID>: <skill name> to the PROJECT.md front matter (common: .llmw/config)\n"), r.Key)
			return ExitOK
		}
		fmt.Fprintf(e.Out, T("scope %s skills (ID → skill · documents):\n"), r.Key)
		for _, id := range wiki.SortedKeys(reg) {
			fmt.Fprintf(e.Out, "- %s → %s · %d\n", id, strings.Join(reg[id], ", "), uses[id])
		}
		return ExitOK
	}
	code := ExitOK
	for _, a := range args {
		d := w.Resolve(a, r.Key)
		if d == nil {
			d = docAtPath(w, e.cwd(), a)
		}
		if d == nil {
			code = e.fail(fmt.Errorf(T("%s not found (scope: %s)"), a, r.Key))
			continue
		}
		names, unknown := w.DocSkills(d)
		line := wiki.Ref(d, r.Key) + ": "
		if len(names) == 0 {
			line += "-"
		} else {
			line += strings.Join(names, ", ")
		}
		if len(unknown) > 0 {
			line += fmt.Sprintf(T(" (unknown skill ID: %s)"), strings.Join(unknown, ", "))
		}
		fmt.Fprintln(e.Out, line)
	}
	return code
}

// docAtPath는 파일 경로(절대 또는 cwd 기준)가 위키 문서이면 그 문서다.
func docAtPath(w *wiki.Wiki, cwd, p string) *wiki.Doc {
	if !strings.HasSuffix(p, ".md") {
		return nil
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(cwd, p)
	}
	roots := []string{w.Root}
	if r, err := filepath.EvalSymlinks(w.Root); err == nil && r != w.Root {
		roots = append(roots, r)
	}
	paths := []string{filepath.Clean(p)}
	if r, err := filepath.EvalSymlinks(p); err == nil && r != paths[0] {
		paths = append(paths, r)
	}
	for _, root := range roots {
		for _, q := range paths {
			rel, err := filepath.Rel(root, q)
			if err != nil || strings.HasPrefix(rel, "..") {
				continue
			}
			if d := w.DocByPath(filepath.ToSlash(rel)); d != nil {
				return d
			}
		}
	}
	return nil
}

// hookInput은 Claude Code·Codex(PreToolUse)와 Gemini CLI(AfterTool)가 훅 stdin으로 주는 JSON 중 쓰는 부분.
type hookInput struct {
	Event     string         `json:"hook_event_name"`
	Session   string         `json:"session_id"`
	Cwd       string         `json:"cwd"`
	ToolInput map[string]any `json:"tool_input"`
}

var (
	tokenSplitRE = regexp.MustCompile(`[\s"'` + "`" + `;|&()<>=,]+`)
	idTokenRE    = regexp.MustCompile(`^(?:[\p{L}\p{N}_-]+:)?[A-Za-z]+-[\p{L}\p{N}_-]+$`)
)

// skillHookRun은 도구가 위키 문서를 읽거나 고치려 할 때 그 문서의 스킬을 맥락으로 넣는다.
// 무엇이 잘못돼도 조용히 끝난다 (도구 사용을 막지 않음). 한 세션에서 같은 문서는 한 번만 알린다.
func skillHookRun(e *Env) {
	var in hookInput
	raw, _ := io.ReadAll(io.LimitReader(stdin, 1<<20))
	_ = json.Unmarshal(raw, &in)
	if in.Event == "" {
		in.Event = "PreToolUse"
	}
	quiet := func() {
		if in.Event != "PreToolUse" { // Gemini는 stdout이 JSON이어야 한다
			fmt.Fprintln(e.Out, "{}")
		}
	}
	// 위키를 읽기 전에 거른다: .md 경로나 llmw 명령이 없으면 할 일이 없다.
	var paths, words []string
	for _, k := range []string{"file_path", "path", "absolute_path", "notebook_path"} {
		if v, ok := in.ToolInput[k].(string); ok && v != "" {
			paths = append(paths, v)
		}
	}
	if v, ok := in.ToolInput["paths"].([]any); ok {
		for _, x := range v {
			if s, ok := x.(string); ok {
				paths = append(paths, s)
			}
		}
	}
	cmd, _ := in.ToolInput["command"].(string)
	if cmd == "" {
		cmd, _ = in.ToolInput["input"].(string) // apply_patch
	}
	for _, t := range tokenSplitRE.Split(cmd, -1) {
		if strings.HasSuffix(t, ".md") {
			paths = append(paths, t)
		} else if idTokenRE.MatchString(t) {
			words = append(words, t)
		}
	}
	if !strings.Contains(cmd, "llmw") {
		words = nil
	}
	if len(paths) == 0 && len(words) == 0 {
		quiet()
		return
	}
	if in.Cwd != "" && e.Global.Cwd == "" {
		e.Global.Cwd = in.Cwd
	}
	r, w, err := e.open()
	if err != nil {
		quiet()
		return
	}
	var docs []*wiki.Doc
	seen := map[*wiki.Doc]bool{}
	add := func(d *wiki.Doc) {
		if d != nil && !seen[d] {
			seen[d] = true
			docs = append(docs, d)
		}
	}
	for _, p := range paths {
		add(docAtPath(w, e.cwd(), p))
	}
	for _, t := range words {
		add(w.Resolve(t, r.Key))
	}
	told := toldDocs(in.Session)
	var lines, newly []string
	for _, d := range docs {
		names, _ := w.DocSkills(d)
		ref := wiki.Ref(d, r.Key)
		if len(names) == 0 || told.has(ref) {
			continue
		}
		newly = append(newly, ref)
		lines = append(lines, fmt.Sprintf(C("%s uses skill %s: load it before working on this document (skip if already loaded)"), ref, strings.Join(names, ", ")))
	}
	if len(lines) == 0 {
		quiet()
		return
	}
	told.add(newly)
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": in.Event, "additionalContext": strings.Join(lines, "\n")}})
	fmt.Fprintln(e.Out, string(b))
}

// toldSet은 이번 세션에서 이미 알린 문서. 세션 ID가 없으면 기억하지 않는다.
type toldSet struct {
	path string
	refs map[string]bool
}

func toldDocs(session string) *toldSet {
	t := &toldSet{refs: map[string]bool{}}
	if session == "" {
		return t
	}
	sum := sha256.Sum256([]byte(session))
	t.path = filepath.Join(os.TempDir(), "llmw-skill", hex.EncodeToString(sum[:8]))
	if b, err := os.ReadFile(t.path); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l != "" {
				t.refs[l] = true
			}
		}
	}
	return t
}

func (t *toldSet) has(ref string) bool { return t.refs[ref] }

func (t *toldSet) add(refs []string) {
	if t.path == "" || len(refs) == 0 {
		return
	}
	sort.Strings(refs)
	if err := os.MkdirAll(filepath.Dir(t.path), 0o700); err != nil {
		return
	}
	f, err := os.OpenFile(t.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(strings.Join(refs, "\n") + "\n")
}
