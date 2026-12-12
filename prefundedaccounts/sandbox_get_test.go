package prefundedaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// probePrefundedAccountID is a well-formed prefunded account id that does not
// exist.
const probePrefundedAccountID = "pa_sdk_probe"

// TestSandboxGet reads the first listed prefunded account. The sandbox list
// was empty on 2026-12-07 (CD-96), so it then pins the refusal the sandbox
// answered for a made-up id on 2026-12-07: 400 not_found, not 404, so
// shared.IsNotFound is false (CD-97).
func TestSandboxGet(t *testing.T) {
	client := sandboxtest.Client(t)

	service := prefundedaccounts.NewService(client)
	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) > 0 {
		id := page.Data[0].ID
		account, err := service.Get(t.Context(), id)
		if err != nil {
			t.Fatalf("Get(%s): %v", id, err)
		}
		t.Logf("got prefunded account %s", account.ID)
		if account.ID != id {
			t.Errorf("ID = %q, want %q", account.ID, id)
		}
		if account.Currency == "" {
			t.Error("Currency is empty")
		}
		return
	}

	account, err := service.Get(t.Context(), probePrefundedAccountID)
	if account != nil {
		t.Errorf("got prefunded account %s, want a refusal", account.ID)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("refused: status %d, code %q", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "not_found" {
		t.Errorf("status, code = %d, %q, want 400, %q", apiErr.StatusCode, apiErr.Code, "not_found")
	}
	if shared.IsNotFound(err) {
		t.Error("IsNotFound = true, want false for the sandbox's 400")
	}
}
