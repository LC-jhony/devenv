package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"devenv/internal/manifest"
)

func TestReleaseKeygenAndVerify(t *testing.T) {
	dir := t.TempDir()
	pubPath := filepath.Join(dir, "manifest.pub")
	if err := cmdRelease([]string{"keygen", "-pub", pubPath}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(pubPath); err != nil || len(b) < 40 {
		t.Fatalf("clave pública no escrita: %q %v", b, err)
	}

	// Un manifiesto firmado por una clave de prueba debe verificar desde el CLI.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Schema: 1, Channel: "stable", Serial: 1,
		Generated: time.Now().UTC(), Expires: time.Now().Add(24 * time.Hour),
		Packages: map[string]map[string]map[string]manifest.Entry{}}
	data, _ := json.MarshalIndent(m, "", "  ")
	data = append(data, '\n')
	mf, sf := filepath.Join(dir, "manifest.json"), filepath.Join(dir, "manifest.json.sig")
	if err := os.WriteFile(mf, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sf, []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data))+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmdRelease([]string{"verify", "-pub", pubPath, "-channel", "stable", mf, sf}); err != nil {
		t.Fatal(err)
	}
	if err := cmdRelease([]string{"verify", "-pub", pubPath, "-channel", "beta", mf, sf}); err == nil {
		t.Fatal("debió rechazar el canal beta")
	}
}

func TestReleaseUnknownSubcommand(t *testing.T) {
	if err := cmdRelease([]string{"no-existe"}); err == nil {
		t.Fatal("esperaba error")
	}
}
