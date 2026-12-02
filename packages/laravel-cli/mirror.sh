#!/usr/bin/env bash
# Espejo del binario de laravel-cli desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/laravel/cli-releases/releases/latest/download/laravel-cli-linux-amd64.zip"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ laravel-cli $version $platform -> $dest"
