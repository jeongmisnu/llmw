package store

import (
	"errors"
	"syscall"
)

// transientReadError: 공유 위반(32), 삭제 대기 중 접근 거부(5).
func transientReadError(err error) bool {
	var en syscall.Errno
	return errors.As(err, &en) && (en == 32 || en == 5)
}
