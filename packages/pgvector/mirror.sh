#!/usr/bin/env bash
# Espejo del binario de pgvector desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/pgvector/pgvector/archive/refs/tags/v0.8.0.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ pgvector $version $platform -> $dest"
