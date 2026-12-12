package liquidationaddresses_test

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	routeExecuteDrain   = "POST /customers/cus_1/liquidation_addresses/la_1/drains/dr_1/execute"
	pathExecuteDrain    = "/customers/cus_1/liquidation_addresses/la_1/drains/dr_1/execute"
	executeDrainKey     = shared.IdempotencyKey("key-execute-drain")
	executeDrainFixture = "spec/liquidationaddresses/execute_drain.json"
)

// executeDrainRoutes serves fixture with status on the bodiless execute
// route of drain dr_1 of address la_1 of customer cus_1.
func executeDrainRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeExecuteDrain: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

func TestExecuteDrain(t *testing.T) {
	service, server := newService(t, executeDrainRoutes(200, executeDrainFixture))

	drain, err := service.ExecuteDrain(t.Context(), "cus_1", "la_1", "dr_1", executeDrainKey)
	if err != nil {
		t.Fatalf("ExecuteDrain: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathExecuteDrain, "")
	assertIdempotencyKey(t, got, executeDrainKey)
	assertJSONBody(t, got.Body, "")

	if drain.ID != "la_123" {
		t.Errorf("ID = %q, want %q", drain.ID, "la_123")
	}
	if drain.LiquidationAddressID != "la_456" {
		t.Errorf("LiquidationAddressID = %q, want %q", drain.LiquidationAddressID, "la_456")
	}
	if drain.State != "funds_received" {
		t.Errorf("State = %q, want %q", drain.State, "funds_received")
	}
	if want := fixtureBytes(t, executeDrainFixture); !bytes.Equal(drain.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", drain.RawJSON(), want)
	}
}

func TestExecuteDrainBadID(t *testing.T) {
	cases := []struct {
		field, customerID, liquidationAddressID, drainID string
	}{
		{field: "customer_id", liquidationAddressID: "la_1", drainID: "dr_1"},
		{field: "liquidation_address_id", customerID: "cus_1", drainID: "dr_1"},
		{field: "drain_id", customerID: "cus_1", liquidationAddressID: "la_1"},
	}
	for _, testCase := range cases {
		for _, badID := range []string{"", ".", "..", "a/b"} {
			t.Run(testCase.field+"/"+badID, func(t *testing.T) {
				customerID, liquidationAddressID, drainID := testCase.customerID, testCase.liquidationAddressID, testCase.drainID
				switch testCase.field {
				case "customer_id":
					customerID = badID
				case "liquidation_address_id":
					liquidationAddressID = badID
				default:
					drainID = badID
				}
				service, server := newService(t, map[string]fakeserver.Route{})

				drain, err := service.ExecuteDrain(t.Context(), customerID, liquidationAddressID, drainID, executeDrainKey)
				if drain != nil {
					t.Errorf("drain = %v, want nil", drain)
				}
				assertValidation(t, err, testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}

func TestExecuteDrainBadIDOrder(t *testing.T) {
	cases := []struct {
		field, customerID, liquidationAddressID, drainID string
	}{
		{field: "customer_id", customerID: "", liquidationAddressID: "", drainID: "dr_1"},
		{field: "liquidation_address_id", customerID: "cus_1", liquidationAddressID: "", drainID: ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.field, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			drain, err := service.ExecuteDrain(t.Context(), testCase.customerID, testCase.liquidationAddressID, testCase.drainID, executeDrainKey)
			if drain != nil {
				t.Errorf("drain = %v, want nil", drain)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestExecuteDrainBlankKey(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{})

	drain, err := service.ExecuteDrain(t.Context(), "cus_1", "la_1", "dr_1", "")
	if drain != nil {
		t.Errorf("drain = %v, want nil", drain)
	}
	if !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
		t.Errorf("err = %v, want shared.ErrIdempotencyKeyRequired", err)
	}
	assertNoRequests(t, server)
}

func TestExecuteDrainRefused(t *testing.T) {
	cases := []struct {
		name, fixture string
		status        int
	}{
		{name: "bad request", fixture: "errors/400_invalid_parameters_key_string.json", status: http.StatusBadRequest},
		{name: "not found", fixture: "errors/404_not_found.json", status: http.StatusNotFound},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, executeDrainRoutes(testCase.status, testCase.fixture))

			drain, err := service.ExecuteDrain(t.Context(), "cus_1", "la_1", "dr_1", executeDrainKey)
			if drain != nil {
				t.Errorf("drain = %v, want nil", drain)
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
