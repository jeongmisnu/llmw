package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
)

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// link writes one SKILL.md per skills folder the chosen tools read, and moves it when the tools change.
func TestLinkWritesSkill(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	claude := filepath.Join(repo, ".claude", "skills", "llmw", "SKILL.md")
	agents := filepath.Join(repo, ".agents", "skills", "llmw", "SKILL.md")
	github := filepath.Join(repo, ".github", "skills", "llmw", "SKILL.md")
	if got := readFile(t, claude); got != SkillFile() {
		t.Fatalf("claude skill:\n%s", got)
	}
	if !strings.HasPrefix(SkillFile(), "---\nname: llmw\ndescription: ") {
		t.Errorf("skill front matter: %q", SkillFile()[:40])
	}
	if exists(agents) || exists(github) {
		t.Error("skill written for tools that were not chosen")
	}

	// Codex, Cursor and Gemini share .agents/skills: one file.
	if code, out, errw := g("link", "aa", "--agents", "gpt,cursor,gemini,vscode"); code != ExitOK {
		t.Fatalf("relink: %d %q %q", code, out, errw)
	}
	if !exists(agents) || !exists(github) {
		t.Error("missing .agents or .github skill")
	}
	if exists(claude) || exists(filepath.Join(repo, ".claude", "skills")) {
		t.Error("Claude skill (and its empty folders) left after Claude was taken out")
	}

	// unlink removes them, and the folders llmw made for them when they are empty.
	if code, out, errw := g("unlink"); code != ExitOK {
		t.Fatalf("unlink: %d %q %q", code, out, errw)
	}
	for _, p := range []string{agents, github, filepath.Join(repo, ".agents"), filepath.Join(repo, ".github", "skills")} {
		if exists(p) {
			t.Errorf("left after unlink: %s", p)
		}
	}
}

// A SKILL.md someone changed is never overwritten or removed.
func TestSkillKeepsEditedFile(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	p := filepath.Join(repo, ".claude", "skills", "llmw", "SKILL.md")
	edited := SkillFile() + "\n- my own rule\n"
	os.WriteFile(p, []byte(edited), 0o644)

	if _, out, _ := g("link", "aa", "--agents", "claude"); !strings.Contains(out, "guide --skill") {
		t.Errorf("link did not warn: %q", out)
	}
	if code, out, _ := g("upgrade"); code != ExitFail || !strings.Contains(out, "guide --skill") {
		t.Errorf("upgrade on an edited skill: %d %q", code, out)
	}
	g("unlink")
	if readFile(t, p) != edited {
		t.Error("edited skill was changed")
	}
}

// upgrade writes the skill in a repository linked before llmw wrote skills, and replaces an old version.
func TestUpgradeSkill(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	p := filepath.Join(repo, ".claude", "skills", "llmw", "SKILL.md")
	os.RemoveAll(filepath.Join(repo, ".claude", "skills"))

	if _, out, _ := g("context"); !strings.Contains(out, "SKILL.md") {
		t.Errorf("context does not mention the missing skill: %q", out)
	}
	if code, out, _ := g("upgrade", "--dry-run"); code != ExitOK || exists(p) || !strings.Contains(out, "--dry-run") {
		t.Fatalf("dry-run: %d %q", code, out)
	}
	if code, out, errw := g("upgrade"); code != ExitOK || readFile(t, p) != SkillFile() {
		t.Fatalf("upgrade: %d %q %q", code, out, errw)
	}

	// An old version (the first skill.md with the first guide.md) counts as llmw's own text.
	vs, gs := i18n.PastVersions("ko", "skill.md"), i18n.PastVersions("ko", "guide.md")
	old := renderSkill(strings.TrimRight(vs[0], "\n"), gs[0]+"\n- 옛 판에만 있던 줄\n")
	if classify(old, SkillFile(), knownSkills()) != stateEdited {
		t.Fatal("a text that no version had must count as edited")
	}
	if got := classify(renderSkill(strings.TrimRight(vs[0], "\n"), gs[0]), SkillFile(), knownSkills()); got == stateEdited {
		t.Error("the first version must be known")
	}
	if _, out, _ := g("upgrade"); strings.Contains(out, "~ ") || strings.Contains(out, "! ") {
		t.Errorf("second upgrade changed something: %q", out)
	}
}

func TestGuideSkill(t *testing.T) {
	code, out, _ := run("guide", "--skill")
	if code != ExitOK || !strings.HasPrefix(out, "---\nname: llmw\n") || !strings.Contains(out, "llmw find") {
		t.Errorf("guide --skill: %d %q", code, out)
	}
}

// The plugin's hooks stay quiet in a repository that has llmw's own Claude Code hooks.
func TestPluginHookSkip(t *testing.T) {
	w := newWiki(t)
	repo, g := linkedRepo(t, w)
	t.Setenv("CLAUDE_PROJECT_DIR", repo)
	if _, out, _ := g("context", "--hook", "--plugin"); out != "" {
		t.Errorf("plugin hook spoke in a linked repository: %q", out)
	}
	if _, out, _ := g("context", "--hook"); out == "" {
		t.Error("the repository's own hook said nothing")
	}
	g("unlink")
	g("link", "aa", "--agents", "cursor")
	if _, out, _ := g("context", "--hook", "--plugin"); out == "" {
		t.Error("plugin hook stayed quiet without the repository's hooks")
	}
}

// The plugin in plugins/llmw ships the English skill as llmw writes it, and its JSON files parse.
func TestPluginFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	skill := filepath.Join(root, "plugins", "llmw", "skills", "llmw", "SKILL.md")
	if got := readFile(t, skill); got != SkillFileIn("en") {
		t.Errorf("%s is not the current English skill: run `llmw --wiki <an English wiki> guide --skill > %s`", skill, filepath.ToSlash(skill))
	}
	for _, f := range []string{
		"plugins/llmw/.claude-plugin/plugin.json", "plugins/llmw/plugin.json", "plugins/llmw/.mcp.json",
		"plugins/llmw/mcp.json", "plugins/llmw/hooks/hooks.json", ".claude-plugin/marketplace.json", ".agents/plugins/marketplace.json",
	} {
		var v map[string]any
		if err := json.Unmarshal([]byte(readFile(t, filepath.Join(root, f))), &v); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	// The plugin hooks call the same commands as llmw link's Claude Code hooks, with --plugin.
	hooks := readFile(t, filepath.Join(root, "plugins", "llmw", "hooks", "hooks.json"))
	for _, k := range hookKinds {
		ct := *targetFor("claude")
		args := `"` + strings.ReplaceAll(k.args(ct), " ", `", "`) + `", "--plugin"`
		if !strings.Contains(hooks, args) || !strings.Contains(hooks, `"`+k.event(ct)+`"`) {
			t.Errorf("plugin hooks.json has no %s hook (%s)", k.name, args)
		}
		if m := k.match(ct); m != "" && !strings.Contains(hooks, `"matcher": "`+m+`"`) {
			t.Errorf("plugin hooks.json: %s matcher is not %q", k.name, m)
		}
	}
}
