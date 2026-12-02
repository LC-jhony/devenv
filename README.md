# devenv — publicador de binarios

Herramienta Go, sin dependencias externas, que **genera y firma los manifiestos de canales** para
distribuir binarios de desarrollo (PHP, Node, PostgreSQL, MariaDB, MySQL, MongoDB, Valkey, Redis,
Meilisearch, Typesense, RustFS, Caddy, Mailpit, cloudflared, Composer, Elasticsearch, stripe-mock y
las extensiones de PostgreSQL pgvector, PostGIS, pgRouting y TimescaleDB).

No instala nada en la máquina: es la **fábrica**, no el instalador. Toma `versions.json` (qué se
publica), `channels.json` (qué decidieron los mantenedores) y los releases de GitHub, y produce tres
manifiestos firmados con Ed25519 que cualquier cliente puede verificar.

> **FrankenPHP no forma parte del proyecto.** No está en el catálogo ni en la lógica de
> planificación o promoción.

## Compilar

```bash
./build.sh                       # requiere Go 1.22+
go test ./...
go vet ./...
```

## Comandos

```bash
devenv release plan      -versions versions.json -repo owner/name [-packages postgres,node] [-php 8.4,8.5]
devenv release manifest  -versions versions.json -channels channels.json -repo owner/name -out dist [-dry-run] [-status issue.md]
devenv release decide    -action promote-beta -target node-22.0.0 -channels channels.json -repo owner/name
devenv release check     -versions versions.json -out findings.json
devenv release verify    -pub manifest.pub -channel stable dist/manifest.json dist/manifest.json.sig
devenv release keygen    -pub manifest.pub          # imprime la semilla privada para MANIFEST_SIGNING_KEY
devenv setup laravel-cli                           # composer global require laravel/installer
devenv version
```

| Comando | Qué hace |
|---|---|
| `plan` | Consulta las fuentes upstream y emite a `$GITHUB_OUTPUT` qué assets faltan, agrupados en `php_macos`, `php_linux`, `php_exts_windows`, `builds`, `extensions`, `mirrors` y `any`. |
| `manifest` | Coloca cada build publicado en su canal, genera `manifest.json`, `manifest-beta.json` y `manifest-experimental.json` con su `.sig`. `-dry-run` imprime la decisión por build sin escribir. |
| `decide` | Registra `promote-beta`, `promote-stable`, `hold`, `unhold`, `yank` o `unyank` en `channels.json`. El objetivo puede ser un build, una versión, todas las plataformas o `all-pending`. |
| `check` | Solo informa: líneas nuevas, fin de vida y versiones fijadas desactualizadas (para convertirlas en issues). |
| `verify` | Comprueba firma Ed25519, canal y expiración de un manifiesto. |
| `keygen` | Genera el par de claves; la pública va al archivo y la semilla privada a stdout para el secreto `MANIFEST_SIGNING_KEY`. |
| `setup` | Ejecuta el script de instalación de un paquete (`packages/<tool>/composer-install.sh` por defecto): `devenv setup laravel-cli` corre `composer global require laravel/installer`. |

## Entradas

- **`versions.json`**: líneas de versión por paquete y plataforma, `how: build|mirror`, número de
  `build` (una reconstrucción de la misma versión), pines (static-php-cli, OpenSSL, GEOS, PROJ,
  extensiones de PHP), `manifest.expires_days` y los temporizadores `channels.patch_hours` y
  `channels.beta_after_days`.
- **`channels.json`**: solo decisiones humanas — `baseline`, `approved`, `hold` y `yanked` —
  keyed por `<paquete>-<versión>-build<N>-<plataforma>`. Los temporizadores **no se guardan**: se
  recalculan en cada ejecución a partir de la fecha de publicación, las decisiones y el reloj.
- **GitHub Releases**: tags `<paquete>-<versión>` con assets
  `<paquete>-<versión>-build<N>-<plataforma>.tar.gz|zip` y un `<tag>.json` con metadatos (LTS de Node).

## Canales

