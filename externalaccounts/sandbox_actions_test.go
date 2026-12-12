package externalaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// actionsIBAN is the account number of the account
// TestSandboxDeactivateReactivate creates. It differs from the other sandbox
// IBANs so a duplicate_external_account refusal cannot hit it.
const actionsIBAN = "DE08370400440532013003"

func TestSandboxDeactivateReactivate(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: actionsIBAN, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	deactivated, err := service.Deactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Deactivate: %v", err)
	}
	logAction(t, "Deactivate", deactivated)
	if deactivated.ID != created.ID || deactivated.Active || deactivated.DeactivationReason == "" {
		t.Errorf("ID, Active, DeactivationReason = %q, %v, %q, want %q, false, non-empty", deactivated.ID, deactivated.Active, deactivated.DeactivationReason, created.ID)
	}

	// A repeated deactivate answers 200 with the inactive account (CD-54).
	again, err := service.Deactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("repeat Deactivate: %v", err)
	}
	logAction(t, "repeat Deactivate", again)
	if again.ID != created.ID || again.Active {
		t.Errorf("repeat Deactivate: ID, Active = %q, %v, want %q, false", again.ID, again.Active, created.ID)
	}

	reactivated, err := service.Reactivate(t.Context(), customerID, created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Reactivate: %v", err)
	}
	logAction(t, "Reactivate", reactivated)
	if reactivated.ID != created.ID || !reactivated.Active {
		t.Errorf("ID, Active = %q, %v, want %q, true", reactivated.ID, reactivated.Active, created.ID)
	}

	// A repeated reactivate answers 400 invalid_parameters (CD-54).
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

// logAction logs the id, active flag and deactivation reason of the account
// call returned, never account data.
func logAction(t *testing.T, call string, account *externalaccounts.ExternalAccount) {
	t.Helper()
	t.Logf("%s account %s: active %v, deactivation_reason %q (known %v)",
		call, account.ID, account.Active, account.DeactivationReason, account.DeactivationReason.IsKnown())
}
