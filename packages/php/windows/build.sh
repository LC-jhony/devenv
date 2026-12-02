#!/usr/bin/env bash
# PHP para Windows: espejo de los builds oficiales de windows.php.net.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
# Los builds oficiales no incluyen extensiones; se empaquetan aparte (php-exts).
url="https://windows.php.net/downloads/releases/php-${version}-nts-Win32-vs17-x64.zip"
curl -fsSL "$url" -o "$dest"
echo "✓ php $version $platform -> $dest (espejo windows.php.net)"
