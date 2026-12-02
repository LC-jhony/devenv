#!/usr/bin/env bash
# Compila Node.js desde el código fuente oficial para la plataforma indicada.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

# Descarga el tarball de fuentes de nodejs.org y compila.
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://nodejs.org/dist/v${version}/node-v${version}.tar.gz" -o "$tmp/node.tar.gz"
tar -xzf "$tmp/node.tar.gz" -C "$tmp"
cd "$tmp"/node-v"$version"
./configure --prefix="$tmp/out" --without-npm
make -j"$(nproc)"
make install
cp "$tmp/out/bin/node" "$dest"
echo "✓ node $version $platform -> $dest"
