# AI tools: local LLMs, MCP, skills and memory

**English** | [한국어](ai-tools.ko.md)

## Using a local LLM

llmw never calls an AI and sends nothing anywhere. The wiki is read by whichever AI tool you run in the repository. If that tool runs on a local model (Ollama, LM Studio, vLLM or any OpenAI-compatible server on your own machine or network), your plans never leave it.

### Codex with a local model

Codex can run on a local model, and `llmw link --agents gpt` already sets up Codex (`AGENTS.md` and the hooks in `.codex/hooks.json`). So this works today:

```sh
llmw link myapp --agents gpt   # or pick Codex in llmw init
ollama pull gpt-oss:20b
codex --oss -m gpt-oss:20b     # Codex on Ollama
```

For LM Studio, vLLM or another OpenAI-compatible server, add it as a model provider in `~/.codex/config.toml` (see the Codex and Ollama documentation). Trust the hooks in `/hooks` as usual. The session start hook then hands the wiki summary to the local model, exactly as with a hosted one.

### Tips for smaller models

- Give the model a context window of at least 32k tokens (Codex asks for 64k). Ollama's default is much smaller.
- The model has to follow `AGENTS.md` and call shell commands on its own. Models made for tool use and coding do this best. Check with "What has been decided for this project?" in a new session.
- The start summary is kept to about 1,500 tokens, so it costs a small model little.

### Apps without a shell: `llmw mcp`

Chat apps such as LM Studio, Goose or Continue cannot run `llmw` in a shell, but they can use MCP servers. `llmw mcp` is one: the app starts it and the model calls its tools, which cover every llmw command.

| Tool | Runs |
| --- | --- |
| `llmw_context` | `llmw context`: the summary to read first |
| `llmw_find`, `llmw_show`, `llmw_list` | `llmw find`, `llmw show [--full]`, `llmw ls` |
| `llmw_status`, `llmw_guide` | `llmw status`, `llmw guide [kind]` |
| `llmw_note`, `llmw_new` | `llmw note` (a quick draft), `llmw new` |
| `llmw_set`, `llmw_fix`, `llmw_save` | `llmw set`, `llmw fix`, `llmw save` |
| `llmw_run` | any other command: `supersede`, `answer`, `move`, `log`, `history`... |

So a model in a chat app works with the wiki exactly like an AI tool with a shell, and the same guards hold: a finished document changes only with your own words in `approved` (`--approved`). Only `serve` and `mcp` itself are not available. `llmw mcp --read-only` offers reading only.

Apps usually start MCP servers outside your repository, so give the wiki and the project. LM Studio (`mcp.json`), and most apps that use the same format:

```json
{
  "mcpServers": {
    "llmw": { "command": "llmw", "args": ["mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"] }
  }
}
```

OpenCode (`opencode.json`):

```json
{
  "mcp": {
    "llmw": { "type": "local", "command": ["llmw", "mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"] }
  }
}
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.llmw]
command = "llmw"
args = ["mcp", "--wiki", "/path/to/llm-wiki", "-p", "myapp"]
```

If `llmw` is not on the app's `PATH`, write its full path as the command. Ask "What has been decided for this project?" to check: the model should call `llmw_context`.

---

## The llmw skill and plugin

Most AI coding tools now read the same skill format ([Agent Skills](https://agentskills.io), a folder with a `SKILL.md`). A skill costs about a hundred tokens until the task needs it; then the tool loads the whole text. llmw ships its guide (`llmw guide`) as such a skill, named `llmw`.

**In the repository.** `llmw init` and `llmw link` write the skill where the tools you chose look for it:

| File | Read by |
| --- | --- |
| `.claude/skills/llmw/SKILL.md` | Claude Code |
| `.agents/skills/llmw/SKILL.md` | Codex, Cursor, Grok Build, Antigravity CLI (which replaced Gemini CLI) |
| `.github/skills/llmw/SKILL.md` | VS Code with Copilot |

Commit them with the rest. Like the `AGENTS.md` block, llmw rewrites a skill file only while it is exactly a version llmw wrote: `llmw upgrade` updates it (and writes it in repositories linked before llmw had skills), and leaves a file someone changed as it is. `llmw unlink` removes it. To put the skill somewhere else, such as your home folder, print it with `llmw guide --skill`.

**As a plugin.** This repository is also a plugin marketplace. The `llmw` plugin bundles the skill, the [`llmw mcp`](#apps-without-a-shell-llmw-mcp) server and the [hooks](hooks.md#hooks), so a tool gets all three in one install. It does not include the `llmw` program: [install llmw](install.md#install) first, so that `llmw` is on your `PATH`.

```sh
# Claude Code
claude plugin marketplace add jeongmisnu/llmw
claude plugin install llmw@llmw

# Codex
codex plugin marketplace add jeongmisnu/llmw
```

The plugin finds the wiki and the project the same way llmw does (`.llmw-link`, then your default wiki). In a repository that already has llmw's own hooks from `llmw link`, the plugin's hooks stay quiet so nothing is said twice. The Codex plugin carries the skill and the MCP server; Codex hooks come from `llmw link`.

Chat apps in a browser (claude.ai, ChatGPT) cannot reach a wiki on your computer, so the plugin does not cover them yet.

---

## Keeping plans out of AI memory

AI tools keep their own memory: `CLAUDE.md`, `GEMINI.md`, `AGENTS.md`, Claude Code's memory folder. Left alone, an AI writes plans and decisions there out of habit, where other AI tools and later sessions never see them, and the wiki slowly goes unused. llmw keeps them apart without you having to point it out:

1. **A boundary rule.** The `llmw` block in `AGENTS.md` and `llmw guide` tell the AI: plans, decisions, questions and to-dos go in the wiki; memory keeps only how to work (build, commands, code rules) and wiki IDs.
2. **A memory reminder hook.** When an AI tool is about to write a memory file, the hook adds one line to its context: if this is a plan, write it in the wiki instead. It never blocks the write, since build commands and code rules belong in memory. `llmw memory` lists the files it watches.

   | AI | Hook | When |
   | --- | --- | --- |
   | Claude Code | `PreToolUse` on `Write`, `Edit`, `MultiEdit` | before the write |
   | Codex (GPT) | `PreToolUse` on `apply_patch`, `Bash` (only commands that write a `.md` file) | before the write |
   | Gemini CLI | `AfterTool` on `write_file`, `replace` | right after the write |
3. **`llmw note`, as easy as writing memory.** `llmw note "Use SQLite for local storage" "One file, no server."` makes a draft decision; `--q` makes a question. The other template sections stay for later.

Limits: installing llmw adds no hooks; they go into a repository when you run `llmw link` or `llmw init` (in repositories linked with an older llmw, run `llmw upgrade`). Hooks only see files written by AI tools on your computer, so memory kept in the cloud (claude.ai project memory, ChatGPT memory) is out of reach; there only the rule in `AGENTS.md` helps.
