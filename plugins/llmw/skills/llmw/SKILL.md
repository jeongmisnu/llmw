---
name: llmw
description: Use when you find, read or write this repository's plans, decisions, specs or open questions in its llmw planning wiki (.llmw-link), or when the user mentions the wiki, llmw or an ID such as ADR-0003, SPEC-x, PLAN-x or Q-0001. Covers the llmw commands and the approval rules for finished documents.
---
<!-- Written by llmw (llmw link, llmw upgrade). llmw updates this file only while nobody has changed it. -->

# llmw usage (summary for AI)
Wiki = memory through which AI carries on the user's plans. The user decides, AI records. Every plan goes in the wiki, from big decisions to the smallest details (ADR, SPEC, PLAN, Q); never leave details in a code repository's `docs/` or chat notes. Never create or edit document files or front matter by hand; use llmw.
Scope: `-p <key>` (default: `.llmw-link` or the current folder, otherwise common). IDs: same scope `ADR-0003`, other scope `myapp:ADR-0003`, common `common:ADR-0003`.

## Reading (read little)
- `llmw context` session start context. Skip it if a hook already injected it
- `llmw find <words>` search IDs, titles, summaries → `llmw show <ID>` front matter + TL;DR (`--full` only when needed). Dictionary: `llmw guide dict`
- `llmw ls` scope INDEX · `llmw status` things to fix · `llmw log [<ID>]` decision history, lineage · never read whole folders
- A document marked `(skill: X)` (front matter `skill: <ID>`, IDs registered as `skill.<ID>` in PROJECT.md): load skill X before reading it in depth or changing it. `llmw skill` lists the IDs

## Writing
```
llmw new adr "Decision in one sentence" --summary "one line" --body - <<'EOF'
## Decision
...
EOF
```
- Quick capture instead of AI memory: `llmw note "title" "body"` → draft ADR (`--q`, `--log`), candidates `llmw keep`
- Kinds: `adr` `q` `log` (numbered automatically), `spec|plan <name> "title"`. Sections: `llmw guide <kind>`
- `llmw set <ID> confirmed` only when the user decided. `llmw set <ID> summary="..." decided_by+=ADR-0010` front matter key=value, += appends to a list
- `llmw supersede <old ADR> <new ADR> --approved "user's words"` · `llmw answer <Q> <ADR>`
- `llmw fix <ID> "old text" "new text" --note reason` replace part of a body (old text must occur exactly once)
- `llmw save` saves the wiki: check→INDEX→record the changed documents in the wiki folder's `.llmw/saves` (not git; nothing is uploaded). Never commit or push the wiki with git. It never touches the code repository you work in; commit that with git as usual. Stops on errors (broken links, required fields, unrecorded changes). Writing rule warnings (`llmw check`) do not stop it, but fix them
- Moving to another scope: never `mv`; with approval, `llmw move <ID> --to <key> --approved "their words"`
- Two documents with the same number after a merge (duplicate ID): `llmw renumber <ID> [--refs documents that meant the new number]`

## Finished documents (confirmed·done·answered·superseded)
- Changes of meaning or status: after the user runs `llmw allow <ID>` in their own terminal, use `--approved "their exact words"`. Otherwise refused (exit code 4)
- Wording fixes (typos, broken links, formatting): fix with `llmw fix`, then tell the user. When the user has seen it: `llmw ack <ID> all`
- History `llmw history <ID>`, undo `llmw revert <ID> <number>`

## End of a thread
Decided → `new adr` (`set confirmed` once the user confirms) · designs, numbers, lists → `new spec` · schedules → `new plan` · open questions → `new q` · session summary → `new log` · `llmw save`
