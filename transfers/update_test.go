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
	routeUpdate = "PUT /transfers/trf_1"
	pathUpdate  = "/transfers/trf_1"
)

// updateRoutes serves fixture with status on the update route of transfer
// trf_1.
func updateRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: status, Fixture: fixture}}
}

func TestUpdate(t *testing.T) {
	cases := []struct {
		name   string
		params transfers.UpdateParams
		body   string
	}{
		{
			name:   "amount",
			params: transfers.UpdateParams{Amount: newAmount("20.00")},
			body:   `{"amount":"20.00"}`,
		},
		{
			name:   "zero developer fee",
			params: transfers.UpdateParams{DeveloperFee: newAmount("0")},
			body:   `{"developer_fee":"0"}`,
		},
		{
			name:   "developer fee percent",
			params: transfers.UpdateParams{DeveloperFeePercent: newAmount("1.5")},
			body:   `{"developer_fee_percent":"1.5"}`,
		},
		{
			name:   "return instructions",
			params: transfers.UpdateParams{ReturnInstructions: &transfers.ReturnInstructions{Address: "addr_1", Memo: "memo-1"}},
			body:   `{"return_instructions":{"address":"addr_1","memo":"memo-1"}}`,
		},
		{
			name: "all fields",
			params: transfers.UpdateParams{
				Amount: newAmount("20.00"), DeveloperFee: newAmount("0.50"), DeveloperFeePercent: newAmount("1.5"),
				ReturnInstructions: &transfers.ReturnInstructions{Address: "addr_1"},
			},
			body: `{"amount":"20.00","developer_fee":"0.50","developer_fee_percent":"1.5","return_instructions":{"address":"addr_1"}}`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, updateRoutes(201, wireOnrampFixture))

			transfer, err := service.Update(t.Context(), "trf_1", testCase.params)
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPut, pathUpdate, "")
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, testCase.body)

			if transfer.ID != "X1" {
				t.Errorf("ID = %q, want %q", transfer.ID, "X1")
			}
			if transfer.State != transfers.TransferStateAwaitingFunds {
				t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateAwaitingFunds)
			}
			if want := fixtureBytes(t, wireOnrampFixture); !bytes.Equal(transfer.RawJSON(), want) {
				t.Errorf("RawJSON() = %s, want the fixture bytes %s", transfer.RawJSON(), want)
			}
		})
	}
}

func TestUpdateRefusals(t *testing.T) {
	amountOnly := transfers.UpdateParams{Amount: newAmount("20.00")}
	cases := []struct {
		name, transferID, field string
		params                  transfers.UpdateParams
	}{
		{name: "blank id", transferID: "", params: amountOnly, field: "transfer_id"},
		{name: "dot id", transferID: ".", params: amountOnly, field: "transfer_id"},
		{name: "dot dot id", transferID: "..", params: amountOnly, field: "transfer_id"},
		{name: "slash id", transferID: "a/b", params: amountOnly, field: "transfer_id"},
		{name: "no field", transferID: "trf_1", params: transfers.UpdateParams{}, field: "params"},
		{
			name: "blank return address", transferID: "trf_1", field: "return_instructions.address",
			params: transfers.UpdateParams{ReturnInstructions: &transfers.ReturnInstructions{Address: "  "}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			transfer, err := service.Update(t.Context(), testCase.transferID, testCase.params)
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestUpdateBadRequest(t *testing.T) {
	service, _ := newService(t, updateRoutes(400, "errors/400_invalid_parameters_key_string.json"))

	transfer, err := service.Update(t.Context(), "trf_1", transfers.UpdateParams{Amount: newAmount("20.00")})
	if transfer != nil {
		t.Errorf("transfer = %v, want nil", transfer)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, http.StatusBadRequest)
	}
}
