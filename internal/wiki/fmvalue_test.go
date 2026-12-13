package wiki

import (
	"strings"
	"testing"
)

// 머리말 값의 ` #`이 주석으로 잘리지 않는다 (SPEC-llmw-stable).
func TestHashInValue(t *testing.T) {
	text := "---\nid: SPEC-x\nstatus: draft             # draft | confirmed\nsummary: C# and F#\nquoted: \"PR #6 # not a comment\"   # comment\nesc: \"say \\\"hi\\\" \\\\ ok\"\n# whole-line comment: x\n---\nbody"
	m, _ := ParseFrontMatter(text)
	for k, want := range map[string]string{"status": "draft", "summary": "C# and F#", "quoted": "PR #6 # not a comment", "esc": `say "hi" \ ok`} {
		if got := m.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if m.Has("# whole-line comment") {
		t.Errorf("comment line read as a field: %#v", m)
	}
}

func TestSetFieldsQuotes(t *testing.T) {
	text := "---\nid: SPEC-x\nstatus: draft             # draft | confirmed\nsummary: old\n---\nbody"
	for _, v := range []string{"fix bug in PR #6 today", `"quoted" start`, "# leading", `back\slash #1`, "plain C#"} {
		out, err := SetFields(text, []Update{{Key: "summary", Value: v}, {Key: "status", Value: "confirmed"}})
		if err != nil {
			t.Fatal(err)
		}
		m, _ := ParseFrontMatter(out)
		if m.Get("summary") != v || m.Get("status") != "confirmed" {
			t.Fatalf("%q → summary %q status %q\n%s", v, m.Get("summary"), m.Get("status"), out)
		}
		if raw, _ := RawField(out, "summary"); raw != v {
			t.Fatalf("RawField %q, want %q", raw, v)
		}
		if !strings.Contains(out, "# draft | confirmed") {
			t.Fatalf("status comment lost:\n%s", out)
		}
		// 두 번 써도 같다 (예전엔 옛 값 뒷부분이 주석으로 남았다)
		again, _ := SetFields(out, []Update{{Key: "summary", Value: v}})
		if again != out {
			t.Fatalf("not stable:\n%s\n---\n%s", out, again)
		}
	}
	if q := QuoteValue("plain value"); q != "plain value" {
		t.Fatalf("plain value quoted: %q", q)
	}
}

// 옛 llmw가 따옴표 없이 쓴 ` #` 값: 읽을 땐 잘리고(YAML과 같음) check가 알리며, set으로 고치면 뒷부분이 남지 않는다.
func TestOldUnquotedHash(t *testing.T) {
	text := "---\nid: ADR-0001\nsummary: plain files (see PR #6)\nstatus: draft   # draft | confirmed\n---\nbody"
	if m, _ := ParseFrontMatter(text); m.Get("summary") != "plain files (see PR" {
		t.Fatalf("summary %q", m.Get("summary"))
	}
	if raw, c, _ := fieldComment(text, "summary"); raw != "plain files (see PR" || c != "#6)" {
		t.Fatalf("fieldComment %q %q", raw, c)
	}
	out, _ := SetFields(text, []Update{{Key: "summary", Value: "plain files (see PR #6)"}})
	if !strings.Contains(out, "\nsummary: \"plain files (see PR #6)\"\n") {
		t.Fatalf("set:\n%s", out)
	}
	if _, c, _ := fieldComment(out, "summary"); c != "" {
		t.Fatalf("comment left: %q", c)
	}
}
