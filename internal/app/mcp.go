package app

// mcp: a Model Context Protocol server on standard input/output (SPEC-llmw-mcp).
// Apps that run a local model but have no shell (LM Studio, Goose, Continue) and agent tools
// that register MCP servers (OpenCode, Codex) can read the wiki through it.
// Each tool runs the llmw command of the same name and returns its output as text.
// Every command is offered (llmw_run), with the same guards as in a terminal: changes to finished
// documents still need the user's own words in --approved. The rule "do not edit wiki files by hand"
// is about files; the model works through llmw like an AI tool with a shell (SPEC-llmw-mcp).

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func init() {
	register(command{name: "mcp", usage: "mcp [--read-only] [--repo folder] [--wiki path] [-p key]",
		summary: "MCP server on stdin/stdout, so local-model apps can use the wiki", v1: true, run: cmdMCP})
}

// mcpVersions are the MCP protocol versions this server speaks, newest first.
var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	write       bool
	args        func(a map[string]any) ([]string, error)
}

func mcpSchema(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func mcpStr(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
func mcpBool(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func mcpEnum(desc string, vals ...string) map[string]any {
	return map[string]any{"type": "string", "description": desc, "enum": vals}
}

// argString reads a string argument. A missing optional one is "".
func argString(a map[string]any, key string, required bool) (string, error) {
	v, ok := a[key]
	if !ok || v == nil {
		if required {
			return "", fmt.Errorf("missing argument %q", key)
		}
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("argument %q must be a string", key)
	}
	s = strings.TrimSpace(s)
	if required && s == "" {
		return "", fmt.Errorf("argument %q is empty", key)
	}
	return s, nil
}

func argBool(a map[string]any, key string) bool {
	b, _ := a[key].(bool)
	return b
}

func argOneOf(a map[string]any, key string, vals ...string) (string, error) {
	s, err := argString(a, key, false)
	if err != nil || s == "" {
		return s, err
	}
	for _, v := range vals {
		if s == v {
			return s, nil
		}
	}
	return "", fmt.Errorf("argument %q must be one of %s", key, strings.Join(vals, ", "))
}

// argStrings reads an array of strings. A missing one is nil.
func argStrings(a map[string]any, key string) ([]string, error) {
	v, ok := a[key]
	if !ok || v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("argument %q must be an array of strings", key)
	}
	out := make([]string, 0, len(list))
	for _, x := range list {
		s, ok := x.(string)
		if !ok {
			return nil, fmt.Errorf("argument %q must be an array of strings", key)
		}
		out = append(out, s)
	}
	return out, nil
}

// withApproval adds --approved and --note when given.
func withApproval(out []string, a map[string]any) ([]string, error) {
	for _, k := range []string{"approved", "note"} {
		v, err := argString(a, k, false)
		if err != nil {
			return nil, err
		}
		if v != "" {
			out = append(out, "--"+k, v)
		}
	}
	return out, nil
}

// mcpNotOffered are commands that cannot work inside an MCP call: they keep running, take over
// the terminal, or would start a second server.
var mcpNotOffered = map[string]bool{"mcp": true, "serve": true}

// mcpUserOnly are commands the user runs: they write outside the wiki (the code repository's
// AI tool settings, hooks and instructions, or the user's own settings file), where no
// --approved guard applies.
var mcpUserOnly = map[string]bool{"init": true, "link": true, "unlink": true, "upgrade": true, "theme": true}

// mcpCommand finds the command word in llmw_run's args, past the global options, and says
// whether the args pick another wiki with --wiki. Words after "--" are values.
func mcpCommand(args []string) (cmd string, otherWiki bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		name, _, hasValue := strings.Cut(a, "=")
		switch name {
		case "--wiki", "-wiki":
			otherWiki = true
			if !hasValue {
				i++
			}
			continue
		case "-p", "--project", "-project", "--lang", "-lang":
			if !hasValue {
				i++
			}
			continue
		case "--no-color", "-no-color":
			continue
		}
		if cmd == "" {
			cmd = a
		}
	}
	return cmd, otherWiki
}

// mcpReadCommands are what llmw_run may run with --read-only.
var mcpReadCommands = map[string]bool{"where": true, "ls": true, "find": true, "show": true, "path": true,
	"log": true, "context": true, "status": true, "guide": true, "skill": true, "memory": true, "check": true,
	"diff": true, "help": true, "--help": true, "-h": true, "--version": true, "-v": true, "version": true}

var mcpTools = []mcpTool{
	{Name: "llmw_context", Description: "Start here, once per session. Returns the project's wiki summary: confirmed decisions, work in progress, open questions.",
		InputSchema: mcpSchema(map[string]any{}),
		args:        func(map[string]any) ([]string, error) { return []string{"context"}, nil }},
	{Name: "llmw_find", Description: "Search the wiki by ID, title and summary. Then read a hit with llmw_show.",
		InputSchema: mcpSchema(map[string]any{"query": mcpStr("words to look for")}, "query"),
		args: func(a map[string]any) ([]string, error) {
			q, err := argString(a, "query", true)
			// find takes its query as is (no "--"), so a leading dash would read as an option
			q = strings.TrimLeft(q, "-")
			if err == nil && strings.TrimSpace(q) == "" {
				err = fmt.Errorf("argument %q is empty", "query")
			}
			return []string{"find", q}, err
		}},
	{Name: "llmw_show", Description: "Read one wiki document by ID (such as ADR-0003 or SPEC-login): front matter and TL;DR. Set full only when you need every section.",
		InputSchema: mcpSchema(map[string]any{"id": mcpStr("document ID"), "full": mcpBool("all sections, not just the TL;DR")}, "id"),
		args: func(a map[string]any) ([]string, error) {
			id, err := argString(a, "id", true)
			out := []string{"show"}
			if argBool(a, "full") {
				out = append(out, "--full")
			}
			return append(out, "--", id), err
		}},
	{Name: "llmw_list", Description: "List the documents of the project (its INDEX). Set all to include finished and replaced ones.",
		InputSchema: mcpSchema(map[string]any{"all": mcpBool("include archived and superseded documents")}),
		args: func(a map[string]any) ([]string, error) {
			if argBool(a, "all") {
				return []string{"ls", "--all"}, nil
			}
			return []string{"ls"}, nil
		}},
	{Name: "llmw_status", Description: "What needs attention in the wiki: drafts, open questions, documents to review.",
		InputSchema: mcpSchema(map[string]any{}),
		args:        func(map[string]any) ([]string, error) { return []string{"status"}, nil }},
	{Name: "llmw_guide", Description: "How to read and write this wiki. With kind, the sections a document of that kind needs.",
		InputSchema: mcpSchema(map[string]any{"kind": mcpEnum("document kind or rules", "adr", "q", "spec", "plan", "log", "rules")}),
		args: func(a map[string]any) ([]string, error) {
			k, err := argOneOf(a, "kind", "adr", "q", "spec", "plan", "log", "rules")
			if k == "" {
				return []string{"guide"}, err
			}
			return []string{"guide", k}, err
		}},
	{Name: "llmw_note", write: true,
		Description: "Record a draft in the wiki instead of keeping it in your memory: a decision (default), an open question (kind q) or a session note (kind log). It stays a draft until the user confirms it.",
		InputSchema: mcpSchema(map[string]any{
			"title": mcpStr("one line"),
			"body":  mcpStr("details (optional)"),
			"kind":  mcpEnum("adr (decision, default), q (question) or log (session note)", "adr", "q", "log"),
		}, "title"),
		args: func(a map[string]any) ([]string, error) {
			title, err := argString(a, "title", true)
			if err != nil {
				return nil, err
			}
			body, err := argString(a, "body", false)
			if err != nil {
				return nil, err
			}
			kind, err := argOneOf(a, "kind", "adr", "q", "log")
			if err != nil {
				return nil, err
			}
			out := []string{"note"}
			if kind == "q" || kind == "log" {
				out = append(out, "--"+kind)
			}
			out = append(out, "--", strings.ReplaceAll(title, "\n", " "))
			if body != "" && body != "-" { // "-" would make note read standard input, which is the MCP stream
				out = append(out, body)
			}
			return out, nil
		}},
	{Name: "llmw_new", write: true,
		Description: "Create a document. kind adr, q or log is numbered automatically; spec and plan need a short name. Call llmw_guide with the kind first for the sections the body needs.",
		InputSchema: mcpSchema(map[string]any{
			"kind":    mcpEnum("document kind", "adr", "q", "log", "spec", "plan"),
			"name":    mcpStr("short name, for spec and plan only (such as login)"),
			"title":   mcpStr("one line"),
			"summary": mcpStr("the INDEX line"),
			"body":    mcpStr("the body in Markdown, with the sections from llmw_guide"),
			"meta":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "front matter key=value, such as related=ADR-0001,SPEC-login"},
		}, "kind", "title", "summary"),
		args: func(a map[string]any) ([]string, error) {
			kind, err := argOneOf(a, "kind", "adr", "q", "log", "spec", "plan")
			if err == nil && kind == "" {
				err = fmt.Errorf("missing argument %q", "kind")
			}
			if err != nil {
				return nil, err
			}
			out := []string{"new", kind}
			if kind == "spec" || kind == "plan" {
				name, err := argString(a, "name", true)
				if err != nil {
					return nil, err
				}
				out = append(out, name)
			}
			title, err := argString(a, "title", true)
			if err != nil {
				return nil, err
			}
			summary, err := argString(a, "summary", true)
			if err != nil {
				return nil, err
			}
			body, err := argString(a, "body", false)
			if err != nil {
				return nil, err
			}
			meta, err := argStrings(a, "meta")
			if err != nil {
				return nil, err
			}
			out = append(out, "--summary", summary)
			if body != "" && body != "-" {
				out = append(out, "--body", body)
			}
			for _, m := range meta {
				out = append(out, "--meta", m)
			}
			return append(out, "--", title), nil
		}},
	{Name: "llmw_set", write: true,
		Description: "Change a document's status or front matter, such as status confirmed or related+=ADR-0002. A finished document (confirmed, done, answered, superseded) changes only after the user allows it in their own terminal (llmw allow <ID>); pass their words in approved. Never write approved yourself.",
		InputSchema: mcpSchema(map[string]any{
			"id":       mcpStr("document ID"),
			"changes":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "a status (such as confirmed) and/or key=value or key+=value"},
			"approved": mcpStr("the user's own words that approve this change, quoted exactly"),
			"note":     mcpStr("one-line reason, kept in history"),
		}, "id", "changes"),
		args: func(a map[string]any) ([]string, error) {
			id, err := argString(a, "id", true)
			if err != nil {
				return nil, err
			}
			ch, err := argStrings(a, "changes")
			if err == nil && len(ch) == 0 {
				err = fmt.Errorf("argument %q is empty", "changes")
			}
			if err != nil {
				return nil, err
			}
			out, err := withApproval([]string{"set"}, a)
			return append(append(out, "--", id), ch...), err
		}},
	{Name: "llmw_fix", write: true,
		Description: "Replace text in a document's body. old must appear exactly once. In a finished document, anything bigger than a tiny wording fix needs the user's permission (they run llmw allow <ID> in their own terminal); pass their words in approved. Tell the user about every change.",
		InputSchema: mcpSchema(map[string]any{
			"id":       mcpStr("document ID"),
			"old":      mcpStr("the exact text to replace"),
			"new":      mcpStr("the new text"),
			"note":     mcpStr("one-line reason (required)"),
			"approved": mcpStr("the user's own words that approve this change, quoted exactly"),
		}, "id", "old", "new", "note"),
		args: func(a map[string]any) ([]string, error) {
			id, err := argString(a, "id", true)
			if err != nil {
				return nil, err
			}
			oldText, ok1 := a["old"].(string)
			newText, ok2 := a["new"].(string)
			if !ok1 || !ok2 || oldText == "" {
				return nil, fmt.Errorf("old and new must be strings, old not empty")
			}
			if _, err := argString(a, "note", true); err != nil {
				return nil, err
			}
			out, err := withApproval([]string{"fix"}, a)
			return append(out, "--", id, oldText, newText), err
		}},
	{Name: "llmw_save", write: true,
		Description: "Save the wiki: check, rebuild the INDEX and record the changed documents. Stops on errors such as broken links. Nothing is sent anywhere.",
		InputSchema: mcpSchema(map[string]any{
			"message":  mcpStr("what this save is about (optional)"),
			"approved": mcpStr("the user's own words, only when a saved image is changed or deleted"),
		}),
		args: func(a map[string]any) ([]string, error) {
			out := []string{"save"}
			m, err := argString(a, "message", false)
			if err != nil {
				return nil, err
			}
			if m != "" {
				out = append(out, "-m", m)
			}
			ap, err := argString(a, "approved", false)
			if ap != "" {
				out = append(out, "--approved", ap)
			}
			return out, err
		}},
	{Name: "llmw_run", // with --read-only it runs only mcpReadCommands
		Description: "Run any other llmw command, as in a terminal: args are the words after llmw, such as [\"supersede\", \"ADR-0003\", \"ADR-0007\", \"--approved\", \"<user's words>\"] or [\"log\", \"ADR-0003\"]. [\"help\"] lists the commands. Finished documents need the user's own words in --approved, as everywhere.",
		InputSchema: mcpSchema(map[string]any{
			"args": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "the command and its arguments"},
		}, "args"),
		args: func(a map[string]any) ([]string, error) {
			args, err := argStrings(a, "args")
			if err == nil && len(args) == 0 {
				err = fmt.Errorf("argument %q is empty", "args")
			}
			if err != nil {
				return nil, err
			}
			if args[0] == "llmw" {
				args = args[1:]
			}
			cmd, otherWiki := mcpCommand(args)
			if len(args) == 0 || mcpNotOffered[cmd] {
				return nil, fmt.Errorf("not available through MCP: llmw %s", strings.Join(args, " "))
			}
			if mcpUserOnly[cmd] {
				return nil, fmt.Errorf("not available through MCP: llmw %s changes settings outside the wiki (code repository, AI tools or user settings). Ask the user to run it in a terminal", cmd)
			}
			if otherWiki {
				return nil, fmt.Errorf("not available through MCP: --wiki. This server serves one wiki; the user starts another server for another wiki")
			}
			return args, nil
		}},
}

