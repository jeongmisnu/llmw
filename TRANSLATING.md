# Translating llmw

**English** | [한국어](TRANSLATING.ko.md)

`llmw` has two languages:

- the **output language**, chosen by each user: help, messages, errors, web viewer
- the **wiki language**, chosen by each wiki: what llmw writes into the wiki and what the AI reads

English is the source language of both. Every other language lives in plain text files,
so you can fix a translation or add a language without touching the Go code.

## What gets translated

| Part | Language | Where |
| --- | --- | --- |
| Help (`llmw help`, `llmw <command> --help`) | output | `internal/app/help/<lang>/` |
| Messages, warnings, errors | output | `internal/i18n/locales/<lang>.po` |
| Web viewer (`llmw serve`) | output | `internal/i18n/locales/<lang>.po` |
| Document templates, AI guide (`llmw guide`), wiki entry file, `AGENTS.md` block | wiki | `internal/i18n/content/<lang>/*.md` |
| `INDEX.md`, change history, session context (`llmw context`), writing rule words | wiki | `internal/i18n/content/<lang>/wiki.po` |

The wiki language belongs to a wiki, not to a user: a wiki shared by several users must not
change its document format with each user's language.

## How llmw picks the output language

The first one that is set wins:

1. `--lang <code>`
2. the `LLMW_LANG` environment variable
3. a `lang: <code>` line in `~/.config/llmw/config` (or `$XDG_CONFIG_HOME/llmw/config`)
4. the system locale: `LC_ALL`, `LC_MESSAGES`, `LANG` (`ko_KR.UTF-8` → `ko`)
5. English

