#!/usr/bin/env bash
# Espejo del binario de redis desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://download.redis.io/releases/redis-7.2.5.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ redis $version $platform -> $dest"
