# Search dictionary rules (before llmw dict add)
The dictionary lets find and the input hook find a plan by other words too. Adding any word makes them hand over the wrong documents.
1. The first word is a word the documents really use, the narrowest one: a word in that plan's title rather than a word found all over the wiki
2. Same words are only words a user would really say for the same thing: other spellings or scripts (Windows ↔ 윈도우), short forms, old names, the name another tool uses. No broader words, related words or opposites
3. A same word is one word by default. Use a phrase only when users say it in exactly that form
4. Never add: one-letter words, work words (merge, commit, test ...), words in more than half of the documents (feature, document, setting ...). `llmw dict add` warns and adds nothing (only with `--force`)
5. A word only one project uses goes in that project's dictionary (`-p <key>`); a word with the same meaning everywhere (spellings and so on) goes in the common dictionary
6. At most 8 same words for one term. More means the term should be split
7. After adding, look at the first document `llmw dict add` shows. If it is not the plan you meant, add again with a narrower word from that plan's title
