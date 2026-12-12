package webhook_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// keyEscaped replaces every newline in pemText with a literal \n, the form an
// environment variable often holds.
func keyEscaped(pemText string) string {
	return strings.ReplaceAll(pemText, "\n", `\n`)
}

// keyPKCS1PEM returns key as PKCS#1 PEM (BEGIN RSA PUBLIC KEY).
func keyPKCS1PEM(key *rsa.PublicKey) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(key)}))
}

// keyECDSAPEM returns a fresh ECDSA P-256 public key as SPKI PEM.
func keyECDSAPEM(t *testing.T) string {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&private.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func TestParsePublicKey(t *testing.T) {
	private := generateKey(t)
	source := &private.PublicKey
	accepted := map[string]string{
		"SPKI":                  publicPEM(t, source),
		"SPKI literal newline":  keyEscaped(publicPEM(t, source)),
		"PKCS1":                 keyPKCS1PEM(source),
		"PKCS1 literal newline": keyEscaped(keyPKCS1PEM(source)),
	}
	for name, pemText := range accepted {
		t.Run(name, func(t *testing.T) {
			key, err := webhook.ParsePublicKey(pemText)
			if err != nil {
				t.Fatalf("ParsePublicKey = %v, want nil", err)
			}
			if key.N.Cmp(source.N) != 0 || key.E != source.E {
				t.Fatal("parsed key differs from the source key")
			}
		})
	}

	privateDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	rejected := map[string]string{
		"private key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})),
		"ECDSA":       keyECDSAPEM(t),
		"empty":       "",
		"garbage":     "not a key MARKER-SENTINEL",
	}
	for name, pemText := range rejected {
		t.Run(name, func(t *testing.T) {
			key, err := webhook.ParsePublicKey(pemText)
			if err == nil || key != nil {
				t.Fatalf("ParsePublicKey = %v, %v, want nil and an error", key, err)
			}
			text := err.Error()
			if !strings.HasPrefix(text, "bridge: webhook") {
				t.Errorf("error %q lacks the bridge: webhook prefix", text)
			}
			if strings.Contains(text, "MARKER-SENTINEL") || (pemText != "" && strings.Contains(text, pemText)) {
				t.Errorf("error %q echoes its input", text)
			}
		})
	}
}

func TestNewVerifier(t *testing.T) {
	valid := &generateKey(t).PublicKey
	refused := map[string][]*rsa.PublicKey{
		"nil":            nil,
		"empty":          {},
		"nil entry":      {nil},
		"valid then nil": {valid, nil},
	}
	for name, keys := range refused {
		t.Run(name, func(t *testing.T) {
			verifier, err := webhook.NewVerifier(keys)
			if err == nil || verifier != nil {
				t.Fatalf("NewVerifier = %v, %v, want nil and an error", verifier, err)
			}
			if !strings.HasPrefix(err.Error(), "bridge: webhook") {
				t.Errorf("error %q lacks the bridge: webhook prefix", err)
			}
			if errors.Is(err, webhook.ErrNoKeys) != (len(keys) == 0) {
				t.Errorf("%s: errors.Is(err, ErrNoKeys) = %v, want %v", name, errors.Is(err, webhook.ErrNoKeys), len(keys) == 0)
			}
		})
	}

	t.Run("one valid key", func(t *testing.T) {
		verifier, err := webhook.NewVerifier([]*rsa.PublicKey{valid})
		if err != nil || verifier == nil {
			t.Fatalf("NewVerifier = %v, %v, want a Verifier", verifier, err)
		}
	})
}
