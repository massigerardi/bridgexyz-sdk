package staticmemos

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// What fmt and slog print for the update params.
const (
	redactedUpdateParams      = "staticmemos.UpdateParams{[REDACTED]}"
	redactedUpdateDestination = "staticmemos.UpdateDestination{[REDACTED]}"
)

// UpdateDestination is the new destination of an UpdateParams. It covers the
// spec schema UpdateStaticMemoDestination. Every field is optional and only
// the fields set are sent. The spec's update destination has no
// bridge_wallet_id and no blockchain_memo; send those through Client.Do
// (CD-94).
//
// UpdateDestination carries the destination address. Every fmt verb prints
// staticmemos.UpdateDestination{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type UpdateDestination struct {
	// Currency is the crypto currency Bridge delivers, such as usdc.
	Currency shared.Currency `json:"currency,omitempty"`
	// PaymentRail is the chain Bridge delivers on, such as base.
	PaymentRail shared.PaymentRail `json:"payment_rail,omitempty"`
	// Address is the crypto address that receives the funds.
	Address string `json:"address,omitempty"`
}

// isEmpty reports whether d sets no field, counting blank fields as unset.
func (d UpdateDestination) isEmpty() bool {
	return strings.TrimSpace(string(d.Currency)) == "" && strings.TrimSpace(string(d.PaymentRail)) == "" &&
		strings.TrimSpace(d.Address) == ""
}

// UpdateParams is a partial update of a static memo. It covers the spec schema
// UpdateStaticMemo. The update merges: only the fields set are sent, and
// fields left unset keep their stored values. At least one field must be
// set.
//
// UpdateParams carries the destination address and the fee. Every fmt verb
// prints staticmemos.UpdateParams{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type UpdateParams struct {
	// Destination is the new destination of the funds.
	Destination *UpdateDestination `json:"destination,omitempty"`
	// DeveloperFeePercent is the new developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100.
	// The fee cannot be cleared with null; set "0" to remove it.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with no field set as "params", a
// destination with no field set (blank fields count as unset) as
// "destination", and a developer_fee_percent below 0 or at least 100 as
// "developer_fee_percent". Unknown currencies and rails pass and are left to
// Bridge. Error messages never contain the value. It runs before any I/O.
func (p UpdateParams) Validate() error {
	if p.Destination == nil && p.DeveloperFeePercent == nil {
		return &shared.ValidationError{Field: "params", Message: "must set at least one field"}
	}
	if p.Destination != nil && p.Destination.isEmpty() {
		return &shared.ValidationError{Field: "destination", Message: "must set at least one field"}
	}
	if fee := p.DeveloperFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	return nil
}

// Update changes the static memo staticMemoID of the customer customerID and
// returns the updated memo. It sends one PUT with no Idempotency-Key and no
// query whose body holds only the fields set in params, never modifies
// params and never retries.
//
// Before any request, a blank customerID or staticMemoID, ".", ".." or an id
// containing "/" returns *shared.ValidationError for customer_id or
// static_memo_id, and params that fail UpdateParams.Validate return its
// *shared.ValidationError. Any 2xx is success (CD-9); a status of 300 or
// above returns *shared.APIError.
//
// A fee-only update and a destination-only update each answered 200, echoed
// the new value and kept the other field, observed in sandbox on 2026-12-07
// (CD-94). Bridge sets the fee's scale, so "1.50" came back as "1.5". A
// destination naming a Bridge wallet's address on a rail other than the
// wallet's chain was refused with 400 invalid_parameters on
// destination.payment_rail, observed in sandbox on 2026-12-07 (CD-94).
func (s *Service) Update(ctx context.Context, customerID, staticMemoID string, params UpdateParams) (*StaticMemo, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	memoSegment, err := request.PathSegment("static_memo_id", staticMemoID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var memo StaticMemo
	if err := s.client.Put(ctx, request.Path(pathCustomers, customerSegment, segmentStaticMemos, memoSegment), params, &memo); err != nil {
		return nil, err
	}
	return &memo, nil
}

// String returns staticmemos.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// GoString returns staticmemos.UpdateParams{[REDACTED]}.
func (p UpdateParams) GoString() string {
	return redactedUpdateParams
}

// Format writes staticmemos.UpdateParams{[REDACTED]} for every verb and flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateParams)
}

// LogValue returns staticmemos.UpdateParams{[REDACTED]} so slog never prints
// the address or fee.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateParams)
}

// String returns staticmemos.UpdateDestination{[REDACTED]}.
func (d UpdateDestination) String() string {
	return redactedUpdateDestination
}

// GoString returns staticmemos.UpdateDestination{[REDACTED]}.
func (d UpdateDestination) GoString() string {
	return redactedUpdateDestination
}

// Format writes staticmemos.UpdateDestination{[REDACTED]} for every verb and
// flag.
func (d UpdateDestination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateDestination)
}

// LogValue returns staticmemos.UpdateDestination{[REDACTED]} so slog never
// prints the address.
func (d UpdateDestination) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateDestination)
}