| Build | Canal |
|---|---|
| Publicado antes de `baseline` | stable |
| Parche de una línea ya stable | beta inmediato, stable tras `patch_hours` (48 h por defecto) |
| Línea, paquete o plataforma nueva, o reconstrucción | experimental; beta con aprobación o tras `beta_after_days` (7 días); stable solo con aprobación (48 h tras la aprobación a beta) |
| Pre-release (RC, beta, alpha) | beta, nunca stable |
| `hold` | congela todos los temporizadores |
| `yank` | sigue listado con su motivo, pero el cliente no lo instala |

Cada canal tiene su propio manifiesto: beta incluye stable, experimental incluye todo. Cada
manifiesto lleva `schema`, `channel`, `serial` (hora de generación, anti-replay), `generated`,
`expires` y `packages[paquete][versión][plataforma]` con `build`, `url`, `sha256`, `size`,
`published`, y opcionalmente `prerelease`, `lts` e `yanked`. La firma es
`base64(Ed25519.Sign(clave, json + "\n"))`.

## Fuentes upstream

`plan` y `check` consultan php.net, windows.php.net, endoflife.date, la API de GitHub (releases y
tags), postgresql.org, downloads.mariadb.org, downloads.mongodb.org, nodejs.org y download.osgeo.org.
Las bases se pueden sustituir para espejos o forks con:

```
DEVENV_PUBLISH_GITHUB_API  DEVENV_PUBLISH_PHP_NET      DEVENV_PUBLISH_WINDOWS_PHP
DEVENV_PUBLISH_EOL         DEVENV_PUBLISH_POSTGRES     DEVENV_PUBLISH_MARIADB
DEVENV_PUBLISH_MONGODB     DEVENV_PUBLISH_NODE         DEVENV_PUBLISH_OSGEO
DEVENV_PUBLISH_POSTGIS
```

Además: `GITHUB_TOKEN` (API de GitHub), `GITHUB_REPOSITORY` (repositorio por defecto) y
`MANIFEST_SIGNING_KEY` (semilla Ed25519 en base64 para firmar).

## Actualizar PHP, Node y Composer (cómo llegan las versiones nuevas)

PHP saca una nueva versión cada pocas semanas (patch), Node cada ~mes (cada minor) y Composer cada
pocas semanas. **Nadie las escribe a mano**: el pipeline las detecta y solo hay que confirmar.

1. **Detección automática** — el job programado `check-versions` de CI corre cada 6 horas y ejecuta
   `devenv release check`: compara las líneas de `versions.json` (p. ej. PHP `8.3`/`8.4`, Node
   `22`/`24`, Composer `2`) con php.net, nodejs.org y los releases de GitHub. Si hay una versión
   nueva de una línea, emite un `::warning` con el hallazgo (`findings.json`).
2. **Qué hay que decidir** — con `devenv release plan` se obtienen los assets que faltan agrupados
   (`php_macos`, `php_linux`, `builds`, `mirrors`...). Ejemplos:
   ```bash
   # PHP: usa la última versión de cada minor que ya esté en versions.json (8.3.x, 8.4.x)
   devenv release plan -versions versions.json -repo owner/name -packages php

   # Node: la última estable de las líneas 22 y 24
   devenv release plan -versions versions.json -repo owner/name -packages node

   # Composer: la última estable de la línea 2 (es mirror, no se compila)
   devenv release plan -versions versions.json -repo owner/name -packages composer
   ```
3. **Construir/publicar los assets** (los builds de PHP y Node se compilan; Composer se copia del
   upstream) y subirlos a un release de GitHub con tag `<paquete>-<versión>`.
4. **El manifiesto se regenera solo** — `devenv release manifest` coloca cada build nuevo en su
   canal: las versiones nuevas de una línea empiezan en **experimental**, pasan a **beta** a los 7
   días (o con `decide -action promote-beta`) y a **stable** solo con aprobación
   (`decide -action promote-stable`). Los parches de una línea ya estable van directos a stable a
   las 48 h.
