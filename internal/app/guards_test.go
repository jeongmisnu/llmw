package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeongmisnu/llmw/internal/locate"
)

// find writes every ID as the current scope reads it: a common document found from a project
// is common:ID, so llmw show with that ID opens the same document.
func TestFindRefsFromProjectScope(t *testing.T) {
	w := newWiki(t)
	run("--wiki", w, "new", "adr", "Shared pantry list", "--summary", "apples and pears")
	run("--wiki", w, "-p", "aa", "new", "adr", "Fruit bowl", "--summary", "apples on the table")
	_, out, _ := run("--wiki", w, "-p", "aa", "find", "--meta", "apples")
	if !strings.Contains(out, "common:ADR-0001 [") || !strings.HasPrefix(out, "ADR-0001 [") && !strings.Contains(out, "\nADR-0001 [") {
		t.Fatalf("refs from aa: %q", out)
	}
	if strings.Contains(out, "aa:ADR-0001") {
		t.Fatalf("own scope written with a key: %q", out)
	}
	_, out, _ = run("--wiki", w, "find", "--meta", "apples")
	if !strings.Contains(out, "aa:ADR-0001 [") {
		t.Fatalf("refs from common: %q", out)
	}
}

// link --wiki records the wiki as the default only when llmw would find no other wiki;
// otherwise the user setting stays as it was (it would switch every other folder too).
func TestLinkWikiFlagKeepsOtherDefault(t *testing.T) {
	for _, tc := range []struct {
		name     string
		homeWiki bool
	}{{"no other wiki", false}, {"home wiki exists", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWiki(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("XDG_CONFIG_HOME", "")
			t.Setenv(locate.EnvRoot, "")
			if tc.homeWiki {
				if code, _, errw := run("init", "--wiki", filepath.Join(home, "llm-wiki")); code != ExitOK && code != ExitFail {
					t.Fatalf("init home wiki: %s", errw)
				}
			}
			repo := filepath.Join(t.TempDir(), "app")
			os.MkdirAll(repo, 0o755)
			exec.Command("git", "-C", repo, "init", "-q").Run()
			oldwd, _ := os.Getwd()
			os.Chdir(repo)
			defer os.Chdir(oldwd)
			code, out, errw := run("--wiki", w, "link", "aa", "--agents", "claude")
			if code != ExitOK {
				t.Fatalf("link: %d %s %s", code, out, errw)
			}
			cfg := filepath.Join(home, ".config", "llmw", "config")
			_, err := os.Stat(cfg)
			if tc.homeWiki {
				if err == nil {
					t.Fatalf("user config written although ~/llm-wiki exists")
				}
				if !strings.Contains(out+errw, "--path") {
					t.Fatalf("no note about --path: %q %q", out, errw)
				}
			} else if err != nil {
				t.Fatalf("user config not written: %v (%q)", err, out+errw)
			}
		})
	}
}

// The viewer answers only to localhost names, so a page that points its own domain at
// 127.0.0.1 (DNS rebinding) cannot read it.
func TestServeLocalHostOnly(t *testing.T) {
	h := localHostOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	for host, want := range map[string]int{
		"127.0.0.1:8070": 200, "localhost:8070": 200, "[::1]:8070": 200, "LOCALHOST": 200,
		"app.localhost:8070": 200, "127.0.0.2:8070": 200,
		"example.com:8070": 403, "example.com": 403, "192.168.0.10:8070": 403, "": 403,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		req.Host = host
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Host %q: %d, want %d", host, rec.Code, want)
		}
	}
}

// Through MCP the model cannot change settings outside the wiki or pick another wiki.
func TestMCPRunRefusesUserCommands(t *testing.T) {
	w := newWiki(t)
	var out, logb bytes.Buffer
	s := &mcpServer{global: Global{Wiki: w, Project: "aa"}, out: &out, log: &logb}
	call := func(args []string) (string, bool) {
		t.Helper()
		out.Reset()
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
			"params": map[string]any{"name": "llmw_run", "arguments": map[string]any{"args": args}}})
		if err := s.serve(bytes.NewReader(b)); err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(out.Bytes(), &m); err != nil {
			t.Fatalf("%q", out.String())
		}
		return mcpResultText(t, m)
	}
	other := t.TempDir()
	for _, args := range [][]string{
		{"init"}, {"init", "--wiki", other}, {"link", "aa", "--agents", "claude"}, {"unlink"},
		{"upgrade"}, {"theme", "paper"}, {"-p", "aa", "unlink"}, {"llmw", "link", "aa"},
		{"--wiki", other, "project", "add", "zz", "Z"}, {"project", "add", "zz", "Z", "--wiki=" + other},
	} {
		if text, isErr := call(args); !isErr {
			t.Errorf("%v ran: %q", args, text)
		}
	}
	if _, err := os.Stat(filepath.Join(other, ".llmw")); err == nil {
		t.Fatal("a wiki was made in another folder")
	}
	// "--" ends the options: a value that looks like --wiki is only text.
	if text, isErr := call([]string{"note", "--", "--wiki is a word here"}); isErr {
		t.Errorf("note with -- : %q", text)
	}
	if text, isErr := call([]string{"-p", "aa", "log"}); isErr {
		t.Errorf("-p then log: %q", text)
	}
	s.readOnly = true
	if text, isErr := call([]string{"-p", "aa", "find", "x"}); isErr {
		t.Errorf("read-only -p find: %q", text)
	}
	if text, isErr := call([]string{"-p", "aa", "note", "x"}); !isErr {
		t.Errorf("read-only -p note ran: %q", text)
	}
}
