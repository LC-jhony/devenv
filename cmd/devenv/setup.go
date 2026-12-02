package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// cmdSetup ejecuta un script de paquete (packages/<tool>/<script>) con argumentos.
// Por defecto corre el script de instalación por Composer (composer-install.sh),
// que ejecuta `composer global require laravel/installer`.
func cmdSetup(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	root := fs.String("root", ".", "raíz del repositorio (donde está packages/)")
	fs.Parse(args)
	rest := fs.Args()
	if len(rest) == 0 {
		return fmt.Errorf("uso: devenv setup <tool> [script.sh] [args...] (script por defecto: composer-install.sh)")
	}
	tool := rest[0]
	script := "composer-install.sh"
	extra := rest[1:]
	if len(rest) > 1 && strings.HasSuffix(rest[1], ".sh") {
		script = rest[1]
		extra = rest[2:]
	}
	path := filepath.Join(*root, "packages", tool, script)
	info, err := os.Stat(path)
	if err != nil {
		// Si no existe el script pedido y no se eligió uno explícito,
		// prueba con el install.sh del paquete (p. ej. laradumps).
		if len(rest) == 1 || !strings.HasSuffix(rest[1], ".sh") {
			if alt := filepath.Join(*root, "packages", tool, "install.sh"); alt != path {
				if altInfo, aerr := os.Stat(alt); aerr == nil && altInfo.Mode()&0o111 != 0 {
					path, script, info = alt, "install.sh", altInfo
					err = nil
				}
			}
		}
		if err != nil {
			return fmt.Errorf("no existe el script %s para %q: %w", script, tool, err)
		}
	}
	if info.Mode()&0o111 == 0 {
		return fmt.Errorf("%s no es ejecutable (chmod +x)", path)
	}
	cmd := exec.Command(path, extra...)
	cmd.Stdout = out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
