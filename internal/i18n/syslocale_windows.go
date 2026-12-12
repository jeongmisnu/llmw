package i18n

import (
	"syscall"
	"unsafe"
)

// windowsUILanguage is the Windows display language as a locale name ("ko-KR"), or "".
// Windows has no LANG variable, so this is how a Korean Windows gets Korean output.
func windowsUILanguage() string {
	k := syscall.NewLazyDLL("kernel32.dll")
	getLang := k.NewProc("GetUserDefaultUILanguage")
	toName := k.NewProc("LCIDToLocaleName")
	if getLang.Find() != nil || toName.Find() != nil {
		return ""
	}
	id, _, _ := getLang.Call()
	buf := make([]uint16, 85) // LOCALE_NAME_MAX_LENGTH
	n, _, _ := toName.Call(id, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func init() { systemLocale = windowsUILanguage }
