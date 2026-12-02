#!/usr/bin/env bash
# Compila el publicador de binarios para todas las plataformas en ./dist.
set -euo pipefail
cd "$(dirname "$0")"
go test ./...
mkdir -p dist
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
  os=${t%/*}; arch=${t#*/}; ext=""; [[ $os == windows ]] && ext=".exe"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=${DEVENV_VERSION:-0.3.0}" \
    -o "dist/devenv-$os-$arch$ext" ./cmd/devenv
  echo "✓ dist/devenv-$os-$arch$ext"
done
