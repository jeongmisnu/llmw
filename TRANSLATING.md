# Translating llmw

**English** | [한국어](TRANSLATING.ko.md)

`llmw` shows its help, messages, errors and web viewer in the user's language.
English is the source language. Every other language lives in a few plain text files,
so you can fix a translation or add a language without touching the Go code.

## What gets translated

| Part | Translated | Where |
| --- | --- | --- |
| Help (`llmw help`, `llmw <command> --help`) | yes | `internal/app/help/<lang>/` |
| Messages, warnings, errors | yes | `internal/i18n/locales/<lang>.po` |
| Web viewer (`llmw serve`) | yes | `internal/i18n/locales/<lang>.po` |
| AI guide (`llmw guide`), session context (`llmw context`) | not yet | `internal/app/guide/`, `internal/app/context.go` |
| What llmw writes into the wiki (templates, `INDEX.md`, change history, the `AGENTS.md` block) | not yet | `internal/wiki/`, `example/` |

The last two rows belong to a wiki, not to a user: a wiki shared by several users must not
change its document format with each user's language. They will get a per-wiki language
setting later. Until then, please leave them as they are.

## How llmw picks the language

The first one that is set wins:

1. `--lang <code>`
2. the `LLMW_LANG` environment variable
3. a `lang: <code>` line in `~/.config/llmw/config` (or `$XDG_CONFIG_HOME/llmw/config`)
4. the system locale: `LC_ALL`, `LC_MESSAGES`, `LANG` (`ko_KR.UTF-8` → `ko`)
5. English

A language code is the two-letter [ISO 639-1](https://en.wikipedia.org/wiki/List_of_ISO_639-1_codes) code (`ko`, `ja`, `de`).
A language counts as supported when `internal/i18n/locales/<code>.po` exists.
`llmw where` shows which language is in use and why.

## Files

```
internal/i18n/
  i18n.go              picks the language, looks messages up (T)
  locales/ko.po        Korean messages
internal/app/help/
  en/overview.txt      llmw help
  en/commands.txt      llmw help <command>, one section per command
  ko/overview.txt
  ko/commands.txt
```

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
  (`llmw sync`, `--approved`, `PROJECT.md`, `ADR-0001`).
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

## Adding a language

Say you are adding Japanese (`ja`):

1. Copy the Korean file as a starting point and clear the translations:
   ```sh
   sed 's/^msgstr ".*"$/msgstr ""/' internal/i18n/locales/ko.po > internal/i18n/locales/ja.po
   ```
   (Multi-line `msgstr` entries need their continuation lines removed by hand.)
2. Fill in every `msgstr`.
3. Copy `internal/app/help/en/` to `internal/app/help/ja/` and translate both files.
4. Add the language to the `Languages:` line in the `== lang` section of every `help/<lang>/commands.txt`,
   and to the language notes in `README.md` and `README.ko.md`.
5. Run the checks below, then try it: `go run ./cmd/llmw --lang ja help`.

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
- Do not translate what llmw writes into wiki files or what only the AI reads (see the table above).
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
- a message wrapped in `T(...)`, a `usage:`/`summary:` string, or a `{{t "..."}}` in a template has no translation in some `.po` file
- a `.po` file has a `msgid` that the code no longer uses
- a translation's printf verbs differ from the English ones
- a help language is missing a command, an option of a command, or a section that English has
- `llmw --lang en help` shows any Korean

To look at the output, run llmw with the language you are working on:

```sh
go run ./cmd/llmw --lang ko help sync
go run ./cmd/llmw --lang ko --wiki example status
go run ./cmd/llmw --lang ko --wiki example serve --open
```

## Style

- Write for users, not for developers: short, plain sentences.
- Say "the user", not "the human" or "a person". In Korean, use 사용자.
- Prefer the words the help already uses for llmw ideas (finished document, wording fix, scope, front matter),
  so that the same idea has the same name everywhere. In Korean: 끝맺은 문서, 표기 수정, 범위, 머리말.
