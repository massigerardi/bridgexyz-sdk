package webhook_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridge-sdk/internal/testkit"
	"github.com/massigerardi/bridge-sdk/webhook"
)

// openSSLVector is testdata/webhook/openssl_vector.json: a header OpenSSL 3
// produced for openssl_body.json with testdata/webhook/test_key.pem.
type openSSLVector struct {
	T      int64  `json:"t"`
	Header string `json:"header"`
}

// loadOpenSSLVector returns the openssl vector and the exact raw bytes of the
// body it signs, with no normalization.
func loadOpenSSLVector(t testing.TB) (openSSLVector, []byte) {
	t.Helper()
	vectorBytes, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "openssl_vector.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vector openSSLVector
	if err := json.Unmarshal(vectorBytes, &vector); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "openssl_body.json"))
	if err != nil {
		t.Fatal(err)
	}
	return vector, body
}

// loadTestKey returns the throwaway PKCS#8 key that signed the openssl
// vector. The key is never committed, so the test skips when it is absent.
func loadTestKey(t testing.TB) *rsa.PrivateKey {
	t.Helper()
	keyText, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "test_key.pem"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("testdata/webhook/test_key.pem is absent; it is never committed")
	}
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(keyText)
	if block == nil {
		t.Fatal("test_key.pem holds no PEM block")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("test_key.pem holds a %T, want *rsa.PrivateKey", parsed)
	}
	return key
}

// generateKey returns a fresh 2048-bit RSA key.
func generateKey(t testing.TB) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// publicPEM returns key as SPKI PEM (BEGIN PUBLIC KEY), the form Bridge uses
// for an endpoint's public_key.
func publicPEM(t testing.TB, key *rsa.PublicKey) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

// newFixedVerifier returns a Verifier over keys whose clock always reads at.
func newFixedVerifier(t testing.TB, at time.Time, keys ...*rsa.PublicKey) *webhook.Verifier {
	t.Helper()
	verifier, err := webhook.NewVerifier(keys)
	if err != nil {
		t.Fatal(err)
	}
	webhook.SetClock(verifier, func() time.Time { return at })
	return verifier
}

// signHeader returns a signature header for body signed by key at the given t
// text. It reproduces Bridge's construction, RSA PKCS#1 v1.5 over
// SHA256(SHA256(t + "." + body)), independently of the package under test;
// the openssl vector is the oracle that keeps it honest.
func signHeader(t testing.TB, key *rsa.PrivateKey, timestamp string, body []byte) string {
	t.Helper()
	inner := sha256.Sum256(append([]byte(timestamp+"."), body...))
	outer := sha256.Sum256(inner[:])
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, outer[:])
	if err != nil {
		t.Fatal(err)
	}
	return "t=" + timestamp + ",v0=" + base64.StdEncoding.EncodeToString(signature)
}

func TestOpenSSLVector(t *testing.T) {
	privateKey := loadTestKey(t)
	vector, body := loadOpenSSLVector(t)
	prefix := "t=" + strconv.FormatInt(vector.T, 10) + ",v0="
	signature, found := strings.CutPrefix(vector.Header, prefix)
	if !found || len(signature) != 344 {
		t.Fatalf("header has the wrong shape: prefix found %t, signature length %d", found, len(signature))
	}

	key, err := webhook.ParsePublicKey(publicPEM(t, &privateKey.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	verifier := newFixedVerifier(t, time.UnixMilli(vector.T), key)
	if err := verifier.Verify(vector.Header, body); err != nil {
		t.Fatalf("Verify(openssl vector) = %v, want nil", err)
	}

	altered := slices.Clone(body)
	altered[0] ^= 0x01
	if err := verifier.Verify(vector.Header, altered); !errors.Is(err, webhook.ErrBadSignature) {
		t.Fatalf("Verify(altered body) = %v, want ErrBadSignature", err)
	}
}
