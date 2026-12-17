# Viewing the wiki in a browser

**English** | [한국어](viewer.ko.md)

Users read; they don't edit. Writing goes through the AI and `llmw` so that front matter, indexes and history stay correct.

```sh
llmw serve --open          # http://127.0.0.1:8070/
```

Run it from anywhere inside the wiki, or pass `--wiki <path>`. What you get:

- **Home**: what needs your judgment (open questions and drafts from every project), recently changed documents, projects, and documents grouped by status
- **Documents**: rendered Markdown with working `[[ID]]` links, images from the wiki folder, front matter, table of contents, and "linked documents" (what it points to and what points to it)
- **Graph** (`/graph`): how documents connect, for the whole wiki, one scope, or centered on one document
- **Search**: multiple words (AND), filters by scope, type and status, with highlighting. Filters alone list every match. Press `/` anywhere to search

The server only answers `GET` and `HEAD` and reloads files on every refresh. It has no authentication, so keep it on `127.0.0.1` (`--addr` changes the address).

### Themes

You can change the viewer's colors, fonts, text size, density, widths and light/dark mode. Put `theme` lines in your user config (`~/.config/llmw/config`), or in the wiki's `.llmw/config` to suggest a look for everyone who opens that wiki. Your own config wins over the wiki's, and changes show on reload.

```
theme: paper                     # preset: default, paper, contrast, compact
theme.accent: #1d6b5f            # light mode colors: bg, panel, fg, muted, line, accent, code, ok, warn, info, off, bad, *-bg
theme.dark.accent: #7cc4b6       # the same names with dark. for dark mode
theme.font-size: 16px            # also font-body, font-mono, line-height, content-width, side-width
theme.density: compact           # or comfortable
theme.mode: auto                 # auto (follow the system), light or dark
theme.css: ~/.config/llmw/viewer.css   # your own CSS, read from this computer only
```

To change it without editing the file, open **theme** in the viewer's sidebar (preset, light/dark, text size, list spacing), or run `llmw theme paper --mode dark` or `llmw theme --set accent=#1d6b5f` in a terminal. Both write only these `theme` lines in your user config, never the wiki. The viewer saves only when it is open on this computer (`127.0.0.1`), and only from its own page.

`llmw serve --theme contrast` tries a preset for one run. Values are checked before use, fonts are referenced by name only, and `@import` and `url()` are removed from your CSS, so a theme never loads anything from outside. If a value is wrong or a color you set has low contrast (below WCAG AA), the viewer lists it at the bottom of each page. `llmw help serve` lists every key.
