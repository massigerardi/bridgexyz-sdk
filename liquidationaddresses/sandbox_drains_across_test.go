package liquidationaddresses_test

import (
	"encoding/json"
	"errors"
	"iter"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// readOnlySandboxService returns a sandbox Service gated by BRIDGE_SANDBOX=1
// only, for tests that create nothing.
func readOnlySandboxService(t *testing.T) *liquidationaddresses.Service {
	t.Helper()
	return liquidationaddresses.NewService(sandboxtest.Client(t))
}

// logDrainPage logs the count, ids and states of page, and the sorted
// top-level keys of its first drain, never their values.
func logDrainPage(t *testing.T, name string, page *shared.Page[liquidationaddresses.Drain]) {
	t.Helper()
	t.Logf("%s: count %d, %d items", name, page.Count, len(page.Data))
	if page.Count != len(page.Data) {
		t.Errorf("%s Count = %d, want len(Data) %d", name, page.Count, len(page.Data))
	}
	for _, drain := range page.Data {
		t.Logf("%s drain %s state %s", name, drain.ID, drain.State)
	}
	if len(page.Data) == 0 {
		return
	}
	var item map[string]json.RawMessage
	if err := json.Unmarshal(page.Data[0].RawJSON(), &item); err != nil {
		t.Fatalf("decode %s item: %v", name, err)
	}
	t.Logf("%s item keys: %v", name, slices.Sorted(maps.Keys(item)))
}

// rangeDrains ranges drains, stopping after acrossItems drains, and fails
// unless every id is distinct. A stalled cursor ends the range (CD-86).
func rangeDrains(t *testing.T, name string, drains iter.Seq2[liquidationaddresses.Drain, error]) {
	t.Helper()
	var ids []string
	for drain, err := range drains {
		if errors.Is(err, shared.ErrCursorStalled) {
			t.Logf("%s: stalled cursor after %d drains", name, len(ids))
			break
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ids = append(ids, drain.ID)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("%s with limit 1: ids %v", name, ids)
	assertDistinct(t, name, ids)
}

// TestSandboxListDrainsAcrossCustomers pins what the sandbox answered on
// 2026-12-07 (CD-91): the drain list across customers is a {count, data}
// page, and each filter alone is accepted. It creates nothing.
func TestSandboxListDrainsAcrossCustomers(t *testing.T) {
	service := readOnlySandboxService(t)

	page, err := service.ListDrainsAcrossCustomers(t.Context(), liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 10}})
	if err != nil {
		t.Fatalf("ListDrainsAcrossCustomers with limit 10: %v", err)
	}
	logDrainPage(t, "ListDrainsAcrossCustomers with limit 10", page)

	filters := map[string]liquidationaddresses.DrainListParams{
		"tx_hash":          {TxHash: "0xabc"},
		"drain_id":         {DrainID: "dr_sdk_probe"},
		"updated_after_ms": {UpdatedAfter: time.Now().Add(-time.Minute)},
	}
	for name, filter := range filters {
		filtered, err := service.ListDrainsAcrossCustomers(t.Context(), filter)
		if err != nil {
			t.Errorf("ListDrainsAcrossCustomers with %s: %v", name, err)
			continue
		}
		logDrainPage(t, "ListDrainsAcrossCustomers with "+name, filtered)
	}

	rangeDrains(t, "AllDrainsAcrossCustomers", service.AllDrainsAcrossCustomers(t.Context(), liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 1}}))
}

// TestSandboxListPendingDrains pins what the sandbox answered on 2026-12-07
// (CD-91): the pending drain list is a {count, data} page, and updated_after_ms
// alone is accepted. It creates nothing.
func TestSandboxListPendingDrains(t *testing.T) {
	service := readOnlySandboxService(t)

	page, err := service.ListPendingDrains(t.Context(), liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 10}})
	if err != nil {
		t.Fatalf("ListPendingDrains with limit 10: %v", err)
	}
	logDrainPage(t, "ListPendingDrains with limit 10", page)

	filtered, err := service.ListPendingDrains(t.Context(), liquidationaddresses.DrainListPendingParams{UpdatedAfter: time.Now().Add(-time.Minute)})
	if err != nil {
		t.Fatalf("ListPendingDrains with updated_after_ms: %v", err)
	}
	logDrainPage(t, "ListPendingDrains with updated_after_ms", filtered)

	rangeDrains(t, "AllPendingDrains", service.AllPendingDrains(t.Context(), liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 1}}))
}
