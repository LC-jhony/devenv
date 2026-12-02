#!/usr/bin/env bash
# Espejo del binario oficial de Caddy desde los releases de GitHub.
# Caddy publica assets comprimidos: caddy_<version>_<os>_<arch>.tar.gz|zip.
# Mapea las plataformas del proyecto a los nombres de asset de Caddy.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

case "$platform" in
  macos-arm64) os_arch="darwin_arm64"; ext="tar.gz" ;;
  linux-x64)   os_arch="linux_amd64";  ext="tar.gz" ;;
  linux-arm64) os_arch="linux_arm64";  ext="tar.gz" ;;
  windows-x64) os_arch="windows_amd64"; ext="zip" ;;
  *) echo "error: plataforma no soportada: $platform" >&2; exit 1 ;;
esac

url="https://github.com/caddyserver/caddy/releases/download/v${version}/caddy_${version}_${os_arch}.${ext}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "descargando $url"
curl -fsSL "$url" -o "$tmp/caddy.$ext"

if [ "$ext" = "zip" ]; then
  unzip -o "$tmp/caddy.zip" -d "$tmp/out" >/dev/null
else
  tar -xzf "$tmp/caddy.tar.gz" -C "$tmp/out" 2>/dev/null || {
    mkdir -p "$tmp/out"
    tar -xzf "$tmp/caddy.tar.gz" -C "$tmp/out"
  }
fi

bin="$(find "$tmp/out" -type f -name 'caddy*' ! -name '*.sig' ! -name '*.txt' ! -name '*.md' | head -1)"
[ -n "$bin" ] || { echo "error: no se encontró el binario caddy en el asset" >&2; exit 1; }
cp "$bin" "$dest"
chmod +x "$dest"
echo "✓ caddy $version $platform -> $dest"
