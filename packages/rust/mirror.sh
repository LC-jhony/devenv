#!/usr/bin/env bash
# Espejo del binario de rust desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://static.rust-lang.org/dist/rust-1.82.0-x86_64-unknown-linux-gnu.tar.xz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ rust $version $platform -> $dest"
