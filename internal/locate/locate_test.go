package locate

import (
	"os"
	"path/filepath"
	"testing"
)

func mkdir(t *testing.T, parts ...string) string {
	p := filepath.Join(parts...)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func write(t *testing.T, path, text string) {
	mkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newWiki는 .llmw/ 표시와 프로젝트 pf가 있는 위키를 만든다.
func newWiki(t *testing.T, dir string) string {
	mkdir(t, dir, MarkerDir)
	mkdir(t, dir, "decisions")
	write(t, filepath.Join(dir, "INDEX.md"), "# INDEX\n")
	write(t, filepath.Join(dir, "projects", "pf", "PROJECT.md"), "---\ntitle: pf\n---\n")
	return dir
}

func opts(cwd string) Options {
	return Options{Cwd: cwd, Getenv: func(string) string { return "" }, Home: "/nonexistent", CloudDirs: []string{}}
}

func TestFlagWins(t *testing.T) {
	w := newWiki(t, t.TempDir())
	o := opts(t.TempDir())
	o.Wiki = w
	o.Getenv = func(k string) string { return "/elsewhere" }
	r, err := Find(o)
	if err != nil || r.Root != w || r.RootFrom != "--wiki" || r.Key != Common {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestEnv(t *testing.T) {
	w := newWiki(t, t.TempDir())
	o := opts(t.TempDir())
	o.Getenv = func(k string) string {
		if k == EnvRoot {
			return w
		}
		return ""
	}
	r, err := Find(o)
	if err != nil || r.Root != w {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestMarkerAndProjectFolder(t *testing.T) {
	w := newWiki(t, t.TempDir())
	r, err := Find(opts(mkdir(t, w, "projects", "pf", "decisions")))
	if err != nil || r.Root != w || r.Key != "pf" {
		t.Fatalf("%+v %v", r, err)
	}
	o := opts(mkdir(t, w, "projects", "pf"))
	o.Project = "common"
	if r, _ := Find(o); r.Key != Common || r.KeyFrom != "-p" {
		t.Fatalf("-p 무시: %+v", r)
	}
}

func TestLinkPathAndKey(t *testing.T) {
	base := t.TempDir()
	w := newWiki(t, filepath.Join(base, "wikis", "mine"))
	repo := mkdir(t, base, "code", "app")
	write(t, filepath.Join(repo, LinkFile), "key: pf\npath: ../../wikis/mine  # 상대 경로\nagents: [claude, gpt]\n")
	r, err := Find(opts(mkdir(t, repo, "src", "deep")))
	if err != nil || r.Root != w || r.Key != "pf" {
		t.Fatalf("%+v %v", r, err)
	}
	if len(r.Link.Agents) != 2 || r.Link.Agents[1] != "gpt" {
		t.Fatalf("agents: %+v", r.Link)
	}
}

func TestConfigFile(t *testing.T) {
	w := newWiki(t, t.TempDir())
	home := t.TempDir()
	write(t, filepath.Join(home, ".config", "llmw", "config"), "wiki: "+w+"\n")
	o := opts(t.TempDir())
	o.Home = home
	r, err := Find(o)
	if err != nil || r.Root != w {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestCloudSiblingClone(t *testing.T) {
	base := t.TempDir()
	w := newWiki(t, filepath.Join(base, "llm-wiki"))
	write(t, filepath.Join(w, ".git", "config"), "[remote \"origin\"]\n\turl = https://github.com/jeongmisnu/llm-wiki\n")
	repo := mkdir(t, base, "app")
	write(t, filepath.Join(repo, LinkFile), "key: pf\nremote: github.com/jeongmisnu/llm-wiki.git\n")
	r, err := Find(opts(repo))
	if err != nil || r.Root != w || r.Key != "pf" {
		t.Fatalf("%+v %v", r, err)
	}
	write(t, filepath.Join(repo, LinkFile), "key: pf\nremote: github.com/other/wiki\n")
	if _, err := Find(opts(repo)); err != ErrNotFound {
		t.Fatalf("다른 remote인데 찾음: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	if _, err := Find(opts(t.TempDir())); err != ErrNotFound {
		t.Fatalf("%v", err)
	}
}
