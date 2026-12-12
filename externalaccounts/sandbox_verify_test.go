package externalaccounts_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// verifyIBAN is the account number of the account TestSandboxVerify creates.
// It differs from the other sandbox IBANs so a duplicate_external_account
// refusal cannot hit it.
const verifyIBAN = "DE78370400440532013004"

func TestSandboxVerify(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: verifyIBAN, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	verified, err := service.Verify(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	started := time.Now()
	if verified.AccountType != externalaccounts.AccountTypeIBAN {
		t.Errorf("AccountType = %q, want %q", verified.AccountType, externalaccounts.AccountTypeIBAN)
	}
	if verified.AccountVerification == nil || verified.AccountVerification.IBAN == nil {
		t.Fatal("AccountVerification.IBAN is nil, want set")
	}
	level := verified.AccountVerification.IBAN.MatchLevel
	t.Logf("Verify account %s (id in body %q): match_level %q (known %v), completed %v",
		created.ID, verified.ID, level, level.IsKnown(), !verified.AccountVerification.CompletedAt.IsZero())
	if !level.IsKnown() {
		t.Errorf("IBAN.MatchLevel = %q, want a known level", level)
	}

	// A repeat while the check runs answers 409 (CD-1). The check can finish
	// between the two calls, so a 200 is logged, not failed.
	again, err := service.Verify(t.Context(), customerID, created.ID)
	elapsed := time.Since(started)
	switch {
	case shared.IsConflict(err):
		t.Logf("repeat Verify account %s: 409 conflict after %v", created.ID, elapsed)
	case err == nil:
		t.Logf("repeat Verify account %s: check already finished, 200 after %v, account_type %q",
			created.ID, elapsed, again.AccountType)
	default:
		t.Errorf("repeat Verify: err = %v, want a 409 conflict", err)
	}
}
