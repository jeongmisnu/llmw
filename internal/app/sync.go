package app

// sync: check → index → commit → pull --rebase → push (SPEC-llmw "sync").

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "sync", usage: "sync [-m message] [--branch] [--continue] [--no-push]",
		summary: "save the wiki: check → index → commit → pull --rebase → push in the wiki's own git repo (never the code repo)", v1: true, run: cmdSync})
}

// blockingWarnings are phrases from wiki warnings (translated like the warnings themselves).
var blockingWarnings = []string{"points to a missing ID", "missing required fields", "duplicate ID", "change without history", "cannot read the history file"}

// blocking은 sync를 멈추는 경고: 기억 자체가 망가지는 것 (ADR-0005 원칙 3의 예외).
func blocking(warn string) bool {
	for _, k := range blockingWarnings {
		if strings.Contains(warn, T(k)) {
			return true
		}
	}
	return false
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// commitMessage는 바뀐 파일에서 문서 ID와 머리말 변화를 모아 만든다.
func commitMessage(w *wiki.Wiki, root string) string {
	out, _ := git(root, "diff", "--cached", "--name-status")
	added, changed := map[string]bool{}, map[string]bool{}
	other := 0
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		path := f[len(f)-1]
		if strings.HasSuffix(path, "INDEX.md") {
			continue
		}
		if strings.Contains(path, "/history/") || strings.HasPrefix(path, "history/") {
			continue // 이력은 본문 변경과 같이 간다
		}
		d := w.DocByPath(path)
		if d == nil {
			other++
			continue
		}
		ref := wiki.Ref(d, wiki.Common)
		if strings.HasPrefix(f[0], "A") {
			added[ref] = true
		} else {
			changed[ref+"("+d.Status+")"] = true
		}
	}
	var parts []string
	if len(added) > 0 {
		parts = append(parts, T("new ")+strings.Join(wiki.SortedKeys(added), ", "))
	}
	if len(changed) > 0 {
		parts = append(parts, T("changed ")+strings.Join(wiki.SortedKeys(changed), ", "))
	}
	if other > 0 {
		parts = append(parts, fmt.Sprintf(T("other files %d"), other))
	}
	if len(parts) == 0 {
		return "llmw sync: INDEX"
	}
	return "llmw sync: " + strings.Join(parts, "; ")
}

func cmdSync(e *Env) int {
	fs := newFlags(e, "sync")
	msg := fs.String("m", "", "commit message (automatic when empty)")
	branch := fs.Bool("branch", false, "push to a llmw/<date> branch instead of main")
	cont := fs.Bool("continue", false, "continue after fixing conflicts")
	noPush := fs.Bool("no-push", false, "stop after commit")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	root := r.Root
	if _, err := git(root, "rev-parse", "--git-dir"); err != nil {
		return e.fail(fmt.Errorf(T("the wiki is not a git repository: %s"), root))
	}
	if *cont {
		if out, err := git(root, "rebase", "--continue"); err != nil {
			return e.fail(fmt.Errorf(T("rebase --continue failed:\n%s"), out))
		}
		return push(e, root, *branch, *noPush)
	}
	warns := append(append([]string{}, w.Warnings...), w.HistoryWarnings()...)
	var stop []string
	for _, x := range warns {
		if blocking(x) {
			stop = append(stop, x)
		}
	}
	if len(stop) > 0 {
		fmt.Fprintf(e.Err, T("stopped: %d error(s) (fix them, then sync again)\n"), len(stop))
		for _, x := range stop {
			fmt.Fprintln(e.Err, "  "+x)
		}
		return ExitFail
	}
	if n := len(warns); n > 0 {
		fmt.Fprintf(e.Out, T("%d warning(s) (continuing) — llmw check\n"), n)
	}
	if err := w.WriteIndexes(); err != nil {
		return e.fail(err)
	}
	// 위키 문서(.md)만 올린다. 같은 저장소의 코드(cli/) 변경은 사람이 따로 커밋한다.
	if out, err := git(root, "add", "-A", "--", "*.md"); err != nil {
		return e.fail(fmt.Errorf(T("git add failed: %s"), out))
	}
	if _, err := git(root, "diff", "--cached", "--quiet"); err != nil {
		m := *msg
		if m == "" {
			m = commitMessage(w, root)
		}
		if out, err := git(root, "commit", "-q", "-m", m); err != nil {
			return e.fail(fmt.Errorf(T("commit failed: %s"), out))
		}
		fmt.Fprintln(e.Out, "commit: "+m)
	} else {
		fmt.Fprintln(e.Out, T("commit: nothing changed"))
	}
	if _, err := git(root, "rev-parse", "--abbrev-ref", "@{u}"); err != nil {
		fmt.Fprintln(e.Out, T("pull: no upstream branch, skipped"))
		return push(e, root, *branch, *noPush)
	}
	if out, err := git(root, "pull", "--rebase", "-q"); err != nil {
		if code, ok := resolveIndexConflicts(e, root); !ok {
			fmt.Fprintf(e.Err, T("pull --rebase conflict. Fix the files, `git add` them, then `llmw sync --continue`\n%s\n"), out)
			return code
		}
	}
	return push(e, root, *branch, *noPush)
}

// resolveIndexConflicts는 INDEX.md만 충돌하면 다시 만들어 rebase를 잇는다.
func resolveIndexConflicts(e *Env, root string) (int, bool) {
	for i := 0; i < 20; i++ {
		out, err := git(root, "diff", "--name-only", "--diff-filter=U")
		if err != nil {
			return ExitFail, false
		}
		if out == "" {
			return ExitOK, true
		}
		files := strings.Split(out, "\n")
		sort.Strings(files)
		for _, f := range files {
			if filepath.Base(f) != "INDEX.md" {
				return ExitFail, false
			}
		}
		w, err := wiki.Load(root)
		if err != nil {
			return e.fail(err), false
		}
		if err := w.WriteIndexes(); err != nil {
			return e.fail(err), false
		}
		if _, err := git(root, append([]string{"add"}, files...)...); err != nil {
			return ExitFail, false
		}
		fmt.Fprintf(e.Out, T("resolved %d INDEX conflict(s) by rebuilding\n"), len(files))
		if _, err := git(root, "rebase", "--continue"); err == nil {
			if st, _ := git(root, "status"); !strings.Contains(st, "rebase in progress") {
				return ExitOK, true
			}
		}
	}
	return ExitFail, false
}

func push(e *Env, root string, toBranch, noPush bool) int {
	if noPush {
		return ExitOK
	}
	if ahead, err := gitOut(root, "rev-list", "--count", "@{u}..HEAD"); err == nil && ahead == "0" && !toBranch {
		fmt.Fprintln(e.Out, T("push: nothing to send"))
		return ExitOK
	}
	if !toBranch {
		out, err := git(root, "push", "-q")
		if err == nil {
			fmt.Fprintln(e.Out, T("push: done"))
			return ExitOK
		}
		fmt.Fprintf(e.Out, T("push rejected (%s) → pushing a branch\n"), firstLine(out))
	}
	b := "llmw/" + wiki.Now().Format("20060102-1504")
	if out, err := git(root, "push", "-q", "origin", "HEAD:refs/heads/"+b); err != nil {
		return e.fail(fmt.Errorf(T("push failed: %s"), out))
	}
	fmt.Fprintf(e.Out, T("push: branch %s (open a PR to merge into main)\n"), b)
	return ExitOK
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}
