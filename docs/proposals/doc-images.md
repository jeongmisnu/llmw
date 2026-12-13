# Proposal: images in wiki documents

[한국어](doc-images.ko.md)

- Status: proposal (open for discussion, nothing implemented)
- Scope: `internal/store` (saves), `internal/viewer` (rendering and serving), `internal/wiki` (check), `internal/app` (save, diff, restore, renumber, show, context, guide)
- Related: the viewer's read-only rule and CSP, the history page, Windows support

## Why

A wiki document is text only today. Some things are much clearer as a picture: a screen layout, a diagram someone drew by hand, an error dialog, a chart. Right now a user has to keep those somewhere else and describe them in words, and the description drifts from the picture.

There are three gaps:

- `llmw save` tracks only `.md` files (`store.Tracked`), so an image in the wiki folder is never versioned. `diff`, `restore` and the history page do not know it exists.
- The viewer renders `![alt](x.png)` as a `!` followed by a link to nothing, because `RelLink` only resolves `.md` targets. There is no route that serves an image.
- AI agents have no way to know a document has images, and nothing tells them how to add one.

## Goals

- Documents reference images with plain Markdown, readable in any editor or on any Markdown host.
- Images are saved, diffed and restored together with documents, in the same `.llmw` store, without git.
- The viewer shows images, from the wiki folder only, without weakening its security headers.
- Agents learn that images exist without spending tokens on them, and can open them if they can read images.
- `llmw check` catches broken image references the same way it catches broken links.
- Works the same on macOS, Linux and Windows.

## Non-goals

- Loading images from the internet in the viewer.
- Image editing, resizing or format conversion inside llmw.
- llmw calling a model to describe images. llmw never calls a model.
- Video, audio, PDF or other attachments. The design should not block them later, but they are out of scope here.

## How a document references an image

Standard Markdown image syntax with a path relative to the document file:

```markdown
![Login screen after the error: the Retry button is greyed out](../assets/SPEC-login-error.png)
```

