package staticmemos_test

import (
	"iter"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// historyPagePerCursor maps each starting_after value to the page that
// answers it: three one-event pages, newest first, then an empty page after
// the third event.
var historyPagePerCursor = map[string]string{
	"":           `{"count":1,"data":[{"id":"sm_event_3","type":"funds_received","static_memo_id":"sm_1"}]}`,
	"sm_event_3": `{"count":1,"data":[{"id":"sm_event_2","type":"funds_received","static_memo_id":"sm_1"}]}`,
	"sm_event_2": `{"count":1,"data":[{"id":"sm_event_1","type":"funds_received","static_memo_id":"sm_1"}]}`,
	"sm_event_1": `{"count":0,"data":[]}`,
}

// historyIterator is one of the two history iterators under test, bound to
// historyCustomerID and historyMemoID where it needs them.
type historyIterator struct {
	name string
	path string
	all  func(*staticmemos.Service, staticmemos.HistoryListParams) iter.Seq2[staticmemos.Event, error]
}

// historyIterators returns AllHistory on historyMemoID and
// AllHistoryAcrossCustomers.
func historyIterators(t *testing.T) []historyIterator {
	return []historyIterator{
		{name: "AllHistory", path: historyPath, all: func(service *staticmemos.Service, params staticmemos.HistoryListParams) iter.Seq2[staticmemos.Event, error] {
			return service.AllHistory(t.Context(), historyCustomerID, historyMemoID, params)
		}},
		{name: "AllHistoryAcrossCustomers", path: historyAcrossPath, all: func(service *staticmemos.Service, params staticmemos.HistoryListParams) iter.Seq2[staticmemos.Event, error] {
			return service.AllHistoryAcrossCustomers(t.Context(), params)
		}},
	}
}

// collectEventIDs ranges over events and returns the ids, failing the test
// on any error.
func collectEventIDs(t *testing.T, events iter.Seq2[staticmemos.Event, error]) []string {
	t.Helper()
	var ids []string
	for event, err := range events {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	return ids
}

func TestAllHistoryPages(t *testing.T) {
	for _, iterator := range historyIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, historyPagePerCursor, &recorded)
			params := staticmemos.HistoryListParams{
				CursorParams: shared.CursorParams{Limit: 1},
				DepositIDs:   []string{"d1", "d2"}, TxHash: "h1", EventType: staticmemos.EventTypeFundsReceived,
			}

			ids := collectEventIDs(t, iterator.all(service, params))
			if want := []string{"sm_event_3", "sm_event_2", "sm_event_1"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			const filters = "deposit_ids%5B%5D=d1&deposit_ids%5B%5D=d2&event_type=funds_received&limit=1"
			assertPagedRequests(t, recorded, iterator.path, []string{
				filters + "&tx_hash=h1",
				filters + "&starting_after=sm_event_3&tx_hash=h1",
				filters + "&starting_after=sm_event_2&tx_hash=h1",
				filters + "&starting_after=sm_event_1&tx_hash=h1",
			})
		})
	}
}

func TestAllHistoryDefaultLimit(t *testing.T) {
	for _, iterator := range historyIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, historyPagePerCursor, &recorded)

			ids := collectEventIDs(t, iterator.all(service, staticmemos.HistoryListParams{EventType: staticmemos.EventTypeFundsReceived}))
			// The first page holds 1 event, fewer than the limit of 100, so
			// it is the last page.
			if want := []string{"sm_event_3"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			assertPagedRequests(t, recorded, iterator.path, []string{"event_type=funds_received&limit=100"})
		})
	}
}
