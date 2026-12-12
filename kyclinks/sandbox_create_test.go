package kyclinks_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateLink(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	params := &kyclinks.CreateParams{
		Email:        sandboxtest.UniqueEmail(t),
		Type:         kyclinks.TypeIndividual,
		FullName:     "Sandbox Tester",
		Endorsements: []shared.Endorsement{shared.EndorsementBase},
	}
	link, err := kyclinks.NewService(client).Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created KYC link %s for customer %s: kyc_status %s, tos_status %s", link.ID, link.CustomerID, link.KYCStatus, link.TosStatus)
	if link.ID == "" || link.CustomerID == "" {
		t.Errorf("ID, CustomerID = %q, %q, want both non-empty", link.ID, link.CustomerID)
	}
	if !link.KYCStatus.IsKnown() {
		t.Errorf("KYCStatus(%q).IsKnown() = false, want true", link.KYCStatus)
	}
	if !link.TosStatus.IsKnown() {
		t.Errorf("TosStatus(%q).IsKnown() = false, want true", link.TosStatus)
	}
}
