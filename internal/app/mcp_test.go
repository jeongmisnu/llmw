package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// mcpSession sends requests to an MCP server for wiki w and returns its answers by id.
func mcpSession(t *testing.T, w string, readOnly bool, reqs ...string) map[string]map[string]any {
	t.Helper()
	var out, logb bytes.Buffer
	s := &mcpServer{global: Global{Wiki: w}, readOnly: readOnly, out: &out, log: &logb}
	if err := s.serve(strings.NewReader(strings.Join(reqs, "\n") + "\n")); err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("not JSON on stdout: %q", line)
		}
		b, _ := json.Marshal(m["id"])
		got[string(b)] = m
	}
	return got
}

func mcpResultText(t *testing.T, m map[string]any) (string, bool) {
	t.Helper()
	r, ok := m["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", m)
	}
	c := r["content"].([]any)[0].(map[string]any)
	return c["text"].(string), r["isError"].(bool)
}

func TestMCPProtocol(t *testing.T) {
	w := newWiki(t)
	got := mcpSession(t, w, false,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"p","method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"no/such"}`,
		`not json`,
		`{"jsonrpc":"2.0","id":4,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`,
	)
	if len(got) != 6 { // the notification gets no answer
		t.Fatalf("answers: %d %v", len(got), got)
	}
	init := got["1"]["result"].(map[string]any)
	if init["protocolVersion"] != "2025-06-18" || init["serverInfo"].(map[string]any)["name"] != "llmw" {
		t.Errorf("initialize: %v", init)
	}
	if v := got["4"]["result"].(map[string]any)["protocolVersion"]; v != mcpVersions[0] {
		t.Errorf("unknown version answered with %v", v)
	}
	var names []string
	for _, x := range got["2"]["result"].(map[string]any)["tools"].([]any) {
		names = append(names, x.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "llmw_context,llmw_find,llmw_show,llmw_list,llmw_status,llmw_guide,llmw_note" {
		t.Errorf("tools: %v", names)
	}
	if got[`"p"`]["result"] == nil {
		t.Errorf("ping: %v", got[`"p"`])
	}
	if e := got["3"]["error"].(map[string]any); e["code"].(float64) != -32601 {
		t.Errorf("unknown method: %v", e)
	}
	if e := got["null"]["error"].(map[string]any); e["code"].(float64) != -32700 {
		t.Errorf("parse error: %v", e)
	}
}

func TestMCPTools(t *testing.T) {
	w := newWiki(t)
	if code, _, errw := run("--wiki", w, "-p", "aa", "new", "adr", "Use SQLite", "--summary", "one file"); code != ExitOK {
		t.Fatal(errw)
	}
	call := func(id int, name, args string) string {
		return `{"jsonrpc":"2.0","id":` + string(rune('0'+id)) + `,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
	}
	var out, logb bytes.Buffer
	s := &mcpServer{global: Global{Wiki: w, Project: "aa"}, out: &out, log: &logb}
	reqs := []string{
		call(1, "llmw_context", `{}`),
		call(2, "llmw_find", `{"query":"sqlite"}`),
		call(3, "llmw_show", `{"id":"ADR-0001"}`),
		call(4, "llmw_show", `{"id":"ADR-0099"}`),
		call(5, "llmw_find", `{}`),
		call(6, "llmw_note", `{"title":"Offline mode?","body":"- maybe\n- later","kind":"q"}`),
		call(7, "llmw_guide", `{"kind":"bogus"}`),
		call(8, "llmw_note", `{"title":"x","body":"-"}`),
	}
	if err := s.serve(strings.NewReader(strings.Join(reqs, "\n"))); err != nil {
		t.Fatal(err)
	}
	ans := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		json.Unmarshal([]byte(line), &m)
		b, _ := json.Marshal(m["id"])
		ans[string(b)] = m
	}
	for id, want := range map[string]struct {
		has   string
		isErr bool
	}{
		"1": {"llmw context", false},
		"2": {"ADR-0001", false},
		"3": {"Use SQLite", false},
		"4": {"ADR-0099", true},
		"5": {"query", true},
		"6": {"Q-0001", false},
		"7": {"kind", true},
		"8": {"ADR-0002", false},
	} {
		text, isErr := mcpResultText(t, ans[id])
		if isErr != want.isErr || !strings.Contains(text, want.has) {
			t.Errorf("call %s: isError=%v %q", id, isErr, text)
		}
		if strings.Contains(text, "\x1b[") {
			t.Errorf("call %s: colors in %q", id, text)
		}
	}
	if code, out, _ := run("--wiki", w, "-p", "aa", "show", "Q-0001", "--full"); code != ExitOK || !strings.Contains(out, "- later") {
		t.Errorf("note body: %d %q", code, out)
	}
	if text, _ := mcpResultText(t, ans["6"]); !strings.Contains(text, "llmw save") {
		t.Errorf("note does not mention saving: %q", text)
	}
}

func TestMCPReadOnly(t *testing.T) {
	w := newWiki(t)
	got := mcpSession(t, w, true,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"llmw_note","arguments":{"title":"x"}}}`,
	)
	for _, x := range got["1"]["result"].(map[string]any)["tools"].([]any) {
		if x.(map[string]any)["name"] == "llmw_note" {
			t.Error("read-only lists llmw_note")
		}
	}
	if got["2"]["error"] == nil {
		t.Errorf("read-only ran llmw_note: %v", got["2"])
	}
}
