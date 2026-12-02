#!/usr/bin/env bash
# Compila PostgreSQL desde el código fuente oficial.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://ftp.postgresql.org/pub/source/v${version}/postgresql-${version}.tar.bz2" -o "$tmp/pg.tar.bz2"
tar -xjf "$tmp/pg.tar.bz2" -C "$tmp"
cd "$tmp"/postgresql-"$version"
./configure --prefix="$tmp/out" --without-readline --without-zlib
make -j"$(nproc)"
make install
cp "$tmp/out/bin/postgres" "$dest"
echo "✓ postgres $version $platform -> $dest"
