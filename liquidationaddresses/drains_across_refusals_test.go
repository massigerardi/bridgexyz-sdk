package liquidationaddresses_test

import (
	"errors"
	"iter"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// drainListRefusal is one set of params a drain list refuses with a
// *shared.ValidationError for field.
type drainListRefusal struct {
	name   string
	params liquidationaddresses.DrainListPendingParams
	field  string
}

// drainListRefusals are the refusals both global drain lists share. They are
// written as DrainListPendingParams, whose fields DrainListParams also has.
var drainListRefusals = []drainListRefusal{
	{name: "limit above 100", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
	{
		name:   "both cursors",
		params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1", EndingBefore: "dr_2"}}, field: "starting_after",
	},
	{
		name:   "cursor and updated after",
		params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}, UpdatedAfter: drainRefusalTime}, field: "updated_after_ms",
	},
	{
		name:   "updated after and before",
		params: liquidationaddresses.DrainListPendingParams{UpdatedAfter: drainRefusalTime, UpdatedBefore: drainRefusalTime}, field: "updated_after_ms",
	},
}

// drainIteratorRefusals are the refusals both global drain iterators share.
var drainIteratorRefusals = []drainListRefusal{
	{name: "limit above 100", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
	{name: "starting_after", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}}, field: "starting_after"},
	{name: "ending_before", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{EndingBefore: "dr_1"}}, field: "ending_before"},
	{name: "updated after", params: liquidationaddresses.DrainListPendingParams{UpdatedAfter: drainRefusalTime}, field: "updated_after_ms"},
	{name: "updated before", params: liquidationaddresses.DrainListPendingParams{UpdatedBefore: drainRefusalTime}, field: "updated_before_ms"},
}

// acrossParams returns params as DrainListParams, with no TxHash or DrainID.
func acrossParams(params liquidationaddresses.DrainListPendingParams) liquidationaddresses.DrainListParams {
	return liquidationaddresses.DrainListParams{CursorParams: params.CursorParams, UpdatedAfter: params.UpdatedAfter, UpdatedBefore: params.UpdatedBefore}
}

// drainIterator is one global drain iterator under test.
type drainIterator struct {
	name string
	path string
	all  func(service *liquidationaddresses.Service, params liquidationaddresses.DrainListPendingParams) iter.Seq2[liquidationaddresses.Drain, error]
}

// drainIterators returns AllDrainsAcrossCustomers and AllPendingDrains.
func drainIterators(t *testing.T) []drainIterator {
	return []drainIterator{
		{
			name: "AllDrainsAcrossCustomers", path: drainsAcrossPath,
			all: func(service *liquidationaddresses.Service, params liquidationaddresses.DrainListPendingParams) iter.Seq2[liquidationaddresses.Drain, error] {
				return service.AllDrainsAcrossCustomers(t.Context(), acrossParams(params))
			},
		},
		{
			name: "AllPendingDrains", path: pendingDrainsPath,
			all: func(service *liquidationaddresses.Service, params liquidationaddresses.DrainListPendingParams) iter.Seq2[liquidationaddresses.Drain, error] {
				return service.AllPendingDrains(t.Context(), params)
			},
		},
	}
}

func TestListDrainsAcrossCustomersRefusals(t *testing.T) {
	for _, testCase := range drainListRefusals {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, routeOn(drainsAcrossPath, drainsCryptoFixture))

			page, err := service.ListDrainsAcrossCustomers(t.Context(), acrossParams(testCase.params))
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestListPendingDrainsRefusals(t *testing.T) {
	for _, testCase := range drainListRefusals {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, routeOn(pendingDrainsPath, drainsCryptoFixture))

			page, err := service.ListPendingDrains(t.Context(), testCase.params)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestDrainListPendingParamsValidate(t *testing.T) {
	params := liquidationaddresses.DrainListPendingParams{UpdatedAfter: drainRefusalTime, UpdatedBefore: drainRefusalTime}
	assertValidation(t, params.Validate(), "updated_after_ms")
	if err := (liquidationaddresses.DrainListPendingParams{UpdatedAfter: drainRefusalTime}).Validate(); err != nil {
		t.Errorf("Validate with UpdatedAfter alone = %v, want nil", err)
	}
}

func TestAllDrainsAcrossRefusals(t *testing.T) {
	for _, iterator := range drainIterators(t) {
		for _, testCase := range drainIteratorRefusals {
			t.Run(iterator.name+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, routeOn(iterator.path, drainsCryptoFixture))

				var errs []error
				for drain, err := range iterator.all(service, testCase.params) {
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
}

func TestAllDrainsAcrossRefusalNamesIterator(t *testing.T) {
	cursor := liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}}
	for _, iterator := range drainIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			service, _ := newService(t, routeOn(iterator.path, drainsCryptoFixture))
			for _, err := range iterator.all(service, cursor) {
				validation, ok := errors.AsType[*shared.ValidationError](err)
				if !ok {
					t.Fatalf("err = %v, want *shared.ValidationError", err)
				}
				if !strings.Contains(validation.Message, "is set by "+iterator.name+";") {
					t.Errorf("Message = %q, want it to name %s", validation.Message, iterator.name)
				}
			}
		})
	}
}
