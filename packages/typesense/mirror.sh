#!/usr/bin/env bash
# Espejo del binario de typesense desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://dl.freesearch.org/typesense-server-27.1-linux-amd64.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ typesense $version $platform -> $dest"
