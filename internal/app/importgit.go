package app

// import-git: 예전에 git으로 관리하던 위키의 커밋 이력을 llmw 저장 기록으로 한 번 옮긴다.
// llmw에서 git을 부르는 곳은 여기뿐이고, 읽기만 한다 (원격에 접속하지 않는다).

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/store"
)

func init() {
	register(command{name: "import-git", usage: "import-git",
		summary: "one time: copy the commit history of a wiki that used git into llmw saves (reads git, never touches remotes)", v1: false, run: cmdImportGit})
}

func gitRead(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	return string(out), err
}

func cmdImportGit(e *Env) int {
	fs := newFlags(e, "import-git")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, _, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := openStore(r.Root)
	if err != nil {
		return e.fail(err)
	}
	if st.Last() != nil {
		return e.fail(errors.New(T("this wiki already has llmw saves; import-git runs only once, before the first save")))
	}
	if _, err := exec.LookPath("git"); err != nil {
		return e.fail(errors.New(T("git is not installed, so there is no git history to import. Start with llmw save")))
	}
	out, err := gitRead(r.Root, "rev-list", "--reverse", "--first-parent", "HEAD")
	if err != nil {
		return e.fail(fmt.Errorf(T("the wiki is not a git repository with commits: %s"), r.Root))
	}
	blobs := map[string]string{} // git blob → llmw 해시
	prev := map[string]string{}
	n := 0
	for _, c := range strings.Fields(out) {
		info, err := gitRead(r.Root, "show", "-s", "--format=%ct%x00%an%x00%s", c)
		if err != nil {
			return e.fail(err)
		}
		parts := strings.SplitN(strings.TrimRight(info, "\n"), "\x00", 3)
		if len(parts) != 3 {
			return e.fail(fmt.Errorf("git show %s: %q", c, info))
		}
		var sec int64
		fmt.Sscan(parts[0], &sec)
		tree, err := gitRead(r.Root, "ls-tree", "-r", "-z", c)
		if err != nil {
			return e.fail(err)
		}
		cur := map[string]string{}
		for _, ent := range strings.Split(tree, "\x00") {
			meta, path, ok := strings.Cut(ent, "\t")
			if !ok || !store.Tracked(path) {
				continue
			}
			f := strings.Fields(meta) // mode type blob
			if len(f) != 3 || f[1] != "blob" {
				continue
			}
			h, ok := blobs[f[2]]
			if !ok {
				b, err := gitRead(r.Root, "cat-file", "blob", f[2])
				if err != nil {
					return e.fail(err)
				}
				if h, err = st.Put([]byte(b)); err != nil {
					return e.fail(err)
				}
				blobs[f[2]] = h
			}
			cur[path] = h
		}
		files := store.Diff(prev, cur)
		prev = cur
		if len(files) == 0 {
			continue
		}
		meta := store.Save{Date: time.Unix(sec, 0).Format("2006-01-02 15:04"), By: parts[1], Message: parts[2], Source: "git " + c[:7]}
		hashes := map[string]string{}
		for _, f := range files {
			hashes[f.Path] = f.Hash
		}
		read := func(p string) ([]byte, error) { return st.Read(hashes[p]) }
		if _, err := st.Commit(files, meta, read); err != nil {
			return e.fail(err)
		}
		n++
	}
	fmt.Fprintf(e.Out, T("imported %d git commit(s) as llmw saves. git is no longer used: from now on save with llmw save\n"), n)
	if files, err := st.Changes(); err == nil && len(files) > 0 {
		fmt.Fprintf(e.Out, T("%d file(s) changed since the last git commit — llmw save\n"), len(files))
	}
	return ExitOK
}
