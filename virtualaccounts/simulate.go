package virtualaccounts

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentSimulateDeposit is the path segment after a virtual account id.
const segmentSimulateDeposit = "simulate_deposit"

// SimulateDepositParams is the body of SimulateDeposit, exactly
// {"amount":"<amount>","currency":"<currency>"}.
type SimulateDepositParams struct {
	// Amount is the fiat amount to deposit. It is sent with the caller's
	// scale and never rounded, so 25.00 stays "25.00".
	Amount shared.Amount `json:"amount"`
	// Currency is the account's fiat source currency, such as
	// shared.CurrencyUSD. Only usd was observed to work: an eur account
	// answers 422 (CD-3). A value the SDK does not name is sent unchanged.
	Currency shared.Currency `json:"currency"`
}

// Validate returns a *shared.ValidationError with Field "amount" for an
// amount that is not positive, or with Field "currency" for a blank
// currency, and nil otherwise. Unknown currencies pass and are left to
// Bridge. It runs before any I/O.
func (p SimulateDepositParams) Validate() error {
	if !p.Amount.IsPositive() {
		return &shared.ValidationError{Field: "amount", Message: "must be positive"}
	}
	if strings.TrimSpace(string(p.Currency)) == "" {
		return &shared.ValidationError{Field: "currency", Message: "is required"}
	}
	return nil
}

// SimulateDepositResult is Bridge's answer to a simulated deposit. Bridge
// returns no deposit id. The deposit settles asynchronously, so callers read
// the account's history for the funds_received event (CD-67).
//
// String, GoString, Format and LogValue show only Success. RawJSON returns
// the unredacted response; do not log it.
type SimulateDepositResult struct {
	shared.Raw
	// Success reports whether Bridge accepted the simulated deposit.
	Success bool `json:"success"`
	// Message is Bridge's free-text description of the deposit. It is never
	// printed.
	Message string `json:"message"`
}

// SimulateDeposit deposits params.Amount of params.Currency into the virtual
// account virtualAccountID of the customer customerID on the sandbox host. It
// sends one POST with key as its Idempotency-Key, unchanged, and params as
// the body, and returns Bridge's result.
//
// The method is sandbox only: a live client refuses it with
// shared.ErrSandboxOnly before any request (CD-26). The route is undocumented
// by Bridge, so its response shape is taken from a response observed in
// sandbox on 2026-11-09 (CD-3). A virtual account that was not active
// answered 422 unprocessable_entity, observed in sandbox on 2026-11-09
// (CD-3). The deposit settles asynchronously: read the account's history for
// the funds_received event (CD-67).
//
// A blank or malformed customerID or virtualAccountID, or params that fail
// Validate, return *shared.ValidationError before any request. The method
// sends one request with no wait and no retry, and the SDK never generates a
// key.
func (s *Service) SimulateDeposit(ctx context.Context, customerID, virtualAccountID string, params SimulateDepositParams, key shared.IdempotencyKey) (*SimulateDepositResult, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	virtualAccountSegment, err := request.PathSegment("virtual_account_id", virtualAccountID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var result SimulateDepositResult
	path := request.Path(pathCustomers, customerSegment, segmentVirtualAccounts, virtualAccountSegment, segmentSimulateDeposit)
	if err := s.client.Post(ctx, path, key, params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// String returns virtualaccounts.SimulateDepositResult{Success: ...}. It
// never shows Message or the raw bytes.
func (r SimulateDepositResult) String() string {
	return "virtualaccounts.SimulateDepositResult{Success: " + strconv.FormatBool(r.Success) + "}"
}

// GoString returns String, so %#v never shows Message or the raw bytes.
func (r SimulateDepositResult) GoString() string {
	return r.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show Message or the raw bytes.
func (r SimulateDepositResult) Format(state fmt.State, verb rune) {
	text := r.String()
	if verb == 'v' && state.Flag('#') {
		text = r.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of success. It never shows Message or the raw
// bytes.
func (r SimulateDepositResult) LogValue() slog.Value {
	return slog.GroupValue(slog.Bool("success", r.Success))
}
