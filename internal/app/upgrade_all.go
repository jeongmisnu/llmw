package app

// upgrade --all: 이 컴퓨터에서 연결된 저장소(repos.go)를 돌며 저장소마다 llmw upgrade를 한 것과 같이 한다.
// 위키는 저장소마다 그 안에서 찾는 위키를 쓰고, 여러 저장소가 같은 위키를 써도 위키 파일은 마지막에 한 번만 본다.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/jeongmisnu/llmw/internal/locate"
)

func upgradeAll(e *Env, dry bool) int {
	p := e.paint(e.Out)
	repos := linkedRepos()
	if d := linkedDir(e.cwd()); d != "" && !hasRepo(repos, d) {
		repos = append(repos, d)
	}
	var wikis []string
	addWiki := func(root string) {
		if !slices.ContainsFunc(wikis, func(w string) bool { return samePath(w, root) }) {
			wikis = append(wikis, root)
		}
	}
	here, hereErr := locate.Find(locate.Options{Wiki: e.Global.Wiki, Cwd: e.Global.Cwd})
	if hereErr != nil && len(repos) == 0 {
		return e.fail(hereErr)
	}

	code, changed, checked := ExitOK, 0, 0
	// one은 폴더 하나를 고치고 결과를 보인다. 모두 최신이면 한 줄로 줄인다.
	one := func(name, dir, wikiRoot string, inWiki bool) {
		var buf bytes.Buffer
		g := e.Global
		g.Project, g.Cwd = "", dir
		if inWiki {
			g.Wiki = wikiRoot
		}
		sub := &Env{Out: &buf, Err: &buf, Global: g, lock: &wikiLock{}}
		defer func() { sub.lock.held.Unlock() }()
		var c, n int
		err := formatGuard("upgrade", sub)
		var r *locate.Result
		if err == nil {
			r, _, err = sub.open()
		}
		if err != nil {
			c = sub.fail(err)
		} else {
			if inWiki {
				r.Link = nil
			} else {
				addWiki(r.Root)
				name += " → " + r.Link.Key
			}
			c, n = upgradeFiles(sub, r, dry, inWiki)
		}
		checked++
		if n > 0 {
			changed++
		}
		if c != ExitOK {
			code = ExitFail
		}
		if c == ExitOK && n == 0 {
			fmt.Fprintf(e.Out, T("%s: up to date\n"), name)
			return
		}
		fmt.Fprintln(e.Out, p.Bold(name))
		e.Out.Write(buf.Bytes())
	}

	for _, repo := range repos {
		if _, err := os.Stat(repo); err != nil {
			// 윗 폴더까지 없으면 빼 둔 외장 디스크일 수 있으니 목록에 남긴다.
			if _, perr := os.Stat(filepath.Dir(repo)); perr != nil || !os.IsNotExist(err) {
				code = ExitFail
				fmt.Fprintf(e.Out, T("! %s: cannot be opened now (is its disk connected?), skipped\n"), repo)
				continue
			}
			dropRepo(e, repo, dry, T("the folder is gone"))
			continue
		}
		if l, err := locate.ReadLink(filepath.Join(repo, locate.LinkFile)); os.IsNotExist(err) {
			dropRepo(e, repo, dry, T("no longer linked"))
			continue
		} else if err != nil || l.Key == "" {
			code = ExitFail
			fmt.Fprintf(e.Out, T("! %s: cannot read %s, skipped\n"), repo, locate.LinkFile)
			continue
		}
		one(repo, repo, "", false)
	}
	if hereErr == nil {
		addWiki(here.Root)
	}
	for _, w := range wikis {
		one(T("wiki")+" "+w, w, w, true)
	}

	if dry {
		fmt.Fprintf(e.Out, T("%d folder(s) checked, %d would change (--dry-run)\n"), checked, changed)
	} else {
		fmt.Fprintf(e.Out, T("%d folder(s) checked, %d changed\n"), checked, changed)
		if changed > 0 {
			fmt.Fprintln(e.Out, T("Commit the changed files in each repository yourself"))
		}
	}
	return code
}

// dropRepo는 이제 연결된 저장소가 아닌 폴더를 목록에서 빼고 알린다.
func dropRepo(e *Env, repo string, dry bool, why string) {
	if dry {
		fmt.Fprintf(e.Out, T("- %s: %s, would take it off the list (--dry-run)\n"), repo, why)
		return
	}
	forgetRepo(repo)
	fmt.Fprintf(e.Out, T("- %s: %s, taken off the list\n"), repo, why)
}

// otherReposNote는 저장소 하나만 upgrade한 뒤, 다른 연결된 저장소가 있으면 --all을 알린다.
func otherReposNote(e *Env, r *locate.Result) {
	n := len(linkedRepos())
	if r.Link != nil && hasRepo(linkedRepos(), realPath(filepath.Dir(r.Link.File))) {
		n--
	}
	if n > 0 {
		fmt.Fprintf(e.Out, T("  other linked repositories on this computer: %d. `llmw upgrade --all` updates them too\n"), n)
	}
}
