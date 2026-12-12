package app

// mcp: a Model Context Protocol server on standard input/output (SPEC-llmw-mcp).
// Apps that run a local model but have no shell (LM Studio, Goose, Continue) and agent tools
// that register MCP servers (OpenCode, Codex) can read the wiki through it.
// Each tool runs the llmw command of the same name and returns its output as text.
// Finished-document changes, set, save and move are not offered: they need the user's own words.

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
	register(command{name: "mcp", usage: "mcp [--read-only] [--wiki path] [-p key]",
		summary: "MCP server on stdin/stdout, so local-model apps can read the wiki (and write drafts)", v1: true, run: cmdMCP})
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
}

func cmdMCP(e *Env) int {
	fs := newFlags(e, "mcp")
	readOnly := fs.Bool("read-only", false, "offer only the reading tools (no llmw_note)")
	if args, err := parse(fs, e.Args); err != nil || len(args) > 0 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("mcp").usage))
		return ExitUsage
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
			"instructions":    "This is the user's planning wiki. Call llmw_context once at the start, then llmw_find and llmw_show to read more. Record new plans and decisions with llmw_note; only the user confirms them.",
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
	code := Run(full, &out, &errb)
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
	if t.write && code == ExitOK {
		text += "\nThe draft is in the wiki but not saved. Tell the user to look at it and run llmw save."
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
