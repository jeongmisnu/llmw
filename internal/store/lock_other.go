//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly || windows)

package store

import "os"

// OS 파일 잠금이 없는 곳: 잠그지 않는다 (원자적 쓰기와 새 문서의 O_EXCL만 남는다).
func tryLock(f *os.File) (bool, error) { return true, nil }

func unlock(f *os.File) {}
