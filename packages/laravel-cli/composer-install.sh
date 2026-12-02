#!/usr/bin/env bash
# Instala el Laravel Installer de forma global vía Composer:
#   composer global require laravel/installer
# Deja el binario `laravel` en el bin-dir de Composer y, si se pasa un destino,
# crea además un wrapper ejecutable con ese nombre (útil para la interfaz).
# Uso: composer-install.sh [version] [platform] [destino]
set -euo pipefail
version="${1:-}"
platform="${2:-}"
dest="${3:-}"

if ! command -v composer >/dev/null 2>&1; then
  echo "error: composer no está instalado; instala el binario con packages/composer/mirror.sh" >&2
  exit 1
fi

if [ -n "$version" ]; then
  composer global require "laravel/installer:^${version#v}"
else
  composer global require laravel/installer
fi

# Localiza el binario `laravel` en las rutas habituales de Composer.
bin_dir="$(composer global config bin-dir --absolute 2>/dev/null | tail -n1 || true)"
[ -n "$bin_dir" ] || bin_dir="${COMPOSER_HOME:-$HOME/.composer}/vendor/bin"
laravel_bin=""
for cand in "$bin_dir/laravel" "${COMPOSER_HOME:-$HOME/.composer}/vendor/bin/laravel" \
            "$HOME/.config/composer/vendor/bin/laravel" "$HOME/.composer/vendor/bin/laravel"; do
  if [ -x "$cand" ]; then
    laravel_bin="$cand"
    break
  fi
done
if [ -z "$laravel_bin" ]; then
  echo "error: no se encontró el binario laravel tras la instalación" >&2
  exit 1
fi

if [ -n "$dest" ]; then
  cat > "$dest" <<EOF
#!/usr/bin/env sh
exec "$laravel_bin" "\$@"
EOF
  chmod +x "$dest"
  echo "✓ wrapper del laravel installer: $dest"
fi

echo "✓ laravel/installer instalado ($laravel_bin)"
echo "  añádelo al PATH: export PATH=\"$(dirname "$laravel_bin"):\$PATH\""
"$laravel_bin" --version

