#!/usr/bin/env bash
# Compila PHP estático para macOS arm64 con static-php-cli.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"

# El release de static-php-cli publica un binario autocontenido: evita tener que
# instalar las dependencias Composer del repositorio fuente.
spc_version="${SPC_VERSION:-3.0.0}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://github.com/crazywhalecc/static-php-cli/releases/download/${spc_version}/spc-macos-aarch64.tar.gz" -o "$tmp/spc.tar.gz"
tar -xzf "$tmp/spc.tar.gz" -C "$tmp"
spc="$tmp/spc"
chmod +x "$spc"
cd "$tmp"

extensions="${STATIC_EXTENSIONS:-bcmath,ctype,curl,dom,fileinfo,gd,intl,mbstring,mysqli,openssl,pcntl,pdo_mysql,pdo_pgsql,pgsql,phar,readline,redis,zip}"
minor="${version%.*}"   # static-php-cli espera may.min, no el patch
"$spc" download --with-php="$minor" --for-extensions="$extensions" --no-interaction
"$spc" build "$extensions" --enable-zts --build-cli --arch=aarch64 --no-interaction
cp output/php "$dest"
echo "✓ php $version $platform -> $dest"
