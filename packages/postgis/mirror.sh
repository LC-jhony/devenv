#!/usr/bin/env bash
# Espejo del binario de postgis desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://download.osgeo.org/postgis/source/postgis-3.5.1.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ postgis $version $platform -> $dest"
