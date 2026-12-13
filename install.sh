#!/bin/sh
# Install llmw on macOS or Linux with one line:
#
#   curl -fsSL https://raw.githubusercontent.com/jeongmisnu/llmw/main/install.sh | sh
#
# It downloads the right build from GitHub Releases, checks it against SHA256SUMS,
# and puts it in ~/.local/bin (no sudo). Run it again to update.
#
# Settings (environment variables):
#   LLMW_VERSION=v0.1.0-beta.1   install this release (default: the newest, betas included)
#   LLMW_INSTALL_DIR=/some/dir   install here (default: ~/.local/bin)
set -eu

REPO="jeongmisnu/llmw"
VERSION="${LLMW_VERSION:-}"
DIR="${LLMW_INSTALL_DIR:-$HOME/.local/bin}"

say() { printf '%s\n' "$*"; }
fail() { printf 'llmw install: %s\n' "$*" >&2; exit 1; }

if command -v curl >/dev/null 2>&1; then
	fetch() { curl -fsSL "$1"; }
	download() { curl -fsSL -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
	fetch() { wget -qO- "$1"; }
	download() { wget -qO "$2" "$1"; }
else
	fail "needs curl or wget"
fi

case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	MINGW* | MSYS* | CYGWIN*) fail "on Windows, run in PowerShell: irm https://raw.githubusercontent.com/$REPO/main/install.ps1 | iex" ;;
	*) fail "no build for $(uname -s); see https://github.com/$REPO#install" ;;
esac
case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "no build for CPU $(uname -m); see https://github.com/$REPO#install" ;;
esac
# A shell running under Rosetta on an Apple silicon Mac reports x86_64; use the native build.
if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
	arch=arm64
fi

if [ -z "$VERSION" ]; then
	# The newest release, pre-releases included (only betas exist so far).
	VERSION=$(fetch "https://api.github.com/repos/$REPO/releases?per_page=1" |
		sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1) || true
	[ -n "$VERSION" ] || fail "could not find the newest release; set LLMW_VERSION, for example LLMW_VERSION=v0.1.0-beta.1"
fi
case "$VERSION" in v*) ;; *) VERSION="v$VERSION" ;; esac

file="llmw-$os-$arch"
base="https://github.com/$REPO/releases/download/$VERSION"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

say "Downloading llmw $VERSION ($os/$arch)..."
download "$base/$file" "$tmp/$file" || fail "could not download $base/$file"
download "$base/SHA256SUMS" "$tmp/SHA256SUMS" || fail "could not download $base/SHA256SUMS"

want=$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")
[ -n "$want" ] || fail "$file is not listed in SHA256SUMS"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$file" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
	got=$(shasum -a 256 "$tmp/$file" | awk '{ print $1 }')
else
	fail "needs sha256sum or shasum to check the download"
fi
[ "$got" = "$want" ] || fail "checksum mismatch for $file (got $got, want $want); nothing was installed"

mkdir -p "$DIR" || fail "could not create $DIR"
chmod +x "$tmp/$file"
# Move into place in one step, so a running llmw is never left half-written.
mv -f "$tmp/$file" "$DIR/llmw.new" && mv -f "$DIR/llmw.new" "$DIR/llmw" || fail "could not write $DIR/llmw"

say "Installed $("$DIR/llmw" --version 2>/dev/null || echo llmw) to $DIR/llmw"

case ":$PATH:" in
	*":$DIR:"*)
		say ""
		say "Next: llmw init --wiki ~/my-wiki   (or just run: llmw)"
		;;
	*)
		case "${SHELL:-}" in
			*/zsh) rc="~/.zshrc" ;;
			*/bash) rc="~/.bashrc" ;;
			*/fish) rc="" ;;
			*) rc="~/.profile" ;;
		esac
		say ""
		say "$DIR is not on your PATH yet. Add it, then open a new terminal:"
		if [ -z "$rc" ]; then
			say "  fish_add_path $DIR"
		else
			say "  echo 'export PATH=\"$DIR:\$PATH\"' >> $rc"
		fi
		say ""
		say "Then: llmw init --wiki ~/my-wiki   (or just run: llmw)"
		;;
esac
