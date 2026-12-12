package term

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	setConsoleMode = kernel32.NewProc("SetConsoleMode")
	getBufferInfo  = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

// terminal reports whether f is a Windows console, and its window width.
// Git Bash (mintty) pipes are not consoles: there llmw writes plain text.
func terminal(f *os.File) (int, bool) {
	var mode uint32
	if syscall.GetConsoleMode(syscall.Handle(f.Fd()), &mode) != nil {
		return 0, false
	}
	var info struct {
		Size, Cursor             [2]int16
		Attr                     uint16
		Left, Top, Right, Bottom int16
		Max                      [2]int16
	}
	if getBufferInfo.Find() == nil {
		if r, _, _ := getBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info))); r != 0 {
			return int(info.Right-info.Left) + 1, true
		}
	}
	return 0, true
}

// enableVT turns on ENABLE_VIRTUAL_TERMINAL_PROCESSING so the console understands color codes.
// Old consoles that refuse it get plain text.
func enableVT(f *os.File) bool {
	var mode uint32
	h := syscall.Handle(f.Fd())
	if syscall.GetConsoleMode(h, &mode) != nil {
		return false
	}
	const vt = 0x0004
	if mode&vt != 0 {
		return true
	}
	if setConsoleMode.Find() != nil {
		return false
	}
	r, _, _ := setConsoleMode.Call(f.Fd(), uintptr(mode|vt))
	return r != 0
}

// Rows is the console window height in lines (0 when unknown).
func Rows(f *os.File) int {
	var info struct {
		Size, Cursor             [2]int16
		Attr                     uint16
		Left, Top, Right, Bottom int16
		Max                      [2]int16
	}
	if getBufferInfo.Find() != nil {
		return 0
	}
	if r, _, _ := getBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info))); r == 0 {
		return 0
	}
	return int(info.Bottom-info.Top) + 1
}
