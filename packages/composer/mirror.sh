#!/usr/bin/env bash
# Espejo del binario de composer desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://getcomposer.org/download/latest-stable/composer.phar"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ composer $version $platform -> $dest"
