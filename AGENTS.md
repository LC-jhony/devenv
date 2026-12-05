# AGENTS.md — devenv

CLI Go (módulo `devenv`, Go 1.22+, **sin dependencias externas**) que genera y firma los manifiestos
de canales (stable/beta/experimental) para distribuir binarios de desarrollo. Es la **fábrica**, no el
instalador: `packages/<tool>/*.sh` compila o copia los assets, y `devenv setup <tool>` los instala en
local. Lair (Electron) es la interfaz que consume estos manifiestos. FrankenPHP está explícitamente
fuera del catálogo y de la lógica de canales.

## Verificación y compilación

- `go test ./...`, `go vet ./...`; CI añade `go test -race ./...` en ubuntu/macos/windows. Los tests son
  locales (inyectan `httptest.Server` en `Source.URLs`), no necesitan red ni servicios externos.
- Test enfocado: `go test ./internal/publisher -run TestPlaceChannels` (o el nombre que corresponda).
- No hay Makefile ni task runner: `build.sh` y `.github/workflows/*.yml` son la fuente ejecutable.
- `./build.sh` = `go test ./...` + cross-compile a `dist/` para `linux/amd64`, `linux/arm64`,
  `darwin/amd64`, `darwin/arm64`, `windows/amd64` (`CGO_ENABLED=0`, `-trimpath`,
  `-ldflags "-s -w -X main.version=${DEVENV_VERSION:-0.3.0}"`). La versión por defecto en código es `0.3.0`.
- `go build ./cmd/devenv` sin `-o` deja un binario `devenv` sin versionar en el cwd: `.gitignore` solo
  cubre `dist/`. Usa `-o` o limpia el artefacto.

## Entrypoints y propiedad

- `cmd/devenv/main.go`: dispatch (`version`, `help`, `setup`, `release`). `cmd/devenv/release.go`:
  `plan`, `manifest`, `decide`, `check`, `verify`, `keygen`.
- `internal/publisher/`: lado productor. Cada `<tool>.go` registra en `init()` su `latestFuncs["tool"]`
  (y, si aplica, `lineSources`/`displayNames`). `internal/manifest/`: tipos y verificación Ed25519
  compartidos con el cliente.
- `versions.json` es la única fuente de qué se construye; `LoadVersions` lo valida (exige
  `manifest.expires_days`, `channels.patch_hours` y `channels.beta_after_days` ≥ 1; cada paquete debe
  tener `latestFuncs`; `how` solo `build|mirror`; `build` ≥ 1).
- **`channels.json` no está en el repo**: lo mantiene una persona. `manifest`/`decide` lo exigen con
  `baseline`; `check` no lo necesita.
- Añadir una herramienta implica: `<tool>.go` con `init()`, entrada en `versions.json` y scripts en
  `packages/<tool>/` (`build.sh` o `mirror.sh`; `install.sh` o `composer-install.sh`). La clave de
  `latestFuncs` no siempre coincide con el directorio (`laravelcli` vs `laravel-cli`).

## Quirks que cambian cómo trabajar

- `channels.json` solo guarda decisiones humanas (`baseline`, `approved`, `hold`, `yanked`). Los
  temporizadores se recalculan en cada ejecución desde la fecha de publicación + decisiones + reloj:
  no los persistas ahí.
- `check` lee `packages/php/macos/build.sh` (por defecto) y extrae pins con los regex
  `xdebug-<ver>.tgz` y `opentelemetry-<ver>.tgz`; si el script falta, el comando falla. `decide`
  reescribe `channels.json` completo; `hold`/`yank` exigen motivo, `yank` exige build concreto y los
  pre-releases (RC/beta/alpha) nunca pasan a stable.
- `plan` imprime a stdout **y** añade a `$GITHUB_OUTPUT` salvo que se pase `-out`. `manifest` produce
  tres archivos (`manifest.json`, `manifest-beta.json`, `manifest-experimental.json`) con su `.sig`;
  beta incluye stable y experimental incluye todo. `-dry-run` solo imprime decisiones.
- Firma: `base64(Ed25519.Sign(clave, json + "\n"))`; `-pub` es la pública en base64; `keygen` escribe
  la semilla privada a stdout para el secreto `MANIFEST_SIGNING_KEY`. Cualquier cambio en el JSON
  (incluido un salto de línea) invalida la firma.
- Upstreams sobreescribibles con `DEVENV_PUBLISH_*` (`_GITHUB_API`, `_PHP_NET`, `_WINDOWS_PHP`, `_EOL`,
  `_POSTGRES`, `_MARIADB`, `_MONGODB`, `_NODE`, `_OSGEO`, `_POSTGIS`) más `GITHUB_TOKEN` y
  `GITHUB_REPOSITORY`. Úsalos para apuntar a espejos o a un servidor local de tests.
- `devenv setup <tool>` ejecuta `packages/<tool>/<script>` (por defecto `composer-install.sh`, con
  fallback a `install.sh`); el script debe tener bit ejecutable y `laravel-cli` requiere `composer`.
- CI: en `.github/workflows/ci.yml` el job `check-versions` tiene `steps:` duplicado (prevalece el
  segundo) y `schedule:` dentro del job, no bajo `on:`. El check cada 6 h que describe el README no
  está activo tal como está escrito: verifica antes de confiar en un `findings.json` automático.
- Release: los tags `v*` disparan `release.yml`, que inyecta la versión con
  `-ldflags "-X main.version=${GITHUB_REF_NAME#v}"`, genera `SHA256SUMS` y publica `dist/*` con
  `gh release create`.
