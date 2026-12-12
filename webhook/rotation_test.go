package webhook_test

import (
	"crypto/rsa"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// rotationParse parses pemText with ParsePublicKey and fails the test on error.
func rotationParse(t *testing.T, pemText string) *rsa.PublicKey {
	t.Helper()
	key, err := webhook.ParsePublicKey(pemText)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestVerify_Rotation(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	timestamp := strconv.FormatInt(vector.T, 10)
	keyA, keyB, keyC := generateKey(t), generateKey(t), generateKey(t)
	publicA := rotationParse(t, publicPEM(t, &keyA.PublicKey))
	publicB := rotationParse(t, keyEscaped(keyPKCS1PEM(&keyB.PublicKey)))
	verifier := newFixedVerifier(t, time.UnixMilli(vector.T), publicA, publicB)

	signatureC := strings.TrimPrefix(signHeader(t, keyC, timestamp, body), "t="+timestamp+",")
	signatureB := strings.TrimPrefix(signHeader(t, keyB, timestamp, body), "t="+timestamp+",")
	cases := map[string]struct {
		header string
		want   error
	}{
		"signed by A":         {header: signHeader(t, keyA, timestamp, body)},
		"signed by B":         {header: signHeader(t, keyB, timestamp, body)},
		"signed by C":         {header: signHeader(t, keyC, timestamp, body), want: webhook.ErrBadSignature},
		"bad v0 then good v0": {header: "t=" + timestamp + "," + signatureC + "," + signatureB},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if err := verifier.Verify(testCase.header, body); !errors.Is(err, testCase.want) {
				t.Fatalf("Verify = %v, want %v", err, testCase.want)
			}
		})
	}
}

func TestVerify_Concurrent(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	timestamp := strconv.FormatInt(vector.T, 10)
	privateA := generateKey(t)
	header := signHeader(t, privateA, timestamp, body)
	keyC := &generateKey(t).PublicKey
	keys := []*rsa.PublicKey{&privateA.PublicKey}
	verifier := newFixedVerifier(t, time.UnixMilli(vector.T), keys...)
	altered := slices.Clone(body)
	altered[0] ^= 0x01

	var group sync.WaitGroup
	for range 32 {
		group.Go(func() {
			for range 4 {
				if err := verifier.Verify(header, body); err != nil {
					t.Errorf("Verify(signed delivery) = %v, want nil", err)
				}
				if err := verifier.Verify(header, altered); !errors.Is(err, webhook.ErrBadSignature) {
					t.Errorf("Verify(altered body) = %v, want ErrBadSignature", err)
				}
			}
		})
	}
	group.Wait()

	keys[0] = keyC
	if err := verifier.Verify(header, body); err != nil {
		t.Fatalf("Verify after the caller changed its key slice = %v, want nil", err)
	}
}
