# Wiki entry file (for every AI)

A shared memory of plans and decisions across projects, linked by ID. The user decides; AI carries the memory forward, implements and records. The goal is to get context with few tokens and never redesign confirmed decisions.

## Start
1. Get context from one `llmw context -p <key>` output (keys: `llmw project list`; for common only, no `-p`)
2. If you need more: `llmw find <words>` → `llmw show <ID>` (TL;DR only). Never read whole folders. Read `sessions/` and `archive/` only when the user asks about history
3. Read `llmw guide` once before writing (commands and rules)
- If `llmw` is not on PATH, use `cli/bin/llmw` in this folder

## Rules
- Write every plan in the wiki, from big decisions to the smallest details: decisions as ADR, designs, numbers and lists as SPEC, schedules as PLAN, open points as Q. Do not leave details in the code repository's `docs/` or in chat notes; move plans found there into the wiki. There are no per-project exceptions
- Do not redesign `confirmed` documents. If a new proposal conflicts, cite the ID and ask the user first. Suggest revisiting an ADR only when one of its `## Revisit when` conditions has happened
- Changes to content or status of finished documents (confirmed·done·answered·superseded) need the user's approval first (`--approved "exact words"`). Fix wording with `llmw fix`, then tell the user
- Never create or edit document files or front matter by hand; write with llmw. To move a document to another project or common, never use `mv` or `cp`: ask the user, then `llmw move <ID> --to <key> --approved "their words"` (it fixes references, history and numbers). Finish with `llmw save` (never push the wiki to git or any remote)
