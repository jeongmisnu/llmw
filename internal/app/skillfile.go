package app

// The llmw skill: llmw's own guide as an Agent Skills file (SKILL.md), which most AI coding tools
// read and load only when a task needs it (SPEC-ai-skills, ADR-0032). llmw init/link writes it in
// the code repository next to the AGENTS.md block, hooks and MCP settings, and llmw upgrade keeps it
// current. Like the AGENTS.md block, it is rewritten only while it is exactly a version llmw wrote.
//
// Not to be confused with document skills (llmw skill, ADR-0015): those point wiki documents at
// other skills. This file is the skill for using llmw itself.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
)

// skillName is the skill's name and folder (the standard wants the two to be the same).
const skillName = "llmw"

// skillDirs says where each AI tool looks for skills in a repository. One file serves every tool
// that reads the same folder.
//   - Claude Code: .claude/skills
//   - Codex, Cursor, Grok Build, Antigravity CLI (which replaced Gemini CLI): .agents/skills
//   - VS Code with Copilot: .github/skills
var skillDirs = map[string]string{
	"claude": ".claude/skills",
	"gpt":    ".agents/skills",
	"codex":  ".agents/skills",
	"gemini": ".agents/skills",
	"cursor": ".agents/skills",
	"grok":   ".agents/skills",
	"vscode": ".github/skills",
}

// skillFileRel is the SKILL.md path in a repository for one skills folder.
func skillFileRel(dir string) string { return dir + "/" + skillName + "/SKILL.md" }

// skillFiles lists the SKILL.md paths (relative, slash-separated) the given tools read, without repeats.
func skillFiles(agents []string) []string {
	var out []string
	for _, a := range agents {
		if d, ok := skillDirs[strings.ToLower(a)]; ok && !slices.Contains(out, skillFileRel(d)) {
			out = append(out, skillFileRel(d))
		}
	}
	slices.Sort(out)
	return out
}

// allSkillFiles lists every SKILL.md path llmw may have written.
func allSkillFiles() []string {
	var out []string
	for _, d := range skillDirs {
		if !slices.Contains(out, skillFileRel(d)) {
			out = append(out, skillFileRel(d))
		}
	}
	slices.Sort(out)
	return out
}

// renderSkill puts a guide into a skill text (content/<lang>/skill.md, which holds {{guide}}).
func renderSkill(skill, guide string) string {
	return strings.ReplaceAll(skill, "{{guide}}", strings.TrimRight(guide, "\n")) + "\n"
}

// SkillFile is the llmw skill in the wiki's language.
func SkillFile() string { return SkillFileIn(i18n.ContentLang()) }

// SkillFileIn is the llmw skill in one language (the plugin in plugins/llmw ships the English one).
func SkillFileIn(lang string) string {
	skill, _ := i18n.ContentFileIn(lang, "skill.md")
	guide, _ := i18n.ContentFileIn(lang, "guide.md")
	return renderSkill(strings.TrimRight(skill, "\n"), guide)
}

// knownSkills is every skill text llmw has written: each version of skill.md with each version of
// guide.md, in the same language.
func knownSkills() []string {
	var out []string
	for _, lang := range i18n.PastLanguages() {
		for _, s := range i18n.PastVersions(lang, "skill.md") {
			for _, g := range i18n.PastVersions(lang, "guide.md") {
				out = append(out, renderSkill(strings.TrimRight(s, "\n"), g))
			}
		}
	}
	return out
}

// skillState is the state of one SKILL.md in a repository.
func skillState(p string) agentsState {
	b, err := os.ReadFile(p)
	if err != nil {
		return stateMissing
	}
	return classify(string(b), SkillFile(), knownSkills())
}

// setSkill writes (on) or removes one SKILL.md. A file someone changed is left as it is (error).
func setSkill(e *Env, repo, rel string, on bool) error {
	p := filepath.Join(repo, filepath.FromSlash(rel))
	st := skillState(p)
	if st == stateEdited {
		return fmt.Errorf(T("%s was changed by someone, so llmw left it as is. See the new text with `llmw guide --skill`"), rel)
	}
	if on {
		return writeIfChanged(e, repo, p, SkillFile())
	}
	if st == stateMissing {
		return nil
	}
	if err := removeFile(e, repo, p); err != nil {
		return err
	}
	if e.files == nil || !e.files.dry {
		dirs := []string{filepath.Dir(p), filepath.Dir(filepath.Dir(p))}
		if top := filepath.Join(repo, ".agents"); strings.HasPrefix(p, top+string(filepath.Separator)) {
			dirs = append(dirs, top) // llmw made .agents for the skill; .claude and .github hold other things
		}
		removeEmptyDirs(repo, dirs...)
	}
	return nil
}

// removeEmptyDirs removes the given folders (deepest first) while they are empty. Never repo itself.
func removeEmptyDirs(repo string, dirs ...string) {
	for _, d := range dirs {
		if d == repo || !strings.HasPrefix(d, repo) {
			return
		}
		if os.Remove(d) != nil {
			return
		}
	}
}

// linkSkills writes the skill for the chosen tools and removes it where no chosen tool reads it any more.
// Errors only become notes: the rest of the link goes on.
func linkSkills(e *Env, repo string, agents, oldAgents []string) {
	want := skillFiles(agents)
	for _, rel := range want {
		if err := setSkill(e, repo, rel, true); err != nil {
			e.note(err.Error())
		}
	}
	for _, rel := range skillFiles(oldAgents) {
		if slices.Contains(want, rel) {
			continue
		}
		if err := setSkill(e, repo, rel, false); err != nil {
			e.note(err.Error())
		}
	}
}

// unlinkSkills removes every llmw skill file llmw wrote in the repository.
func unlinkSkills(e *Env, repo string) {
	for _, rel := range allSkillFiles() {
		if err := setSkill(e, repo, rel, false); err != nil {
			e.note(err.Error())
		}
	}
}

// skillCheck is one SKILL.md that llmw upgrade looks at.
type skillCheck struct {
	repo, rel, label string
	state            agentsState
}

// upgradeSkillChecks lists the skill files of the linked code repository (from the tools in .llmw-link).
func upgradeSkillChecks(r *locate.Result) []skillCheck {
	if r.Link == nil || r.Link.Key == "" {
		return nil
	}
	repo := filepath.Dir(r.Link.File)
	if abs, _ := filepath.Abs(repo); abs == r.Root {
		return nil
	}
	var out []skillCheck
	for _, rel := range skillFiles(r.Link.Agents) {
		out = append(out, skillCheck{repo: repo, rel: rel, label: filepath.Base(repo) + "/" + rel,
			state: skillState(filepath.Join(repo, filepath.FromSlash(rel)))})
	}
	return out
}

// pluginHookSkip says whether a hook of the llmw plugin (plugins/llmw in the llmw repository) should stay
// quiet: when the repository already has llmw's own Claude Code hooks (llmw link), those run, and the
// plugin would only say the same thing twice.
func pluginHookSkip(e *Env) bool {
	dir := os.Getenv("CLAUDE_PROJECT_DIR")
	if dir == "" {
		dir = e.cwd()
	}
	return hasLLMWHook(repoRoot(dir), *targetFor("claude"))
}
