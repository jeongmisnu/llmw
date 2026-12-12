package viewer

// 테마 저장 (ADR-0020): 사용자 설정 파일의 theme 줄만 바꾼다. 다른 줄과 위키는 건드리지 않는다.
// llmw theme 명령과 뷰어의 테마 화면이 같이 쓴다.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CheckThemeSetting은 사용자가 정하려는 theme 키와 값을 검사한다. key는 "theme" 또는 "theme." 뒤 부분.
func CheckThemeSetting(key, val string) error {
	if key == "theme" || key == "" {
		if _, ok := Presets[val]; !ok {
			return fmt.Errorf(T("unknown theme %q (presets: %s)"), val, strings.Join(PresetNames, ", "))
		}
		return nil
	}
	if key == "css" {
		if strings.TrimSpace(val) == "" || strings.ContainsAny(val, "\n\r") {
			return errors.New(T("give a file path"))
		}
		return nil
	}
	if e := checkToken(key, val); e != "" {
		return fmt.Errorf("theme.%s: %s", key, e)
	}
	return nil
}

// SaveThemeSettings는 사용자 설정 파일의 theme 줄을 바꾼다.
// set의 키는 "theme"(프리셋) 또는 "theme." 뒤 부분, 값이 ""이면 그 줄을 지운다.
// reset이면 먼저 theme 줄을 모두 지운다. 값은 미리 CheckThemeSetting으로 검사한다.
func SaveThemeSettings(file string, set map[string]string, reset bool) error {
	if file == "" {
		return errors.New(T("no user settings file (set HOME or XDG_CONFIG_HOME)"))
	}
	for k, v := range set {
		if v == "" {
			continue
		}
		if err := CheckThemeSetting(k, v); err != nil {
			return err
		}
	}
	full := map[string]string{}
	for k, v := range set {
		if k == "theme" || k == "" {
			full["theme"] = v
		} else {
			full["theme."+k] = v
		}
	}
	var lines []string
	mode := os.FileMode(0o644)
	if b, err := os.ReadFile(file); err == nil {
		lines = strings.Split(strings.TrimRight(string(b), "\n"), "\n")
		if fi, err := os.Stat(file); err == nil {
			mode = fi.Mode().Perm()
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	done := map[string]bool{}
	var out []string
	for _, l := range lines {
		k, _, ok := strings.Cut(l, ":")
		k = strings.TrimSpace(k)
		isTheme := ok && (k == "theme" || strings.HasPrefix(k, "theme."))
		if !isTheme {
			out = append(out, l)
			continue
		}
		v, mine := full[k]
		switch {
		case mine && !done[k] && v != "":
			out = append(out, k+": "+v)
			done[k] = true
		case mine || reset:
			// 지우거나, 같은 키가 두 번째로 나오면 뺀다.
		default:
			out = append(out, l)
		}
	}
	keys := make([]string, 0, len(full))
	for k := range full {
		keys = append(keys, k)
	}
	sortKeys(keys)
	for _, k := range keys {
		if !done[k] && full[k] != "" {
			out = append(out, k+": "+full[k])
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".tmp"
	text := strings.Join(out, "\n")
	if text != "" {
		text += "\n"
	}
	if err := os.WriteFile(tmp, []byte(text), mode); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// sortKeys는 "theme"을 먼저, 나머지는 이름순.
func sortKeys(k []string) {
	for i := 1; i < len(k); i++ {
		for j := i; j > 0 && less(k[j], k[j-1]); j-- {
			k[j], k[j-1] = k[j-1], k[j]
		}
	}
}

func less(a, b string) bool {
	if a == "theme" {
		return b != "theme"
	}
	if b == "theme" {
		return false
	}
	return a < b
}
