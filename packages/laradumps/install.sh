#!/usr/bin/env bash
# Instala el CLI de LaraDumps (laradumps-go) para uso local.
# Si se pasa un destino, compila el binario allí; si no, usa `go install` en el GOPATH.
# Uso: install.sh [version] [platform] [destino]
set -euo pipefail
version="${1:-}"; platform="${2:-}"; dest="${3:-}"
v="latest"
[ -n "$version" ] && v="v${version#v}"

if [ -n "$dest" ]; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL "https://github.com/laradumps/laradumps-go/archive/refs/tags/$v.tar.gz" -o "$tmp/src.tar.gz"
  tar -xzf "$tmp/src.tar.gz" -C "$tmp"
  (cd "$tmp"/laradumps-go-* && CGO_ENABLED=0 go build -trimpath -o "$dest" .)
  echo "✓ laradumps $v -> $dest"
else
  go install "github.com/laradumps/laradumps-go@$v"
  echo "✓ laradumps $v instalado en $(go env GOPATH)/bin"
fi
