#!/usr/bin/env bash
# Espejo del binario de mysql desde upstream.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
url="https://cdn.mysql.com/archives/mysql-8.4/mysql-8.4.2-linux-glibc2.28-x86_64.tar.xz"
url="${url//VERSION/$version}"
curl -fsSL "$url" -o "$dest"
echo "✓ mysql $version $platform -> $dest"
