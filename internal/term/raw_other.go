//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly || windows)

package term

import (
	"errors"
	"os"
)

func MakeRaw(*os.File) (func(), error) { return nil, errors.New("raw mode is not supported here") }

func IsTerminal(f *os.File) bool { _, ok := terminal(f); return ok }
