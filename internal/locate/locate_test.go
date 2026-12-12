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

// newWiki는 .llmw/ 표시와 프로젝트 myapp가 있는 위키를 만든다.
func newWiki(t *testing.T, dir string) string {
	mkdir(t, dir, MarkerDir)
	mkdir(t, dir, "decisions")
	write(t, filepath.Join(dir, "INDEX.md"), "# INDEX\n")
	write(t, filepath.Join(dir, "projects", "myapp", "PROJECT.md"), "---\ntitle: myapp\n---\n")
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
	r, err := Find(opts(mkdir(t, w, "projects", "myapp", "decisions")))
	if err != nil || r.Root != w || r.Key != "myapp" {
		t.Fatalf("%+v %v", r, err)
	}
	o := opts(mkdir(t, w, "projects", "myapp"))
	o.Project = "common"
	if r, _ := Find(o); r.Key != Common || r.KeyFrom != "-p" {
		t.Fatalf("-p 무시: %+v", r)
	}
}

func TestLinkPathAndKey(t *testing.T) {
	base := t.TempDir()
	w := newWiki(t, filepath.Join(base, "wikis", "mine"))
	repo := mkdir(t, base, "code", "app")
	write(t, filepath.Join(repo, LinkFile), "key: myapp\npath: ../../wikis/mine  # 상대 경로\nagents: [claude, gpt]\n")
	r, err := Find(opts(mkdir(t, repo, "src", "deep")))
	if err != nil || r.Root != w || r.Key != "myapp" {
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

// 연결된 저장소 옆이나 홈/mnt(클라우드에서 연결한 사용자 기기 폴더)의 llm-wiki 폴더를 찾는다.
func TestFolderSearch(t *testing.T) {
	base := t.TempDir()
	w := newWiki(t, filepath.Join(base, "llm-wiki"))
	repo := mkdir(t, base, "app")
	write(t, filepath.Join(repo, LinkFile), "key: myapp\nremote: example.com/someone/wiki.git\n") // 옛 remote 줄은 무시
	r, err := Find(opts(repo))
	if err != nil || r.Root != w || r.Key != "myapp" {
		t.Fatalf("%+v %v", r, err)
	}
	home := t.TempDir()
	mw := newWiki(t, filepath.Join(home, "mnt", "llm-wiki"))
	o := opts(t.TempDir())
	o.Home, o.CloudDirs = home, nil
	if r, err := Find(o); err != nil || r.Root != mw {
		t.Fatalf("홈/mnt: %+v %v", r, err)
	}
}

func TestNotFound(t *testing.T) {
	if _, err := Find(opts(t.TempDir())); err != ErrNotFound {
		t.Fatalf("%v", err)
	}
}

func TestExpandHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "me")
	cases := map[string]string{
		"~":           home,
		"~/wiki":      filepath.Join(home, "wiki"),
		"~/a/b":       filepath.Join(home, "a", "b"),
		"/abs/wiki":   "/abs/wiki",
		"rel/wiki":    "rel/wiki",
		"~other/wiki": "~other/wiki",
	}
	if filepath.Separator == '\\' {
		cases[`~\wiki`] = filepath.Join(home, "wiki")
		cases[`C:\Users\me\wiki`] = `C:\Users\me\wiki`
	}
	for in, want := range cases {
		if got := expandHome(in, home); got != want {
			t.Errorf("expandHome(%q) = %q, want %q", in, got, want)
		}
	}
}
