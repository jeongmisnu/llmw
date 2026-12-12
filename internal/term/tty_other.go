//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly || windows)

package term

import "os"

func terminal(f *os.File) (int, bool) {
	st, err := f.Stat()
	return 0, err == nil && st.Mode()&os.ModeCharDevice != 0
}

func enableVT(*os.File) bool { return true }

func Rows(*os.File) int { return 0 }
