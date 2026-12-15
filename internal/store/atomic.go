package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrOutside는 위키 안 경로가 링크를 따라 위키 밖을 가리킬 때.
var ErrOutside = errors.New("refused: this path leads outside the wiki through a link")

// Inside는 path(링크를 따라간 실제 자리)가 root 안에 있으면 nil, 밖이면 ErrOutside.
// path가 아직 없으면 그 폴더를 따라간다.
func Inside(root, path string) error {
	r, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if real, err := filepath.EvalSymlinks(r); err == nil {
		r = real
	}
	p, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	p = resolveExisting(p)
	rel, err := filepath.Rel(r, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: %s → %s", ErrOutside, path, p)
	}
	return nil
}

// resolveExisting은 p에서 가장 가까운 있는 조상까지 링크를 따라가고, 아직 없는 나머지 이름을 붙인다.
// (macOS의 /var → /private/var처럼 위쪽 폴더가 링크여도 아직 만들지 않은 파일을 위키 밖으로 보지 않게.)
func resolveExisting(p string) string {
	rest := ""
	for cur := p; ; {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			if rest == "" {
				return real
			}
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		if rest == "" {
			rest = filepath.Base(cur)
		} else {
			rest = filepath.Join(filepath.Base(cur), rest)
		}
		cur = parent
	}
}

// WriteFileIn은 WriteFile과 같지만, 링크를 따라가 root(위키) 밖에 쓰게 되면 쓰지 않는다.
// 위키 문서·이력·색인처럼 위키 안에만 있어야 하는 파일에 쓴다.
func WriteFileIn(root, path string, data []byte, perm fs.FileMode) error {
	if err := Inside(root, path); err != nil {
		return err
	}
	return WriteFile(path, data, perm)
}

// WriteFile은 path를 data로 통째로 바꾼다: 같은 폴더의 임시 파일에 쓰고 rename.
// 동시에 읽는 쪽(뷰어, 다른 AI의 show·find)은 옛 판이나 새 판 전체만 본다 (SPEC-llmw-concurrency).
// path가 링크면 링크가 가리키는 파일을 바꾼다. 이미 있는 파일은 권한을 그대로 둔다.
func WriteFile(path string, data []byte, perm fs.FileMode) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if st, err := os.Stat(path); err == nil {
		perm = st.Mode().Perm()
	}
	tmp, err := writeTemp(path, data, perm)
	if err != nil {
		return err
	}
	if err := renameRetry(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// CreateFile은 path가 없을 때만 data로 만든다 (있으면 fs.ErrExist). 새 문서 번호를 다른 llmw와 겹쳐 쓰지 않게.
// 임시 파일을 다 쓴 뒤 link로 붙이므로 빈 파일이 보이지 않는다. link를 못 쓰는 파일 시스템이면 O_EXCL로 만든다.
func CreateFile(path string, data []byte, perm fs.FileMode) error {
	tmp, err := writeTemp(path, data, perm)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	err = os.Link(tmp, path)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return err
	}
	if _, serr := os.Lstat(path); serr == nil {
		return fs.ErrExist
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func writeTemp(path string, data []byte, perm fs.FileMode) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".llmw-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(name, perm)
	}
	if err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}

// renameRetry: Windows에서는 다른 프로세스가 그 파일을 읽는 동안 rename이 잠깐 거부될 수 있어 몇 번 다시 한다.
func renameRetry(from, to string) error {
	var err error
	for i := 0; i < 20; i++ {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return err
}
