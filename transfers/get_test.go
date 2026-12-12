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
	getFixture             = "sandbox/transfers/get.json"
	getUnknownStateFixture = "spec/transfers/get_unknown_state.json"
	routeGet               = "GET /transfers/trf_1"
	pathGet                = "/transfers/trf_1"
)

// getRoutes serves fixture with status on the route of transfer trf_1.
func getRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeGet: {Status: status, Fixture: fixture}}
}

func TestGet(t *testing.T) {
	service, server := newService(t, getRoutes(200, getFixture))

	transfer, err := service.Get(t.Context(), "trf_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pathGet, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if transfer.ID != "bridge_id_X4" {
		t.Errorf("ID = %q, want %q", transfer.ID, "bridge_id_X4")
	}
	if transfer.State != transfers.TransferStatePaymentProcessed || !transfer.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and known",
			transfer.State, transfer.State.IsKnown(), transfers.TransferStatePaymentProcessed)
	}
	if transfer.Receipt == nil {
		t.Fatal("Receipt = nil, want the fixture's receipt")
	}
	assertAmount(t, "Receipt.FinalAmount", transfer.Receipt.FinalAmount, "1.23")
	if transfer.Receipt.URL == "" || transfer.Receipt.DestinationTxHash == "" {
		t.Errorf("Receipt URL, DestinationTxHash empty = %v, %v, want both set",
			transfer.Receipt.URL == "", transfer.Receipt.DestinationTxHash == "")
	}
	if transfer.SourceDepositInstructions != nil {
		t.Errorf("SourceDepositInstructions = %v, want nil", transfer.SourceDepositInstructions)
	}
	if want := fixtureBytes(t, getFixture); !bytes.Equal(transfer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", transfer.RawJSON(), want)
	}
}

func TestGetSpecWireOnramp(t *testing.T) {
	service, _ := newService(t, getRoutes(200, wireOnrampFixture))

	transfer, err := service.Get(t.Context(), "trf_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if transfer.State != transfers.TransferStateAwaitingFunds {
		t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateAwaitingFunds)
	}
	if transfer.Receipt == nil {
		t.Error("Receipt = nil, want the fixture's receipt")
	}
	instructions := transfer.SourceDepositInstructions
	if instructions == nil {
		t.Fatal("SourceDepositInstructions = nil, want fiat instructions")
	}
	if instructions.PaymentRail != shared.PaymentRailWire {
		t.Errorf("PaymentRail = %q, want %q", instructions.PaymentRail, shared.PaymentRailWire)
	}
	if instructions.BankAccountNumber == "" || instructions.DepositMessage == "" {
		t.Errorf("BankAccountNumber, DepositMessage empty = %v, %v, want both set",
			instructions.BankAccountNumber == "", instructions.DepositMessage == "")
	}
}

func TestGetUnknownState(t *testing.T) {
	service, _ := newService(t, getRoutes(200, getUnknownStateFixture))

	transfer, err := service.Get(t.Context(), "trf_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if transfer.State != "sdk_unnamed_state" || transfer.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and unknown", transfer.State, transfer.State.IsKnown(), "sdk_unnamed_state")
	}
}

func TestGetRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "dot": ".", "dot dot": "..", "slash": "a/b"}
	for name, badID := range badIDs {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			transfer, err := service.Get(t.Context(), badID)
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			assertValidation(t, err, "transfer_id")
			assertNoRequests(t, server)
		})
	}
}

func TestGetNotFound(t *testing.T) {
	service, _ := newService(t, getRoutes(404, "errors/404_not_found.json"))

	transfer, err := service.Get(t.Context(), "trf_1")
	if transfer != nil {
		t.Errorf("transfer = %v, want nil", transfer)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
}
