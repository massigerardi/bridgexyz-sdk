package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// sandboxService skips the test unless sandbox reads and writes are enabled,
// and returns a Service backed by the sandbox client. The read gate runs
// first, so without any flag the skip message names BRIDGE_SANDBOX=1.
func sandboxService(t *testing.T) *transfers.Service {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	return transfers.NewService(client)
}
