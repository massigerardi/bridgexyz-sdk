package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxDelete(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: sandboxIBAN, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Bridge answers 200 with the deleted account, marked deleted_by_developer
	// (CD-53).
	deleted, err := service.Delete(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	t.Logf("Delete customer %s account %s: ok, id %q, active %v, deactivation_reason %q", customerID, created.ID, deleted.ID, deleted.Active, deleted.DeactivationReason)
	if deleted.ID != created.ID {
		t.Errorf("ID = %q, want %q", deleted.ID, created.ID)
	}
	if deleted.Active || deleted.DeactivationReason != externalaccounts.DeactivationReasonDeletedByDeveloper {
		t.Errorf("Active, DeactivationReason = %v, %q, want false, %q", deleted.Active, deleted.DeactivationReason, externalaccounts.DeactivationReasonDeletedByDeveloper)
	}

	// The account is then gone: Get answers 404.
	got, err := service.Get(t.Context(), customerID, created.ID)
	t.Logf("Get account %s after delete: not found %v", created.ID, shared.IsNotFound(err))
	if got != nil || !shared.IsNotFound(err) {
		t.Errorf("Get after delete: account nil %v, IsNotFound %v, want true, true", got == nil, shared.IsNotFound(err))
	}

	// A repeated delete answers 404.
	again, err := service.Delete(t.Context(), customerID, created.ID)
	t.Logf("repeat Delete account %s: not found %v", created.ID, shared.IsNotFound(err))
	if again != nil || !shared.IsNotFound(err) {
		t.Errorf("repeat Delete: account nil %v, IsNotFound %v, want true, true", again == nil, shared.IsNotFound(err))
	}
}
