package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

// fileTxn은 여러 파일을 바꾸는 명령(move·renumber)을 한 묶음으로 다룬다.
// 바꾸기 전에 옛 상태를 기억해 두었다가, 중간에 실패하면(예: Windows 파일 잠금, 디스크 부족)
// 거꾸로 되돌린다. 그래서 문서가 두 벌 남거나 이력만 옮겨진 채로 끝나지 않는다.
type fileTxn struct {
	root string // 위키 루트: 링크를 따라 위키 밖에 쓰지 않는다
	undo []func() error
	seen map[string]bool
}

func newFileTxn(root string) *fileTxn { return &fileTxn{root: root, seen: map[string]bool{}} }

// remember는 path의 지금 상태(내용, 또는 없음)를 한 번만 기억한다.
func (t *fileTxn) remember(path string) error {
	if t.seen[path] {
		return nil
	}
	b, err := store.ReadFile(path)
	switch {
	case err == nil:
		st, serr := os.Stat(path)
		perm := fs.FileMode(0o644)
		if serr == nil {
			perm = st.Mode().Perm()
		}
		t.undo = append(t.undo, func() error { return store.WriteFile(path, b, perm) })
	case errors.Is(err, fs.ErrNotExist):
		t.undo = append(t.undo, func() error {
			if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		})
	default:
		return err
	}
	t.seen[path] = true
	return nil
}

// write는 path를 data로 바꾼다.
func (t *fileTxn) write(path string, data []byte) error {
	if err := store.Inside(t.root, path); err != nil {
		return err
	}
	if err := t.remember(path); err != nil {
		return err
	}
	return store.WriteFile(path, data, 0o644)
}

// touch는 다른 함수(이력 Append, WriteDoc 등)가 path를 바꾸기 전에 부른다.
func (t *fileTxn) touch(path string) error { return t.remember(path) }

// remove는 path를 지운다.
func (t *fileTxn) remove(path string) error {
	if err := t.remember(path); err != nil {
		return err
	}
	return os.Remove(path)
}

// rename은 from을 to로 옮긴다. to가 이미 있으면 덮어쓰지 않는다.
func (t *fileTxn) rename(from, to string) error {
	if err := store.Inside(t.root, to); err != nil {
		return err
	}
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf(T("%s already exists"), to)
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	t.undo = append(t.undo, func() error { return os.Rename(to, from) })
	return nil
}

// rollback은 한 일을 거꾸로 되돌린다. 되돌리지 못한 것은 오류로 모아 돌려준다.
func (t *fileTxn) rollback() error {
	var errs []string
	for i := len(t.undo) - 1; i >= 0; i-- {
		if err := t.undo[i](); err != nil {
			errs = append(errs, err.Error())
		}
	}
	t.undo = nil
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// fail은 되돌린 뒤 오류를 알린다. 되돌리기도 실패하면 그것도 함께 알린다.
func (t *fileTxn) fail(e *Env, err error) int {
	if rerr := t.rollback(); rerr != nil {
		return e.fail(fmt.Errorf(T("%v (could not undo every step, check these files by hand: %v)"), err, rerr))
	}
	return e.fail(fmt.Errorf(T("%v (nothing was changed)"), err))
}
