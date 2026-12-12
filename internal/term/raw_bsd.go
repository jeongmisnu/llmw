//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package term

import "syscall"

const ioctlGet, ioctlSet = syscall.TIOCGETA, syscall.TIOCSETA
