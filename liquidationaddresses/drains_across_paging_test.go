package liquidationaddresses_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestAllDrainsAcrossCustomersPages(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, oneDrainPerCursor, &recorded)

	var ids []string
	params := liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 1}, TxHash: "0xabc"}
	for drain, err := range service.AllDrainsAcrossCustomers(t.Context(), params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, drain.ID)
	}
	if want := []string{"dr_1", "dr_2", "dr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	assertPagedRequests(t, recorded, drainsAcrossPath, []string{
		"limit=1&tx_hash=0xabc",
		"limit=1&starting_after=dr_1&tx_hash=0xabc",
		"limit=1&starting_after=dr_2&tx_hash=0xabc",
		"limit=1&starting_after=dr_3&tx_hash=0xabc",
	})
}

func TestAllDrainsAcrossCustomersDrainID(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, oneDrainPerCursor, &recorded)

	for _, err := range service.AllDrainsAcrossCustomers(t.Context(), liquidationaddresses.DrainListParams{DrainID: "dr_1"}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
	}
	// The first page holds 1 item, fewer than the limit of 100, so it is
	// the last page.
	assertPagedRequests(t, recorded, drainsAcrossPath, []string{"drain_id=dr_1&limit=100"})
}

func TestAllPendingDrainsPages(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, oneDrainPerCursor, &recorded)

	var ids []string
	for drain, err := range service.AllPendingDrains(t.Context(), liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, drain.ID)
	}
	if want := []string{"dr_1", "dr_2", "dr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	assertPagedRequests(t, recorded, pendingDrainsPath, []string{
		"limit=1",
		"limit=1&starting_after=dr_1",
		"limit=1&starting_after=dr_2",
		"limit=1&starting_after=dr_3",
	})
}

func TestAllDrainsAcrossStalledCursor(t *testing.T) {
	for _, iterator := range drainIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, ignoredDrainCursor, &recorded)

			var ids []string
			var errs []error
			for drain, err := range iterator.all(service, liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 1}}) {
				if err != nil {
					errs = append(errs, err)
					continue
				}
				ids = append(ids, drain.ID)
			}
			// The repeated page is yielded before the iterator sees the
			// repeated cursor.
			if want := []string{"dr_1", "dr_1"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
				t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
			}
			assertPagedRequests(t, recorded, iterator.path, []string{"limit=1", "limit=1&starting_after=dr_1"})
		})
	}
}
