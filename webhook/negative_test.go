package webhook_test

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// vectorSignature returns the v0 value of the openssl vector's header.
func vectorSignature(t *testing.T, header string) string {
	t.Helper()
	_, signature, found := strings.Cut(header, ",v0=")
	if !found {
		t.Fatal("openssl vector header has no v0")
	}
	return signature
}

// expectVerifyError fails the test unless verifier.Verify(header, body)
// returns an error matching want.
func expectVerifyError(t *testing.T, verifier *webhook.Verifier, header string, body []byte, want error) {
	t.Helper()
	if err := verifier.Verify(header, body); !errors.Is(err, want) {
		t.Fatalf("Verify = %v, want %v", err, want)
	}
}

func TestVerify_Negative(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	key := loadTestPublicKey(t)
	timestamp := strconv.FormatInt(vector.T, 10)
	signedAt := time.UnixMilli(vector.T)
	verifier := newFixedVerifier(t, signedAt, key)

	t.Run("single hash", func(t *testing.T) {
		privateKey := generateKey(t)
		inner := sha256.Sum256(append([]byte(timestamp+"."), body...))
		signature, err := rsa.SignPKCS1v15(nil, privateKey, crypto.SHA256, inner[:])
		if err != nil {
			t.Fatal(err)
		}
		header := "t=" + timestamp + ",v0=" + base64.StdEncoding.EncodeToString(signature)
		singleHashVerifier := newFixedVerifier(t, signedAt, &privateKey.PublicKey)
		expectVerifyError(t, singleHashVerifier, header, body, webhook.ErrBadSignature)
	})

	t.Run("seconds timestamp", func(t *testing.T) {
		seconds := vector.T / 1000
		header := "t=" + strconv.FormatInt(seconds, 10) + ",v0=" + vectorSignature(t, vector.Header)
		expectVerifyError(t, verifier, header, body, webhook.ErrStaleTimestamp)
		secondsVerifier := newFixedVerifier(t, time.UnixMilli(seconds), key)
		expectVerifyError(t, secondsVerifier, header, body, webhook.ErrBadSignature)
	})

	t.Run("re-serialized body", func(t *testing.T) {
		var decoded any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Fatal(err)
		}
		reserialized, err := json.Marshal(decoded)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(reserialized, body) {
			t.Fatal("re-serialized body equals the signed bytes, so this row would prove nothing")
		}
		expectVerifyError(t, verifier, vector.Header, reserialized, webhook.ErrBadSignature)
	})

	t.Run("wrong key", func(t *testing.T) {
		wrongKeyVerifier := newFixedVerifier(t, signedAt, &generateKey(t).PublicKey)
		expectVerifyError(t, wrongKeyVerifier, vector.Header, body, webhook.ErrBadSignature)
	})

	t.Run("altered body", func(t *testing.T) {
		altered := slices.Clone(body)
		altered[len(altered)/2] ^= 0x01
		expectVerifyError(t, verifier, vector.Header, altered, webhook.ErrBadSignature)
	})
}

func TestVerify_SignatureOrder(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	timestamp := strconv.FormatInt(vector.T, 10)
	verifier := newFixedVerifier(t, time.UnixMilli(vector.T), loadTestPublicKey(t))
	otherKeySignature := vectorSignature(t, signHeader(t, generateKey(t), timestamp, body))
	decoys := []string{
		base64.StdEncoding.EncodeToString(make([]byte, 256)),
		otherKeySignature,
		"YR==",
	}
	headerOf := func(signatures []string) string {
		return "t=" + timestamp + ",v0=" + strings.Join(signatures, ",v0=")
	}

	positions := map[string]int{"first": 0, "middle": 2, "last": len(decoys)}
	for name, position := range positions {
		t.Run(name, func(t *testing.T) {
			signatures := slices.Insert(slices.Clone(decoys), position, vectorSignature(t, vector.Header))
			if err := verifier.Verify(headerOf(signatures), body); err != nil {
				t.Fatalf("Verify with the real v0 %s = %v, want nil", name, err)
			}
		})
	}
	t.Run("decoys only", func(t *testing.T) {
		expectVerifyError(t, verifier, headerOf(decoys), body, webhook.ErrBadSignature)
	})
}
