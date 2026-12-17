# Documents: safety, saving and writing rules

**English** | [한국어](documents.ko.md)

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

The AI sees `(skill: frontend-design)` next to the document in `llmw context`, `show` and `find`, plus one guide rule: load that skill before reading the document in depth or changing it. The [skill reminder hook](hooks.md#hooks) that `llmw init` installs also reminds it right before a tool reads or edits such a document, once per document per session.

The hook only reminds; it never blocks a tool. `llmw check` warns about IDs that are not registered.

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
