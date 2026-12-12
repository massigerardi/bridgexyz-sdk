package transfers_test

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

const (
	routeExecute = "POST /transfers/trf_1/execute"
	pathExecute  = "/transfers/trf_1/execute"
	executeKey   = shared.IdempotencyKey("key-execute")
)

// executeRoutes serves fixture with status on the bodiless execute route of
// transfer trf_1.
func executeRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeExecute: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

func TestExecute(t *testing.T) {
	service, server := newService(t, executeRoutes(200, wireOnrampFixture))

	transfer, err := service.Execute(t.Context(), "trf_1", executeKey)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathExecute, "")
	assertIdempotencyKey(t, got, executeKey)
	assertJSONBody(t, got.Body, "")

	if transfer.ID != "X1" {
		t.Errorf("ID = %q, want %q", transfer.ID, "X1")
	}
	if transfer.State != transfers.TransferStateAwaitingFunds {
		t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateAwaitingFunds)
	}
	if want := fixtureBytes(t, wireOnrampFixture); !bytes.Equal(transfer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", transfer.RawJSON(), want)
	}
}

func TestExecuteBadID(t *testing.T) {
	for _, transferID := range []string{"", ".", "..", "a/b"} {
		t.Run(transferID, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			transfer, err := service.Execute(t.Context(), transferID, executeKey)
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			assertValidation(t, err, "transfer_id")
			assertNoRequests(t, server)
		})
	}
}

func TestExecuteBlankKey(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{})

	transfer, err := service.Execute(t.Context(), "trf_1", "")
	if transfer != nil {
		t.Errorf("transfer = %v, want nil", transfer)
	}
	if !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
		t.Errorf("err = %v, want shared.ErrIdempotencyKeyRequired", err)
	}
	assertNoRequests(t, server)
}

func TestExecuteRefused(t *testing.T) {
	cases := []struct {
		name, fixture string
		status        int
	}{
		{name: "bad request", fixture: "errors/400_invalid_parameters_key_string.json", status: http.StatusBadRequest},
		{name: "not found", fixture: "errors/404_not_found.json", status: http.StatusNotFound},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, executeRoutes(testCase.status, testCase.fixture))

			transfer, err := service.Execute(t.Context(), "trf_1", executeKey)
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			apiErr, ok := errors.AsType[*shared.APIError](err)
			if !ok {
				t.Fatalf("err = %v, want *shared.APIError", err)
			}
			if apiErr.StatusCode != testCase.status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, testCase.status)
			}
			if got := shared.IsNotFound(err); got != (testCase.status == http.StatusNotFound) {
				t.Errorf("IsNotFound = %t, want %t", got, testCase.status == http.StatusNotFound)
			}
			onlyRequest(t, server)
		})
	}
}
