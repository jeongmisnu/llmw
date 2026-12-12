//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package term

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

// MakeRaw puts the terminal f into raw mode (keys arrive one by one, no echo) and returns
// a function that restores it.
func MakeRaw(f *os.File) (func(), error) {
	var old syscall.Termios
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(ioctlGet), uintptr(unsafe.Pointer(&old))); e != 0 {
		return nil, errors.New("not a terminal")
	}
	raw := old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(ioctlSet), uintptr(unsafe.Pointer(&raw))); e != 0 {
		return nil, e
	}
	return func() {
		syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(ioctlSet), uintptr(unsafe.Pointer(&old)))
	}, nil
}

// IsTerminal reports whether f is a terminal.
func IsTerminal(f *os.File) bool { _, ok := terminal(f); return ok }
