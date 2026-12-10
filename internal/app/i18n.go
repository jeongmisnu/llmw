package app

import "github.com/jeongmisnu/llmw/internal/i18n"

// T translates a user-facing English message (see internal/i18n and TRANSLATING.md).
func T(msg string) string { return i18n.T(msg) }

// C translates a wiki text (written into the wiki or read by the AI) into the wiki's language.
func C(msg string) string { return i18n.C(msg) }
