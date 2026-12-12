package liquidationaddresses_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// TestSandboxListDrains pins what the sandbox answered on 2026-12-07
// (CD-89): a fresh address's drain list is a {count, data} page, and each
// filter alone is accepted. The sandbox produced no drain, so the item shape
// stays spec-derived.
func TestSandboxListDrains(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainOptimism)
	address, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created liquidation address %s on %s", address.ID, address.Chain)

	page, err := service.ListDrains(t.Context(), customerID, address.ID, liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 10}})
	if err != nil {
		t.Fatalf("ListDrains with limit 10: %v", err)
	}
	t.Logf("ListDrains with limit 10: count %d, %d items", page.Count, len(page.Data))
	if page.Count != len(page.Data) {
		t.Errorf("Count = %d, want len(Data) %d", page.Count, len(page.Data))
	}
	for _, drain := range page.Data {
		if drain.LiquidationAddressID != address.ID {
			t.Errorf("drain %s LiquidationAddressID = %q, want %s", drain.ID, drain.LiquidationAddressID, address.ID)
		}
	}

	filters := map[string]liquidationaddresses.DrainListParams{
		"tx_hash":          {TxHash: "0xabc"},
		"drain_id":         {DrainID: "dr_sdk_probe"},
		"updated_after_ms": {UpdatedAfter: time.Now().Add(-time.Minute)},
	}
	for name, filter := range filters {
		filtered, err := service.ListDrains(t.Context(), customerID, address.ID, filter)
		if err != nil {
			t.Errorf("ListDrains with %s: %v", name, err)
			continue
		}
		t.Logf("ListDrains with %s: count %d, %d items", name, filtered.Count, len(filtered.Data))
	}

	iterated := 0
	for _, err := range service.AllDrains(t.Context(), customerID, address.ID, liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("AllDrains with limit 1: %v", err)
		}
		iterated++
	}
	t.Logf("AllDrains with limit 1: %d drains", iterated)
}
