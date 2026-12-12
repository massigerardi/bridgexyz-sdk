package virtualaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestSandboxDeactivateReactivate(t *testing.T) {
	service := sandboxService(t)
	created := newSandboxVirtualAccount(t)
	customerID := created.CustomerID

	deactivated, err := service.Deactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Deactivate: %v", err)
	}
	logAction(t, "Deactivate", deactivated)
	assertAction(t, "Deactivate", deactivated, created.ID, shared.VirtualAccountActivationStatusDeactivated)

	// A repeated deactivate answers 200 with the deactivated account (CD-66).
	again, err := service.Deactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("repeat Deactivate: %v", err)
	}
	logAction(t, "repeat Deactivate", again)
	assertAction(t, "repeat Deactivate", again, created.ID, shared.VirtualAccountActivationStatusDeactivated)

	reactivated, err := service.Reactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Reactivate: %v", err)
	}
	logAction(t, "Reactivate", reactivated)
	assertAction(t, "Reactivate", reactivated, created.ID, shared.VirtualAccountActivationStatusActivated)

	// A reactivate of the now active account answers 400 invalid_parameters
	// (CD-66).
	refused, err := service.Reactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("repeat Reactivate: err = %v, want *shared.APIError", err)
	}
	t.Logf("repeat Reactivate account %s: status %d, code %q, fields %v", created.ID, apiError.StatusCode, apiError.Code, apiError.Fields)
	if refused != nil || apiError.StatusCode != http.StatusBadRequest || apiError.Code != "invalid_parameters" {
		t.Errorf("repeat Reactivate: account nil %v, status %d, code %q, want true, 400, %q", refused == nil, apiError.StatusCode, apiError.Code, "invalid_parameters")
	}
}

// logAction logs the id and status of the account call returned, never
// account data.
func logAction(t *testing.T, call string, account *virtualaccounts.VirtualAccount) {
	t.Helper()
	t.Logf("%s account %s: status %s", call, account.ID, account.Status)
}

// assertAction fails unless account has the id wantID and the status
// wantStatus.
func assertAction(t *testing.T, call string, account *virtualaccounts.VirtualAccount, wantID string, wantStatus shared.VirtualAccountActivationStatus) {
	t.Helper()
	if account.ID != wantID || account.Status != wantStatus {
		t.Errorf("%s: ID, Status = %q, %q, want %q, %q", call, account.ID, account.Status, wantID, wantStatus)
	}
}
