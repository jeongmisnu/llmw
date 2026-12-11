## Planning wiki (llmw)
The plans and decisions of this repository are kept in the wiki project `{{key}}` (`.llmw-link`).
- Every plan of this repository, from big decisions to the smallest details (specs, numbers, lists, plans, open questions), goes in the wiki, not in `docs/` or chat notes
- Before work, read the output of `llmw context` (skip it if a session start hook already injected it). Do not redesign confirmed decisions
- Changes to content or status of finished documents (confirmed·done·answered·superseded) need the user's approval first
- To record decisions, specs, plans, questions or a session summary: read `llmw guide` once, write with llmw commands, then `llmw sync` (it commits and pushes the wiki repository only, not this repository)
- If `llmw` is missing, use `cli/bin/llmw` in the wiki clone (find it: `find / -maxdepth 4 -name llm-wiki -type d 2>/dev/null`)
