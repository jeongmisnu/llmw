#!/bin/sh
# Build llmw and put the binaries into a wiki clone at <wiki>/cli/bin, with launchers
# that pick the right binary for the machine: cli/bin/llmw (sh: macOS, Linux, Git Bash on
# Windows) and cli/bin/llmw.cmd (Windows Command Prompt and PowerShell). Commit cli/bin in the wiki so cloud
# sessions and hooks can run llmw without Go (the hook and AGENTS.md look for cli/bin/llmw).
# Usage: ./vendor.sh <wiki-folder>
# Run it again after pulling a new llmw to update the binaries.
set -eu
if [ $# -ne 1 ]; then
  echo "usage: ./vendor.sh <wiki-folder>" >&2
  exit 2
fi
here=$(cd "$(dirname "$0")" && pwd)
wiki=$(cd "$1" && pwd)
if [ ! -d "$wiki/.llmw" ]; then
  echo "vendor.sh: $wiki is not a wiki root (no .llmw/ folder; run llmw init there first)" >&2
  exit 1
fi
"$here/build.sh"
mkdir -p "$wiki/cli/bin"
cp "$here"/dist/llmw-* "$wiki/cli/bin/"
cat > "$wiki/cli/bin/llmw" <<'LAUNCHER'
#!/bin/sh
# Run the llmw binary for this machine. Exit quietly if there is none, so hooks never block a session.
dir=$(dirname "$0")
case "$(uname -s)-$(uname -m)" in
  Linux-x86_64) bin=llmw-linux-amd64 ;;
  Linux-aarch64|Linux-arm64) bin=llmw-linux-arm64 ;;
  Darwin-arm64) bin=llmw-darwin-arm64 ;;
  Darwin-x86_64) bin=llmw-darwin-amd64 ;;
  MINGW*-x86_64|MSYS*-x86_64|CYGWIN*-x86_64) bin=llmw-windows-amd64.exe ;;
  MINGW*-aarch64|MSYS*-aarch64|CYGWIN*-aarch64|MINGW*-arm64|MSYS*-arm64) bin=llmw-windows-arm64.exe ;;
  *) exit 0 ;;
esac
exec "$dir/$bin" "$@"
LAUNCHER
# Windows launcher (CRLF line endings for cmd.exe)
printf '%s\r\n' \
  '@echo off' \
  'rem Run the llmw binary for this machine. Exit quietly if there is none, so hooks never block a session.' \
  'setlocal' \
  'set "bin=llmw-windows-amd64.exe"' \
  'if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" set "bin=llmw-windows-arm64.exe"' \
  'if /i "%PROCESSOR_ARCHITEW6432%"=="ARM64" set "bin=llmw-windows-arm64.exe"' \
  'if not exist "%~dp0%bin%" exit /b 0' \
  '"%~dp0%bin%" %*' > "$wiki/cli/bin/llmw.cmd"
chmod +x "$wiki/cli/bin/llmw" "$wiki"/cli/bin/llmw-*
echo "updated $wiki/cli/bin: llmw $(git -C "$here" describe --tags --always --dirty 2>/dev/null || echo dev)"
