#!/usr/bin/env bash
# Copia el binario oficial de Node.js y lo deja listo para empaquetar.
# Uso: mirror.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

case "$platform" in
  macos-arm64)  os=darwin; arch=arm64; ext=tar.xz ;;
  linux-x64)    os=linux;  arch=x64;   ext=tar.xz ;;
  linux-arm64)  os=linux;  arch=arm64; ext=tar.xz ;;
  windows-x64)  os=win32;  arch=x64;   ext=zip     ;;
  *) echo "error: plataforma no soportada: $platform" >&2; exit 1 ;;
esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

url="https://nodejs.org/dist/v${version}/node-v${version}-${os}-${arch}.${ext}"
curl -fsSL "$url" -o "$tmp/node-archive.$ext"

if [ "$ext" = "zip" ]; then
  unzip -q "$tmp/node-archive.zip" -d "$tmp"
  bin="$(find "$tmp" -type f -name node.exe | head -1)"
else
  tar -xf "$tmp/node-archive.tar.xz" -C "$tmp"
  bin="$(find "$tmp" -type f -name node | head -1)"
fi

if [ -z "$bin" ]; then
  echo "error: no se encontró el binario de node en $url" >&2
  exit 1
fi

cp "$bin" "$dest"
if [ "$platform" != "windows-x64" ]; then chmod +x "$dest"; fi
echo "✓ node $version $platform -> $dest"