A language code is the two-letter [ISO 639-1](https://en.wikipedia.org/wiki/List_of_ISO_639-1_codes) code (`ko`, `ja`, `de`).
A language counts as supported when `internal/i18n/locales/<code>.po` exists.
`llmw where` shows which language is in use and why.

## The wiki language

It is the `lang:` line in `<wiki>/.llmw/config`. `llmw init --wiki` writes the output language there
(English if that language has no wiki pack). A wiki without the line is Korean, because wikis made
before languages existed were written in Korean. `llmw where` shows it.

The code finds parts of documents by their text: section names such as `## Alternatives considered`,
the `- Next:` line of a session log, the "Words not to use" column of `glossary.md`.
So a wiki pack's templates must use exactly the texts its `wiki.po` gives (a test checks this).
Change history is read in every language, so a wiki keeps working when its language changes.

## Files

```
internal/i18n/
  i18n.go              picks the language, looks messages up (T)
  locales/ko.po        Korean messages
  content/en/           English wiki pack (the source)
    templates/*.md     templates for llmw new (adr, q, spec, plan, log, project)
    guide.md rules.md  llmw guide, llmw guide rules
    AGENTS.md          entry file of a new wiki
    agents-block.md    block llmw link writes into a code repository's AGENTS.md ({{key}} = project key)
  content/ko/          Korean wiki pack: the same files, plus
    wiki.po            short wiki texts (English msgid → Korean)
  past/<lang>/         every version llmw ever wrote of AGENTS.md and agents-block.md, oldest first
    AGENTS/<n>.md      (llmw upgrade replaces only text that is exactly one of them)
    agents-block/<n>.md
internal/app/help/
  en/overview.txt      llmw help
  en/commands.txt      llmw help <command>, one section per command
  ko/overview.txt
  ko/commands.txt
```

When you change `content/<lang>/AGENTS.md` or `agents-block.md`, or add a language, copy the new text to `past/<lang>/AGENTS/` or `past/<lang>/agents-block/` under the next number. That lets `llmw upgrade` recognize the text users already have; a test tells you if you forget. Never delete old versions.

### Message files (`locales/<lang>.po`)

A small subset of the gettext PO format. Each entry maps an English message to its translation:

```po
# comment
msgid "%s: no history\n"
msgstr "%s: 이력 없음\n"
```

- `msgid` is the English text exactly as it appears in the code. Do not change it in a `.po` file.
- `msgstr` is your translation. Strings use Go escapes (`\n`, `\"`, `\t`).
  A long string may continue on the next lines, each holding only a quoted string.
- Keep every printf verb (`%s`, `%d`, `%q`, `%v`, `%w`) and the same number of each.
  The order of the verbs must stay the same as in the English text, so rephrase the sentence around them if needed.
- Keep leading and trailing spaces and `\n`: messages are often joined together.
- Keep command names, options, file names, IDs and anything in backticks as they are
  (`llmw save`, `--approved`, `PROJECT.md`, `ADR-0001`).
- An empty `msgstr ""` means "not translated yet"; llmw shows the English text.
- Some entries are usage lines with nothing to translate (`check [--strict]`). Copy them unchanged.

### Help files (`help/<lang>/`)

`overview.txt` is the text of `llmw help`. `commands.txt` holds one section per command,
each starting with a `== <command>` line. The section `== lang` is a help topic, not a command.

- Translate the prose. Keep the first line's shape: `llmw <command> — <one-line description>`.
- Keep the command lines in `overview.txt` as two spaces, the command name, then a space,
  because a test reads them.
- Keep every option (`--full`, `--approved`, ...) that the command's usage line has.
- A language without help files, or a section missing in one, falls back to English.

### Wiki packs (`content/<lang>/`)

- Translate every file of `content/en/`. Keep front matter keys, IDs, statuses, commands and `{{key}}` as they are;
  translate the comments after `#` in front matter, section names and hint text.
- `wiki.po` works like the message files. Some entries are comma-separated word lists that the writing rule
  check looks for (relative time words, pointing words, vague words). Write the words your language uses
  for those ideas; they need not be word-for-word translations. Words made of ASCII letters are matched as
  whole words, ignoring case; other words are matched as written.
- Section names in templates must equal the matching `wiki.po` texts (`Alternatives considered`, `Not doing`,
  `Content`, the `Alternative` table column, `- Next:`, the summary placeholders).
- Keep `rules.md` and `guide.md` short: the AI reads them, and every line costs tokens.

## Adding a language

Say you are adding Japanese (`ja`):

1. Copy the Korean file as a starting point and clear the translations:
   ```sh
   sed 's/^msgstr ".*"$/msgstr ""/' internal/i18n/locales/ko.po > internal/i18n/locales/ja.po
   ```
   (Multi-line `msgstr` entries need their continuation lines removed by hand.)
2. Fill in every `msgstr`.
3. Copy `internal/app/help/en/` to `internal/app/help/ja/` and translate both files.
4. Optional but welcome: a wiki pack. Copy `internal/i18n/content/en/` to `internal/i18n/content/ja/`,
   translate the files, and create `wiki.po` from `content/ko/wiki.po` the same way as in step 1.
5. Add the language to the `Languages:` line in the `== lang` section of every `help/<lang>/commands.txt`,
   and to the language notes in `README.md`, `README.ko.md`, `docs/usage.md` and `docs/usage.ko.md`.
6. Run the checks below, then try it: `go run ./cmd/llmw --lang ja help`, and for a wiki pack
   `go run ./cmd/llmw --lang ja init --wiki /tmp/ja-wiki`.

Nothing in the Go code needs to change: the `.po` file and the help folder are embedded into the binary when it is built.

## Changing or adding a message in the code

When you write Go code that prints something to a user:

- Write the message in English and wrap it in `T(...)`, with a constant string inside:
  ```go
  fmt.Fprintf(e.Out, T("%s: fixed%s\n"), ref, tag)
  return e.fail(fmt.Errorf(T("%s not found"), id))
  return e.fail(errors.New(T("id cannot be changed")))
  ```
  `T` is in each package (`internal/app/i18n.go` and friends) and calls `i18n.T`.
- Command `usage:` and `summary:` strings in `register(...)` are translated when printed; write them in English.
- In viewer templates, use `{{t "text"}}`, or `{{printf (t "%d item(s)") .N}}` for text with numbers.
- Call `T` when the message is printed, not in a package-level `var`: the language is chosen when llmw starts, after package variables are set.
- Text that llmw writes into a wiki or that the AI reads is a wiki text: wrap it in `C(...)` instead of `T(...)`
  and add it to every `content/<lang>/wiki.po`. Longer texts go in the pack's `.md` files.
- When you parse a wiki file, accept every language: `i18n.CAll(msg)` gives a text in all wiki languages.
- Add the new English message and its translation to every `locales/<lang>.po`.
  If you change an English message, change its `msgid` in every `.po` file too, and mark the translation for review
  if you cannot update it yourself (an empty `msgstr` falls back to English).
- If you add or change a command's help, update every `help/<lang>/` folder.

## Checks

```sh
go vet ./... && go test ./...
```

The tests fail when:

- a `.po` file does not parse, or has the same `msgid` twice
- a message wrapped in `T(...)`, a `usage:`/`summary:` string, or a `{{t "..."}}` in a template has no translation in some `locales/*.po`,
  or a `C(...)`/`CList(...)` text has none in some `content/*/wiki.po`
- a `.po` file has a `msgid` that the code no longer uses
- a wiki pack misses a file that English has, or its templates do not use its `wiki.po` section names
- a translation's printf verbs differ from the English ones
- a help language is missing a command, an option of a command, or a section that English has
- `llmw --lang en help` shows any Korean

To look at the output, run llmw with the language you are working on:

```sh
go run ./cmd/llmw --lang ko help save
go run ./cmd/llmw --lang ko init --wiki /tmp/llmw-ko   # a scratch wiki in that language
go run ./cmd/llmw --lang ko --wiki /tmp/llmw-ko status
go run ./cmd/llmw --lang ko --wiki /tmp/llmw-ko serve --open
```

## Style

- Write for users, not for developers: short, plain sentences.
- Say "the user", not "the human" or "a person". In Korean, use 사용자.
- Prefer the words the help already uses for llmw ideas (finished document, wording fix, scope, front matter),
  so that the same idea has the same name everywhere. In Korean: 끝맺은 문서, 표기 수정, 범위, 머리말.
