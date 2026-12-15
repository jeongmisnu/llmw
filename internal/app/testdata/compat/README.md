# Upgrade test data

Each folder is a small wiki and a linked code repository made by a published llmw,
so `TestCompat` can check that the current llmw reads and updates them safely.

- `wiki/`: made with that release's own binary: `init --wiki` (English), `project add demo`,
  one ADR (confirmed, one `fix` in its history), one spec, one question, three saves.
- `repo/`: a code repository linked to `demo` with `link demo --agents claude,codex,gemini`
  (its `.git` folder is left out; the test makes a new one).

Add a folder for every release. Do not edit the files by hand: make them again with that release.
