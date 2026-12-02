#!/usr/bin/env bash
# Compila PHP estático para linux x64/arm64 con static-php-cli.
# Uso: build.sh <version> <platform> <destino>
set -euo pipefail
version="$1"; platform="$2"; dest="$3"
arch="${platform#linux-}"   # x64 o arm64
case "$arch" in
  x64)  arch=amd64 ;;
  arm64) arch=arm64 ;;
esac

spc_url="https://github.com/crazywhalecc/static-php-cli/archive/refs/tags/${SPC_VERSION:-2.1.2}.tar.gz"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$spc_url" -o "$tmp/spc.tar.gz"
tar -xzf "$tmp/spc.tar.gz" -C "$tmp"
cd "$tmp"/static-php-cli-*
./bin/spc download --with-php="$version" --with-extension="${STATIC_EXTENSIONS:-bcmath,ctype,curl,dom,fileinfo,gd,intl,mbstring,mysqli,openssl,pcntl,pdo_mysql,pdo_pgsql,pgsql,phar,readline,redis,zip}"
./bin/spc build --enable-zts-static --build-custom --arch="$arch" --with-php="$version" --with-extension="${STATIC_EXTENSIONS:-bcmath,ctype,curl,dom,fileinfo,gd,intl,mbstring,mysqli,openssl,pcntl,pdo_mysql,pdo_pgsql,pgsql,phar,readline,redis,zip}"
cp output/php "$dest"
echo "✓ php $version $platform -> $dest"
