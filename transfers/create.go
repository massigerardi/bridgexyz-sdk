package transfers

import (
	"context"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// CreateParams is the body of Create. It covers the spec schema
// TransferRequest except dry_run, initiation and travel_rule_data, and
// except source.co_bank_transfer and destination.deposit_id, which the SDK
// does not model: send a body with any of them through Client.Do instead. A
// dry run is Service.DryRun (TRF-02).
//
// CreateParams carries addresses, references and the client reference id.
// Every fmt verb prints transfers.CreateParams{[REDACTED]} and slog prints
// the same. Its JSON encoding is the request body and is not redacted.
type CreateParams struct {
	// OnBehalfOf is the id of the customer the funds move for.
	OnBehalfOf string `json:"on_behalf_of"`
	// ClientReferenceID is the caller's own reference for the transfer, 1 to
	// 256 characters. Bridge neither enforces its uniqueness nor filters
	// lists by it.
	ClientReferenceID string `json:"client_reference_id,omitempty"`
	// Amount is the amount to move, in the source currency if it is fiat, or
	// in the fiat currency the source token is pegged to. Leave it nil with
	// Features.FlexibleAmount.
	Amount *shared.Amount `json:"amount,omitempty"`
	// DeveloperFee is the fixed fee kept for the developer, deducted from
	// what the customer receives. An explicit "0" is sent and differs from
	// nil, which leaves the fee to Bridge's default.
	DeveloperFee *shared.Amount `json:"developer_fee,omitempty"`
	// DeveloperFeePercent is the fee kept for the developer as a percentage
	// from 0.0 to 100.0. It replaces DeveloperFee with flexible amounts.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
	// Source is where the funds come from.
	Source Source `json:"source"`
	// Destination is where the funds go.
	Destination Destination `json:"destination"`
	// Features turns on transfer features.
	Features *Features `json:"features,omitempty"`
	// ReturnInstructions says where returned funds go, for crypto sources.
	ReturnInstructions *ReturnInstructions `json:"return_instructions,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural problem
// in p, and nil otherwise. It checks, in order: a blank on_behalf_of,
// source.currency, source.payment_rail, destination.currency or
// destination.payment_rail, and return instructions with a blank address.
// Unknown currencies and rails pass, as do decimal places, minimums and
// rail and currency pairings, which are left to Bridge. It runs before any
// I/O.
func (p CreateParams) Validate() error {
	required := []struct{ field, value string }{
		{"on_behalf_of", p.OnBehalfOf},
		{"source.currency", string(p.Source.Currency)},
		{"source.payment_rail", string(p.Source.PaymentRail)},
		{"destination.currency", string(p.Destination.Currency)},
		{"destination.payment_rail", string(p.Destination.PaymentRail)},
	}
	for _, check := range required {
		if strings.TrimSpace(check.value) == "" {
			return &shared.ValidationError{Field: check.field, Message: "is required"}
		}
	}
	if p.ReturnInstructions != nil && strings.TrimSpace(p.ReturnInstructions.Address) == "" {
		return &shared.ValidationError{Field: "return_instructions.address", Message: "is required"}
	}
	return nil
}

// Create creates a transfer and returns it, with its state, receipt and any
// deposit instructions. It sends one POST to /transfers with key as its
// Idempotency-Key, unchanged, and params as the body.
//
// Params that fail Validate return *shared.ValidationError, and a blank key
// returns shared.ErrIdempotencyKeyRequired, before any request. The spec
// documents 201 and any 2xx is success (CD-9, CD-73). The SDK never generates
// a key and never retries: retry a failed or interrupted create, or a 409
// resource_state_conflict, with the same key and the same params, and Bridge
// returns the transfer the first attempt created (CD-73).
//
// A transfer from a Bridge wallet starts in in_review and debits the wallet
// at create, observed in sandbox on 2026-11-01 (Blinx P59). More than 2
// decimals on a usdc wallet-to-address amount was refused, observed in
// sandbox on 2026-11-01 (CD-73); the SDK does not check precision.
// ClientReferenceID is not unique.
func (s *Service) Create(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*Transfer, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var transfer Transfer
	if err := s.client.Post(ctx, pathTransfers, key, params, &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}