5. **Agregar una línea nueva** (p. ej. PHP 8.5 o Node 26): `check` también avisa de líneas nuevas
   upstream. Se añade `"8.5"` (o `"26"`) a la lista `minors`/`lines` del paquete en `versions.json`
   y el pipeline la trata como experimental → beta → stable. Los RCs (`8.6.0RC1`) se detectan y
   planifican solos, y nunca pasan de beta.

Resumen del flujo por paquete:

| Paquete | Fuente de la versión | Líneas (en versions.json) | Publicación |
|---|---|---|---|
| PHP (macOS/Linux) | php.net (última de cada minor) | `php.macos.minors`, `php.linux.minors` | build propio (static-php-cli) |
| PHP (Windows) | windows.php.net | `php.windows.minors` | mirror |
| Node | nodejs.org/dist/index.json | `packages.node.lines` | build propio |
| Composer | GitHub releases de composer/composer | `packages.composer.lines` | mirror |

## Estructura

```
cmd/devenv/               CLI: solo el subcomando release
internal/manifest/        tipos del manifiesto y verificación Ed25519 (compartidos con el cliente)
internal/publisher/       configuración, fuentes, plan, canales, decisiones, manifiestos y check
  catalog.go              genérico: comparador de versiones, GitHub releases/tags
  php.go node.go composer.go postgres.go mysql.go mariadb.go mongodb.go redis.go valkey.go
  meilisearch.go typesense.go rustfs.go cloudflared.go rust.go laravelcli.go pgvector.go
  timescaledb.go postgis.go pgrouting.go laradumps.go
                         una herramienta por archivo: su fuente de versiones, líneas y nombre
packages/<tool>/build.sh o mirror.sh
                         script por herramienta: compila el binario (build) o lo copia del
                         upstream (mirror); PHP tiene uno por plataforma (macos/linux/windows)
packages/<tool>/install.sh o composer-install.sh
                         script de instalación local invocado por `devenv setup <tool>`
                         (p. ej. laradumps usa install.sh; laravel-cli usa composer-install.sh)
.github/workflows/        CI, chequeo de versiones nuevas y release
```

## Estado

El núcleo Go (planificación, canales, firma, verificación y decisiones) está cubierto por tests,
incluyendo roundtrips de firma, reglas de promoción y consultas contra servidores locales. Falta la
capa de GitHub Actions que construye, prueba y sube los assets (`packages/<tool>/mirror.sh`,
`build.sh`, `source.sh` y `scripts/smoke-*.sh`).

## Relación con Lair (la interfaz gráfica)

Este proyecto es la **fábrica de binarios**; [Lair](https://github.com/TU-USUARIO/lair) es la
**interfaz gráfica** (Electron + React) que la administra. El flujo completo:

1. `devenv release check` (programado cada 6 h en CI) detecta versiones nuevas de PHP, Node,
   Composer, laradumps y el resto de herramientas.
2. `devenv release plan` dice qué assets faltan (builds vs mirrors) y `packages/<tool>/build.sh`
   o `mirror.sh` los genera/sube a un release de GitHub.
3. `devenv release manifest` firma los manifiestos de canales (stable/beta/experimental) que
   cualquier cliente verifica con Ed25519.
4. **Lair** se descarga las actualizaciones de sus propios releases de GitHub y, al ejecutar
   acciones (instalar PHP, activar un servicio, `devenv setup laravel-cli`), invoca el binario
   `devenv` **empaquetado dentro de la app** (`resources/bin/`) mediante `window.lair.run(...)`
   (preload + IPC seguro, sin shell).

```
┌─────────────────────────────┐      releases GitHub       ┌──────────────────────────────┐
│  devenv (fábrica, CLI Go)   │ ─────────────────────────► │  Lair (interfaz Electron)    │
│  plan / manifest / decide   │                            │  window.lair.run("devenv")   │
│  check / verify / setup     │ ◄───────────────────────── │  autoUpdater (electron)      │
└─────────────────────────────┘    binario empaquetado     └──────────────────────────────┘
```

Para empaquetar el binario dentro de Lair: `cd ../devenv && ./build.sh` y luego
`cd ../lair && npm run sync:devenv`. El binario queda en `resources/bin/` (gitignored) y se
resuelve en tiempo de ejecución con `devenvPath()`.
