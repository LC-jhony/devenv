#!/usr/bin/env bash
# Espejo del binario de mongodb desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://fastdl.mongodb.org/linux/mongodb-linux-x86_64-8.0.4.tgz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ mongodb $version $platform -> $dest"
