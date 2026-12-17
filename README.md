# llmw

**English** | [한국어](README.ko.md)

A small CLI that gives AI coding tools a memory of your plans and decisions.
**Users plan and decide; AI implements and records.** `llmw` keeps those records in a plain Markdown wiki on your computer and hands the AI a short summary at the start of every session, in a few hundred tokens.

**llmw does not call any AI model.** It is a local program that reads and writes Markdown files. The AI tool you already use (Claude Code, Codex, Gemini CLI, Cursor, VS Code, Grok Build, or any tool that can run commands) runs llmw with that tool's own model.

> **Your plans stay on your computer.** llmw does not use git and never uploads your wiki anywhere. See [Saving and history without git](docs/documents.md#saving-and-history-without-git).
>
> **Beta** (0.1.0-beta.x): expect rough edges. Help, messages and the web viewer come in English and Korean ([Language and colors](docs/usage.md#language-and-colors)).

## Why

AI is now better than most of us at implementation. What it lacks is **memory**: every new session starts from scratch, so it re-asks settled questions, re-designs decided things, and feels "forgetful" while you build together.

`llmw` fills that gap:

| Principle | What it means |
| --- | --- |
| Every plan, big or small | Decisions *and* their details (specs, numbers, lists, plans, open questions) live in the wiki, not in a code repository's `docs/`. A wiki that holds only decisions leaves the AI to rediscover the details every session. |
| Reasons over rules | Record *what* was decided, *why*, and *what was rejected and why*, so the AI can reason instead of following a rigid harness. |
| Revisit conditions over prohibitions | Each decision says when it should be reconsidered. Until then, the AI follows it; when things change, it asks with evidence. |
| Inject, don't enforce | The tool feeds memory to the AI; it doesn't block it. The one hard rule is the [finished-document safeguard](docs/documents.md#safety-for-finished-documents). |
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
2. `llmw save` checks links and IDs, rebuilds the indexes, then records the changes in the wiki's own save history (no git, nothing is uploaded; see [Saving and history without git](docs/documents.md#saving-and-history-without-git)). Your code repository is never committed or pushed by `llmw`; `llmw init` only writes link files there (`.llmw-link`, a block in `AGENTS.md`, AI tool entry files and session hooks), which you commit yourself if you want.
3. The next session, in any linked code repository, starts with `llmw context`, so the AI already knows what was decided and what not to redo.
4. You browse everything in a read-only web viewer.

One wiki can serve many projects: the root holds shared documents, and each project has its own folder.

---

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
```

Or `brew install jeongmisnu/tap/llmw`. Other ways (downloading a build, `go install`, building from source), updating and Windows notes: [Install and update llmw](docs/install.md).

---

## Quick start

In your code repository:

```sh
cd ~/code/myapp
llmw init
```

It asks a few questions (Enter takes the default), shows every file it will write, and asks before writing any. After that you mostly talk; the AI runs the commands:

```sh
llmw context                          # done automatically at session start
llmw find "login"                     # search the wiki
llmw new adr "Use Go for the CLI"     # record a decision
llmw save                             # save the wiki (stays on this computer)
```

You read the wiki in your browser with `llmw serve --open`. To try llmw first, make a throwaway wiki: `llmw init --wiki /tmp/llmw-try`.

---

## Documentation

| Read this | For |
| --- | --- |
| [Install and update llmw](docs/install.md) | Every way to install, updating, version compatibility, Windows |
| [Using llmw](docs/usage.md) | Quick start in full, how llmw finds the wiki, language, wiki layout, command reference |
| [Viewing the wiki in a browser](docs/viewer.md) | The read-only viewer and its themes |
| [Hooks](docs/hooks.md) | What llmw adds to your AI tools, how to check it works, removing it |
| [AI tools](docs/ai-tools.md) | Local LLMs, `llmw mcp`, the llmw skill and plugin, keeping plans out of AI memory |
| [Documents](docs/documents.md) | Safety for finished documents, saving and history, images, skills per document, writing rules |

`llmw help` lists every command, and `llmw help <command>` explains one.

---

## Roadmap

- Local LLMs: more agent tools (such as `llmw link --agents opencode`). See [Using a local LLM](docs/ai-tools.md#using-a-local-llm) for what works today
- Install with winget on Windows: each release already carries the manifests

---

## Contributing

Issues and pull requests are welcome, especially reports of how it went with your own AI tool and wiki. Please use the [bug report or feature request form](https://github.com/jeongmisnu/llmw/issues/new/choose), and open an issue before a large change so we can agree on it first. Do not paste your wiki documents or plans into an issue: issues are public. `main` always holds the code of the latest release; send pull requests to the `develop` branch, where the next release is put together. Please run `go vet ./... && go test ./...` before sending a change. Translations are welcome too: [TRANSLATING.md](TRANSLATING.md) explains how to fix one or add a language. `llmw` uses only the Go standard library; please keep it that way.

## License

[MIT](LICENSE)
