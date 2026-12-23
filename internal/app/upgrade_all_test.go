package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
)

// allEnv는 저마다 다른 프로젝트에 연결된 저장소 n개와, 아무 폴더에서나 llmw를 부르는 함수를 만든다.
func allEnv(t *testing.T, w string, n int) ([]string, func(dir string, args ...string) (int, string)) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(locate.EnvRoot, w)
	g := func(dir string, args ...string) (int, string) {
		t.Helper()
		var out bytes.Buffer
		old, _ := os.Getwd()
		os.Chdir(dir)
		defer os.Chdir(old)
		c := Run(args, &out, &out)
		return c, out.String()
	}
	var repos []string
	base := realPath(t.TempDir())
	for i := 0; i < n; i++ {
		repo := filepath.Join(base, "group"+string(rune('0'+i)), "repo")
		os.MkdirAll(repo, 0o755)
		exec.Command("git", "-C", repo, "init", "-q").Run()
		if c, out := g(repo, "link", "aa", "--agents", "claude"); c != ExitOK {
			t.Fatalf("link: %s", out)
		}
		repos = append(repos, repo)
	}
	return repos, g
}

func makeOld(t *testing.T, repo string) string {
	t.Helper()
	p := filepath.Join(repo, "AGENTS.md")
	os.WriteFile(p, []byte(blockFrom(i18n.PastVersions("ko", "agents-block.md")[0], "aa")+"\n"), 0o644)
	return p
}

func TestUpgradeAll(t *testing.T) {
	w := newWiki(t)
	repos, g := allEnv(t, w, 3)
	if got := linkedRepos(); len(got) != 3 {
		t.Fatalf("link did not fill the list: %v", got)
	}
	a, b := makeOld(t, repos[0]), makeOld(t, repos[1])
	edited := strings.Replace(readFile(t, filepath.Join(repos[2], "AGENTS.md")), blockEnd, "- 내 줄\n"+blockEnd, 1)
	os.WriteFile(filepath.Join(repos[2], "AGENTS.md"), []byte(edited), 0o644)
	before := readFile(t, a)
	elsewhere := t.TempDir()

	if _, out := g(elsewhere, "upgrade", "--all", "--dry-run"); readFile(t, a) != before || !strings.Contains(out, repos[1]) {
		t.Fatalf("dry-run: %s", out)
	}
	c, out := g(elsewhere, "upgrade", "--all")
	if c != ExitFail || !strings.Contains(out, "upgrade --show") {
		t.Errorf("an edited repository must be reported: %d %s", c, out)
	}
	for _, p := range []string{a, b} {
		if !strings.Contains(readFile(t, p), AgentsBlock("aa")) {
			t.Errorf("not updated: %s", p)
		}
	}
	if readFile(t, filepath.Join(repos[2], "AGENTS.md")) != edited {
		t.Error("an edited block was overwritten")
	}
	if strings.Count(out, w) != 1 {
		t.Errorf("the shared wiki must be handled once:\n%s", out)
	}
	if c, _ := g(elsewhere, "upgrade", "--all", "--show"); c != ExitUsage {
		t.Errorf("--all --show: %d", c)
	}
	if _, out := g(repos[0], "upgrade"); !strings.Contains(out, "--all") {
		t.Errorf("a single upgrade does not mention the others: %s", out)
	}
}

// 없어졌거나 연결이 끊긴 폴더는 목록에서 빠지고, 윗 폴더까지 없으면(빼 둔 디스크) 남는다.
func TestUpgradeAllMissingFolders(t *testing.T) {
	repos, g := allEnv(t, newWiki(t), 4)
	os.RemoveAll(repos[0])
	os.RemoveAll(filepath.Dir(repos[1]))
	os.Remove(filepath.Join(repos[2], locate.LinkFile))
	if _, out := g(t.TempDir(), "upgrade", "--all", "--dry-run"); len(linkedRepos()) != 4 {
		t.Fatalf("dry-run changed the list: %s", out)
	}
	c, out := g(t.TempDir(), "upgrade", "--all")
	if got := linkedRepos(); c != ExitFail || len(got) != 2 || got[0] != repos[1] || got[1] != repos[3] {
		t.Errorf("%d %v\n%s", c, got, out)
	}
	if c, out := g(repos[3], "unlink"); c != ExitOK || len(linkedRepos()) != 1 {
		t.Errorf("unlink kept the repository on the list: %s", out)
	}
}

// 목록이 없던 때 연결한 저장소는 거기서 llmw를 쓰면 들어온다. git worktree는 들어오지 않는다.
func TestReposFillThemselves(t *testing.T) {
	repos, g := allEnv(t, newWiki(t), 2)
	os.Remove(reposFile())
	os.RemoveAll(filepath.Join(repos[1], ".git"))
	os.WriteFile(filepath.Join(repos[1], ".git"), []byte("gitdir: /x/.git/worktrees/repo\n"), 0o644)
	for i := 0; i < 2; i++ {
		for _, r := range repos {
			g(r, "context", "--hook")
		}
	}
	if got := linkedRepos(); len(got) != 1 || got[0] != repos[0] {
		t.Errorf("list: %v", got)
	}
	// 목록에 없어도 지금 있는 저장소는 --all에 들어간다.
	os.Remove(reposFile())
	p := makeOld(t, repos[0])
	if c, out := g(repos[0], "upgrade", "--all"); c != ExitOK || !strings.Contains(readFile(t, p), AgentsBlock("aa")) {
		t.Errorf("%d %s", c, out)
	}
}
