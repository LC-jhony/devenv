#!/usr/bin/env bash
# Espejo del binario de rustfs desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/rustfs/rustfs/releases/download/v0.6.0/rustfs-linux-x86_64.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ rustfs $version $platform -> $dest"
