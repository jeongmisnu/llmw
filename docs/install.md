# Install and update llmw

**English** | [한국어](install.ko.md)

## Install

`llmw` is a single program file with nothing else to install.

**One line** (recommended). It picks the build for your computer from the [Releases page](https://github.com/jeongmisnu/llmw/releases), checks it against `SHA256SUMS`, and installs it for your user only (no administrator password). Run the same line again to update.

macOS and Linux (installs to `~/.local/bin`):

```sh
curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
```

Windows, in PowerShell (installs to `%LOCALAPPDATA%\Programs\llmw` and adds it to your `PATH`; open a new terminal afterwards):

```powershell
irm https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.ps1 | iex
```

The newest release is installed, betas included. To pick one, set `LLMW_VERSION` (`curl ... | LLMW_VERSION=v0.1.0-beta.2 sh`, or `$env:LLMW_VERSION='v0.1.0-beta.2'` in PowerShell first). `LLMW_INSTALL_DIR` changes the folder. If the folder is not on your `PATH`, the script prints the line to add. You can read both scripts before running them: [install.sh](../install.sh), [install.ps1](../install.ps1).

**Homebrew** (macOS and Linux): `brew install jeongmisnu/tap/llmw`, and `brew upgrade llmw` to update.

**Download a build yourself.** Each release on the [Releases page](https://github.com/jeongmisnu/llmw/releases) has ready-made files for macOS, Linux and Windows, and `SHA256SUMS` to check them. Releases marked **Pre-release** are betas.

1. Pick the file for your computer: `llmw-darwin-arm64` (Mac with Apple silicon), `llmw-darwin-amd64` (Intel Mac), `llmw-linux-amd64`, `llmw-linux-arm64`, `llmw-windows-amd64.exe` (most Windows PCs), `llmw-windows-arm64.exe`.
2. Rename it to `llmw` (Windows: `llmw.exe`) and put it in a folder on your `PATH`, so that the [hooks](hooks.md#hooks) can find it.
3. On macOS and Linux, make it runnable: `chmod +x llmw`. On macOS, a file downloaded with a browser is blocked the first time; allow it with `xattr -d com.apple.quarantine llmw`.
4. Check: `llmw --version` shows the release, for example `llmw 0.1.0-beta.2`.

**With Go** (1.22+):

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest           # newest release
go install github.com/jeongmisnu/llmw/cmd/llmw@v0.1.0-beta.2    # one release
```

Or build from source:

```sh
git clone https://github.com/jeongmisnu/llmw
cd llmw
go run ./cmd/llmw help     # run without installing
./build.sh                 # vet, test, and build Linux, macOS and Windows binaries into dist/
./vendor.sh ~/my-wiki      # build, then copy the binaries and launchers into ~/my-wiki/cli/bin
```

Tests: `go test ./...`

### Updating llmw

A new `llmw` changes `llmw guide`, `llmw context`, help and checks at once. The text that `init` and `link` wrote into files does not change by itself: the `llmw` block in each linked repository's `AGENTS.md`, and the wiki's own `AGENTS.md`. Update it with:

```sh
cd ~/code/myapp && llmw upgrade --dry-run   # see what would change
llmw upgrade
```

`llmw` keeps every version of that text it has ever written, so it only replaces text that is exactly one of them. If you or another AI edited it, or the `<!-- llmw -->` marks do not pair up, `upgrade` leaves the file as it is and tells you; `llmw upgrade --show` prints the new text so you can merge it by hand. Text outside the block is never touched, and `llmw link` follows the same rule. When the text is an old version, `llmw context` says so in one line. Run `upgrade` once in each linked repository.

Version numbers follow [semantic versioning](https://semver.org). From 1.0.0 on, three things stay compatible within a major version: the wiki's files, the commands and options AI tools use (`context`, `find`, `show`, `new`, `set`, `fix`, `save`, `guide`), and the `<!-- llmw -->` block. A wiki records its file format in `.llmw/config` (`format: 1`; a wiki without the line is format 1). If a newer `llmw` ever changes the format, an older `llmw` (say, on another computer or inside an AI tool) still reads the wiki but refuses to change it until you update it. Every release is tested against wikis made by earlier releases. The viewer's settings page checks for a newer release when you press its button.

`upgrade` also brings the hooks up to date. A newer `llmw` may add a hook (such as the [memory reminder](ai-tools.md#keeping-plans-out-of-ai-memory)) or change a hook command, and the settings files written by `link` do not change by themselves. `upgrade` rewrites only llmw's own hook entries, for the AI tools listed in `.llmw-link` and tools whose settings already have an llmw hook (in the wiki: only tools that already have one). Your other hooks and settings stay. `llmw context` mentions old hooks in one line too. Codex asks you to trust a changed hook again in `/hooks`.

With the one-line installer, run the same line again, then `llmw upgrade` once in each linked repository.

With `go install`, updating is:

```sh
go install github.com/jeongmisnu/llmw/cmd/llmw@latest
cd ~/code/myapp && llmw upgrade   # once in each linked repository
```

### Windows

`llmw` runs on Windows 10 and 11 (x64; an ARM64 build is included too) in PowerShell, Command Prompt and Git Bash.

1. Install with the [one line](#install) in PowerShell (no Go needed). Or install Go from [go.dev/dl](https://go.dev/dl/), then in PowerShell:

   ```powershell
   go install github.com/jeongmisnu/llmw/cmd/llmw@latest
   llmw --version
   ```

   `go install` puts `llmw.exe` in `%USERPROFILE%\go\bin`, which the Go installer adds to `PATH`. If `llmw` is not found, open a new terminal.
2. Paths work either way: `llmw init --wiki C:\Users\me\my-wiki` or `llmw init --wiki ~/my-wiki` (`~` is your user folder, `C:\Users\<you>`). The settings file is `%USERPROFILE%\.config\llmw\config`.
3. To build from source, run `./build.sh` and `./vendor.sh` in Git Bash (comes with [Git for Windows](https://gitforwindows.org/)). `vendor.sh` adds `cli\bin\llmw.cmd`, so `cli\bin\llmw` works from PowerShell and Command Prompt too.

Session start hooks work on Windows as well (see [Hooks](hooks.md#hooks)).

### Coming from a version before 0.1.0-beta.1

Those versions ran `git pull` and `git push` in `llmw sync`, so a wiki with a remote was uploaded to it. That is gone: `llmw sync` has been removed and `llmw save` never leaves your computer. Check whether your wiki has a remote (`git -C <wiki> remote -v`), remove it or the remote copy if you did not want it there, and run `llmw import-git` once to keep your history.