func cmdMCP(e *Env) int {
	fs := newFlags(e, "mcp")
	readOnly := fs.Bool("read-only", false, "offer only the reading tools")
	repo := fs.String("repo", "", "start in this folder, as if the app had started the server there")
	if args, err := parse(fs, e.Args); err != nil || len(args) > 0 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("mcp").usage))
		return ExitUsage
	}
	// Cursor and VS Code do not say which folder they start a server in. llmw init writes
	// --repo ${workspaceFolder} for them, so the server finds the folder's .llmw-link (SPEC-first-run).
	// An app that leaves the variable as it is gets a note on standard error, and the server goes on.
	if *repo != "" {
		if err := os.Chdir(*repo); err != nil {
			fmt.Fprintln(e.Err, "llmw mcp: --repo:", err)
		}
	}
	s := &mcpServer{global: e.Global, readOnly: *readOnly, out: e.Out, log: e.Err}
	if err := s.serve(mcpStdin); err != nil {
		return e.fail(err)
	}
	return ExitOK
}

// mcpStdin is where the server reads requests (a variable for tests).
var mcpStdin io.Reader = os.Stdin

type mcpServer struct {
	global   Global
	readOnly bool
	out      io.Writer
	log      io.Writer
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// serve reads one JSON-RPC message per line until the input ends.
func (s *mcpServer) serve(in io.Reader) error {
	r := bufio.NewReader(in)
	for {
		line, err := r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			s.handle(line)
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (s *mcpServer) handle(line []byte) {
	var req rpcRequest
	if err := json.Unmarshal(line, &req); err != nil {
		s.reply(json.RawMessage("null"), nil, &rpcError{-32700, "parse error"})
		return
	}
	notification := len(req.ID) == 0
	if req.JSONRPC != "2.0" || req.Method == "" {
		if !notification {
			s.reply(req.ID, nil, &rpcError{-32600, "invalid request"})
		}
		return
	}
	result, rerr := s.dispatch(req.Method, req.Params)
	if notification {
		return // notifications/initialized and the like get no answer
	}
	s.reply(req.ID, result, rerr)
}

func (s *mcpServer) dispatch(method string, params json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(params, &p)
		v := mcpVersions[0]
		for _, known := range mcpVersions {
			if p.ProtocolVersion == known {
				v = known
			}
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "llmw", "version": versionString()},
			"instructions":    "This is the user's planning wiki. Call llmw_context once at the start, then llmw_find and llmw_show to read more. Call llmw_guide before writing. Record plans and decisions in the wiki, not in your memory. Only the user confirms decisions: approved must be the user's own words.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		tools := []mcpTool{}
		for _, t := range mcpTools {
			if !(t.write && s.readOnly) {
				tools = append(tools, t)
			}
		}
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &rpcError{-32602, "invalid params"}
		}
		for _, t := range mcpTools {
			if t.Name == p.Name && !(t.write && s.readOnly) {
				return s.call(t, p.Arguments), nil
			}
		}
		return nil, &rpcError{-32602, "unknown tool: " + p.Name}
	}
	if strings.HasPrefix(method, "notifications/") {
		return nil, nil
	}
	return nil, &rpcError{-32601, "method not found: " + method}
}

// call runs the tool's llmw command in this process and returns its output as MCP content.
func (s *mcpServer) call(t mcpTool, a map[string]any) map[string]any {
	if a == nil {
		a = map[string]any{}
	}
	args, err := t.args(a)
	if err != nil {
		return mcpText(err.Error(), true)
	}
	if s.readOnly && t.Name == "llmw_run" {
		if cmd, _ := mcpCommand(args); !mcpReadCommands[cmd] {
			if cmd == "" {
				cmd = args[0]
			}
			return mcpText("read-only: llmw "+cmd+" is not available (the server was started with --read-only)", true)
		}
	}
	var full []string
	if s.global.Wiki != "" {
		full = append(full, "--wiki", s.global.Wiki)
	}
	if s.global.Project != "" {
		full = append(full, "-p", s.global.Project)
	}
	full = append(full, "--no-color")
	full = append(full, args...)
	var out, errb bytes.Buffer
	code := runNoStdin(full, &out, &errb)
	text := strings.TrimRight(out.String(), "\n")
	if e := strings.TrimSpace(errb.String()); e != "" {
		if text != "" {
			text += "\n"
		}
		text += e
	}
	if text == "" {
		text = "(no output)"
	}
	if t.Name == "llmw_note" && code == ExitOK {
		text += "\nIt stays a draft until the user confirms it. Save with llmw_save."
	}
	return mcpText(text, code != ExitOK)
}

func mcpText(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
}

func (s *mcpServer) reply(id json.RawMessage, result any, rerr *rpcError) {
	msg := map[string]any{"jsonrpc": "2.0", "id": id}
	if rerr != nil {
		msg["error"] = rerr
	} else {
		msg["result"] = result
	}
	b, err := json.Marshal(msg)
	if err != nil {
		fmt.Fprintln(s.log, "llmw mcp:", err)
		return
	}
	s.out.Write(append(b, '\n'))
}

// runNoStdin runs an llmw command with standard input closed off: the MCP messages arrive on
// standard input, and a command that reads it (a body of "-", a question from init) must not eat them.
func runNoStdin(args []string, out, errw io.Writer) int {
	null, err := os.Open(os.DevNull)
	if err != nil {
		return Run(args, out, errw)
	}
	defer null.Close()
	oldStdin, oldPkg := os.Stdin, stdin
	os.Stdin, stdin = null, null
	defer func() { os.Stdin, stdin = oldStdin, oldPkg }()
	return Run(args, out, errw)
}
