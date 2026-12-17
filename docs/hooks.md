# Hooks

**English** | [한국어](hooks.ko.md)

Hooks are small commands that an AI tool runs by itself at certain moments. llmw uses them so that you never have to say "read the wiki first" or "use the skill for this document". The llmw hooks only add text to what the AI reads. They never block the AI, never stop a tool, and never change files.

### What llmw installs

| Hook | When it runs | What it does |
| --- | --- | --- |
| Session start | when a session starts or resumes | runs `llmw context` and hands its summary (confirmed decisions, work in progress, open questions) to the AI |
| Skill reminder | right before the AI reads or edits a file (Gemini CLI: right after) | if the file is a wiki document with a [registered skill](documents.md#skills-per-document), tells the AI to load that skill. Once per document per session |
| Memory reminder | right before the AI writes an AI memory file such as `CLAUDE.md` or `GEMINI.md` (Gemini CLI: right after) | reminds the AI that plans and decisions go in the wiki, not in memory. See [Keeping plans out of AI memory](ai-tools.md#keeping-plans-out-of-ai-memory) |

`llmw link` and `llmw init` write these hooks into the code repository, for the AI tools you pick. A new wiki made with `llmw init --wiki` gets them too, so sessions opened in the wiki folder itself also start with the wiki summary. For a wiki made earlier, run `llmw init --hooks` inside the wiki.

| AI tool | Hook file | Session start | Skill and memory reminders | Before the first run |
| --- | --- | --- | --- | --- |
| Claude Code | `.claude/settings.json` | `SessionStart` | `PreToolUse` on `Read`, `Edit`, `MultiEdit`, `Write`, `Bash` (memory: `Write`, `Edit`, `MultiEdit`) | nothing to do |
| Codex | `.codex/hooks.json` | `SessionStart` | `PreToolUse` on `Bash`, `apply_patch` (memory too) | **trust the project, then review and trust the hooks with `/hooks`**. Until then Codex skips them |
| Gemini CLI | `.gemini/settings.json` | `SessionStart` (as `llmw-context`, JSON output) | `AfterTool` on `read_file`, `read_many_files`, `write_file`, `replace`, `run_shell_command` (as `llmw-skill`; memory: `write_file`, `replace`) | Gemini warns before it runs a new or changed project hook. Allow it |

Each hook may take at most 10 seconds. Anything else in those files, including your own hooks, is kept: llmw only adds or replaces its own entries (the ones whose command contains `context --hook`, `skill --hook` or `memory --hook`).

### The hook has to find llmw

The hook files contain no path to llmw, so the same files work on every computer. Each hook looks for llmw in this order and runs the first one it finds:

| Where the hook runs | Looks for |
| --- | --- |
| macOS, Linux, and Claude Code on Windows with Git Bash | `llmw` on `PATH` → `llm-wiki/cli/bin/llmw` in the folder next to the repository → `~/llm-wiki/cli/bin/llmw` → `/home/user/llm-wiki/cli/bin/llmw` and `/home/claude/llm-wiki/cli/bin/llmw` (cloud sessions) |
| Windows PowerShell (Gemini CLI, and Claude Code without Git Bash) | `llmw` on `PATH` → `llmw-windows-amd64.exe` (or `-arm64`) in `..\llm-wiki\cli\bin` and `~\llm-wiki\cli\bin` |
| Codex on Windows (Command Prompt) | `llmw` on `PATH` only |
| Inside the wiki folder itself | the wiki's own `cli/bin/llmw` (Codex on Windows: `cli\bin\llmw.cmd`), then `llmw` on `PATH` |

**The simplest setup that works everywhere is to have `llmw` on `PATH`.** If your wiki lives somewhere else (an external drive, say) and llmw is not on `PATH`, the hook in a code repository finds nothing. The `cli/bin` places are for computers without Go, such as cloud sessions: run `./vendor.sh <wiki-folder>` from the llmw source to put the binaries there.

Once llmw runs, it finds the wiki the usual way (see [How llmw finds the wiki](usage.md#how-llmw-finds-the-wiki)). In a code repository without `.llmw-link`, the session start hook adds nothing.

If llmw is not found, the wiki is not found, or anything else goes wrong, the hook ends quietly. That keeps your sessions safe, but it also means a hook that cannot run looks exactly like no hook. So check it once after setup.

### Check that it works

1. In the code repository, run `llmw where`: it should show your wiki and project. Then run `llmw context`: this exact text is what the AI gets at session start.
2. Check that the AI tool sees the hooks: `/hooks` in Claude Code, `/hooks` in Codex (trust them there), `/hooks panel` in Gemini CLI.
3. Start a **new** session and ask "What has been decided for this project?" The AI should answer from the summary without running any command first.
4. To try the skill reminder by hand, give it a document that has a skill:

   ```sh
   echo '{"tool_input":{"file_path":"<path to the document>"}}' | llmw skill --hook
   ```

   It prints a line of JSON with the reminder, or nothing if the document has no skill.

### What hooks cannot reach

Hooks run only inside the AI tools above, on a computer (yours or a cloud session) that has the repository and can run llmw. They do nothing for:

- chat apps that do not run on your files, such as the claude.ai or ChatGPT chat, and their own memory (for example claude.ai project memory or ChatGPT memory). llmw cannot see or change that memory
- other AI tools. Tools that read `AGENTS.md` still get the rules in the llmw block, but no hook
- a cloud session where llmw is not in one of the places listed above

### Sharing a repository

The hook files are meant to be committed. Others who pull the repository get them, and one file works on macOS, Linux and Windows. Each user still needs llmw installed (on `PATH` is easiest), and each Codex user trusts the hooks once in `/hooks`. On Windows each AI tool uses a different shell, and the commands are written for all of them:

| AI | Shell on Windows | What llmw writes |
| --- | --- | --- |
| Claude Code | Git Bash, or PowerShell when Git Bash is not installed | one command that both sh and PowerShell can run |
| Gemini CLI | PowerShell | the same command as Claude Code |
| Codex | Command Prompt (`cmd.exe`) | a separate `commandWindows` command |

### After updating llmw (existing users)

Updating llmw does **not** change hook files that are already in your repositories, so a repository linked earlier may lack a newer hook (such as the memory reminder) or the Windows-ready commands. `llmw context` tells the AI in one line when the hooks are an old version. After each update, run this once in each linked code repository and once inside the wiki folder:

```sh
llmw upgrade --dry-run   # see what would change
llmw upgrade
```

It rewrites only llmw's own hook entries (see [Updating llmw](install.md#updating-llmw)); your other hooks and settings stay. Then:

- start a new session (AI tools read hook files when a session starts)
- Codex: trust the changed hooks again in `/hooks`. Codex skips a changed hook until you do
- Gemini CLI: allow the changed hook when it warns
- commit the changed hook files so others get them too

A wiki made before hooks existed has no hook files for `upgrade` to update: run `llmw init --hooks` inside it once.

### Removing hooks

In a code repository, `llmw unlink` removes `.llmw-link`, the llmw block in `AGENTS.md`, the pointers llmw added, and llmw's entries in all three hook files. A hook file that llmw created and that holds nothing else is deleted. Your own hooks stay.

There is no command for the wiki folder: open the three hook files and delete the entries whose command contains `llmw` (or delete a file if it holds nothing else). To pause hooks without removing them, use the AI tool itself, for example `/hooks disable llmw-context` in Gemini CLI.

`llmw help hooks` shows a short version of this section.
