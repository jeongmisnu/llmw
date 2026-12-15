//go:build !windows

package store

func transientReadError(err error) bool { return false }
