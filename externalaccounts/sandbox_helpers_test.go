package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridge-sdk/externalaccounts"
	"github.com/massigerardi/bridge-sdk/internal/sandboxtest"
)

// sandboxService skips the test unless sandbox writes are enabled, and
// returns a Service on the sandbox client.
func sandboxService(t *testing.T) *externalaccounts.Service {
	t.Helper()
	sandboxtest.RequireWrite(t)
	return externalaccounts.NewService(sandboxtest.Client(t))
}
