// Package webhooktest signs Bridge webhook deliveries for tests of handlers
// built on package webhook.
//
// It is test support only. Its keys are generated in the test process and
// must never be configured as an endpoint key outside tests. The package ships
// no constant, embedded or committed private key.
//
// Signature reproduces Bridge's scheme: RSA PKCS#1 v1.5 over
// SHA256(SHA256(t + "." + body)), sent as t=<ms>,v0=<base64>.
package webhooktest

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// generatedKey is the process-wide test key and its public half as SPKI PEM.
type generatedKey struct {
	key       *rsa.PrivateKey
	publicPEM string
}

// cachedKey generates the test key once per process.
var cachedKey = sync.OnceValues(func() (generatedKey, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return generatedKey{}, err
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return generatedKey{}, err
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	return generatedKey{key: key, publicPEM: string(publicPEM)}, nil
})

// GenerateKey returns a throwaway 2048-bit RSA key and its public half as SPKI
// PEM (BEGIN PUBLIC KEY), the form webhook.ParsePublicKey reads. The key is
// generated once per process: every call returns the same key and PEM. A test
// that needs a second, distinct key generates it itself with rsa.GenerateKey.
// It fails the test when the key cannot be generated.
func GenerateKey(t testing.TB) (*rsa.PrivateKey, string) {
	t.Helper()
	generated, err := cachedKey()
	if err != nil {
		t.Fatalf("bridge: webhooktest: generate key: %v", err)
	}
	return generated.key, generated.publicPEM
}

// Signature returns the X-Webhook-Signature header value Bridge would send for
// body signed with key at time at: t=<ms>,v0=<base64>. t is at in Unix
// milliseconds, so sub-millisecond time is truncated. v0 is the padded
// standard base64 of the RSA PKCS#1 v1.5 signature over
// SHA256(SHA256(t + "." + body)).
//
// Signature panics when key cannot sign, which only an invalid or undersized
// key causes.
func Signature(key *rsa.PrivateKey, at time.Time, body []byte) string {
	milliseconds := strconv.FormatInt(at.UnixMilli(), 10)
	inner := sha256.Sum256(append([]byte(milliseconds+"."), body...))
	outer := sha256.Sum256(inner[:])
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, outer[:])
	if err != nil {
		panic("bridge: webhooktest: sign: " + err.Error())
	}
	return "t=" + milliseconds + ",v0=" + base64.StdEncoding.EncodeToString(signature)
}

// NewRequest returns a POST request to "/" carrying body, with Content-Type
// application/json and the webhook.SignatureHeader header signed with key at
// time.Now(). Inside a testing/synctest bubble, time.Now() is the bubble's
// clock. The request's context is t.Context().
func NewRequest(t testing.TB, key *rsa.PrivateKey, body []byte) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body))
	request.Header.Set(webhook.SignatureHeader, Signature(key, time.Now(), body))
	request.Header.Set("Content-Type", "application/json")
	return request
}
