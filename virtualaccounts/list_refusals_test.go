package virtualaccounts_test

import (
	"iter"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// listCall calls one of the four list methods with customerID and params,
// ignoring customerID where the method takes none, and returns every error
// it got.
type listCall func(t *testing.T, service *virtualaccounts.Service, customerID string, params virtualaccounts.ListParams) []error

// listCalls returns the four list methods keyed by name.
func listCalls() map[string]listCall {
	return map[string]listCall{
		"List": func(t *testing.T, service *virtualaccounts.Service, customerID string, params virtualaccounts.ListParams) []error {
			page, err := service.List(t.Context(), customerID, params)
			return pageErrors(t, page, err)
		},
		"ListAcrossCustomers": func(t *testing.T, service *virtualaccounts.Service, _ string, params virtualaccounts.ListParams) []error {
			page, err := service.ListAcrossCustomers(t.Context(), params)
			return pageErrors(t, page, err)
		},
		"All": func(t *testing.T, service *virtualaccounts.Service, customerID string, params virtualaccounts.ListParams) []error {
			return iteratorErrors(t, service.All(t.Context(), customerID, params))
		},
		"AllAcrossCustomers": func(t *testing.T, service *virtualaccounts.Service, _ string, params virtualaccounts.ListParams) []error {
			return iteratorErrors(t, service.AllAcrossCustomers(t.Context(), params))
		},
	}
}

// pageErrors returns err as the only error, failing the test on a non-nil
// page.
func pageErrors(t *testing.T, page *shared.Page[virtualaccounts.VirtualAccount], err error) []error {
	t.Helper()
	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}
	return []error{err}
}

// iteratorErrors ranges over accounts and returns every yielded error,
// failing the test on any yielded account.
func iteratorErrors(t *testing.T, accounts iter.Seq2[virtualaccounts.VirtualAccount, error]) []error {
	t.Helper()
	var errs []error
	for account, err := range accounts {
		if err == nil {
			t.Errorf("yielded account %s, want only an error", account.ID)
			continue
		}
		errs = append(errs, err)
	}
	return errs
}

func TestListRefusals(t *testing.T) {
	calls := listCalls()
	cases := []struct {
		name       string
		methods    []string
		customerID string
		params     virtualaccounts.ListParams
		field      string
	}{
		{name: "blank customer id", methods: []string{"List", "All"}, customerID: "", field: "customer_id"},
		{name: "customer id with slash", methods: []string{"List", "All"}, customerID: "a/b", field: "customer_id"},
		{
			name: "limit above 100", methods: []string{"List", "ListAcrossCustomers", "All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: virtualaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit",
		},
		{
			name: "starting_after", methods: []string{"All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: virtualaccounts.ListParams{CursorParams: shared.CursorParams{StartingAfter: "va_1"}}, field: "starting_after",
		},
		{
			name: "ending_before", methods: []string{"All", "AllAcrossCustomers"},
			customerID: listCustomerID, params: virtualaccounts.ListParams{CursorParams: shared.CursorParams{EndingBefore: "va_1"}}, field: "ending_before",
		},
	}
	for _, testCase := range cases {
		for _, method := range testCase.methods {
			t.Run(method+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, listRoutes(listFixture))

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
