package staticmemos_test

import (
	"iter"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// historyCall calls one of the four history methods with customerID,
// staticMemoID and params, ignoring the ids where the method takes none, and
// returns every error it got.
type historyCall func(t *testing.T, service *staticmemos.Service, customerID, staticMemoID string, params staticmemos.HistoryListParams) []error

// historyCalls returns the four history methods keyed by name.
func historyCalls() map[string]historyCall {
	return map[string]historyCall{
		"ListHistory": func(t *testing.T, service *staticmemos.Service, customerID, staticMemoID string, params staticmemos.HistoryListParams) []error {
			page, err := service.ListHistory(t.Context(), customerID, staticMemoID, params)
			return historyPageErrors(t, page, err)
		},
		"ListHistoryAcrossCustomers": func(t *testing.T, service *staticmemos.Service, _, _ string, params staticmemos.HistoryListParams) []error {
			page, err := service.ListHistoryAcrossCustomers(t.Context(), params)
			return historyPageErrors(t, page, err)
		},
		"AllHistory": func(t *testing.T, service *staticmemos.Service, customerID, staticMemoID string, params staticmemos.HistoryListParams) []error {
			return historyIteratorErrors(t, service.AllHistory(t.Context(), customerID, staticMemoID, params))
		},
		"AllHistoryAcrossCustomers": func(t *testing.T, service *staticmemos.Service, _, _ string, params staticmemos.HistoryListParams) []error {
			return historyIteratorErrors(t, service.AllHistoryAcrossCustomers(t.Context(), params))
		},
	}
}

// historyPageErrors returns err as the only error, failing the test on a
// non-nil page.
func historyPageErrors(t *testing.T, page *shared.Page[staticmemos.Event], err error) []error {
	t.Helper()
	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}
	return []error{err}
}

// historyIteratorErrors ranges over events and returns every yielded error,
// failing the test on any yielded event.
func historyIteratorErrors(t *testing.T, events iter.Seq2[staticmemos.Event, error]) []error {
	t.Helper()
	var errs []error
	for event, err := range events {
		if err == nil {
			t.Errorf("yielded event %s, want only an error", event.ID)
			continue
		}
		errs = append(errs, err)
	}
	return errs
}

func TestHistoryRefusals(t *testing.T) {
	calls := historyCalls()
	allMethods := []string{"ListHistory", "ListHistoryAcrossCustomers", "AllHistory", "AllHistoryAcrossCustomers"}
	perMemo := []string{"ListHistory", "AllHistory"}
	iterators := []string{"AllHistory", "AllHistoryAcrossCustomers"}
	cases := []struct {
		name         string
		methods      []string
		customerID   string
		staticMemoID string
		params       staticmemos.HistoryListParams
		field        string
	}{
		{name: "deposit id and deposit ids", methods: allMethods, params: staticmemos.HistoryListParams{DepositID: "d1", DepositIDs: []string{"d2"}}, field: "deposit_ids"},
		{name: "empty deposit ids entry", methods: allMethods, params: staticmemos.HistoryListParams{DepositIDs: []string{"d1", ""}}, field: "deposit_ids"},
		{name: "limit above 100", methods: allMethods, params: staticmemos.HistoryListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
		{
			name: "both cursors", methods: allMethods, field: "starting_after",
			params: staticmemos.HistoryListParams{CursorParams: shared.CursorParams{StartingAfter: "sm_event_1", EndingBefore: "sm_event_2"}},
		},
		{name: "caller starting_after", methods: iterators, params: staticmemos.HistoryListParams{CursorParams: shared.CursorParams{StartingAfter: "sm_event_1"}}, field: "starting_after"},
		{name: "caller ending_before", methods: iterators, params: staticmemos.HistoryListParams{CursorParams: shared.CursorParams{EndingBefore: "sm_event_1"}}, field: "ending_before"},
		{name: "blank customer id", methods: perMemo, customerID: "", staticMemoID: historyMemoID, field: "customer_id"},
		{name: "customer id with slash", methods: perMemo, customerID: "a/b", staticMemoID: historyMemoID, field: "customer_id"},
		{name: "blank static memo id", methods: perMemo, customerID: historyCustomerID, staticMemoID: "", field: "static_memo_id"},
		{name: "static memo id with slash", methods: perMemo, customerID: historyCustomerID, staticMemoID: "a/b", field: "static_memo_id"},
	}
	for _, testCase := range cases {
		// Only the id cases set ids; the others use valid ones.
		customerID, staticMemoID := testCase.customerID, testCase.staticMemoID
		if testCase.field != "customer_id" && testCase.field != "static_memo_id" {
			customerID, staticMemoID = historyCustomerID, historyMemoID
		}
		for _, method := range testCase.methods {
			t.Run(method+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, historyRoutes(historyFixture))

				errs := calls[method](t, service, customerID, staticMemoID, testCase.params)
				if len(errs) != 1 {
					t.Fatalf("got %d errors, want 1", len(errs))
				}
				assertValidation(t, errs[0], testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}

func TestHistoryListParamsValidate(t *testing.T) {
	for name, params := range map[string]staticmemos.HistoryListParams{
		"none":         {},
		"deposit id":   {DepositID: "d1"},
		"deposit ids":  {DepositIDs: []string{"d1", "d2"}},
		"unknown type": {EventType: "zzz", TxHash: "h1"},
		"one cursor":   {CursorParams: shared.CursorParams{Limit: 100, EndingBefore: "sm_event_1"}},
	} {
		if err := params.Validate(); err != nil {
			t.Errorf("%s: Validate() = %v, want nil", name, err)
		}
	}
}
