#!/usr/bin/env bash
# Espejo del binario de meilisearch desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/meilisearch/meilisearch/releases/download/v1.11.1/meilisearch-linux-amd64"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ meilisearch $version $platform -> $dest"
