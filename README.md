# devenv — fábrica de binarios y manifiestos firmados

CLI en Go 1.22+ **sin dependencias externas**. Genera y firma los manifiestos de canales
(`stable`, `beta`, `experimental`) que usa **Lair** (interfaz Electron) para distribuir binarios de
desarrollo.

devenv es la **fábrica**, no el instalador: decide qué publicar, planea los assets que faltan,
genera los manifiestos y los firma con Ed25519. La instalación en la máquina la hacen los scripts
de `packages/<tool>/` y, desde la interfaz, `devenv setup <tool>`.

> **FrankenPHP no forma parte del proyecto.** No está en el catálogo ni en la lógica de
> planificación o promoción de canales.

## Índice

1. [Flujo de una versión](#1-flujo-de-una-versión)
2. [Catálogo de aplicaciones](#2-catálogo-de-aplicaciones)
3. [Compilación y pruebas](#3-compilación-y-pruebas)
4. [Entradas: versions.json, channels.json y releases](#4-entradas-versionsjson-channelsjson-y-releases)
5. [Añadir una nueva versión a un paquete existente](#5-añadir-una-nueva-versión-a-un-paquete-existente)
6. [Añadir una herramienta nueva](#6-añadir-una-herramienta-nueva)
7. [Canales y manifiestos](#7-canales-y-manifiestos)
8. [Referencia de comandos](#8-referencia-de-comandos)
9. [Variables de entorno](#9-variables-de-entorno)
10. [CI y estado actual](#10-ci-y-estado-actual)
11. [Relación con Lair](#11-relación-con-lair)
12. [Solución de problemas](#12-solución-de-problemas)

---

## 1. Flujo de una versión

```
versions.json  ──▶  devenv release plan     ──▶  packages/<tool>/{build,mirror}.sh
      │                    │                              │
      │                    ▼                              ▼
      │             assets que faltan            GitHub Releases
      │                                         (<tool>-<versión>-build<N>-<plataforma>)
      ▼
channels.json  ──▶  devenv release manifest  ──▶  manifest.json + .sig
(decisiones humanas)        │                     manifest-beta.json + .sig
                            │                     manifest-experimental.json + .sig
                            ▼
                      Lair verifica Ed25519 y ofrece la descarga
```

Reglas básicas del flujo:

1. `versions.json` es la **única fuente** de qué se construye y publica.
2. `plan` consulta las fuentes upstream y dice qué assets faltan. Es solo lectura.
3. Los scripts de `packages/<tool>/` compilan (`build.sh`) o copian del upstream (`mirror.sh`) el
   binario; se empaquetan con el nombre que espera el manifiesto y se suben a un release de GitHub.
4. `manifest` lee los releases publicados, aplica las decisiones humanas de `channels.json` y los
   temporizadores, y escribe los tres manifiestos firmados.
5. `decide` registra las decisiones humanas (promociones, esperas, retiradas).
6. El cliente (Lair) verifica la firma, el canal y la expiración antes de instalar.

---

## 2. Catálogo de aplicaciones

Hay **20 herramientas soportadas**: 19 con consulta de versión registrada en
`internal/publisher/` más PHP, que tiene configuración propia. Todas tienen carpeta en
`packages/`.

`Activa` significa que aparece en `versions.json`, por lo que `plan`, `manifest` y `check` la
procesan. Las demás están implementadas (código + script), pero hay que activarlas en
`versions.json` para que el pipeline las tenga en cuenta.

| Herramienta | Clave en `versions.json` | Líneas activas | Origen de la versión | Publicación | Script en `packages/` | `devenv setup` |
|---|---|---|---|---|---|---|
| PHP | `php` (sección propia) | `7.4`–`8.6` | php.net, windows.php.net, endoflife.date | build (macOS/Linux) + mirror (Windows) | `php/{macos,linux,windows}/build.sh` | — |
| Node.js | `node` | `18`–`26` | `nodejs.org/dist/index.json` (+ EOL `nodejs`) | mirror | `node/mirror.sh` | — |
| Composer | `composer` | `2` | releases de `composer/composer` | mirror | `composer/mirror.sh` | — |
| Caddy | `caddy` | `2` | releases de `caddyserver/caddy` | mirror | `caddy/mirror.sh` | — |
| Laravel CLI | `laravelcli` (directorio `laravel-cli`) | — | releases de `laravel/cli-releases` | mirror | `laravel-cli/mirror.sh` | `composer-install.sh` |
| cloudflared | `cloudflared` | — | releases de `cloudflare/cloudflared` | mirror | `cloudflared/mirror.sh` | — |
| MariaDB | `mariadb` | — | endoflife.date `mariadb` (solo LTS) | mirror | `mariadb/mirror.sh` | — |
| Meilisearch | `meilisearch` | — | releases de `meilisearch/meilisearch` | mirror | `meilisearch/mirror.sh` | — |
| MongoDB | `mongodb` | — | endoflife.date `mongodb` | mirror | `mongodb/mirror.sh` | — |
| MySQL | `mysql` | — | endoflife.date `mysql` (solo LTS) | mirror | `mysql/mirror.sh` | — |
| pgRouting | `pgrouting` | — | releases de `pgRouting/pgrouting` | mirror | `pgrouting/mirror.sh` | — |
| pgvector | `pgvector` | — | releases de `pgvector/pgvector` | mirror | `pgvector/mirror.sh` | — |
| PostGIS | `postgis` | — | releases de `postgis/postgis` | mirror | `postgis/mirror.sh` | — |
| PostgreSQL | `postgres` | — | endoflife.date `postgresql` + postgresql.org | build | `postgres/build.sh` | — |
| Redis | `redis` | — | releases de `redis/redis` | mirror | `redis/mirror.sh` | — |
| Rust | `rust` | — | releases de `rust-lang/rust` | mirror | `rust/mirror.sh` | — |
| RustFS | `rustfs` | — | releases de `rustfs/rustfs` | mirror | `rustfs/mirror.sh` | — |
| TimescaleDB | `timescaledb` | — | releases de `timescale/timescaledb` | mirror | `timescaledb/mirror.sh` | — |
| Typesense | `typesense` | — | releases de `typesense/typesense` | mirror | `typesense/mirror.sh` | — |
| Valkey | `valkey` | — | releases de `valkey-io/valkey` | mirror | `valkey/mirror.sh` | — |

Notas sobre el catálogo:

- `static-php-cli` 3.0.0 no puede construir PHP `7.4`, `8.0`, `8.1` (falla `./configure`) ni
  `8.6.0` (falla `make`). Esas líneas quedan declaradas en `versions.json`, pero solo aparecen en
  los manifiestos cuando exista un asset publicado; hasta entonces el cliente no las ofrece.

- **Plataformas**: `macos-arm64`, `linux-x64`, `linux-arm64`, `windows-x64` (`.tar.gz` salvo
  Windows, que usa `.zip`). PHP Windows y sus extensiones van por mirror.
- **Extensiones de PostgreSQL**: `pgvector`, `postgis`, `pgrouting` y `timescaledb` se declaran con
  `postgres: ["16", ...]` o `platforms.<plataforma>.postgres`; `plan` genera paquetes sintéticos
  `<paquete>-pg<major>` y `manifest` los acepta como tales.
- **`setup`**: `devenv setup <tool> [script.sh] [args...]` ejecuta
  `packages/<tool>/<script>`; por defecto `composer-install.sh`, con fallback a `install.sh` si no
  se indicó un script explícito. Hoy solo `laravel-cli` trae instalador (`composer global require
  laravel/installer`); requiere Composer instalado.
- **Fuera del catálogo**: FrankenPHP. LaraDumps fue eliminado por completo (código, scripts,
  `versions.json` y documentación); los manifests tampoco aceptan releases de paquetes que no estén
  en el catálogo.

---

## 3. Compilación y pruebas

Requiere **Go 1.22+**. No hay Makefile: `build.sh` y los workflows de `.github/workflows/` son la
fuente ejecutable.

```bash
./build.sh                       # tests + cross-compile a dist/ (5 plataformas)
go test ./...                    # tests unitarios (sin red ni servicios externos)
go test -race ./...              # lo que ejecuta CI en ubuntu/macos/windows
go vet ./...
go build -o /tmp/devenv ./cmd/devenv
```

`./build.sh` compila para `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` y
`windows/amd64` con `CGO_ENABLED=0`, `-trimpath` y
`-ldflags "-s -w -X main.version=${DEVENV_VERSION:-0.3.0}"`. La versión por defecto en código es
`0.3.0`.

> Usa siempre `go build -o ...`: sin `-o` queda un binario `devenv` en el cwd y `.gitignore` solo
> cubre `dist/`.

Test enfocado, por ejemplo:

```bash
go test ./internal/publisher -run TestPlaceChannels
go test ./internal/publisher -run TestPublishedBuildsIgnoresUnknownPackages
```

---

## 4. Entradas: versions.json, channels.json y releases

### `versions.json`

Ejemplo ilustrativo (recortado a lo esencial):

```json
{
  "php": {
    "macos": {
      "minors": ["8.3", "8.4"],
      "build": 1,
      "spc": "2.1.2",
      "min_os": "13.0",
      "static_extensions": "bcmath,ctype,curl,dom,fileinfo,gd,intl,mbstring,mysqli,openssl,pcntl,pdo_mysql,pdo_pgsql,pgsql,phar,readline,redis,zip",
      "shared_extensions": "xdebug,opentelemetry"
    },
    "linux": { "minors": ["8.3", "8.4"], "build": 1, "spc": "2.1.2", "min_os": "20.04" },
    "windows": {
      "build": 1,
      "minors": ["8.3", "8.4"],
      "extensions": { "build": 1, "from_source": {}, "mongodb": "1.19.2" }
    }
  },
  "packages": {
    "node": {
      "lines": ["22", "24"],
      "platforms": {
        "macos-arm64": { "how": "build", "build": 1 },
        "linux-x64":   { "how": "build", "build": 1 }
      }
    }
  },
  "manifest": { "expires_days": 30 },
  "channels": { "patch_hours": 48, "beta_after_days": 7 }
}
```

Reglas que valida `LoadVersions`:

- `manifest.expires_days`, `channels.patch_hours` y `channels.beta_after_days` deben ser ≥ 1.
- Cada paquete en `packages` debe tener `lines` no vacías y una función de versión registrada en
  `latestFuncs` (de lo contrario: `versions.json: no hay consulta de versión para "x"`).
- Cada plataforma debe ser una de las cuatro conocidas; `how` solo `build` o `mirror`; `build ≥ 1`.
- `upstream` (si se usa) debe existir en `upstreamFuncs`.
- Las extensiones de PostgreSQL (`postgres` / `platforms.*.postgres`) solo pueden ser `build`.

El número `build` es una **reconstrucción de la misma versión**. Súbelo cuando vuelvas a publicar
idéntica versión (cambió el script, el pin o el binario).

### `channels.json`

No está en el repo: lo mantiene una persona. Contiene **solo decisiones humanas**:

```json
{
  "baseline": "2025-06-01T00:00:00Z",
  "approved": {
    "node-22.1.0-build1-linux-x64": {
      "beta": "2025-06-10T00:00:00Z",
      "stable": "2025-06-12T00:00:00Z"
    }
  },
  "hold": { "php-8.5.0RC1-build1-linux-x64": "esperando GA" },
  "yanked": { "composer-2.8.5-build1-linux-x64": "binario roto" }
}
```

- `baseline` es obligatoria: todo lo publicado antes de ella entra directo a `stable`.
- Las claves son `<paquete>-<versión>-build<N>-<plataforma>`.
- `hold` y `yank` exigen motivo; `yank` además exige un build concreto.
- **Los temporizadores no se guardan**: se recalculan en cada ejecución desde la fecha de
  publicación, las decisiones y el reloj. No guardes `patch_hours`/`beta_after_days` aquí.

### GitHub Releases

- Tag: `<paquete>-<versión>` (p. ej. `node-22.1.0`, `php-8.4.28`, `composer-2.8.6`).
- Asset de build: `<paquete>-<versión>-build<N>-<plataforma>.tar.gz|.zip`.
- Asset opcional `<tag>.json` con metadatos; `"lts": "<codename>"` marca LTS (por ejemplo Node).
- `plan` compara esos assets con lo que pide `versions.json`; `manifest` los usa para construir el
  manifiesto (URL, SHA256, tamaño y fecha de publicación).
- `publishedBuilds` ignora tags de paquetes que no están en `versions.json`, salvo los sintéticos
  `php`, `php-exts` y `<paquete>-pg<major>`.

---

## 5. Añadir una nueva versión a un paquete existente

### Paso 1: detectar qué hay arriba

```bash
devenv release check -versions versions.json -out /tmp/findings.json
```

`check` solo informa; escribe `findings.json` con hallazgos de tipo:

- `line`: hay una línea nueva upstream o falta una versión de una línea configurada.
- `eol`: una línea configurada llegó a fin de vida.
- `pins`: hay actualizaciones disponibles para versiones fijadas (`spc`, GEOS, PROJ, libxml2,
  Boost, extensiones de PHP y MongoDB Windows).

Lee `packages/php/macos/build.sh` por defecto (`-php-build` para cambiarlo): si el archivo no
existe, el comando falla. Los upstreams se pueden sustituir con `DEVENV_PUBLISH_*` para apuntar a
espejos o a un servidor local de pruebas.

> **Importante**: el job `check-versions` de CI no está activo tal como está escrito (ver
> [CI y estado actual](#10-ci-y-estado-actual)). Ejecuta `check` manualmente y verifica
> `findings.json` antes de confiar en un hallazgo automático.

### Paso 2: decidir la línea

- **Patch de una línea ya configurada** (p. ej. PHP `8.4.27` → `8.4.28`, Composer `2.8.5` →
  `2.8.6`): no toques `versions.json`. La función de versión consulta el upstream y devuelve la
  última estable de cada línea.
- **Línea nueva** (p. ej. PHP `8.5`, Node `26`, Composer `3`): añade el valor a `minors`/`lines`
  en `versions.json`. Esa línea se tratará como **experimental** hasta que se promocione.
- **Reconstrucción de la misma versión**: sube el `build` en `versions.json`.
- **Cambio de pin**: edita el pin (`spc`, `mongodb`, `extensions.from_source.*`, etc.).

Los pre-releases (RC/beta/alpha) se detectan solos, pero **nunca pasan a stable**.

### Paso 3: planificar

```bash
devenv release plan -versions versions.json -repo owner/name -packages node
devenv release plan -versions versions.json -repo owner/name -packages php -php 8.4.28,8.3.33
devenv release plan -versions versions.json -repo owner/name -out /tmp/plan.txt
```

- `-packages` admite una lista separada por comas; vacío = todo lo configurado.
- `-php` sustituye las versiones de PHP a planificar (útil para forzar una patch concreta).
- La salida se imprime en stdout **y** se añade a `$GITHUB_OUTPUT` salvo que pases `-out`.
- Grupos de salida: `php_macos`, `php_linux`, `php_exts_windows`, `builds`, `extensions`,
  `mirrors` y `any`.

### Paso 4: construir o copiar el asset y publicarlo

Cada script recibe `<version> <platform> <destino>`:

```bash
mkdir -p /tmp/assets
packages/node/build.sh   22.1.0 linux-x64   /tmp/assets/node
packages/composer/mirror.sh 2.8.6 linux-x64 /tmp/assets/composer
```

Empaqueta el binario con el nombre canónico y crea el release con el tag del paquete:

```bash
tar -czf /tmp/assets/node-22.1.0-build1-linux-x64.tar.gz -C /tmp/assets node
gh release create node-22.1.0 /tmp/assets/node-22.1.0-build1-*.tar.gz \
  --title "node 22.1.0" --generate-notes
```

Para Node LTS, añade el asset `<tag>.json` con `{"lts": "Jod"}`. Para PHP Windows, publica el
build de cada minor y el asset de extensiones `php-exts-<minor>-build<N>-windows-x64.zip`.

### Paso 5: regenerar el manifiesto y promocionar

```bash
devenv release manifest -versions versions.json -channels channels.json \
  -repo owner/name -out dist -dry-run        # previsualizar decisiones
devenv release manifest -versions versions.json -channels channels.json \
  -repo owner/name -out dist -status dist/status.md
devenv release verify -pub manifest.pub -channel stable dist/manifest.json dist/manifest.json.sig
```

Un build nuevo de una línea existente empieza según las reglas de la sección
[Canales y manifiestos](#7-canales-y-manifiestos). Para acelerar o frenar:

```bash
devenv release decide -action promote-beta   -target node-22.1.0 -channels channels.json -repo owner/name
devenv release decide -action promote-stable -target node-22.1.0-build1-linux-x64 -channels channels.json -repo owner/name
devenv release decide -action hold           -target php-8.5.0RC1 -reason "esperando GA" -channels channels.json -repo owner/name
devenv release decide -action yank           -target composer-2.8.5-build1-linux-x64 -reason "binario roto" -channels channels.json -repo owner/name
```

`decide` reescribe `channels.json` completo. Objetos válidos de `-target`: build concreto
(`<pkg>-<ver>-build<N>-<plataforma>`), `<pkg>-<ver>-build<N>`, `<pkg>-<ver>` (todas las
plataformas, la última build por plataforma), `<pkg>-<ver>-<plataforma>` o `all-pending` (solo con
`promote-beta`/`promote-stable`). `yank`/`unyank` exigen build concreto.

---

## 6. Añadir una herramienta nueva

1. **Registrar la fuente de versión** en `internal/publisher/<tool>.go`:

   ```go
   package publisher

   func init() {
       latestFuncs["mitool"] = latestMiTool
       lineSources["mitool"] = lineSource{github: "org/repo"} // o eol: "producto"
       displayNames["mitool"] = "Mi Herramienta"
   }

   func latestMiTool(s *Source, lines []string) (map[string]string, error) {
       return githubReleases("org/repo")(s, lines)
   }
   ```

   Usa `githubReleases` / `githubTags` para tags de GitHub o `eolCycles` para endoflife.date. Si
   la herramienta publica assets binarios, debe ser `mirror`; si solo publica tags o fuentes,
   `build`. La clave de `latestFuncs` no siempre coincide con el directorio (`laravelcli` vs
   `laravel-cli`).

2. **Añadir la entrada en `versions.json`** dentro de `packages`, con `lines`, `platforms`, `how`
   y `build`. Sin esta entrada `LoadVersions` rechazará la configuración.

3. **Crear el script** `packages/<tool>/build.sh` o `mirror.sh` con bit ejecutable y firma
   `<version> <platform> <destino>`. Opcionalmente `install.sh` o `composer-install.sh` para
   `devenv setup <tool>`.

4. **Probar**: `go test ./...` y un `plan -packages <tool>` contra un upstream de prueba
   (`DEVENV_PUBLISH_*`).

5. **Publicar** los assets y regenerar manifiestos como en la sección anterior.

Si la herramienta solo se usa en local y no se distribuye, no la añadas a `versions.json`: basta
el script en `packages/`.

---

## 7. Canales y manifiestos

| Situación del build | Canal |
|---|---|
| Publicado antes de `baseline` | `stable` |
| Patch de una línea ya stable | `beta` inmediato, `stable` tras `patch_hours` (48 h por defecto) |
| Línea, paquete o plataforma nueva, o reconstrucción | `experimental`; `beta` con aprobación o tras `beta_after_days` (7 días); `stable` solo con aprobación (48 h tras la aprobación a beta) |
| Pre-release (RC, beta, alpha) | `beta`, nunca `stable` |
| `hold` | congela todos los temporizadores |
| `yank` | sigue listado con su motivo, pero el cliente no lo instala |

Se generan tres archivos por directorio `-out`:

| Archivo | Contenido |
|---|---|
| `manifest.json` | solo `stable` |
| `manifest-beta.json` | `stable` + `beta` |
| `manifest-experimental.json` | los tres canales |

Cada manifiesto lleva `schema`, `channel`, `serial` (hora de generación, anti-replay),
`generated`, `expires` y `packages[paquete][versión][plataforma]` con `build`, `url`, `sha256`,
`size`, `published` y, cuando aplica, `prerelease`, `lts` e `yanked`.

La firma es `base64(Ed25519.Sign(clave, json + "\n"))` y se guarda en `<manifiesto>.sig`.
`keygen` escribe la clave pública al archivo y la semilla privada a stdout (secreto
`MANIFEST_SIGNING_KEY`). **Cualquier cambio en el JSON, incluido un salto de línea, invalida la
firma**: regenera y vuelve a firmar.

`-status <archivo>` escribe un informe "Listo para probar" y un `<archivo>.waiting` con los builds
que siguen esperando.

---

## 8. Referencia de comandos

```bash
devenv version
devenv help
devenv setup <tool> [script.sh] [args...]

devenv release plan      -versions versions.json -repo owner/name [-packages node,php] [-php 8.4.28] [-out archivo]
devenv release manifest  -versions versions.json -channels channels.json -repo owner/name -out dist [-dry-run] [-status issue.md]
devenv release decide    -action promote-beta -target node-22.1.0 -channels channels.json -repo owner/name [-reason motivo]
devenv release check     -versions versions.json [-php-build packages/php/macos/build.sh] -out findings.json
devenv release verify    -pub manifest.pub [-channel stable] dist/manifest.json dist/manifest.json.sig
devenv release keygen    -pub manifest.pub
```

| Comando | Qué hace |
|---|---|
| `plan` | Consulta upstreams y emite a `$GITHUB_OUTPUT` los assets que faltan, agrupados por tipo. No modifica nada. |
| `manifest` | Coloca cada build publicado en su canal y escribe los tres manifiestos con su `.sig`. `-dry-run` solo imprime la decisión. |
| `decide` | Registra `promote-beta`, `promote-stable`, `hold`, `unhold`, `yank` o `unyank` en `channels.json`. |
| `check` | Informa de líneas nuevas, fin de vida y pins desactualizados; no publica nada. |
| `verify` | Comprueba firma Ed25519, canal exigido y expiración de un manifiesto. |
| `keygen` | Genera el par de claves; pública al archivo, semilla a stdout. |
| `setup` | Ejecuta el script de instalación de un paquete. |

---

## 9. Variables de entorno

| Variable | Uso |
|---|---|
| `GITHUB_TOKEN` | Autenticación para la API de GitHub. |
| `GITHUB_REPOSITORY` | Repositorio por defecto (`-repo`) en `plan`, `manifest` y `decide`. |
| `MANIFEST_SIGNING_KEY` | Semilla Ed25519 en base64 para firmar; la genera `keygen`. |
| `DEVENV_PUBLISH_GITHUB_API` | Base de la API de GitHub. |
| `DEVENV_PUBLISH_PHP_NET` | Base de php.net. |
| `DEVENV_PUBLISH_WINDOWS_PHP` | Base de windows.php.net. |
| `DEVENV_PUBLISH_EOL` | Base de endoflife.date/api. |
| `DEVENV_PUBLISH_POSTGRES` | Base de postgresql.org. |
| `DEVENV_PUBLISH_MARIADB` | Base de downloads.mariadb.org. |
| `DEVENV_PUBLISH_MONGODB` | Base de downloads.mongodb.org. |
| `DEVENV_PUBLISH_NODE` | Base de `nodejs.org/dist` (`index.json`). |
| `DEVENV_PUBLISH_OSGEO` / `DEVENV_PUBLISH_POSTGIS` | Bases para PostGIS. |

Los `DEVENV_PUBLISH_*` permiten apuntar a espejos o a un `httptest.Server` en pruebas, sin cambiar
la lógica.

---

## 10. CI y estado actual

- `.github/workflows/ci.yml`: en `push` y `pull_request`, matrix `ubuntu-latest`, `macos-14`,
  `windows-latest`; corre `go vet ./...`, `go test -race ./...` y compila el CLI.
- `.github/workflows/release.yml`: los tags `v*` inyectan la versión con
  `-ldflags "-X main.version=${GITHUB_REF_NAME#v}"`, generan `dist/SHA256SUMS` y publican `dist/*`
  con `gh release create`.

`check-versions` corre cada 6 h (`schedule` bajo `on:`), ejecuta `release check`, avisa con
`::warning::` cuando hay líneas nuevas o fin de vida y sube `findings.json` como artifact. Así se
detectan versiones nuevas de PHP, Node y el resto del catálogo para decidir su incorporación.

**Estado del proyecto:** el núcleo Go (planificación, canales, firma, verificación, decisiones y
detección de versiones) está cubierto por tests. `.github/workflows/php-assets.yml` compila los
assets de PHP en runners por plataforma (`workflow_dispatch`); los de Composer/Caddy/Node se
publican desde binarios oficiales con los scripts `mirror.sh`/`build.sh`.

### Manifiestos publicados

Los manifiestos firmados se publican en dos URLs:

- Por defecto, en el release `manifests-v*`:
  `https://github.com/LC-jhony/devenv/releases/latest/download`
- De forma estable, en la rama `manifests`:
  `https://raw.githubusercontent.com/LC-jhony/devenv/manifests`

Lair usa la primera por defecto, pero `/releases/latest` cambia cada vez que se publican nuevos
assets y puede dejar de apuntar a los manifiestos. La URL de la rama `manifests` es estable;
configúrala así:

```bash
LAIR_MANIFEST_BASE=https://raw.githubusercontent.com/LC-jhony/devenv/manifests
```

Tras publicar nuevos assets hay que regenerar y volver a subir los siete archivos (`manifest*.json`,
sus `.sig` y `manifest.pub`) con `devenv release manifest` y la misma semilla Ed25519.

---

## 11. Relación con Lair

devenv es la fábrica de binarios; [Lair](https://github.com/TU-USUARIO/lair) es la interfaz
gráfica (Electron + React) que la administra:

1. `devenv release check` detecta versiones nuevas (hoy manual, ver CI).
2. `devenv release plan` dice qué assets faltan y los scripts de `packages/` los generan/suben a un
   release de GitHub.
3. `devenv release manifest` firma los manifiestos de canales que el cliente verifica con Ed25519.
4. Lair se descarga sus propias actualizaciones con `autoUpdater` y, al ejecutar acciones, invoca
   el binario `devenv` empaquetado en `resources/bin/` mediante `window.lair.run(...)` (preload +
   IPC seguro, sin shell).

Para empaquetar el binario dentro de Lair:

```bash
cd ../devenv && ./build.sh
cd ../lair && npm run sync:devenv
```

El binario queda en `resources/bin/` (gitignored) y se resuelve en tiempo de ejecución con
`devenvPath()`.

---

## 12. Solución de problemas

| Síntoma | Causa probable / solución |
|---|---|
| `versions.json: no hay consulta de versión para "x"` | Falta el `init()` con `latestFuncs["x"]` en `internal/publisher/`. |
| `versions.json: channels.patch_hours y channels.beta_after_days deben estar definidos` | Faltan los temporizadores o `manifest.expires_days` en `versions.json`. |
| `no hay release para la línea X` | El upstream no publica esa línea; revisa `lines`/`minors` o espera el release. |
| `GET https://api.github.com/...: 404` | `-repo` equivocado, repo inexistente o token sin permisos; usa `GITHUB_TOKEN`. |
| `no existe el script composer-install.sh para "x"` | Esa herramienta no trae instalador local; distribuye el binario con `manifest` o pasa un script explícito. |
| `MANIFEST_SIGNING_KEY debe ser una semilla ed25519 en base64` | Ejecuta `devenv release keygen -pub manifest.pub` y guarda la semilla como secreto. |
| `la firma del manifiesto NO verifica` / `firma ilegible` | El JSON cambió (incluso un salto de línea) o la clave pública no es la del firmante; regenera y vuelve a firmar. |
| `el manifiesto es del canal "x", no de "y"` | Elegiste `-channel` distinto del manifiesto; usa el archivo del canal correcto. |
| `el manifiesto expiró el YYYY-MM-DD` | `expires` se calcula con `manifest.expires_days`; regenera el manifiesto. |
| Un paquete retirado sigue apareciendo | Comprueba `channels.json`: `yank` lo mantiene listado con motivo; `publishedBuilds` ya filtra paquetes fuera de `versions.json`. |
| `check` falla al leer el script de PHP | Falta `packages/php/macos/build.sh` en la ruta; usa `-php-build` o créalo. |
