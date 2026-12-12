package liquidationaddresses_test

import (
	"iter"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// listCall calls one of the four list methods with customerID and params,
// ignoring customerID where the method takes none, and returns every error
// it got.
type listCall func(t *testing.T, service *liquidationaddresses.Service, customerID string, params liquidationaddresses.ListParams) []error

// pageCall returns a listCall for a method that returns one page.
func pageCall(list func(*testing.T, *liquidationaddresses.Service, string, liquidationaddresses.ListParams) (*shared.Page[liquidationaddresses.LiquidationAddress], error)) listCall {
	return func(t *testing.T, service *liquidationaddresses.Service, customerID string, params liquidationaddresses.ListParams) []error {
		page, err := list(t, service, customerID, params)
		if page != nil {
			t.Errorf("page = %v, want nil", page)
		}
		return []error{err}
	}
}

// iteratorCall returns a listCall for an iterator, failing the test on any
// yielded address.
func iteratorCall(all func(*testing.T, *liquidationaddresses.Service, string, liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error]) listCall {
	return func(t *testing.T, service *liquidationaddresses.Service, customerID string, params liquidationaddresses.ListParams) []error {
		var errs []error
		for address, err := range all(t, service, customerID, params) {
			if err == nil {
				t.Errorf("yielded address %s, want only an error", address.ID)
				continue
			}
			errs = append(errs, err)
		}
		return errs
	}
}

var (
	callList = pageCall(func(t *testing.T, service *liquidationaddresses.Service, customerID string, params liquidationaddresses.ListParams) (*shared.Page[liquidationaddresses.LiquidationAddress], error) {
		return service.List(t.Context(), customerID, params)
	})
	callListAcrossCustomers = pageCall(func(t *testing.T, service *liquidationaddresses.Service, _ string, params liquidationaddresses.ListParams) (*shared.Page[liquidationaddresses.LiquidationAddress], error) {
		return service.ListAcrossCustomers(t.Context(), params)
	})
	callAll = iteratorCall(func(t *testing.T, service *liquidationaddresses.Service, customerID string, params liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error] {
		return service.All(t.Context(), customerID, params)
	})
	callAllAcrossCustomers = iteratorCall(func(t *testing.T, service *liquidationaddresses.Service, _ string, params liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error] {
		return service.AllAcrossCustomers(t.Context(), params)
	})
)

func TestListRefusals(t *testing.T) {
	calls := map[string]listCall{
		"List": callList, "ListAcrossCustomers": callListAcrossCustomers,
		"All": callAll, "AllAcrossCustomers": callAllAcrossCustomers,
	}
	cases := []struct {
		name       string
		methods    []string
		customerID string
		params     liquidationaddresses.ListParams
		field      string
	}{
		{name: "blank customer id", methods: []string{"List", "All"}, customerID: "", field: "customer_id"},
		{name: "customer id with slash", methods: []string{"List", "All"}, customerID: "a/b", field: "customer_id"},
		{
			name: "limit above 100", methods: []string{"List", "ListAcrossCustomers", "All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: liquidationaddresses.ListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit",
		},
		{
			name: "both cursors", methods: []string{"List", "ListAcrossCustomers"}, customerID: listCustomerID,
			params: liquidationaddresses.ListParams{CursorParams: shared.CursorParams{StartingAfter: "la_1", EndingBefore: "la_2"}}, field: "starting_after",
		},
		{
			name: "starting_after", methods: []string{"All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: liquidationaddresses.ListParams{CursorParams: shared.CursorParams{StartingAfter: "la_1"}}, field: "starting_after",
		},
		{
			name: "ending_before", methods: []string{"All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: liquidationaddresses.ListParams{CursorParams: shared.CursorParams{EndingBefore: "la_1"}}, field: "ending_before",
		},
	}
	for _, testCase := range cases {
		for _, method := range testCase.methods {
			t.Run(method+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, listRoutes())

				errs := calls[method](t, service, testCase.customerID, testCase.params)
				if len(errs) != 1 {
					t.Fatalf("got %d errors, want 1", len(errs))
				}
				assertValidation(t, errs[0], testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}
