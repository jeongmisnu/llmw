# llmw

**English** | [한국어](README.ko.md)

A small CLI that gives AI coding tools a memory of your plans and decisions.
**Users plan and decide; AI implements and records.** `llmw` keeps those records in a plain Markdown wiki on your computer and hands the AI a short summary at the start of every session, in a few hundred tokens.

**llmw does not call any AI model.** It is a local program that reads and writes Markdown files. The AI tool you already use (Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, or any tool that can run commands) runs llmw with that tool's own model. The tools named in this README are the ones llmw sets up to get the wiki summary or skill automatically, not models you need to sign up or pay for.

> **Your plans stay on your computer.** llmw does not use git and never uploads your wiki to GitHub or any other remote. It saves and keeps history by itself (`llmw save`, `llmw diff`, `llmw restore`). See [Saving and history without git](#saving-and-history-without-git) and [Privacy, cost and safety](#privacy-cost-and-safety).
>
> **Coming from a version before 0.1.0-beta.1?** Those versions ran `git pull` and `git push` in `llmw sync`, so a wiki with a remote was uploaded to it. That is gone: `llmw sync` has been removed and `llmw save` never leaves your computer. Check whether your wiki has a remote (`git -C <wiki> remote -v`), remove it or the remote copy if you did not want it there, and run `llmw import-git` once to keep your history.

> **Beta.** llmw is in beta (0.1.0-beta.x): the tool as its author uses it every day, opened early to hear what other users think. Expect rough edges, and see [Updating llmw](#updating-llmw) for what stays compatible.
> **Language:** help, messages, errors and the web viewer come in **English** (default) and **Korean**. Pick one with `--lang ko`, `LLMW_LANG=ko`, or a `lang: ko` line in `~/.config/llmw/config`; otherwise `llmw` follows your system locale (`LANG=ko_KR.UTF-8` → Korean; on Windows, the Windows display language). See `llmw help lang`.
> **Colors:** in a terminal, `llmw` uses colors and an aligned layout for lists. `--no-color` or `NO_COLOR=1` turns colors off. Output read by a pipe (how AI tools run `llmw`) is always plain and unchanged.
> Each wiki also has its own language (`lang:` in `.llmw/config`) for what llmw writes into it and what the AI reads: templates, `INDEX.md`, change history, `llmw guide` and `llmw context`. `llmw init --wiki` uses your output language. Want another language? See [TRANSLATING.md](TRANSLATING.md).

---

## Contents

- [Privacy, cost and safety](#privacy-cost-and-safety)
- [Why](#why)
- [How it works](#how-it-works)
- [Install](#install)
- [Quick start](#quick-start)
- [Wiki layout](#wiki-layout)
- [Command reference](#command-reference)
- [Viewing the wiki in a browser](#viewing-the-wiki-in-a-browser)
- [Images in documents](#images-in-documents)
- [Hooks](#hooks)
- [Using a local LLM](#using-a-local-llm)
- [The llmw skill and plugin](#the-llmw-skill-and-plugin)
- [Skills per document](#skills-per-document)
- [Keeping plans out of AI memory](#keeping-plans-out-of-ai-memory)
- [Collecting what to save](#collecting-what-to-save)
- [Safety for finished documents](#safety-for-finished-documents)
- [Saving and history without git](#saving-and-history-without-git)
- [Writing rules](#writing-rules)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)

---

## Privacy, cost and safety

Short answers to what users ask most.

**Does llmw use AI?**
No. llmw never calls any AI model. It is a local program that reads and writes Markdown files on your computer. Your AI tool runs llmw with that tool's own model.

**Does llmw itself upload my wiki?**
No. Your wiki and its history stay in the wiki folder on your computer. llmw does not use git, does not save to GitHub and sends nothing to any server. The viewer (`llmw serve`) runs on your own computer. The one time llmw itself goes online is when you press "Check for new version" in the viewer's settings: it reads the latest version from GitHub and sends nothing from your wiki. **Your AI tool does read the wiki, though: see the next question.**

**Then what does my AI service see?**
The AI tool you use (Claude Code, Codex, Gemini CLI, ...) reads the wiki. At every session start it gets llmw's summary, and during the session it opens the documents it needs. Whatever the AI reads is sent to that AI service and handled under its data policy, just like any other file you work on with it.
- At work, use an AI tool your company has approved, such as a business plan of an AI service.
- Where outside AI services are not allowed, you can use an AI tool that runs on a model hosted on your company's own servers, so the wiki is read only by that model. Whether that meets your company's rules is for your company to decide.

**Is it free? Can my company use it?**
Yes. llmw is free and open source under the MIT License, for individuals and companies, for personal and commercial work. There is no paid version you need. A server edition for teams is planned as a separate product: free to use, with its source code not published. llmw itself does not change.

**What should I not write in the wiki?**
Secrets: passwords, API keys, tokens and similar values. The AI reads the wiki, so keep secrets where you keep secrets and write only their names or where to find them.

---

## Why

AI is now better than most of us at implementation. What it lacks is **memory**: every new session starts from scratch, so it re-asks settled questions, re-designs decided things, and feels "forgetful" while you build together.

`llmw` fills that gap:

| Principle | What it means |
| --- | --- |
| Every plan, big or small | Decisions *and* their details (specs, numbers, lists, plans, open questions) live in the wiki, not in a code repository's `docs/`. A wiki that holds only decisions leaves the AI to rediscover the details every session. |
| Reasons over rules | Record *what* was decided, *why*, and *what was rejected and why*, so the AI can reason instead of following a rigid harness. |
| Revisit conditions over prohibitions | Each decision says when it should be reconsidered. Until then, the AI follows it; when things change, it asks with evidence. |
| Inject, don't enforce | The tool feeds memory to the AI; it doesn't block it. The one hard rule is the [finished-document safeguard](#safety-for-finished-documents). |
| Users decide, AI records | You make the calls. The AI writes them down with `llmw`. |
| Few tokens | Documents are written for AI to read with few tokens. A session starts from one `llmw context` output instead of reading whole folders. |

Measured in the author's environment, on the author's own projects: session start context went from about 3,250 to 1,540 tokens, and understanding a design went from about 20k tokens of narrative docs to about 1.8k with the wiki. These are measurements from those projects, not a guarantee for every project; running the same scenario on your own wiki gives the numbers for your environment. To check yours, run `llmw savings`: it replays the same questions on your wiki with grep and file reads and with llmw, and estimates the difference without calling any LLM.

---

## How it works

```
 User (plan / decide)                      AI tool (Claude, Codex, Gemini, ...)
        │                                              │
        │  "Let's do X, not Y, because Z"              │  session starts
        ▼                                              ▼
   AI records it ──► llmw new adr ...        hook runs `llmw context`
                         │                            │
                         ▼                            ▼
              ┌──────────────────────┐     ~1,500-token summary: confirmed
              │  your wiki (local)   │ ──► decisions, rejected options,
              │  decisions / specs / │     open questions, next steps
              │  plans / questions   │
              └──────────────────────┘
                         ▲
                         │  read-only
                 `llmw serve` (browser viewer for users)
```

1. You discuss and decide. The AI records decisions (ADR), questions (Q), specs, plans and session logs with `llmw`.
2. `llmw save` checks links and IDs, rebuilds the indexes, then records the changes in the wiki's own save history (no git, nothing is uploaded; see [Saving and history without git](#saving-and-history-without-git)). Your code repository is never committed or pushed by `llmw`; `llmw init` only writes link files there (`.llmw-link`, a block in `AGENTS.md`, AI tool entry files and session hooks), which you commit yourself if you want.
3. The next session, in any linked code repository, starts with `llmw context`, so the AI already knows what was decided and what not to redo.
4. You browse everything in a read-only web viewer.

One wiki can serve many projects: the root holds shared documents, and each project has its own folder.

---

## Install

`llmw` is a single program file with nothing else to install.

**One line** (recommended). It picks the build for your computer from the [Releases page](https://github.com/jeongmisnu/llmw/releases), checks it against `SHA256SUMS`, and installs it for your user only (no administrator password). Run the same line again to update.

macOS and Linux (installs to `~/.local/bin`):

```sh
curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
```

Windows, in PowerShell (installs to `%LOCALAPPDATA%\Programs\llmw` and adds it to your `PATH`; open a new terminal afterwards):

```powershell
irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
```

The newest release is installed, betas included. To pick one, set `LLMW_VERSION` (`curl ... | LLMW_VERSION=v0.1.0-beta.2 sh`, or `$env:LLMW_VERSION='v0.1.0-beta.2'` in PowerShell first). `LLMW_INSTALL_DIR` changes the folder. If the folder is not on your `PATH`, the script prints the line to add. You can read both scripts before running them: [install.sh](install.sh), [install.ps1](install.ps1).

**Homebrew** (macOS and Linux): `brew install jeongmisnu/tap/llmw`, and `brew upgrade llmw` to update.

**Download a build yourself.** Each release on the [Releases page](https://github.com/jeongmisnu/llmw/releases) has ready-made files for macOS, Linux and Windows, and `SHA256SUMS` to check them. Releases marked **Pre-release** are betas.

1. Pick the file for your computer: `llmw-darwin-arm64` (Mac with Apple silicon), `llmw-darwin-amd64` (Intel Mac), `llmw-linux-amd64`, `llmw-linux-arm64`, `llmw-windows-amd64.exe` (most Windows PCs), `llmw-windows-arm64.exe`.
2. Rename it to `llmw` (Windows: `llmw.exe`) and put it in a folder on your `PATH`, so that the [hooks](#hooks) can find it.
3. On macOS and Linux, make it runnable: `chmod +x llmw`. On macOS, a file downloaded with a browser is blocked the first time; allow it with `xattr -d com.apple.quarantine llmw`.
4. Check: `llmw --version` shows the release, for example `llmw 0.1.0-beta.2`.

**With Go** (1.22+):

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest           # newest release
go install github.com/jeongmisnu/llmw/cmd/llmw@v0.1.0-beta.2    # one release
```

Or build from source:

```sh
git clone https://github.com/jeongmisnu/llmw
cd llmw
go run ./cmd/llmw help     # run without installing
./build.sh                 # vet, test, and build Linux, macOS and Windows binaries into dist/
./vendor.sh ~/my-wiki      # build, then copy the binaries and launchers into ~/my-wiki/cli/bin
```

Tests: `go test ./...`

### Updating llmw

A new `llmw` changes `llmw guide`, `llmw context`, help and checks at once. The text that `init` and `link` wrote into files does not change by itself: the `llmw` block in each linked repository's `AGENTS.md`, and the wiki's own `AGENTS.md`. Update it with:

```sh
cd ~/code/myapp && llmw upgrade --dry-run   # see what would change
llmw upgrade
```

`llmw` keeps every version of that text it has ever written, so it only replaces text that is exactly one of them. If you or another AI edited it, or the `<!-- llmw -->` marks do not pair up, `upgrade` leaves the file as it is and tells you; `llmw upgrade --show` prints the new text so you can merge it by hand. Text outside the block is never touched, and `llmw link` follows the same rule. When the text is an old version, `llmw context` says so in one line. Run `upgrade` once in each linked repository, or update them all at once:

```sh
llmw upgrade --all --dry-run   # every linked repository on this computer, and their wikis
llmw upgrade --all
```

The list of linked repositories is in `~/.config/llmw/repos`. `link` and `init` add to it, and a repository linked with an older `llmw` is added the next time `llmw` or its hooks run there. Commit the changed files in each repository yourself.

Version numbers follow [semantic versioning](https://semver.org). From 1.0.0 on, three things stay compatible within a major version: the wiki's files, the commands and options AI tools use (`context`, `find`, `show`, `new`, `set`, `fix`, `save`, `guide`), and the `<!-- llmw -->` block. A wiki records its file format in `.llmw/config` (`format: 1`; a wiki without the line is format 1). If a newer `llmw` ever changes the format, an older `llmw` (say, on another computer or inside an AI tool) still reads the wiki but refuses to change it until you update it. Every release is tested against wikis made by earlier releases. The viewer's settings page checks for a newer release when you press its button.

`upgrade` also brings the hooks up to date. A newer `llmw` may add a hook (such as the [memory reminder](#keeping-plans-out-of-ai-memory)) or change a hook command, and the settings files written by `link` do not change by themselves. `upgrade` rewrites only llmw's own hook entries, for the AI tools listed in `.llmw-link` and tools whose settings already have an llmw hook (in the wiki: only tools that already have one). Your other hooks and settings stay. `llmw context` mentions old hooks in one line too. Codex asks you to trust a changed hook again in `/hooks`.

With the one-line installer, run the same line again, then `llmw upgrade --all`.

With `go install`, updating is:

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest
llmw upgrade --all
```

### Windows

`llmw` runs on Windows 10 and 11 (x64; an ARM64 build is included too) in PowerShell, Command Prompt and Git Bash.

1. Install with the [one line](#install) in PowerShell (no Go needed). Or install Go from [go.dev/dl](https://go.dev/dl/), then in PowerShell:

   ```powershell
   go install github.com/jeongmisnu/llmw/cmd/llmw@latest
   llmw --version
   ```

   `go install` puts `llmw.exe` in `%USERPROFILE%\go\bin`, which the Go installer adds to `PATH`. If `llmw` is not found, open a new terminal.
2. Paths work either way: `llmw init --wiki C:\Users\me\my-wiki` or `llmw init --wiki ~/my-wiki` (`~` is your user folder, `C:\Users\<you>`). The settings file is `%USERPROFILE%\.config\llmw\config`.
3. To build from source, run `./build.sh` and `./vendor.sh` in Git Bash (comes with [Git for Windows](https://gitforwindows.org/)). `vendor.sh` adds `cli\bin\llmw.cmd`, so `cli\bin\llmw` works from PowerShell and Command Prompt too.

Session start hooks work on Windows as well (see [Hooks](#hooks)).

---

## Quick start

**1. In your code repository, run `llmw init`.** The first time, that is all:

```sh
cd ~/code/myapp
llmw init
```

It asks a few questions, and Enter takes the default each time: where to make the wiki (`~/llm-wiki`), the project (named after the folder), the AI tools you use (Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build; the ones found on your computer are picked), and whether they should also use the wiki through MCP (`llmw mcp`). Then it lists every file it will write and asks before writing any. At the end it shows what you got: the wiki, the project, what each tool is connected with, and what to do next.

In the repository it writes `.llmw-link`, an `llmw` block in `AGENTS.md`, `CLAUDE.md` / `GEMINI.md` pointers as needed, the session start hooks, the [skill reminder hooks](#skills-per-document), the [memory reminder hooks](#keeping-plans-out-of-ai-memory), the [candidate hooks](#collecting-what-to-save), [the llmw skill](#the-llmw-skill-and-plugin) (`SKILL.md`) and, with MCP, the `llmw` server in each tool's project settings (`.mcp.json`, `.codex/config.toml`, `.gemini/settings.json`, `.cursor/mcp.json`, `.vscode/mcp.json`, `.grok/config.toml`). Existing content in those files is left alone, settings in your home folder are not changed, and `llmw unlink` removes it all again.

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
| `llmw mcp [--read-only]` | MCP server for apps that run a local model ([details](#apps-without-a-shell-llmw-mcp)) |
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
| `llmw memory` | Files counted as AI memory, and the memory/wiki boundary ([below](#keeping-plans-out-of-ai-memory)) |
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
| `llmw upgrade [--all] [--dry-run] [--show]` | After updating llmw, update (`--all`: in every linked repository) the `llmw` text in `AGENTS.md` (unless someone edited it) and the llmw hooks ([Updating llmw](#updating-llmw)) |
| `llmw serve [--open]` | Read-only web viewer (below) |
| `llmw theme [<preset>] [--mode m] [--set k=v]` | Show or change the viewer theme (saved in your user config) |

Exit codes worth knowing: `4` means a finished document was about to change without your approval.

---

## Viewing the wiki in a browser

Users read; they don't edit. Writing goes through the AI and `llmw` so that front matter, indexes and history stay correct.

```sh
llmw serve --open          # http://127.0.0.1:8070/
```

Run it from anywhere inside the wiki, or pass `--wiki <path>`. What you get:

- **Home**: what needs your judgment (open questions and drafts from every project), recently changed documents, projects, and documents grouped by status
- **Documents**: rendered Markdown with working `[[ID]]` links, images from the wiki folder, front matter, table of contents, and "linked documents" (what it points to and what points to it)
- **Graph** (`/graph`): how documents connect, for the whole wiki, one scope, or centered on one document
- **Search**: multiple words (AND), filters by scope, type and status, with highlighting. Filters alone list every match. Press `/` anywhere to search

The server only answers `GET` and `HEAD` and reloads files on every refresh. It has no authentication, so keep it on `127.0.0.1` (`--addr` changes the address).

### Themes

You can change the viewer's colors, fonts, text size, density, widths and light/dark mode. Put `theme` lines in your user config (`~/.config/llmw/config`), or in the wiki's `.llmw/config` to suggest a look for everyone who opens that wiki. Your own config wins over the wiki's, and changes show on reload.

```
theme: paper                     # preset: default, paper, contrast, compact
theme.accent: #1d6b5f            # light mode colors: bg, panel, fg, muted, line, accent, code, ok, warn, info, off, bad, *-bg
theme.dark.accent: #7cc4b6       # the same names with dark. for dark mode
theme.font-size: 16px            # also font-body, font-mono, line-height, content-width, side-width
theme.density: compact           # or comfortable
theme.mode: auto                 # auto (follow the system), light or dark
theme.css: ~/.config/llmw/viewer.css   # your own CSS, read from this computer only
```

To change it without editing the file, open **theme** in the viewer's sidebar (preset, light/dark, text size, list spacing), or run `llmw theme paper --mode dark` or `llmw theme --set accent=#1d6b5f` in a terminal. Both write only these `theme` lines in your user config, never the wiki. The viewer saves only when it is open on this computer (`127.0.0.1`), and only from its own page.

`llmw serve --theme contrast` tries a preset for one run. Values are checked before use, fonts are referenced by name only, and `@import` and `url()` are removed from your CSS, so a theme never loads anything from outside. If a value is wrong or a color you set has low contrast (below WCAG AA), the viewer lists it at the bottom of each page. `llmw help serve` lists every key.

---

## Images in documents

Documents point to images with plain Markdown, relative to the document:

```markdown
![Login error: the Retry button is greyed out](../assets/SPEC-login-error.png)
```

- Images live in an `assets/` folder per scope (`assets/` for common, `projects/<key>/assets/` for a project), named `<ID>-<name>.<ext>`. PNG, JPEG, GIF and WebP, at most 5 MB each (`image_max_mb:` in `.llmw/config`).
- `llmw attach <ID> <file> --alt "what it shows"` copies the file there and adds the line. Alt text is required: it is what an AI that cannot see images gets.
- `llmw save` keeps versions of images with the documents (stored once per content). Adding an image is free, but changing or deleting an image that was already saved needs your approval: `save` stops until the AI runs `llmw save --approved "your words"`, and the words stay in the save record. `diff` shows their size, `restore <ID>` also brings back the images the document used, `renumber` renames `<old ID>-*` images.
- The viewer shows images from the wiki folder only. Images on the internet are never loaded; they appear as links.
- `llmw show` lists a document's images (path, size, alt text) without their contents; `show --images <ID>` prints the file paths for an AI that can read images.
- `llmw check` reports missing files, paths outside the wiki, unsupported formats, files over the limit, missing alt text, `\` in paths and names that differ only in letter case; `--strict` also lists unused images.

---

## Hooks

Hooks are small commands that an AI tool runs by itself at certain moments. llmw uses them so that you never have to say "read the wiki first" or "use the skill for this document". The llmw hooks only add text to what the AI reads. They never block the AI, never stop a tool, and never change documents. Only the candidate hook writes, to its own list in the wiki.

### What llmw installs

| Hook | When it runs | What it does |
| --- | --- | --- |
| Session start | when a session starts or resumes | runs `llmw context` and hands its summary (confirmed decisions, work in progress, open questions) to the AI |
| Skill reminder | right before the AI reads or edits a file (Gemini CLI: right after) | if the file is a wiki document with a [registered skill](#skills-per-document), tells the AI to load that skill. Once per document per session |
| Memory reminder | right before the AI writes an AI memory file such as `CLAUDE.md` or `GEMINI.md` (Gemini CLI: right after) | reminds the AI that plans and decisions go in the wiki, not in memory. See [Keeping plans out of AI memory](#keeping-plans-out-of-ai-memory) |
| Candidates | when you send a message | keeps sentences that look like a decision, preference or correction as candidates to save. Only what you pick becomes a document. See [Collecting what to save](#collecting-what-to-save) |

`llmw link` and `llmw init` write these hooks into the code repository, for the AI tools you pick. A new wiki made with `llmw init --wiki` gets them too, so sessions opened in the wiki folder itself also start with the wiki summary. For a wiki made earlier, run `llmw init --hooks` inside the wiki.

| AI tool | Hook file | Session start | Skill and memory reminders | Before the first run |
| --- | --- | --- | --- | --- |
| Claude Code | `.claude/settings.json` | `SessionStart` | `PreToolUse` on `Read`, `Edit`, `MultiEdit`, `Write`, `Bash` (memory: `Write`, `Edit`, `MultiEdit`) | nothing to do |
| Codex | `.codex/hooks.json` | `SessionStart` | `PreToolUse` on `Bash`, `apply_patch` (memory too) | **trust the project, then review and trust the hooks with `/hooks`**. Until then Codex skips them |
| Gemini CLI | `.gemini/settings.json` | `SessionStart` (as `llmw-context`, JSON output) | `AfterTool` on `read_file`, `read_many_files`, `write_file`, `replace`, `run_shell_command` (as `llmw-skill`; memory: `write_file`, `replace`) | Gemini warns before it runs a new or changed project hook. Allow it |

The candidate hook goes in `UserPromptSubmit` for Claude Code and Codex, and in `BeforeAgent` for Gemini CLI (as `llmw-keep`).

Each hook may take at most 10 seconds. Anything else in those files, including your own hooks, is kept: llmw only adds or replaces its own entries (the ones whose command contains `context --hook`, `skill --hook`, `memory --hook` or `keep --hook`).

### The hook has to find llmw

The hook files contain no path to llmw, so the same files work on every computer. Each hook looks for llmw in this order and runs the first one it finds:

| Where the hook runs | Looks for |
| --- | --- |
| macOS, Linux, and Claude Code on Windows with Git Bash | `llmw` on `PATH` → `llm-wiki/cli/bin/llmw` in the folder next to the repository → `~/llm-wiki/cli/bin/llmw` → `/home/user/llm-wiki/cli/bin/llmw` and `/home/claude/llm-wiki/cli/bin/llmw` (cloud sessions) |
| Windows PowerShell (Gemini CLI, and Claude Code without Git Bash) | `llmw` on `PATH` → `llmw-windows-amd64.exe` (or `-arm64`) in `..\llm-wiki\cli\bin` and `~\llm-wiki\cli\bin` |
| Codex on Windows (Command Prompt) | `llmw` on `PATH` only |
| Inside the wiki folder itself | the wiki's own `cli/bin/llmw` (Codex on Windows: `cli\bin\llmw.cmd`), then `llmw` on `PATH` |

**The simplest setup that works everywhere is to have `llmw` on `PATH`.** If your wiki lives somewhere else (an external drive, say) and llmw is not on `PATH`, the hook in a code repository finds nothing. The `cli/bin` places are for computers without Go, such as cloud sessions: run `./vendor.sh <wiki-folder>` from the llmw source to put the binaries there.

Once llmw runs, it finds the wiki the usual way (see [How llmw finds the wiki](#how-llmw-finds-the-wiki)). In a code repository without `.llmw-link`, the session start hook adds nothing.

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

It rewrites only llmw's own hook entries (see [Updating llmw](#updating-llmw)); your other hooks and settings stay. Then:

- start a new session (AI tools read hook files when a session starts)
- Codex: trust the changed hooks again in `/hooks`. Codex skips a changed hook until you do
- Gemini CLI: allow the changed hook when it warns
- commit the changed hook files so others get them too

A wiki made before hooks existed has no hook files for `upgrade` to update: run `llmw init --hooks` inside it once.

### Removing hooks

In a code repository, `llmw unlink` removes `.llmw-link`, the llmw block in `AGENTS.md`, the pointers llmw added, and llmw's entries in all three hook files. A hook file that llmw created and that holds nothing else is deleted. Your own hooks stay.

There is no command for the wiki folder: open the three hook files and delete the entries whose command contains `llmw` (or delete a file if it holds nothing else). To pause hooks without removing them, use the AI tool itself, for example `/hooks disable llmw-context` in Gemini CLI.

`llmw help hooks` shows a short version of this section.

---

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

**As a plugin.** This repository is also a plugin marketplace. The `llmw` plugin bundles the skill, the [`llmw mcp`](#apps-without-a-shell-llmw-mcp) server and the [hooks](#hooks), so a tool gets all three in one install. It does not include the `llmw` program: [install llmw](#install) first, so that `llmw` is on your `PATH`.

```sh
# Claude Code
claude plugin marketplace add jeongmisnu/llmw
claude plugin install llmw@llmw

# Codex
codex plugin marketplace add jeongmisnu/llmw
```

The plugin finds the wiki and the project the same way llmw does (`.llmw-link`, then your default wiki). In a repository that already has llmw's own hooks from `llmw link`, the plugin's hooks stay quiet so nothing is said twice. The Codex plugin carries the skill and the MCP server; Codex hooks come from `llmw link`.

Chat apps in a browser (claude.ai, ChatGPT) cannot reach a wiki on your computer, so the plugin does not cover them yet.

## Skills per document

Some documents are best handled with a particular skill of your AI tool: a design skill for UI specs, a review skill for security decisions. Register the skills a project uses once, under short IDs, in the front matter of `projects/<key>/PROJECT.md`, and put the ID in each document:

```yaml
# projects/myapp/PROJECT.md
skill.ui: frontend-design
skill.review: [code-review, security-review]

# specs/SPEC-login.md  (llmw set SPEC-login skill=ui)
skill: ui
```

Documents name IDs rather than skill names, so a renamed skill is a one-line fix. Skills every project can use go in the wiki's `.llmw/config` in the same form; a project entry wins over a common one with the same ID.

The AI sees `(skill: frontend-design)` next to the document in `llmw context`, `show` and `find`, plus one guide rule: load that skill before reading the document in depth or changing it. The [skill reminder hook](#hooks) that `llmw init` installs also reminds it right before a tool reads or edits such a document, once per document per session.

The hook only reminds; it never blocks a tool. `llmw check` warns about IDs that are not registered.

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

---

## Collecting what to save

Decisions slip by in conversation: "let's go with that", "no, I meant weekly". llmw keeps them as **candidates** and asks you once, at the end:

1. A hook looks at each message you send and keeps sentences that look like a decision, a preference or a correction, word for word. It uses word rules, not an AI model, so it misses many; the AI adds what it missed with `llmw keep add`. Questions, code, long pastes and anything that looks like a password or key are not kept.
2. When you say something like "that's all for today", the AI shows the numbered list.
3. You pick, and only the picked ones become confirmed decisions with your words quoted (`llmw keep ok 1 3 --approved "save 1 and 3"`). The rest are dropped or wait: the next session starts with one line saying how many are left.

Candidates are not documents. They stay out of `INDEX.md`, `find` and the save records, in `.llmw/keep.jsonl` inside the wiki. They hold your words as they are, so if you keep the wiki in git, add that file to `.gitignore`. To turn this off, write `keep: off` in the wiki's `.llmw/config`.

## Safety for finished documents

This is the one rule the tool enforces.

A document is **finished** when its status is `confirmed`, `done`, `answered` or `superseded`.

| Kind of change | What happens |
| --- | --- |
| Meaning or status changes | The AI must ask you first and pass your words with `--approved "..."`. Without it, `llmw` refuses (exit code 4). |
| Wording fixes (typos, broken links, formatting) | The AI fixes them with `llmw fix` and tells you afterwards. You confirm with `llmw ack <ID> all`. |
| Any change | Recorded in `history/<ID>.md`, so you can review it (`llmw history`) and undo it (`llmw revert`). |

`llmw check` also flags finished documents that were edited outside `llmw` without a history entry, and `llmw save` stops until that is resolved.

---

## Saving and history without git

Your plans stay on your computer. `llmw` does not use git and never uploads anything.

- `llmw save` is the commit: it checks the wiki, rebuilds the indexes and records the changed documents as one save in `.llmw/saves/` (what, when, who, why) with their contents in `.llmw/objects/` (each version stored once, compressed).
- `llmw status` shows what is not saved yet, `llmw diff` shows the changed lines, `llmw log --saves` lists the saves.
- `llmw restore <ID> --save N` brings a document back as it was in save N (a deleted one by its path). Finished documents still need your approval.
- Cloud AI sessions work on the wiki folder on your computer (connected to the session), not on a copy somewhere else.
- Several AI tools or sessions can use the same wiki at once. Commands that write (`new`, `set`, `fix`, `save` and the others) take turns through a lock file, `.llmw/lock`, so numbers never clash and no change or history entry is lost. Reading never waits, and files are replaced whole, so a reader never sees half a document. If another `llmw` keeps the wiki busy for 10 seconds, the command writes nothing and exits with code 5; run it again.
- `llmw save` refuses to run when the wiki sits inside the llmw source folder, and this repository's tests fail if any wiki other than the examples is added to it, so your records do not end up in the public llmw repository by mistake.

**Starting from the docs you already have.** An empty wiki helps nobody. `llmw import ~/code/myapp` (a folder, one `.md` file, or a Notion "Markdown & CSV" export `.zip`) shows which documents it would create and writes a plan; nothing changes yet. You can change a row's kind (spec, plan, adr, q or skip), name or title in the plan, then `llmw import --apply` creates them. Each original becomes one draft SPEC with its text kept whole; links between the files become `[[ID]]` and their images are copied into `assets/`. llmw then looks up every line of each original in its new document, prints how many are missing (0), and keeps the table of source → ID in a LOG document. The originals are only read. Ask your AI to write each document's TL;DR and summary afterwards.

**Moving from a git-managed wiki.** Run `llmw import-git` once, before the first `llmw save`: it reads the commit history and records each commit as a save (git is only read, remotes are never touched). After that you can delete the wiki's `.git` folder and any remote copy whenever you like.

---

## Writing rules

Documents are meant to read the same to any AI. `llmw guide rules` has the full list; the short version:

- Fixed section names and order per document type (use the templates)
- One fact per sentence, with an explicit subject
- Refer to other documents by `[[ID]]`, never "the decision above"
- Absolute dates only, no "yesterday" or "recently"
- Decision strength only through status and "do / don't / prefer"
- Every rejected option gets a reason
- Your decisions are quoted with the date
- Plain Markdown only

`llmw check` warns about the ones a machine can measure.

---

## Roadmap

- Local LLMs: more agent tools (such as `llmw link --agents opencode`). See [Using a local LLM](#using-a-local-llm) for what works today
- Install with winget on Windows: each release already carries the manifests

---

## Contributing

Issues and pull requests are welcome, especially reports of how it went with your own AI tool and wiki. Please use the [bug report or feature request form](https://github.com/jeongmisnu/llmw/issues/new/choose), and open an issue before a large change so we can agree on it first. Do not paste your wiki documents or plans into an issue: issues are public. `main` always holds the code of the latest release; send pull requests to the `develop` branch, where the next release is put together. Please run `go vet ./... && go test ./...` before sending a change. Translations are welcome too: [TRANSLATING.md](TRANSLATING.md) explains how to fix one or add a language. `llmw` uses only the Go standard library; please keep it that way.

## License

[MIT](LICENSE)
