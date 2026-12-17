# Using llmw

**English** | [한국어](usage.ko.md)

## Quick start

**1. In your code repository, run `llmw init`.** The first time, that is all:

```sh
cd ~/code/myapp
llmw init
```

It asks a few questions, and Enter takes the default each time: where to make the wiki (`~/llm-wiki`), the project (named after the folder), the AI tools you use (Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build; the ones found on your computer are picked), and whether they should also use the wiki through MCP (`llmw mcp`). Then it lists every file it will write and asks before writing any. At the end it shows what you got: the wiki, the project, what each tool is connected with, and what to do next.

In the repository it writes `.llmw-link`, an `llmw` block in `AGENTS.md`, `CLAUDE.md` / `GEMINI.md` pointers as needed, the session start hooks, the [skill reminder hooks](documents.md#skills-per-document), the [memory reminder hooks](ai-tools.md#keeping-plans-out-of-ai-memory), [the llmw skill](ai-tools.md#the-llmw-skill-and-plugin) (`SKILL.md`) and, with MCP, the `llmw` server in each tool's project settings (`.mcp.json`, `.codex/config.toml`, `.gemini/settings.json`, `.cursor/mcp.json`, `.vscode/mcp.json`, `.grok/config.toml`). Existing content in those files is left alone, settings in your home folder are not changed, and `llmw unlink` removes it all again.

**2. More repositories or wikis.** Run `llmw init` in each repository and pick a project by number, or type a new key. Without questions (for scripts and AI):

```sh
llmw link myapp --agents claude,cursor --mcp
llmw init --wiki ~/my-wiki                  # a wiki somewhere else, made on its own
llmw project add myapp "My App"
```

Prefer menus? Type just `llmw` in a terminal: arrow keys and Enter to list and create projects, link or unlink this folder, turn hooks on or off per AI tool, run `llmw upgrade`, look at the save history, pick the screen language and open the viewer. The menu never edits plan documents. When `llmw` is not run in a terminal (an AI tool or a pipe), it prints the help as before.

**3. Day to day you mostly talk; the AI runs the commands.** A typical session looks like:

```sh
llmw context                          # done automatically by the hook
llmw find "login"                     # IDs, titles, summaries and body lines
llmw show ADR-0007                    # front matter + summary section
llmw new adr "Use Go for the CLI" --summary "one line" --body - <<'EOF'
## Decision
...
EOF
llmw set ADR-0011 confirmed           # only after you have decided
llmw save                             # save the wiki: check → index → record (no git, stays on this computer)
```

**Try it on a scratch wiki.** To look around before using llmw for real, make a throwaway wiki in a temporary folder. Delete the folder when you are done.

```sh
llmw init --wiki /tmp/llmw-try
llmw --wiki /tmp/llmw-try project add demo "Demo"
llmw serve --wiki /tmp/llmw-try --open
```

### How llmw finds the wiki

It uses the first match (`llmw where` shows which one):

1. `--wiki <path>` or the `LLMW_ROOT` environment variable
2. A `.llmw/` folder in the current directory or any parent (the wiki root itself)
3. A `.llmw-link` file in a parent (a linked code repository)
4. The default path in `~/.config/llmw/config`
5. A folder named `llm-wiki` next to the linked repository, in your home folder, or in `~/mnt` (where cloud sessions see folders connected from your computer)

---

## Language and colors

**Language:** help, messages, errors and the web viewer come in **English** (default) and **Korean**. Pick one with `--lang ko`, `LLMW_LANG=ko`, or a `lang: ko` line in `~/.config/llmw/config`; otherwise `llmw` follows your system locale (`LANG=ko_KR.UTF-8` → Korean; on Windows, the Windows display language). See `llmw help lang`.

**Colors:** in a terminal, `llmw` uses colors and an aligned layout for lists. `--no-color` or `NO_COLOR=1` turns colors off. Output read by a pipe (how AI tools run `llmw`) is always plain and unchanged.

Each wiki also has its own language (`lang:` in `.llmw/config`) for what llmw writes into it and what the AI reads: templates, `INDEX.md`, change history, `llmw guide` and `llmw context`. `llmw init --wiki` uses your output language. Want another language? See [TRANSLATING.md](../TRANSLATING.md).

---

## Wiki layout

```
my-wiki/
├── AGENTS.md          # Entry file for AI (CLAUDE.md / GEMINI.md just say @AGENTS.md)
├── INDEX.md           # Generated index of shared documents
├── glossary.md        # One name per term
├── decisions/         # ADR-NNNN  decisions (proposed → confirmed → superseded)
├── specs/             # SPEC-<name>  current design
├── plans/             # PLAN-<name>  work plans
├── questions/         # Q-NNNN  open questions
├── sessions/          # LOG-YYYYMMDD-NN  session summaries
├── history/           # Edit history of finished documents
├── archive/           # Retired documents
├── assets/            # Images used by documents (<ID>-<name>.png)
└── projects/
    ├── _template/
    └── <key>/         # Same folders as above, per project, with PROJECT.md and INDEX.md
```

**IDs.** Inside the same scope you write `ADR-0003`; across scopes you write `<key>:ADR-0003`, and the shared scope is `common:ADR-0003`. Documents link to each other with `[[ID]]`.

**Document status.**

| Type | Statuses |
| --- | --- |
| ADR | `proposed` → `confirmed` → `superseded` |
| SPEC, PLAN | `draft` → `confirmed` → `deprecated` |
| Q | `open` → `answered` |

---

## Command reference

`llmw help` lists every command for users; `llmw help <command>` (or `llmw <command> --help`) explains one command with options and examples. AI tools read the shorter `llmw guide` instead. `-p <key>` picks a project scope; `--wiki <path>` picks a wiki.

**Start and orient**

| Command | What it does |
| --- | --- |
| `llmw guide [adr\|q\|spec\|plan\|log\|rules]` | Short usage guide for AI (about 700 tokens), section lists per document type, writing rules |
| `llmw mcp [--read-only]` | MCP server for apps that run a local model ([details](ai-tools.md#apps-without-a-shell-llmw-mcp)) |
| `llmw context [--budget N] [--full] [--json]` | Session start context within a token budget (default 1,500): confirmed decisions, rejected options, open questions, next steps |
| `llmw where` | Which wiki root and project key were found, and why |
| `llmw status` | Drafts, open questions, warnings, fixes awaiting your acknowledgement, unsaved changes |

**Read**

| Command | What it does |
| --- | --- |
| `llmw find <words>` | Search IDs, titles, summaries and body lines in the current project and common (`--all`: every project) |
| `llmw show <ID> [--full]` | Front matter and the first section (`--full` for everything) |
| `llmw ls` | The index of the current scope |
| `llmw log [<ID>]` | Decision timeline; with an ID, its supersede chain, edit history and related sessions |
| `llmw path <ID>` | File path of a document |
| `llmw skill [<ID>...]` | Skills registered for the scope, or the skills of documents (below) |
| `llmw memory` | Files counted as AI memory, and the memory/wiki boundary ([below](ai-tools.md#keeping-plans-out-of-ai-memory)) |
| `llmw savings [--docs <folder>]` | Estimate how many tokens llmw saves the AI on your own wiki (replays the same questions with grep and file reads vs. llmw; no LLM) |

**Write**

| Command | What it does |
| --- | --- |
| `llmw new adr\|q\|log "title"` / `new spec\|plan <name> "title"` | Create a document with an automatic number |
| `llmw note "title" ["body"] [--q\|--log]` | Quick capture: a draft decision (or question, session note) from a title and body |
| `llmw set <ID> [status] [key=value] [key+=ID]` | Change status or front matter |
| `llmw supersede <old> <new>` | Replace an old decision with a new one |
| `llmw answer <Q> <ADR>` | Mark a question as answered by a decision |
| `llmw fix <ID> "old" "new" --note why` | Replace text in a body, with history |
| `llmw attach <ID> <file> --alt "..."` | Add an image to a document (copied into `assets/`) |
| `llmw history <ID>` / `revert <ID> <n>` / `ack <ID> all` | View, undo, or acknowledge edits |
| `llmw renumber <ID> [--refs ...]` | Resolve duplicate numbers after a merge |
| `llmw move <ID> --to <key> --approved "..."` | Move a document to another project or common (fixes references and history; never `mv` files) |
| `llmw project add <key> "name"` | Add a project |

**Check and publish**

| Command | What it does |
| --- | --- |
| `llmw check [--strict]` | Broken links, duplicate IDs, missing fields, writing-rule warnings (changes nothing) |
| `llmw index` | Rebuild every `INDEX.md` |
| `llmw save [-m msg]` | Save the wiki: check → index → record the changed documents in `.llmw/saves/` (no git, nothing uploaded, never the code repository). Stops on errors |
| `llmw diff [<ID>] [--save N]` | Changed lines since the last save (or in save N) |
| `llmw restore <ID\|path> [--save N]` | Bring a document back as it was in a save |
| `llmw log --saves` | List saves, newest first |
| `llmw import <folder\|zip>` | Bring existing Markdown docs (README, `docs/`, a Notion export) into the wiki: preview, then `--apply` |
| `llmw import-git` | One time: copy a git-managed wiki's history into saves |

**Connect**

| Command | What it does |
| --- | --- |
| `llmw init` | Link a code repository interactively. `init --wiki [path]` creates a new wiki; `init --hooks` adds hooks to the wiki repo itself |
| `llmw link <key> --agents claude,gpt,gemini,cursor,vscode,grok [--mcp]` | Non-interactive `init` |
| `llmw unlink` | Undo `link` |
| `llmw upgrade [--dry-run] [--show]` | After updating llmw, update the `llmw` text in `AGENTS.md` (unless someone edited it) and the llmw hooks ([Updating llmw](install.md#updating-llmw)) |
| `llmw serve [--open]` | Read-only web viewer (below) |
| `llmw theme [<preset>] [--mode m] [--set k=v]` | Show or change the viewer theme (saved in your user config) |

Exit codes worth knowing: `4` means a finished document was about to change without your approval.
