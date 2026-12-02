package manifest

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestVerify(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("{\"schema\":1}\n")
	good := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data)) + "\n")
	if err := Verify(data, good, pub); err != nil {
		t.Fatal(err)
	}
	bad := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte("otro"))) + "\n")
	if err := Verify(data, bad, pub); err == nil {
		t.Fatal("debió rechazar la firma de otros datos")
	}
	if err := Verify(data, []byte("no-base64"), pub); err == nil {
		t.Fatal("debió rechazar una firma ilegible")
	}
}
