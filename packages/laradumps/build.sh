#!/usr/bin/env bash
# Compila el CLI de LaraDumps (laradumps-go) desde el código fuente.
# El repo upstream no publica assets binarios (solo tags vX.Y.Z), por eso se compila.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://github.com/laradumps/laradumps-go/archive/refs/tags/v${version}.tar.gz" -o "$tmp/src.tar.gz"
tar -xzf "$tmp/src.tar.gz" -C "$tmp"
cd "$tmp"/laradumps-go-*
CGO_ENABLED=0 go build -trimpath -o "$dest" .
echo "✓ laradumps $version $platform -> $dest"
