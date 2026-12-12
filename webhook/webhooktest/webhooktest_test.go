package webhooktest_test

import (
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"math/big"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
	"github.com/massigerardi/bridgexyz-sdk/webhook/webhooktest"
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

// loadTestPublicKey returns the public half of the throwaway key that signed
// the openssl vector, committed as testdata/webhook/test_key.pub.pem.
func loadTestPublicKey(t testing.TB) *rsa.PublicKey {
	t.Helper()
	keyText, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "test_key.pub.pem"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := webhook.ParsePublicKey(string(keyText))
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// signatureBytes returns the strict-base64-decoded v0 value of a header that
// carries exactly t=<ms>,v0=<base64>.
func signatureBytes(t testing.TB, header string) []byte {
	t.Helper()
	_, encoded, found := strings.Cut(header, ",v0=")
	if !found {
		t.Fatalf("header has no v0: %q", header)
	}
	signature, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil {
		t.Fatalf("v0 is not strict base64: %v", err)
	}
	return signature
}

// encodedMessage recovers the PKCS#1 v1.5 encoded message a signature was
// made over: signature^E mod N, left-padded to the key size.
func encodedMessage(key *rsa.PublicKey, signature []byte) []byte {
	recovered := new(big.Int).Exp(new(big.Int).SetBytes(signature), big.NewInt(int64(key.E)), key.N)
	return recovered.FillBytes(make([]byte, key.Size()))
}

func TestSignatureOpenSSLBytes(t *testing.T) {
	keyText, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "test_key.pem"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("testdata/webhook/test_key.pem is absent: the private key is gitignored and never committed")
	}
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(keyText)
	if block == nil {
		t.Fatal("testdata/webhook/test_key.pem holds no PEM block")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("test_key.pem is a %T, want *rsa.PrivateKey", parsed)
	}
	vector, body := loadOpenSSLVector(t)

	if got := webhooktest.Signature(key, time.UnixMilli(vector.T), body); got != vector.Header {
		t.Fatalf("Signature = %q, want the openssl header %q", got, vector.Header)
	}
}

func TestSignatureEncodedMessage(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	key, _ := webhooktest.GenerateKey(t)

	header := webhooktest.Signature(key, time.UnixMilli(vector.T), body)

	const prefix = "t=1767225600000,v0="
	if !strings.HasPrefix(header, prefix) {
		t.Fatalf("header %q lacks the prefix %q", header, prefix)
	}
	if length := len(strings.TrimPrefix(header, prefix)); length != 344 {
		t.Fatalf("v0 is %d characters, want 344", length)
	}
	signed := encodedMessage(&key.PublicKey, signatureBytes(t, header))
	openSSL := encodedMessage(loadTestPublicKey(t), signatureBytes(t, vector.Header))
	if !bytes.Equal(signed, openSSL) {
		t.Fatalf("encoded message differs from the openssl vector's\n got %x\nwant %x", signed, openSSL)
	}
}

func TestSignatureTruncatesToMilliseconds(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	key, _ := webhooktest.GenerateKey(t)
	at := time.UnixMilli(vector.T)

	exact := webhooktest.Signature(key, at, body)
	later := webhooktest.Signature(key, at.Add(999*time.Microsecond), body)
	if exact != later {
		t.Fatalf("Signature changed within one millisecond:\n%q\n%q", exact, later)
	}
}

func TestGenerateKey(t *testing.T) {
	key, publicPEM := webhooktest.GenerateKey(t)
	again, againPEM := webhooktest.GenerateKey(t)

	if key != again || publicPEM != againPEM {
		t.Fatal("GenerateKey returned a different key on the second call")
	}
	if !strings.HasPrefix(publicPEM, "-----BEGIN PUBLIC KEY-----") {
		t.Fatalf("PEM does not start with BEGIN PUBLIC KEY: %q", publicPEM)
	}
	if bits := key.N.BitLen(); bits != 2048 {
		t.Fatalf("key is %d bits, want 2048", bits)
	}
	parsed, err := webhook.ParsePublicKey(publicPEM)
	if err != nil {
		t.Fatalf("ParsePublicKey: %v", err)
	}
	if !parsed.Equal(&key.PublicKey) {
		t.Fatal("parsed PEM is not the key's public half")
	}
}

func TestNewRequest(t *testing.T) {
	key, publicPEM := webhooktest.GenerateKey(t)
	body := []byte(`{"event_id":"wh_test"}`)

	request := webhooktest.NewRequest(t, key, body)

	if request.Method != http.MethodPost {
		t.Fatalf("method = %q, want POST", request.Method)
	}
	if request.URL.Path != "/" {
		t.Fatalf("path = %q, want /", request.URL.Path)
	}
	if contentType := request.Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	header := request.Header.Get(webhook.SignatureHeader)
	if header == "" {
		t.Fatalf("%s header is missing", webhook.SignatureHeader)
	}
	readBody, err := io.ReadAll(request.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readBody, body) {
		t.Fatalf("body = %q, want %q", readBody, body)
	}
	publicKey, err := webhook.ParsePublicKey(publicPEM)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := webhook.NewVerifier([]*rsa.PublicKey{publicKey})
	if err != nil {
		t.Fatal(err)
	}
	if err := verifier.Verify(header, body); err != nil {
		t.Fatalf("Verify = %v, want nil", err)
	}
}
