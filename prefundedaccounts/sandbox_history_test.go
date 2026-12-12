package prefundedaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// historyPlaceholderAccountID is a well-formed prefunded account id that
// cannot exist.
const historyPlaceholderAccountID = "00000000-0000-0000-0000-000000000000"

// TestSandboxHistory reads the history of every listed prefunded account.
// The sandbox list was empty on 2026-12-07 (CD-96), so it also pins what the
// sandbox answered for a placeholder id on 2026-12-07: 400 not_found, not
// 404 (CD-98).
func TestSandboxHistory(t *testing.T) {
	client := sandboxtest.Client(t)

	service := prefundedaccounts.NewService(client)
	accounts, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	t.Logf("sandbox test: %d prefunded accounts", len(accounts.Data))
	for _, account := range accounts.Data {
		assertSandboxAccountHistory(t, service, account.ID)
	}

	page, err := service.ListHistory(t.Context(), historyPlaceholderAccountID, prefundedaccounts.HistoryListParams{})
	if page != nil {
		t.Errorf("placeholder history = count %d, %d events, want a refusal", page.Count, len(page.Data))
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("sandbox test: placeholder history refused: status %d, code %q", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "not_found" {
		t.Errorf("status, code = %d, %q, want 400, %q", apiErr.StatusCode, apiErr.Code, "not_found")
	}
}

// assertSandboxAccountHistory reads the history of the prefunded account
// accountID with ListHistory and with AllHistory at limit 1, and fails on an
// error, an empty event id or a repeated event id.
func assertSandboxAccountHistory(t *testing.T, service *prefundedaccounts.Service, accountID string) {
	t.Helper()
	page, err := service.ListHistory(t.Context(), accountID, prefundedaccounts.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory(%s): %v", accountID, err)
	}
	t.Logf("sandbox test: ListHistory on %s: count %d, %d events", accountID, page.Count, len(page.Data))

	seen := map[string]bool{}
	for event, err := range service.AllHistory(t.Context(), accountID, prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("AllHistory(%s): %v", accountID, err)
		}
		t.Logf("sandbox test: event %s, type %q", event.ID, event.Type)
		if event.ID == "" {
			t.Errorf("AllHistory(%s) yielded an event with an empty id", accountID)
		}
		if seen[event.ID] {
			t.Errorf("AllHistory(%s) yielded event %s twice", accountID, event.ID)
		}
		seen[event.ID] = true
	}
	t.Logf("sandbox test: AllHistory with limit 1 on %s: %d events", accountID, len(seen))
}
