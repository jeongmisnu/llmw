# Proposal: the viewer as a desktop app

[한국어](viewer-desktop-app.ko.md)

- Status: **draft** (open for discussion, nothing is decided)
- Scope: planning only. This proposal adds no code.

## Why

Today users read their wiki with `llmw serve --open`: llmw starts a small
web server on `127.0.0.1:8070` and opens the default browser. That works,
but it asks users to:

- keep a terminal open while they read,
- remember a command, a port, and sometimes `--wiki <path>`,
- find the right browser tab among their other tabs,
- deal with a port that is already in use.

Users who do not live in a terminal (the people llmw most wants to reach:
users who plan and decide, while AI writes) would rather double-click an
app. The goal is **an app window that shows the same viewer**, on macOS,
Windows and Linux, with no extra setup.

## What stays the same

These are not up for change in this proposal:

1. **Read-only.** The viewer never changes the wiki. Only AI changes it,
   through llmw. The desktop app adds no editing, no form that writes, and
   no "save" button. Native menus are for navigation only (open a wiki,
   reload, search, zoom).
2. **Local only.** Plans never leave the user's computer. The app makes no
   network request with wiki content, sends no telemetry, loads no remote
   fonts or scripts, and opens outside links in the system browser instead
   of inside the app window.
3. **One viewer.** The desktop app shows the same pages as `llmw serve`
   (`internal/viewer`). There is no second UI to keep in sync. Every viewer
   change (settings, previous versions, graph, themes) reaches both.
4. **The CLI stays simple.** `llmw` stays a pure Go binary built with
   `CGO_ENABLED=0`, so `go install` and `./build.sh` keep working for every
   platform from one machine. Desktop dependencies must not leak into it.

## Options

| | A. Wails (Go) | B. Tauri + llmw sidecar | C. Small webview binding | D. No app, better browser launch |
|---|---|---|---|---|
| Languages added | none (Go) | Rust + JS config | none (Go + cgo) | none |
| How the viewer is served | in process: the viewer's `http.Handler` is the app's asset handler, **no open port** | sidecar runs `llmw serve` on a loopback port, window points at it | in process or loopback port | loopback port, as today |
| macOS | WKWebView | WKWebView | WKWebView | user's browser |
| Windows | WebView2 | WebView2 | WebView2 | user's browser |
| Linux | WebKitGTK | WebKitGTK | WebKitGTK | user's browser |
| Menus, tray, file dialog | yes | yes | mostly no | no |
| Build | cgo on macOS and Linux, so one build per OS (CI matrix) | Rust toolchain per OS, plus one sidecar per target triple | cgo per OS | nothing new |
| Size (rough) | small (system webview) | small app + llmw sidecar | smallest | none |
| Maturity | v3.0.0 released 2026-10-26 after a long alpha/beta; v2 is the older stable line | Tauri 2 is stable and widely used | small projects, several forks | n/a |

Electron is left out: it ships a full browser engine (large downloads,
frequent security updates) for pages that already run in any webview.

### A. Wails (recommended to try first)

A new command, for example `cmd/llmw-desktop`, in **its own Go module**
(`desktop/go.mod`) so the CLI module never pulls in Wails or cgo. It imports
`internal/viewer` and hands the viewer's handler to Wails as the asset
server. Nothing listens on a port, so there is no port conflict and no
other local program can reach the viewer.

- First run: pick a wiki folder with a native dialog (or reuse the wiki
  that `llmw where` would find). Remember recent wikis.
- Menus: Open wiki…, Recent, Reload, Search (`/`), Graph, Zoom, Theme.
- Keep the existing Content-Security-Policy. The viewer's own `app.js` and
  `graph.js` run as they do in a browser.

Costs: macOS and Linux builds need cgo, so they are built on each OS (CI
matrix) rather than cross-compiled from one machine. Pin a Wails version
and test on all three webviews.

### B. Tauri + llmw sidecar

The app is a thin Tauri shell; the existing `llmw` binary is bundled as a
sidecar and started with `serve --addr 127.0.0.1:0`. No Go changes are
needed, but the project takes on Rust, a second build system, and a
sidecar per target triple. A loopback port is open while the app runs.
Worth it only if Wails falls short on one platform.

### C. Small webview binding

A Go binding to a minimal webview library gives a window and little else.
Smallest result, but no menus, tray or file dialog, and the maintained
bindings are small projects. Useful as a fallback.

### D. No app, better launch

Keep the browser, but make starting easier: `llmw serve --open` picks a
free port when 8070 is taken, opens the browser in an app-style window
where available, and an OS shortcut (`.app` / Start menu / `.desktop`
file) runs it. Cheapest, and worth doing regardless, but it is still a
browser tab and still needs a running process.

## Platforms

**Windows.** Windows 10 and 11 normally have the WebView2 runtime
installed; the installer should install it when missing. Ship amd64 and
arm64. Unsigned apps trigger SmartScreen warnings; code signing is an open
question (cost and who holds the certificate). Installer: NSIS or MSIX.
Wiki paths with spaces, non-ASCII names and drive letters must work.

**macOS.** Universal build (arm64 + amd64). Without an Apple Developer
account the app is not notarized and Gatekeeper blocks a plain
double-click; users would right-click → Open the first time. Ship as
`.dmg` or zipped `.app`.

**Linux.** Depends on the system WebKitGTK. Ship AppImage and `.deb`,
and document the package name to install on other distributions.

All three: no auto-update that runs without asking. If update checks are
added later, they are opt-in, fetch only the release list, and never send
anything about the wiki.

## Related viewer work

- **Read-only viewer decision.** This proposal keeps it as is (see
  "What stays the same").
- **Settings and previous versions.** Viewer settings should be stored
  the same way for both (in the viewer's own settings, not a desktop-only
  file). Previous versions come from llmw's local saves (`.llmw/saves`) and
  are shown read-only, so they work in the app unchanged.
- **Graph improvements.** The graph runs as JavaScript in the page. It
  must be tested in WKWebView, WebView2 and WebKitGTK, not only in Chrome.
- **Themes.** Themes are part of the viewer, so the app gets them for
  free. The app may follow the OS light/dark setting by default.

## Plan (if accepted)

1. Do option D's small fixes (free port, shortcut) — useful either way.
2. Prototype option A on macOS: open a wiki, browse, search, graph.
3. Run the prototype on Windows and Linux; note webview differences.
4. Decide A or B from what the prototype shows.
5. Packaging per OS, then a release.

## Open questions

1. One app with menus, or also a tray icon that keeps running?
2. Should the app open several wikis (window per wiki), or one at a time?
3. Code signing and notarization: pay for certificates, or ship unsigned
   with clear first-run steps?
4. Separate download (`llmw-desktop`) next to `llmw`, or one installer that
   installs both?
5. Should the app show "this wiki changed" live (watching files), or keep
   today's "reload to see changes"?
6. Minimum OS versions (for example Windows 10 22H2, macOS 12, a WebKitGTK
   version).

## References

- Wails releases: https://github.com/wailsapp/wails/releases
- Wails v3 changelog: https://v3.wails.io/changelog
- Tauri 2 sidecars: https://v2.tauri.app/develop/sidecar/
