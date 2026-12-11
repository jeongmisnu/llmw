#!/bin/sh
# Build llmw for Linux, macOS and Windows into dist/ (runs go vet and tests first).
# Usage: ./build.sh
set -eu
cd "$(dirname "$0")"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo dev)
go vet ./...
go test ./...
mkdir -p dist
for target in linux/amd64 linux/arm64 darwin/arm64 darwin/amd64 windows/amd64 windows/arm64; do
  os=${target%/*}; arch=${target#*/}
  ext=; [ "$os" = windows ] && ext=.exe
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X github.com/jeongmisnu/llmw/internal/app.Version=$VERSION" \
    -o "dist/llmw-$os-$arch$ext" ./cmd/llmw
done
ls -l dist/
