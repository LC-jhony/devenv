#!/usr/bin/env bash
# Espejo del binario de cloudflared desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ cloudflared $version $platform -> $dest"
