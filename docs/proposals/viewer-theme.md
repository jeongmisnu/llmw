# Proposal: user-customizable themes for the local web viewer

[한국어](viewer-theme.ko.md)

- Status: proposal (open for discussion, nothing implemented)
- Scope: `llmw serve` (`internal/viewer`)
- Related: the settings screen being added to the viewer, the planned desktop app, the viewer's read-only rule

## Why

The viewer has one look. It follows the system light or dark setting and nothing else. Users read the wiki for long stretches, often next to an editor or terminal they have already tuned. They should be able to make the viewer match: a different accent, a larger or smaller text size, a denser list, their own font, or a fixed light or dark mode.

This should not turn the viewer into something users have to configure. The default stays as it is. Every setting is optional.

## Goals

- Change colors, fonts, text size, density and light/dark without editing llmw's source.
- A few built-in presets for users who just want to pick one.
- Keep the viewer read-only: choosing a theme never writes to the wiki.
- Keep the current security model: no inline styles, no outside resources, local only.
- Never let a theme make the viewer unreadable without the user being told.

## Non-goals

- Changing the layout or the page structure (which panels exist, what they show). Themes change how things look, not what is shown.
- Theme plugins with JavaScript.
- Downloading themes from the internet, or a theme gallery.
- Per-document styling from inside wiki documents.

## What can be customized

The viewer's `style.css` already keeps most colors in CSS variables (`--bg`, `--panel`, `--fg`, `--muted`, `--line`, `--accent`, `--code`, and the status colors `--ok`, `--warn`, `--info`, `--off`, `--bad` with their backgrounds). Sizes and fonts are still written directly in rules. The plan is to give everything a user might want to change a variable first, then let themes set those variables.

| Group | Variables (proposed names) | Notes |
| --- | --- | --- |
| Colors | `bg`, `panel`, `fg`, `muted`, `line`, `accent`, `code` | Separate values for light and dark |
| Status colors | `ok`, `warn`, `info`, `off`, `bad` and `*-bg` | Used by status badges and question counts |
| Fonts | `font-body`, `font-mono` | Names of fonts installed on the computer only |
| Text | `font-size` (base), `line-height` | Other sizes scale from the base with `em`/`rem` |
| Density | `density`: `comfortable` (default) or `compact` | Changes list row padding and gaps |
| Widths | `content-width`, `side-width` | Reading width for documents, sidebar width |
| Mode | `mode`: `auto` (default), `light`, `dark` | `auto` keeps following the system |

Three levels, from simplest to most flexible:

1. **Preset**: pick a built-in theme by name.
2. **Tokens**: override single variables from the table above.
3. **Custom CSS**: point to a local `.css` file for anything the tokens do not cover.

Each level is applied on top of the one before, so a user can pick a preset and change only the accent.

## Built-in presets

A small set, each a plain list of token values in the binary:

- `default`: today's look.
- `paper`: warmer background, serif body text, wider line height for long reading.
- `contrast`: high-contrast colors that meet WCAG AAA for body text.
- `compact`: default colors, compact density and smaller base size for large wikis.

Presets should look like ordinary reading tools. No gradients, no glow, no decorative cards or badge rows. A preset is only added when it serves a real reading need, not to fill out a list.

## How it is configured

Settings use the same `key: value` config files llmw already reads.

**User config** (`$XDG_CONFIG_HOME/llmw/config` or `~/.config/llmw/config`) is for personal taste and applies to every wiki the user opens:

```
theme: paper
theme.accent: #1d6b5f
theme.dark.accent: #7cc4b6
theme.font-size: 16px
theme.density: compact
theme.css: ~/.config/llmw/viewer.css
```

**Wiki config** (`<wiki>/.llmw/config`) can set a default look for everyone who opens that wiki, for example a team's wiki. It uses the same keys.

**Command line**: `llmw serve --theme <preset>` for trying a preset once.

Order, first wins:

1. `--theme` flag
2. User config
3. Wiki config
4. Built-in `default`

The user's own config comes before the wiki's because the look is a personal preference: a team can suggest a theme, but a user who needs larger text or more contrast should always get it. Values merge key by key, so a wiki can set the accent and a user can still set only the font size.

`theme.css` is read from the local disk only. A relative path in the wiki config is resolved from the wiki root; in the user config, from the config folder.

