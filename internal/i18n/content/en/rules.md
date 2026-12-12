# Writing rules (so any AI reads the same)
1. Section names and order exactly as in the template (`llmw guide <kind>`)
2. One fact per sentence, with an explicit subject
3. `[[ID]]` instead of "the decision above", "as mentioned"
4. Absolute dates only (2026-12-09). No "yesterday", "recently"
5. Strength of a decision only through status and "do / do not / prefer". No "if possible", "ideally"
6. Every rejected alternative has a reason (so it is not proposed again)
7. One name per term, as in `glossary.md`
8. Units on numbers. Paths, commands and keys as code with real values
9. A user's decision with date and exact quote: `2026-12-09 alex: "..."`
10. Plain Markdown only (headings, lists, tables, code). No HTML, emoji, or assumptions about a specific AI tool
11. Images through `llmw attach <ID> <file> --alt "..."`. Alt text says what the picture shows; anything a decision depends on is in the text too. Adding an image is free; changing or deleting a saved image only when the user asks (`llmw save --approved`)
- One topic per document, about 150 lines or fewer. State a fact in one place and point to it by ID elsewhere
- One project only → that project (`-p <key>`); two or more → common
- Body in English, IDs and front matter fields in English
