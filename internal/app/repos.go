package app

// 이 컴퓨터에서 위키에 연결된 코드 저장소 목록. 저장소는 .llmw-link로 자기 위키를 알지만 그 반대 방향이 없어서,
// llmw upgrade --all이 저장소를 찾아가려면 목록이 필요하다.
// 경로는 컴퓨터마다 다르므로 위키가 아니라 사용자 설정 폴더(~/.config/llmw/repos)에 한 줄에 하나씩 둔다.
// 목록은 편의일 뿐이다: 쓰지 못해도 명령은 그대로 되고, 빠진 저장소는 거기서 llmw를 다시 쓸 때 들어온다.

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
)

const reposHeader = "# code repositories linked to an llmw wiki on this computer, one folder per line (llmw upgrade --all)\n"

func reposFile() string { return filepath.Join(filepath.Dir(userConfigFile()), "repos") }

// linkedRepos는 목록에 적힌 폴더들 (겹친 줄은 한 번만).
func linkedRepos() []string {
	var out []string
	for _, l := range strings.Split(readOrEmpty(reposFile()), "\n") {
		if l = strings.TrimRight(l, "\r"); filepath.IsAbs(l) && !hasRepo(out, l) {
			out = append(out, l)
		}
	}
	return out
}

func sameRepo(a, b string) bool {
	if a == b || (runtime.GOOS == "windows" && strings.EqualFold(a, b)) {
		return true
	}
	// 대소문자를 가리지 않는 디스크에서 다르게 적힌 같은 폴더
	if !strings.EqualFold(a, b) {
		return false
	}
	sa, err1 := os.Stat(a)
	sb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(sa, sb)
}

func hasRepo(list []string, repo string) bool {
	return slices.ContainsFunc(list, func(r string) bool { return sameRepo(r, repo) })
}

func realPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		p = a
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

// rememberRepo는 저장소를 목록에 더한다. 여러 llmw가 동시에 더해도 서로 지우지 않게 끝에 덧붙인다.
func rememberRepo(repo string) {
	repo = realPath(repo)
	if strings.ContainsAny(repo, "\r\n") || hasRepo(linkedRepos(), repo) {
		return
	}
	p := reposFile()
	if os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	line := repo + "\n"
	if st, err := f.Stat(); err == nil && st.Size() == 0 {
		line = reposHeader + line
	}
	f.WriteString(line)
}

// rememberLinked는 llmw를 쓴 저장소를 저절로 목록에 넣는다 (목록이 생기기 전에 연결한 저장소도 들어오게).
// git worktree는 뺀다: 같은 저장소의 임시 작업 폴더라, 원래 폴더와 함께 고치면 같은 변경이 여러 번 생긴다.
func rememberLinked(r *locate.Result) {
	if r.Link == nil || r.Link.Key == "" {
		return
	}
	repo := filepath.Dir(r.Link.File)
	if samePath(repo, r.Root) || isWorktree(repo) {
		return
	}
	rememberRepo(repo)
}

// isWorktree는 git worktree add로 만든 폴더인지 (.git이 .../worktrees/<이름>을 가리키는 파일).
func isWorktree(repo string) bool {
	b, err := os.ReadFile(filepath.Join(repo, ".git"))
	return err == nil && strings.Contains(filepath.ToSlash(string(b)), "/worktrees/")
}

// forgetRepo는 저장소를 목록에서 뺀다.
func forgetRepo(repo string) {
	list := linkedRepos()
	if real := realPath(repo); !hasRepo(list, repo) {
		repo = real
	}
	kept := slices.DeleteFunc(slices.Clone(list), func(r string) bool { return sameRepo(r, repo) })
	if len(kept) == len(list) {
		return
	}
	text := reposHeader
	for _, r := range kept {
		text += r + "\n"
	}
	store.WriteFile(reposFile(), []byte(text), 0o600)
}

// linkedDir은 dir부터 위로 올라가며 .llmw-link가 있는 폴더를 찾는다. 없으면 "".
func linkedDir(dir string) string {
	dir = realPath(dir)
	for {
		if st, err := os.Stat(filepath.Join(dir, locate.LinkFile)); err == nil && !st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
