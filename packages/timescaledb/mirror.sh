#!/usr/bin/env bash
# Espejo del binario de timescaledb desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/timescale/timescaledb/archive/refs/tags/2.17.2.tar.gz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ timescaledb $version $platform -> $dest"
