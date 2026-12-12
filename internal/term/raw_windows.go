package term

import (
	"errors"
	"os"
	"syscall"
)

// MakeRaw turns off line input and echo on the Windows console and asks for VT key sequences,
// so arrow keys arrive as the same escape sequences as on Unix.
func MakeRaw(f *os.File) (func(), error) {
	h := syscall.Handle(f.Fd())
	var old uint32
	if syscall.GetConsoleMode(h, &old) != nil {
		return nil, errors.New("not a console")
	}
	const (
		processed = 0x0001
		lineInput = 0x0002
		echo      = 0x0004
		vtInput   = 0x0200
	)
	mode := old&^(processed|lineInput|echo) | vtInput
	if r, _, err := setConsoleMode.Call(f.Fd(), uintptr(mode)); r == 0 {
		return nil, err
	}
	return func() { setConsoleMode.Call(f.Fd(), uintptr(old)) }, nil
}

// IsTerminal reports whether f is a console.
func IsTerminal(f *os.File) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(f.Fd()), &mode) == nil
}
