#!/usr/bin/env bash
# Espejo del binario de valkey desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/valkey-io/valkey/archive/refs/tags/8.0.2.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ valkey $version $platform -> $dest"
