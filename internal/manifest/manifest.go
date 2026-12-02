// Package manifest contiene el formato del manifiesto firmado y su verificación.
// Lo comparten el productor (internal/publisher, que lo genera y firma) y cualquier
// herramienta que necesite comprobar la firma de un manifiesto publicado.
package manifest

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Entry es el build más reciente (no retirado) de una versión de un paquete en una plataforma.
type Entry struct {
	Build      int               `json:"build"`
	URL        string            `json:"url"`
	SHA256     string            `json:"sha256"`
	Size       int64             `json:"size"`
	Published  time.Time         `json:"published"`
	Prerelease bool              `json:"prerelease,omitempty"`
	LTS        bool              `json:"lts,omitempty"`
	Yanked     map[string]string `json:"yanked,omitempty"` // build -> motivo
}

// Manifest es un manifiesto de un canal: paquete -> versión -> plataforma -> Entry.
type Manifest struct {
	Schema    int                                    `json:"schema"`
	Channel   string                                 `json:"channel"`
	Serial    int64                                  `json:"serial"`
	Generated time.Time                              `json:"generated"`
	Expires   time.Time                              `json:"expires"`
	Packages  map[string]map[string]map[string]Entry `json:"packages"`
}

func decodeB64(s string, n int) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	if len(b) != n {
		return nil, fmt.Errorf("longitud %d, se esperaban %d bytes", len(b), n)
	}
	return b, nil
}

// Verify comprueba la firma Ed25519 (en base64) de data contra la clave pública dada.
func Verify(data, sig []byte, pub ed25519.PublicKey) error {
	s, err := decodeB64(string(sig), ed25519.SignatureSize)
	if err != nil {
		return fmt.Errorf("firma ilegible: %w", err)
	}
	if !ed25519.Verify(pub, data, s) {
		return errors.New("la firma del manifiesto NO verifica")
	}
	return nil
}