- **Where files live:** an `assets/` folder in each scope. Common scope: `<wiki>/assets/`. Project scope: `<wiki>/projects/<key>/assets/`. Documents in `decisions/`, `specs/`, `questions/`, `archive/` and the other kind folders are all one level below the scope root, so the reference is always `../assets/<name>` and does not change when a document is archived.
- **Names:** `<DOC-ID>-<short-slug>.<ext>`, for example `SPEC-login-error.png` or `ADR-0012-flow.png`. The prefix makes the owner obvious and lets `renumber` find the images of a document. An image used by several documents keeps the name of the first one.
- **Paths:** always `/`, never `\`, even on Windows. No `..` that leaves the wiki, no absolute paths, no `file:` or `data:` URLs.
- **Formats:** PNG, JPEG, GIF and WebP. SVG is an open question (see below).
- **Alt text is required.** It is what agents and screen readers get, so it should say what the image shows, not "screenshot".
- **Remote images** (`![x](https://...)`) are allowed in the text but never loaded: the viewer shows them as an outside link and `check` warns.

### Adding an image

Agents write the wiki only through llmw, so adding an image should too:

```
llmw attach <ID> <file> [--alt "text"] [--name slug]
```

It copies the file into the document's scope `assets/` folder with the name above, checks the format and the size limit, and prints the Markdown line to paste (or, with `--alt`, appends it to the document body through the normal edit path). Users can also drop a file into `assets/` by hand; `save` and `check` treat both the same.

## Saving and versions

- `store.Tracked` accepts the image extensions in addition to `.md`. Dot-folders and macOS `._` files stay excluded. Image files are tracked anywhere outside dot-folders, not only in `assets/`, so a misplaced file is still versioned and `check` points at it.
- Images go into `.llmw/objects` like documents. Objects are addressed by SHA-256, so the same image saved twice, or used under two names, is stored once.
- Objects stay gzip-compressed for one simple format. Gzip gains little on PNG or JPEG, but the cost is small and readers stay unchanged.
- **Size limit:** default 5 MB per image, set with `image_max_mb` in `.llmw/config`. `save` stops before writing anything when a file is over the limit, names the file and tells the user how to shrink it or raise the limit. `status` reports the wiki's total image size so growth is visible.
- The save record lists image files with `A`/`M`/`D` and their hash, like documents.

## Diff, restore, renumber, archive

- **diff:** images show as one line, not a text diff: `M assets/SPEC-login-error.png  212 KB → 180 KB`. `diff <ID>` also lists changes to images the document references.
- **restore:** `restore <path>` works for an image like for any file. `restore <ID>` restores the document and also the images it referenced at that save, if they are missing or different now; it lists them first. An image still used by another document at its current version is not touched, and the output says so.
- **History page:** a past version of a document shows the images as they were at that save, served from the store (`/a/<path>?save=N`).
- **renumber:** when a document's number changes, images named with the old ID are renamed to the new ID, and references are rewritten in every document, the same way `renumber` rewrites `[[ID]]` links today.
- **archive:** the image stays where it is; the `../assets/` path still works.

## Viewer

- **Rendering:** the Markdown renderer handles `![alt](path)` before ordinary links and outputs `<img src="/a/<scope-relative path>" alt="..." loading="lazy">`. Images scale to the content width; clicking opens the full-size image. A missing image renders as a marked box with the alt text and "missing image", like a broken `[[link]]`.
- **New route:** `GET /a/{path...}`, read-only like the rest of the viewer. It serves a file only when:
  - the cleaned path has an allowed image extension,
  - no path part starts with `.`,
  - the real path, after resolving symlinks, is inside the wiki root (the same check `/raw/` already does),
  - the file is under the size limit.
- **Headers:** `Content-Type` is set from the extension, never sniffed; `X-Content-Type-Options: nosniff` stays. The page CSP keeps `img-src 'self'`, so outside images cannot load and no CSP change is needed. Image responses also get `Content-Security-Policy: default-src 'none'; sandbox` so an image opened directly cannot run anything.
- **Local only:** the viewer still listens on `127.0.0.1` by default. Nothing is sent anywhere.

## What agents get

Images must not cost tokens unless an agent asks for them.

- **context:** no image content and no list. At most a count per scope in the summary line when a scope has images (`12 docs, 3 images`).
- **show:** after the front matter, one line per image: path, size and alt text. `--full` prints the body as written, which already contains the alt text.
- **show --images:** prints the absolute file paths only, so an agent that can read images opens the files itself with its own tools. llmw never sends image data to a model.
- **Describing images:** the alt text is the description. `guide` tells agents to write alt text that says what matters in the picture, and to put anything a decision depends on in the text too, because not every agent can see images. llmw does not generate or store machine descriptions.

## `llmw check`

| Problem | Level |
| --- | --- |
| Referenced image file does not exist | error |
| Path leaves the wiki, is absolute, or uses `file:`/`data:` | error |
| Unsupported format | error |
| File over the size limit | error |
| Missing or empty alt text | warning |
| Path uses `\` | warning (with the fixed path) |
| Remote image (`http(s)://`) | warning |
| Two image paths that differ only in letter case | warning |
| Image file not referenced by any document | warning with `--strict` |

`check` keeps changing no files.

## Windows

- References are always written with `/`. llmw converts with `filepath.FromSlash` only when it touches the disk. `attach` writes `/`; `check` flags `\` and prints the fixed path.
- Windows and default macOS file systems ignore letter case, Linux does not. `check` warns about names that differ only in case, and `attach` refuses to create one.
- `attach` refuses names Windows cannot hold (`CON`, `NUL`, trailing dot or space, `<>:"|?*`).
- The Windows CI job covers `attach`, `save`, `restore` and the `/a/` route with a nested path.

## Security summary

- Only files inside the wiki root, with allowed image extensions, are served or saved.
- No outside loads (`img-src 'self'`), no `data:` URLs, no sniffing, image responses sandboxed.
- Alt text and paths are HTML-escaped in the renderer.
- Size limits on save and on serving.

## Implementation steps

1. Viewer: `![alt](path)` rendering, the `/a/` route with its checks and headers, missing-image display. Tests for path escapes, symlinks and dot-folders.
2. Store: track image extensions, size limit in `save`, image lines in the save record. Tests that old wikis load unchanged.
3. `check` rules from the table above.
4. `diff`/`restore`/`renumber` image handling, history page images from the store.
5. `attach`, `show` image lines and `--images`, the `context` count, `guide` text.
6. Help text and both READMEs, Korean translation, Windows CI cases.

Steps 1 and 2 are useful alone: images show in the viewer and are versioned.

## Open questions

1. **Where images live.** One `assets/` folder per scope (proposed), a folder per document, or anywhere next to the document?
2. **SVG.** Allow it (served sandboxed, never inlined), or leave it out at first because it is a script-capable format?
3. **Size limit.** Is 5 MB per image right? Should `save` stop on a large file (proposed) or skip it with a warning?
4. **`llmw attach`.** Is a new command worth it, or is "copy into `assets/` and save" enough?
5. **Finished documents.** Changing an image that a finished document uses changes what the document says. Should it need the user's approval (`--approved`), like a text change?
6. **Remote images.** Never load them (proposed), or allow an opt-in setting?
7. **Descriptions for agents.** Alt text only (proposed), or a separate optional description field that agents fill in after looking at the image?
8. **Unused images.** Only warn under `--strict` (proposed), or also offer a cleanup command?

## Recommendation

Do steps 1 and 2 first with per-scope `assets/`, PNG/JPEG/GIF/WebP only, a 5 MB limit that stops `save`, and no remote loading. Those choices are the safest and the easiest to loosen later. Decide SVG, approval for finished documents and `attach` after users have tried images in a real wiki.
