package kyclinks_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGet(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := kyclinks.NewService(client)
	params := &kyclinks.CreateParams{
		Email:        sandboxtest.UniqueEmail(t),
		Type:         kyclinks.TypeIndividual,
		FullName:     "Sandbox Tester",
		Endorsements: []shared.Endorsement{shared.EndorsementBase},
	}
	created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created KYC link %s for customer %s", created.ID, created.CustomerID)

	link, err := service.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("got KYC link %s for customer %s: kyc_status %s, tos_status %s", link.ID, link.CustomerID, link.KYCStatus, link.TosStatus)
	if link.ID != created.ID || link.CustomerID != created.CustomerID {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", link.ID, link.CustomerID, created.ID, created.CustomerID)
	}
	if !link.KYCStatus.IsKnown() {
		t.Errorf("KYCStatus(%q).IsKnown() = false, want true", link.KYCStatus)
	}
	if !link.TosStatus.IsKnown() {
		t.Errorf("TosStatus(%q).IsKnown() = false, want true", link.TosStatus)
	}
}
