package transfers_test

import (
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestAllForCustomer(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, &recorded)
	params := transfers.ListParams{
		CursorParams: shared.CursorParams{Limit: 2},
		State:        transfers.TransferStateAwaitingFunds,
	}

	var ids []string
	for transfer, err := range service.AllForCustomer(t.Context(), "cus_1", params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, transfer.ID)
	}
	if want := []string{"tr_5", "tr_4", "tr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantQueries := []string{
		"limit=2&state=awaiting_funds",
		"limit=2&starting_after=tr_4&state=awaiting_funds",
	}
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	const wantPath = "/v0/customers/cus_1/transfers"
	for index, request := range recorded {
		if request.path != wantPath || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want %s?%s", index, request.path, request.rawQuery, wantPath, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

func TestAllForCustomerRefusals(t *testing.T) {
	cases := []struct {
		name       string
		customerID string
		params     transfers.ListParams
		field      string
	}{
		{name: "blank customer id", customerID: "", field: "customer_id"},
		{
			name: "starting after", customerID: "cus_1", field: "starting_after",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}},
		},
		{
			name: "ending before", customerID: "cus_1", field: "ending_before",
			params: transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}},
		},
		{
			name: "updated after", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{UpdatedAfter: time.UnixMilli(1794247890144)},
		},
		{
			name: "updated before", customerID: "cus_1", field: "updated_before_ms",
			params: transfers.ListParams{UpdatedBefore: time.UnixMilli(1794247990144)},
		},
		{
			name: "limit above 100", customerID: "cus_1", field: "limit",
			params: transfers.ListParams{CursorParams: shared.CursorParams{Limit: 101}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, customerListRoutes())

			yielded := 0
			for _, err := range service.AllForCustomer(t.Context(), testCase.customerID, testCase.params) {
				yielded++
				assertValidation(t, err, testCase.field)
			}
			if yielded != 1 {
				t.Errorf("yielded %d times, want 1", yielded)
			}
			assertNoRequests(t, server)
		})
	}
}
