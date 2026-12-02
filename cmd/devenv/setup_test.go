package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSetupRunsComposerInstall verifica que `devenv setup <tool>` ejecuta el
// script composer-install.sh del paquete (composer global require laravel/installer).
func TestSetupRunsComposerInstall(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "packages", "fake-tool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "composer-install.sh")
	body := "#!/usr/bin/env bash\necho 'composer global require laravel/installer'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := cmdSetup([]string{"-root", root, "fake-tool"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "laravel/installer") {
		t.Fatalf("salida inesperada: %q", out.String())
	}
}

// TestSetupCustomScript verifica que se puede elegir otro script del paquete con args.
func TestSetupCustomScript(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "packages", "fake-tool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "mirror.sh")
	body := "#!/usr/bin/env bash\necho \"args=$*\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := cmdSetup([]string{"-root", root, "fake-tool", "mirror.sh", "2.8.6", "linux-x64"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "args=2.8.6 linux-x64") {
		t.Fatalf("salida inesperada: %q", out.String())
	}
}

// TestSetupMissingTool verifica que falla si el paquete no existe.
func TestSetupMissingTool(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	if err := cmdSetup([]string{"-root", root, "no-existe"}, &out); err == nil {
		t.Fatal("esperaba error para un paquete inexistente")
	}
}

// TestSetupFallsBackToInstall verifica que, si el paquete no tiene composer-install.sh,
// se ejecuta su install.sh (p. ej. laradumps).
func TestSetupFallsBackToInstall(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "packages", "fake-tool")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "install.sh")
	body := "#!/usr/bin/env bash\necho 'INSTALL.SH ejecutado'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := cmdSetup([]string{"-root", root, "fake-tool"}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "INSTALL.SH ejecutado") {
		t.Fatalf("salida inesperada: %q", out.String())
	}
}
