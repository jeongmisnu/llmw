package locate

import "github.com/jeongmisnu/llmw/internal/i18n"

// T translates a user-facing English message (see internal/i18n and TRANSLATING.md).
func T(msg string) string { return i18n.T(msg) }
