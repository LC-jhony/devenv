#!/usr/bin/env bash
# Espejo del binario de mariadb desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://downloads.mariadb.org/rest-api/mariadb/11.4/"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ mariadb $version $platform -> $dest"
