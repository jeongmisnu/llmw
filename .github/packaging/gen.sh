#!/bin/sh
# Write a Homebrew formula and winget manifests for one release, from its SHA256SUMS.
# release.yml runs this after building, so every release carries files ready for
# a Homebrew tap and for a winget-pkgs submission.
#
# Usage: .github/packaging/gen.sh <tag> <dir with SHA256SUMS> [out dir, default: same dir]
set -eu

TAG=$1
SUMS="$2/SHA256SUMS"
OUT=${3:-$2}
VERSION=${TAG#v}
REPO=jeongmisnu/llmw
BASE="https://github.com/$REPO/releases/download/$TAG"
DESC="Memory of plans and decisions for AI coding tools, in a Markdown wiki"
ID=jeongmisnu.llmw
MV=1.6.0

sum() {
	s=$(awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$SUMS")
	[ -n "$s" ] || { echo "gen.sh: $1 is not in $SUMS" >&2; exit 1; }
	printf '%s' "$s"
}

mkdir -p "$OUT"

# Homebrew: installs the prebuilt binary, so Go is not needed.
cat > "$OUT/llmw.rb" <<EOF
class Llmw < Formula
  desc "$DESC"
  homepage "https://jeongmisnu.github.io/llmw/"
  version "$VERSION"
  license "MIT"

  on_macos do
    on_arm do
      url "$BASE/llmw-darwin-arm64"
      sha256 "$(sum llmw-darwin-arm64)"
    end
    on_intel do
      url "$BASE/llmw-darwin-amd64"
      sha256 "$(sum llmw-darwin-amd64)"
    end
  end

  on_linux do
    on_arm do
      url "$BASE/llmw-linux-arm64"
      sha256 "$(sum llmw-linux-arm64)"
    end
    on_intel do
      url "$BASE/llmw-linux-amd64"
      sha256 "$(sum llmw-linux-amd64)"
    end
  end

  def install
    bin.install Dir["llmw-*"].first => "llmw"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/llmw --version")
  end
end
EOF

# winget: a portable package (one exe, no installer); winget puts it on PATH as "llmw".
up() { printf '%s' "$1" | tr 'a-f' 'A-F'; }
cat > "$OUT/$ID.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $MV
EOF
cat > "$OUT/$ID.locale.en-US.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
PackageLocale: en-US
Publisher: jeongmisnu
PublisherUrl: https://github.com/jeongmisnu
PackageName: llmw
PackageUrl: https://jeongmisnu.github.io/llmw/
License: MIT
LicenseUrl: https://github.com/$REPO/blob/$TAG/LICENSE
ShortDescription: $DESC
Moniker: llmw
Tags:
- ai
- cli
- wiki
- markdown
ReleaseNotesUrl: https://github.com/$REPO/releases/tag/$TAG
ManifestType: defaultLocale
ManifestVersion: $MV
EOF
cat > "$OUT/$ID.installer.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.$MV.schema.json
PackageIdentifier: $ID
PackageVersion: $VERSION
InstallerType: portable
Commands:
- llmw
Installers:
- Architecture: x64
  InstallerUrl: $BASE/llmw-windows-amd64.exe
  InstallerSha256: $(up "$(sum llmw-windows-amd64.exe)")
- Architecture: arm64
  InstallerUrl: $BASE/llmw-windows-arm64.exe
  InstallerSha256: $(up "$(sum llmw-windows-arm64.exe)")
ManifestType: installer
ManifestVersion: $MV
EOF

echo "wrote $OUT/llmw.rb and $OUT/$ID{,.locale.en-US,.installer}.yaml"
