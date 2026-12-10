package i18n

import (
	"testing"
)

func TestLocalesParse(t *testing.T) {
	if err := LoadError(); err != nil {
		t.Fatal(err)
	}
	if !Supported("ko") {
		t.Fatal("ko locale missing")
	}
}
