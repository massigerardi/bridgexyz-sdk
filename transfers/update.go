package transfers

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// redactedUpdateParams is what fmt and slog print for the update params.
const redactedUpdateParams = "transfers.UpdateParams{[REDACTED]}"

// UpdateParams is a partial update of a transfer. It covers the spec schema
// TransferUpdateRequest. Every field is optional and only the fields set are
// sent; fields left unset keep their stored values. At least one field must
// be set.
//
// UpdateParams carries the return address. Every fmt verb prints
// transfers.UpdateParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type UpdateParams struct {
	// Amount is the new amount of the transfer, in the source currency if it
	// is fiat, or in the fiat currency the source token is pegged to.
	Amount *shared.Amount `json:"amount,omitempty"`
	// DeveloperFee is the new fixed fee kept for the developer, deducted from
	// what the customer receives. An explicit "0" is sent and differs from
	// nil, which leaves the stored fee unchanged.
	DeveloperFee *shared.Amount `json:"developer_fee,omitempty"`
	// DeveloperFeePercent is the new fee kept for the developer as a
	// percentage from 0.0 to 100.0. It replaces DeveloperFee with flexible
	// amounts.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
	// ReturnInstructions says where returned funds go. It is supported only
	// when the source rail is a chain.
	ReturnInstructions *ReturnInstructions `json:"return_instructions,omitempty"`
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with no field set as "params" and
// return instructions with a blank address as "return_instructions.address".
// Decimal places, minimums and fee combinations are left to Bridge, as
// CreateParams.Validate leaves them. Error messages never contain the value.
// It runs before any I/O.
func (p UpdateParams) Validate() error {
	if p.Amount == nil && p.DeveloperFee == nil && p.DeveloperFeePercent == nil && p.ReturnInstructions == nil {
		return &shared.ValidationError{Field: "params", Message: "must set at least one field"}
	}
	if p.ReturnInstructions != nil && strings.TrimSpace(p.ReturnInstructions.Address) == "" {
		return &shared.ValidationError{Field: "return_instructions.address", Message: "is required"}
	}
	return nil
}

// Update changes the transfer transferID through PUT /transfers/{transferID}
// and returns the updated transfer. It sends one PUT with no Idempotency-Key
// whose body holds only the fields set in params, never modifies params,
// never retries and never polls.
//
// The transfer "must be in the awaiting_funds state, except that
// return_instructions can still be updated after funds are received until
// the transfer begins processing" (spec). The SDK does not check the state
// locally: Bridge refuses an update in another state. Return instructions
// are supported only when the source rail is a chain.
//
// Before any request, a blank transferID, ".", ".." or an id containing "/"
// returns *shared.ValidationError for transfer_id, and params that fail
// UpdateParams.Validate return its *shared.ValidationError. Bridge answers
// 201 and any 2xx is success (CD-9); a status of 300 or above, including
// Bridge's refusal of a transfer in another state, returns *shared.APIError.
//
// An amount and developer fee update of an awaiting_funds wire onramp
// succeeded, echoed the new values and kept the state awaiting_funds, and a
// return instructions update of an awaiting_funds usdc on base transfer
// succeeded and echoed the address lowercased, observed in sandbox on
// 2026-12-06. An amount update of a wallet-sourced transfer in in_review was
// refused with 400 invalid_parameters and no field names, observed in
// sandbox on 2026-12-06 (CD-79).
func (s *Service) Update(ctx context.Context, transferID string, params UpdateParams) (*Transfer, error) {
	segment, err := request.PathSegment("transfer_id", transferID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var transfer Transfer
	if err := s.client.Put(ctx, request.Path(pathTransfers, segment), params, &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}

// String returns transfers.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// GoString returns transfers.UpdateParams{[REDACTED]}.
func (p UpdateParams) GoString() string {
	return redactedUpdateParams
}

// Format writes transfers.UpdateParams{[REDACTED]} for every verb and flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateParams)
}

// LogValue returns transfers.UpdateParams{[REDACTED]} so slog never prints
// the params.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateParams)
}
