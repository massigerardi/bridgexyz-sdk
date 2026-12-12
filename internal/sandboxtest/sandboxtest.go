// Package sandboxtest gates and supports opt-in tests against the real Bridge
// sandbox. Those tests run only with BRIDGE_SANDBOX=1 in the environment, and
// state-changing ones also need BRIDGE_SANDBOX_WRITE=1. They are never
// selected by build tags, so go test ./... compiles them and skips them.
//
// Run them with -count=1, because the test cache cannot see remote state, and
// keep them serial. They log only statuses and ids, never keys or PII.
package sandboxtest

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/dotenv"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// skipSandbox is the skip message of a sandbox test without the flag.
	skipSandbox = "sandbox test: set BRIDGE_SANDBOX=1 to run it against the Bridge sandbox"
	// skipWrite is the skip message of a state-changing sandbox test without
	// the write flag.
	skipWrite = "sandbox test changes state: set BRIDGE_SANDBOX_WRITE=1 to run it"
	// missingKey is the failure message when the flag is set but no sandbox
	// key is. It never contains the key.
	missingKey = "sandbox test: BRIDGE_API_KEY must be an sk-test sandbox key; set BRIDGE_API_KEY or copy .env.test.example to .env.test and fill it in"
	// sandboxKeyPrefix starts every sandbox API key.
	sandboxKeyPrefix = "sk-test"
	// timeout matches the timeout of the default HTTP client bridge.New uses.
	timeout = 30 * time.Second
)

// APIKey returns the sandbox API key. It skips the test unless
// BRIDGE_SANDBOX=1, read from the environment only. It then loads the
// module-root .env.test when present (variables already set in the
// environment win) and fails the test when BRIDGE_API_KEY is empty or not an
// sk-test key.
func APIKey(t *testing.T) string {
	t.Helper()
	if os.Getenv("BRIDGE_SANDBOX") != "1" {
		t.Skip(skipSandbox)
	}
	if err := dotenv.Load(testkit.Path(t, ".env.test")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("sandbox test: %v", err)
	}
	apiKey := os.Getenv("BRIDGE_API_KEY")
	if !strings.HasPrefix(apiKey, sandboxKeyPrefix) {
		t.Fatal(missingKey)
	}
	return apiKey
}

// Client returns a transport client for the Bridge sandbox, gated like
// APIKey. It goes through the same key/host guard as bridge.New with
// bridge.WithSandbox, and makes no request.
func Client(t *testing.T) *transport.Client {
	t.Helper()
	client, err := transport.New(APIKey(t), true, &http.Client{Timeout: timeout})
	if err != nil {
		t.Fatalf("sandbox test: %v", err)
	}
	return client
}

// RequireWrite skips a state-changing sandbox test unless
// BRIDGE_SANDBOX_WRITE=1, read from the environment only. Call it in every
// test that changes sandbox state.
func RequireWrite(t *testing.T) {
	t.Helper()
	if os.Getenv("BRIDGE_SANDBOX_WRITE") != "1" {
		t.Skip(skipWrite)
	}
}

// IdempotencyKey returns a fresh idempotency key for a sandbox test:
// "sdk-test-" followed by 26 random base32 characters. Only tests generate
// keys; the SDK never does.
func IdempotencyKey(t *testing.T) shared.IdempotencyKey {
	t.Helper()
	return shared.IdempotencyKey("sdk-test-" + rand.Text())
}

// UniqueEmail returns a fresh lower-case email address for a sandbox test:
// "sdk-test-", 26 random base32 characters and "@example.com".
func UniqueEmail(t *testing.T) string {
	t.Helper()
	return "sdk-test-" + strings.ToLower(rand.Text()) + "@example.com"
}
