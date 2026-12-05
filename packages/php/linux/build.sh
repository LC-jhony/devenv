#!/usr/bin/env bash
# Compila PHP estático para linux x64/arm64 con static-php-cli.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
arch="${platform#linux-}"   # x64 o arm64
case "$arch" in
  x64)   spc_arch=x86_64;  build_arch=amd64 ;;
  arm64) spc_arch=aarch64; build_arch=arm64 ;;
  *) echo "error: plataforma no soportada: $platform" >&2; exit 1 ;;
esac

# El release de static-php-cli publica un binario autocontenido: evita tener que
# instalar las dependencias Composer del repositorio fuente.
spc_version="${SPC_VERSION:-3.0.0}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://github.com/crazywhalecc/static-php-cli/releases/download/${spc_version}/spc-linux-${spc_arch}.tar.gz" -o "$tmp/spc.tar.gz"
tar -xzf "$tmp/spc.tar.gz" -C "$tmp"
spc="$tmp/spc"
chmod +x "$spc"
cd "$tmp"

extensions="${STATIC_EXTENSIONS:-bcmath,ctype,curl,dom,fileinfo,gd,intl,mbstring,mysqli,openssl,pcntl,pdo_mysql,pdo_pgsql,pgsql,phar,readline,redis,zip}"
minor="${version%.*}"   # static-php-cli espera may.min, no el patch
"$spc" download --with-php="$minor" --for-extensions="$extensions" --no-interaction
"$spc" build "$extensions" --enable-zts --build-cli --arch="$build_arch" --no-interaction
cp output/php "$dest"
echo "✓ php $version $platform -> $dest"
