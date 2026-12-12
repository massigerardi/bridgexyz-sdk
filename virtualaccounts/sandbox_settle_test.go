package virtualaccounts_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

const (
	// settleInterval is the wait between two history reads (D-14).
	settleInterval = 2 * time.Second
	// settleTimeout bounds the wait for settled events (D-14).
	settleTimeout = 60 * time.Second
)

// sandboxHistory holds the only history fields the settle helper reads. It
// is raw on purpose: the typed history (VAC-06) does not exist yet.
type sandboxHistory struct {
	Data []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	} `json:"data"`
}

// awaitEvents reads the history of the virtual account virtualAccountID of
// customerID every settleInterval until at least want events of eventType
// exist, and returns their ids. It fails the test after settleTimeout or on
// a read error, and stops when the test's context is done. Only test code
// polls; SDK methods never wait (D-14).
func awaitEvents(t *testing.T, customerID, virtualAccountID, eventType string, want int) []string {
	t.Helper()
	client := sandboxtest.Client(t)
	ctx := t.Context()
	path := "/customers/" + url.PathEscape(customerID) + "/virtual_accounts/" + url.PathEscape(virtualAccountID) + "/history"
	start := time.Now()
	var ids []string
	for {
		var history sandboxHistory
		if err := client.Get(ctx, path, url.Values{"limit": {"100"}}, &history); err != nil {
			t.Fatalf("sandbox test: history of %s: %v", virtualAccountID, err)
		}
		ids = ids[:0]
		for _, event := range history.Data {
			if event.Type == eventType {
				ids = append(ids, event.ID)
			}
		}
		elapsed := time.Since(start)
		if len(ids) >= want {
			t.Logf("sandbox test: %d %s events on %s after %s", len(ids), eventType, virtualAccountID, elapsed.Round(time.Millisecond))
			return ids
		}
		if elapsed >= settleTimeout {
			t.Fatalf("sandbox test: %d %s events on %s after %s, want %d", len(ids), eventType, virtualAccountID, elapsed.Round(time.Millisecond), want)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("sandbox test: waiting for %s on %s: %v", eventType, virtualAccountID, ctx.Err())
		case <-time.After(settleInterval):
		}
	}
}
