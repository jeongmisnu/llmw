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
	register(command{name: "sync", usage: "sync [-m 메시지] [--branch] [--continue] [--no-push]",
		summary: "check → index → commit → pull --rebase → push", v1: true, run: cmdSync})
}

// blocking은 sync를 멈추는 경고: 기억 자체가 망가지는 것 (ADR-0005 원칙 3의 예외).
func blocking(warn string) bool {
	for _, k := range []string{"없는 ID", "필수 필드", "중복 ID", "이력 없는 변경", "이력 파일"} {
		if strings.Contains(warn, k) {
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
		parts = append(parts, "새 "+strings.Join(wiki.SortedKeys(added), ", "))
	}
	if len(changed) > 0 {
		parts = append(parts, "수정 "+strings.Join(wiki.SortedKeys(changed), ", "))
	}
	if other > 0 {
		parts = append(parts, fmt.Sprintf("기타 파일 %d", other))
	}
	if len(parts) == 0 {
		return "llmw sync: INDEX"
	}
	return "llmw sync: " + strings.Join(parts, "; ")
}

func cmdSync(e *Env) int {
	fs := newFlags(e, "sync")
	msg := fs.String("m", "", "커밋 메시지 (없으면 자동)")
	branch := fs.Bool("branch", false, "main 대신 llmw/<날짜> 브랜치로 push")
	cont := fs.Bool("continue", false, "충돌을 고친 뒤 이어서")
	noPush := fs.Bool("no-push", false, "commit까지만")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	root := r.Root
	if _, err := git(root, "rev-parse", "--git-dir"); err != nil {
		return e.fail(fmt.Errorf("위키가 git 저장소가 아님: %s", root))
	}
	if *cont {
		if out, err := git(root, "rebase", "--continue"); err != nil {
			return e.fail(fmt.Errorf("rebase --continue 실패:\n%s", out))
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
		fmt.Fprintf(e.Err, "멈춤: 오류 %d개 (고친 뒤 다시 sync)\n", len(stop))
		for _, x := range stop {
			fmt.Fprintln(e.Err, "  "+x)
		}
		return ExitFail
	}
	if n := len(warns); n > 0 {
		fmt.Fprintf(e.Out, "경고 %d개 (계속함) — llmw check\n", n)
	}
	if err := w.WriteIndexes(); err != nil {
		return e.fail(err)
	}
	// 위키 문서(.md)만 올린다. 같은 저장소의 코드(cli/) 변경은 사람이 따로 커밋한다.
	if out, err := git(root, "add", "-A", "--", "*.md"); err != nil {
		return e.fail(fmt.Errorf("git add 실패: %s", out))
	}
	if _, err := git(root, "diff", "--cached", "--quiet"); err != nil {
		m := *msg
		if m == "" {
			m = commitMessage(w, root)
		}
		if out, err := git(root, "commit", "-q", "-m", m); err != nil {
			return e.fail(fmt.Errorf("commit 실패: %s", out))
		}
		fmt.Fprintln(e.Out, "commit: "+m)
	} else {
		fmt.Fprintln(e.Out, "commit: 바뀐 것 없음")
	}
	if _, err := git(root, "rev-parse", "--abbrev-ref", "@{u}"); err != nil {
		fmt.Fprintln(e.Out, "pull: 추적 브랜치 없음, 건너뜀")
		return push(e, root, *branch, *noPush)
	}
	if out, err := git(root, "pull", "--rebase", "-q"); err != nil {
		if code, ok := resolveIndexConflicts(e, root); !ok {
			fmt.Fprintf(e.Err, "pull --rebase 충돌. 파일을 고치고 `git add` 후 `llmw sync --continue`\n%s\n", out)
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
		fmt.Fprintf(e.Out, "INDEX 충돌 %d개 다시 만들어 해결\n", len(files))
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
		fmt.Fprintln(e.Out, "push: 보낼 것 없음")
		return ExitOK
	}
	if !toBranch {
		out, err := git(root, "push", "-q")
		if err == nil {
			fmt.Fprintln(e.Out, "push: 완료")
			return ExitOK
		}
		fmt.Fprintf(e.Out, "push 거부 (%s) → 브랜치로\n", firstLine(out))
	}
	b := "llmw/" + wiki.Now().Format("20060102-1504")
	if out, err := git(root, "push", "-q", "origin", "HEAD:refs/heads/"+b); err != nil {
		return e.fail(fmt.Errorf("push 실패: %s", out))
	}
	fmt.Fprintf(e.Out, "push: %s 브랜치 (main에 합치려면 PR)\n", b)
	return ExitOK
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}
