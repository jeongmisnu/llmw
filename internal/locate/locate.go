// Package locate는 SPEC-llmw의 "위키 찾기" 순서대로 위키 루트와 프로젝트 키를 찾는다.
package locate

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	MarkerDir = ".llmw"      // 위키 루트 표시 폴더
	LinkFile  = ".llmw-link" // 코드 저장소 루트의 연결 파일
	EnvRoot   = "LLMW_ROOT"
	Common    = "common"
)

// Options는 찾기 입력. 빈 값은 기본값(os.Getwd, os.Getenv, 홈 폴더)을 쓴다.
type Options struct {
	Wiki    string // --wiki
	Project string // -p
	Cwd     string
	Getenv  func(string) string
	Home    string
	// CloudDirs는 5단계에서 클론을 찾을 폴더. nil이면 홈 → /home/user → /home/claude.
	CloudDirs []string
}

// Link는 .llmw-link 내용. 형식은 머리말처럼 `key: value` 줄.
type Link struct {
	File   string
	Key    string
	Remote string
	Path   string
	Agents []string
}

// Result는 찾은 위키.
type Result struct {
	Root     string
	Key      string // 프로젝트 키 (없으면 common)
	RootFrom string // 위키를 찾은 근거
	KeyFrom  string // 키를 정한 근거
	Link     *Link
}

var ErrNotFound error = notFound{}

type notFound struct{}

func (notFound) Error() string { return T("wiki not found") }

func (o *Options) fill() error {
	if o.Getenv == nil {
		o.Getenv = os.Getenv
	}
	if o.Cwd == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		o.Cwd = wd
	}
	if o.Home == "" {
		o.Home, _ = os.UserHomeDir()
	}
	if o.CloudDirs == nil {
		o.CloudDirs = []string{o.Home, "/home/user", "/home/claude"}
	}
	return nil
}

func isDir(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

// IsWiki는 p가 위키 루트로 보이는지: .llmw/ 가 있거나, 옛 위키처럼 INDEX.md와 decisions/가 있다.
func IsWiki(p string) bool {
	if isDir(filepath.Join(p, MarkerDir)) {
		return true
	}
	_, err := os.Stat(filepath.Join(p, "INDEX.md"))
	return err == nil && isDir(filepath.Join(p, "decisions"))
}

// upward는 dir부터 위로 올라가며 name이 있는 첫 폴더를 찾는다.
func upward(dir, name string, wantDir bool) string {
	for {
		st, err := os.Stat(filepath.Join(dir, name))
		if err == nil && st.IsDir() == wantDir {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ReadLink는 .llmw-link 파일을 읽는다.
func ReadLink(path string) (*Link, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	l := &Link{File: path}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(strings.SplitN(sc.Text(), "#", 2)[0])
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "key":
			l.Key = v
		case "remote":
			l.Remote = v
		case "path":
			l.Path = v
		case "agents":
			for _, a := range strings.Split(strings.Trim(v, "[]"), ",") {
				if a = strings.TrimSpace(a); a != "" {
					l.Agents = append(l.Agents, a)
				}
			}
		}
	}
	return l, sc.Err()
}

func configPath(o *Options) string {
	if x := o.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "llmw", "config")
	}
	return filepath.Join(o.Home, ".config", "llmw", "config")
}

// configWiki는 ~/.config/llmw/config 의 `wiki: <경로>` 값.
func configWiki(o *Options) string {
	b, err := os.ReadFile(configPath(o))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.SplitN(line, "#", 2)[0], ":")
		if ok && strings.TrimSpace(k) == "wiki" {
			return expandHome(strings.TrimSpace(v), o.Home)
		}
	}
	return ""
}

func expandHome(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}

// remoteMatches는 클론의 .git/config에 remote 문자열이 들어 있는지 본다. remote가 비면 참.
func remoteMatches(dir, remote string) bool {
	if remote == "" {
		return true
	}
	b, err := os.ReadFile(filepath.Join(dir, ".git", "config"))
	return err == nil && strings.Contains(string(b), strings.TrimSuffix(remote, ".git"))
}

// Find는 위키 루트와 키를 찾는다.
func Find(o Options) (*Result, error) {
	if err := o.fill(); err != nil {
		return nil, err
	}
	r := &Result{}
	cwd, _ := filepath.Abs(o.Cwd)

	if d := upward(cwd, LinkFile, false); d != "" {
		if l, err := ReadLink(filepath.Join(d, LinkFile)); err == nil {
			r.Link = l
		}
	}

	switch {
	case o.Wiki != "":
		r.Root, r.RootFrom = o.Wiki, "--wiki"
	case o.Getenv(EnvRoot) != "":
		r.Root, r.RootFrom = o.Getenv(EnvRoot), T("environment variable ")+EnvRoot
	}
	if r.Root == "" {
		if d := upward(cwd, MarkerDir, true); d != "" {
			r.Root, r.RootFrom = d, T("above the current folder: ")+MarkerDir+"/"
		}
	}
	if r.Root == "" && r.Link != nil && r.Link.Path != "" {
		p := expandHome(r.Link.Path, o.Home)
		if !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(r.Link.File), p)
		}
		r.Root, r.RootFrom = p, r.Link.File+T(" path")
	}
	if r.Root == "" {
		if p := configWiki(&o); p != "" {
			r.Root, r.RootFrom = p, configPath(&o)
		}
	}
	if r.Root == "" {
		var dirs []string
		if r.Link != nil {
			dirs = append(dirs, filepath.Dir(filepath.Dir(r.Link.File)))
		}
		dirs = append(dirs, o.CloudDirs...)
		remote := ""
		if r.Link != nil {
			remote = r.Link.Remote
		}
		for _, d := range dirs {
			c := filepath.Join(d, "llm-wiki")
			if IsWiki(c) && remoteMatches(c, remote) {
				r.Root, r.RootFrom = c, T("clone search (")+d+")"
				break
			}
		}
	}
	if r.Root == "" {
		return nil, ErrNotFound
	}
	root, err := filepath.Abs(r.Root)
	if err != nil {
		return nil, err
	}
	r.Root = root
	if !isDir(root) {
		return nil, fmt.Errorf(T("wiki folder does not exist: %s (%s)"), root, r.RootFrom)
	}

	switch {
	case o.Project != "":
		r.Key, r.KeyFrom = o.Project, "-p"
	case r.Link != nil && r.Link.Key != "":
		r.Key, r.KeyFrom = r.Link.Key, r.Link.File
	default:
		r.Key, r.KeyFrom = Common, T("default")
		if rel, err := filepath.Rel(filepath.Join(root, "projects"), cwd); err == nil && !strings.HasPrefix(rel, "..") && rel != "." {
			first := strings.Split(filepath.ToSlash(rel), "/")[0]
			if !strings.HasPrefix(first, "_") && !strings.HasPrefix(first, ".") {
				r.Key, r.KeyFrom = first, T("current folder inside the wiki")
			}
		}
	}
	return r, nil
}

// KeyExists는 키가 common이거나 projects/<키>/PROJECT.md가 있는지.
func KeyExists(root, key string) bool {
	if key == Common {
		return true
	}
	_, err := os.Stat(filepath.Join(root, "projects", key, "PROJECT.md"))
	return err == nil
}
