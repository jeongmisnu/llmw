<!-- llmw -->
## Planning wiki (llmw)
The plans and decisions of this repository are kept in the wiki project `demo` (`.llmw-link`).
- Every plan of this repository, from big decisions to the smallest details (specs, numbers, lists, plans, open questions), goes in the wiki, not in `docs/` or chat notes
- Plans, decisions, questions and to-dos go in the wiki, not in AI memory (CLAUDE.md, MEMORY.md, memory folders...) (quick capture: `llmw note "title" "body"`). Memory keeps only how to work (build, commands, code rules) and wiki IDs
- Before work, read the output of `llmw context` (skip it if a session start hook already injected it). Do not redesign confirmed decisions
- Changes to content or status of finished documents (confirmed·done·answered·superseded) need the user's approval first
- Never move wiki document files with `mv` or `cp`. To move one to another project: ask the user, then `llmw move <ID> --to <key> --approved "their words"`
- To record decisions, specs, plans, questions or a session summary: read `llmw guide` once, write with llmw commands, then `llmw save` (it records inside the wiki folder only; no git, no remote, and never this repository)
- The wiki lives only on the user's computer. Never upload or copy its content anywhere (GitHub included). If it is not on this machine (a cloud session), ask the user to connect the wiki folder
- If `llmw` is missing, use `cli/bin/llmw` in the wiki folder (find it: `find / -maxdepth 4 -name llm-wiki -type d 2>/dev/null`)
<!-- /llmw -->
