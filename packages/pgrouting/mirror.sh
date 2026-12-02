#!/usr/bin/env bash
# Espejo del binario de pgrouting desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/pgRouting/pgrouting/archive/refs/tags/v3.7.3.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ pgrouting $version $platform -> $dest"
