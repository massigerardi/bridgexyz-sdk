package transfers_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// TestSandboxExecute pins the refusal the sandbox answered on 2026-12-06:
// execute on an awaiting_funds wire onramp, which has no pending trade, is
// refused with 400 invalid_parameters. The sandbox cannot produce a pending
// USDT trade, so the 200 path is not exercised (CD-84).
func TestSandboxExecute(t *testing.T) {
	service := sandboxService(t)
	created := createSandboxTransfer(t, service, transfers.CreateParams{
		OnBehalfOf:  sandboxtest.ApprovedCustomer(t),
		Amount:      newAmount("10.00"),
		Source:      transfers.Source{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
		Destination: transfers.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress},
	})

	executed, err := service.Execute(t.Context(), created.ID, sandboxtest.IdempotencyKey(t))
	if executed != nil {
		t.Errorf("executed transfer %s in state %s, want a refusal", executed.ID, executed.State)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("refused: status %d, code %q", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "invalid_parameters" {
		t.Errorf("status, code = %d, %q, want 400, %q", apiErr.StatusCode, apiErr.Code, "invalid_parameters")
	}
}