## How it is applied

- The server builds the theme once when it starts and again on reload, and serves it as `/static/theme.css`, loaded right after `style.css`. Nothing is inlined into the HTML.
- Token values become CSS custom properties in `:root` (and in a `prefers-color-scheme: dark` block, or on `:root` directly when `mode` is fixed).
- The custom CSS file, if any, is appended after the tokens.
- Changes to the config or the CSS file show up on reload, the same way wiki files do today.

## Security

The viewer's Content-Security-Policy stays as it is (`default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self'; ...`).

- **Token values are validated**, not copied. Each token has a type: color (`#rgb`, `#rrggbb`, `rgb()`, `hsl()`), length (number with `px`, `rem`, `em`, `ch`), number, keyword (`compact`, `auto`, ...), or font list (names made of letters, digits, spaces, hyphens, quotes and commas). Anything else is rejected with a warning, so a value cannot close the declaration and inject other rules.
- **No outside resources.** Fonts are referenced by name only; llmw does not download fonts. `url()` and `@import` in the custom CSS are stripped with a warning. The CSP would block them anyway, but stripping them gives a clear message instead of a silent failure.
- **Local fonts from files** (a `.woff2` next to the theme) are not supported at first. Supporting them would need `font-src 'self'` and a served theme folder. Listed under open questions.
- **No JavaScript in themes.** Themes are CSS only.
- **Local only.** Nothing about the theme leaves the computer, and the server still binds to `127.0.0.1` by default.

## Accessibility

- **Contrast check.** When the theme is built, llmw checks `fg` on `bg`, `muted` on `bg` and `panel`, `accent` on `bg`, and each status color on its background against WCAG AA (4.5:1 for text). A failing pair is listed as a warning in the viewer's warnings area and on the settings screen, with the measured ratio. The theme is still applied; the user decides.
- **Focus stays visible.** The focus outline uses `accent`; if `accent` fails contrast, the outline falls back to `fg`.
- **Text size scales.** Sizes are moved to `rem`/`em` so browser zoom and the `font-size` token scale the whole page.
- **System settings are respected.** `prefers-reduced-motion` and `forced-colors` (Windows high-contrast) keep working; in `forced-colors` mode the theme's colors are not applied.
- **Status is not color alone.** Badges keep their text label, so a theme that changes status colors does not hide status.

## Settings screen

A settings screen is being added to the viewer in separate work. Themes add an **Appearance** section to it:

- The active preset and where each value came from (flag, user config, wiki config, default).
- A short sample: heading, paragraph, link, code, each status badge, a list row. This shows the current theme at a glance.
- Contrast warnings, if any.
- The config lines that would produce the current look, ready to copy.

Following the viewer's read-only rule, the settings screen does not save anything. To change a theme, the user edits the config file or asks their AI to. The section shows the file path and the exact lines.

An optional later step: a preset picker on the settings screen that stores the choice in the browser only (`localStorage`, through `app.js`). This writes nothing to the wiki or to the config files, so it may fit the read-only rule, but it creates a second place where the theme is set. Listed under open questions.

## Desktop app

A desktop version of the viewer is also being planned. It should read the same config keys and the same `theme.css`, so a user sets their theme once.

## Implementation steps

1. Move hard-coded sizes, widths and fonts in `style.css` to variables, without changing how anything looks. A screenshot comparison or a test of computed values confirms nothing moved.
2. Add the theme builder: read config, merge by priority, validate, run the contrast check, serve `/static/theme.css`.
3. Add the presets.
4. Add `theme.css` support with `url()`/`@import` stripping.
5. Add the Appearance section once the settings screen exists.
6. Document the keys in `llmw help serve`, both READMEs, and the Korean translation.

Each step can ship alone. Steps 1 and 2 are enough for users who only want to change colors and size.

## Open questions

1. Should the user config beat the wiki config, as proposed, or should a wiki be able to lock its look?
2. Is a browser-only preset picker (`localStorage`) acceptable under the read-only rule, or should the config file be the only place?
3. Should local font files be supported (`font-src 'self'`), or are installed fonts enough?
4. Which presets are worth shipping? Is four too many?
5. Should `llmw check` also report theme problems (bad values, low contrast), or only the viewer?
6. Should the graph view get its own tokens (node and edge colors), or reuse `accent`, `line` and `muted`?
