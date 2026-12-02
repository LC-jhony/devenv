// devenv: herramienta de publicación de binarios. Genera y firma los manifiestos
// de los canales (stable, beta, experimental) a partir de versions.json y channels.json.
package main

import (
	"fmt"
	"os"
	"runtime"
)

// version se puede fijar al compilar: -ldflags "-X main.version=1.2.3".
var version = "0.3.0"

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("devenv", version, runtime.GOOS+"/"+runtime.GOARCH)
		return
	}
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		if len(os.Args) >= 2 && os.Args[1] != "help" && os.Args[1] != "-h" && os.Args[1] != "--help" {
			os.Exit(2)
		}
		return
	}
	if os.Args[1] == "setup" {
		if err := cmdSetup(os.Args[2:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if os.Args[1] != "release" {
		fmt.Fprintf(os.Stderr, "error: comando desconocido %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err := cmdRelease(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`devenv ` + version + ` — publicador de binarios

Uso:
  devenv release plan      [-versions versions.json] [-repo owner/name] [-packages p1,p2] [-php 8.4,8.5]
  devenv release manifest  [-versions versions.json] [-channels channels.json] [-repo owner/name] [-out dir] [-dry-run] [-status issue.md]
  devenv release decide    -action promote-beta|promote-stable|hold|unhold|yank|unyank -target <destino> [-reason texto]
  devenv release check     [-versions versions.json] [-php-build packages/php/macos/build.sh] [-out findings.json]
  devenv release verify    -pub manifest.pub [-channel stable] <manifiesto> <firma>
  devenv release keygen    -pub manifest.pub
  devenv setup <tool> [script.sh] [args...]   ejecuta el script del paquete (por defecto composer-install.sh)
  devenv version

Variables: GITHUB_TOKEN, GITHUB_REPOSITORY, MANIFEST_SIGNING_KEY, DEVENV_PUBLISH_*
(DEVENV_PUBLISH_GITHUB_API, _PHP_NET, _WINDOWS_PHP, _EOL, _POSTGRES, _MARIADB, _MONGODB,
_NODE, _OSGEO y _POSTGIS para apuntar a espejos propios).
`)
}
