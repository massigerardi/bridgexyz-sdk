package liquidationaddresses_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// drainRefusalTime is a non-zero time for the time filter refusal cases.
var drainRefusalTime = time.UnixMilli(1764979200000)

func TestListDrainsRefusals(t *testing.T) {
	cases := []struct {
		name                 string
		customerID           string
		liquidationAddressID string
		params               liquidationaddresses.DrainListParams
		field                string
	}{
		{name: "blank customer id", customerID: "", liquidationAddressID: drainsAddressID, field: "customer_id"},
		{name: "address id dot dot", customerID: listCustomerID, liquidationAddressID: "..", field: "liquidation_address_id"},
		{name: "address id with slash", customerID: listCustomerID, liquidationAddressID: "la/1", field: "liquidation_address_id"},
		{
			name: "limit above 100", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit",
		},
		{
			name: "both cursors", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1", EndingBefore: "dr_2"}}, field: "starting_after",
		},
		{
			name: "cursor and updated after", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}, UpdatedAfter: drainRefusalTime}, field: "updated_after_ms",
		},
		{
			name: "updated after and before", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{UpdatedAfter: drainRefusalTime, UpdatedBefore: drainRefusalTime}, field: "updated_after_ms",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, drainRoutes(drainsCryptoFixture))

			page, err := service.ListDrains(t.Context(), testCase.customerID, testCase.liquidationAddressID, testCase.params)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestAllDrainsRefusals(t *testing.T) {
	cases := []struct {
		name                 string
		customerID           string
		liquidationAddressID string
		params               liquidationaddresses.DrainListParams
		field                string
	}{
		{name: "blank customer id", customerID: "", liquidationAddressID: drainsAddressID, field: "customer_id"},
		{name: "blank address id", customerID: listCustomerID, liquidationAddressID: "", field: "liquidation_address_id"},
		{
			name: "limit above 100", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit",
		},
		{
			name: "starting_after", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}}, field: "starting_after",
		},
		{
			name: "ending_before", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{EndingBefore: "dr_1"}}, field: "ending_before",
		},
		{
			name: "updated after", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{UpdatedAfter: drainRefusalTime}, field: "updated_after_ms",
		},
		{
			name: "updated before", customerID: listCustomerID, liquidationAddressID: drainsAddressID,
			params: liquidationaddresses.DrainListParams{UpdatedBefore: drainRefusalTime}, field: "updated_before_ms",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, drainRoutes(drainsCryptoFixture))

			var errs []error
			for drain, err := range service.AllDrains(t.Context(), testCase.customerID, testCase.liquidationAddressID, testCase.params) {
				if err == nil {
					t.Errorf("yielded drain %s, want only an error", drain.ID)
					continue
				}
				errs = append(errs, err)
			}
			if len(errs) != 1 {
				t.Fatalf("got %d errors, want 1", len(errs))
			}
			assertValidation(t, errs[0], testCase.field)
			assertNoRequests(t, server)
		})
	}
}
