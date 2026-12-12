package prefundedaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// historyCall calls ListHistory or AllHistory with prefundedAccountID and
// params and returns every error it got.
type historyCall func(t *testing.T, service *prefundedaccounts.Service, prefundedAccountID string, params prefundedaccounts.HistoryListParams) []error

// historyCalls returns ListHistory and AllHistory keyed by name.
func historyCalls() map[string]historyCall {
	return map[string]historyCall{
		"ListHistory": func(t *testing.T, service *prefundedaccounts.Service, prefundedAccountID string, params prefundedaccounts.HistoryListParams) []error {
			page, err := service.ListHistory(t.Context(), prefundedAccountID, params)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			return []error{err}
		},
		"AllHistory": func(t *testing.T, service *prefundedaccounts.Service, prefundedAccountID string, params prefundedaccounts.HistoryListParams) []error {
			var errs []error
			for event, err := range service.AllHistory(t.Context(), prefundedAccountID, params) {
				if err == nil {
					t.Errorf("yielded event %s, want only an error", event.ID)
					continue
				}
				errs = append(errs, err)
			}
			return errs
		},
	}
}

// assertHistoryRefusal fails unless errs is exactly one
// *shared.ValidationError for field.
func assertHistoryRefusal(t *testing.T, errs []error, field string) {
	t.Helper()
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1", len(errs))
	}
	validation, ok := errors.AsType[*shared.ValidationError](errs[0])
	if !ok {
		t.Fatalf("err = %v, want *shared.ValidationError", errs[0])
	}
	if validation.Field != field {
		t.Errorf("Field = %q, want %q", validation.Field, field)
	}
}

func TestHistoryRefusals(t *testing.T) {
	calls := historyCalls()
	both := []string{"ListHistory", "AllHistory"}
	allOnly := []string{"AllHistory"}
	cursor := func(limit int, startingAfter, endingBefore string) prefundedaccounts.HistoryListParams {
		return prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: limit, StartingAfter: startingAfter, EndingBefore: endingBefore}}
	}
	cases := []struct {
		name    string
		methods []string
		id      string
		params  prefundedaccounts.HistoryListParams
		field   string
	}{
		{name: "blank id", methods: both, id: "", field: "prefunded_account_id"},
		{name: "dot id", methods: both, id: ".", field: "prefunded_account_id"},
		{name: "dot dot id", methods: both, id: "..", field: "prefunded_account_id"},
		{name: "id with slash", methods: both, id: "a/b", field: "prefunded_account_id"},
		{name: "id with escaped slash", methods: both, id: "a%2Fb", field: "prefunded_account_id"},
		{name: "limit above 100", methods: both, id: historyAccountID, params: cursor(101, "", ""), field: "limit"},
		{name: "negative limit", methods: both, id: historyAccountID, params: cursor(-1, "", ""), field: "limit"},
		{name: "both cursors", methods: both, id: historyAccountID, params: cursor(0, "e1", "e2"), field: "starting_after"},
		{name: "caller starting_after", methods: allOnly, id: historyAccountID, params: cursor(0, "e1", ""), field: "starting_after"},
		{name: "caller ending_before", methods: allOnly, id: historyAccountID, params: cursor(0, "", "e1"), field: "ending_before"},
	}
	for _, testCase := range cases {
		for _, method := range testCase.methods {
			t.Run(method+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, historyRoutes(http.StatusOK, historyFixture))

				errs := calls[method](t, service, testCase.id, testCase.params)
				assertHistoryRefusal(t, errs, testCase.field)
				if recorded := server.Recorded(); len(recorded) != 0 {
					t.Errorf("recorded %d requests, want 0", len(recorded))
				}
			})
		}
	}
}

func TestAllHistoryCursorRefusalMessage(t *testing.T) {
	service, _ := newService(t, historyRoutes(http.StatusOK, historyFixture))

	errs := historyCalls()["AllHistory"](t, service, historyAccountID,
		prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{StartingAfter: "e1"}})
	assertHistoryRefusal(t, errs, "starting_after")
	validation, _ := errors.AsType[*shared.ValidationError](errs[0])
	if want := "is set by AllHistory; use ListHistory to page manually"; validation.Message != want {
		t.Errorf("Message = %q, want %q", validation.Message, want)
	}
}
