package liquidationaddresses

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// redactedUpdateParams is what fmt and slog print for UpdateParams.
const redactedUpdateParams = "liquidationaddresses.UpdateParams{[REDACTED]}"

// UpdateDestination is the new destination of an UpdateParams. It covers the
// spec schema UpdateLiquidationAddressDestination. It changes the
// destination currency of a crypto liquidation address, or the rail of a usd
// bank liquidation address, which can move between ach, ach_same_day, fednow
// and wire. The destination address itself cannot be changed.
type UpdateDestination struct {
	// Currency is the new destination currency. It is required.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the new destination rail. The external account must
	// support it.
	PaymentRail shared.PaymentRail `json:"payment_rail,omitempty"`
}

// UpdateParams is a partial update of a liquidation address. It covers the
// spec schema UpdateLiquidationAddress except return_address (deprecated),
// currency and chain (the all_supported and evm upgrades) and
// travel_rule_data, which the SDK does not model: send a body with those
// through Client.Do instead. Every field is optional and only the fields set
// are sent; fields left unset keep their stored values. At least one field
// must be set.
//
// The Nullable fields are left out when unset. shared.Null clears a
// reference or wire message, resets DestinationChargeBearer to Bridge's
// default sha and clears DestinationSWIFTDetails. shared.Some(SWIFTDetails{})
// also clears the SWIFT details, and a set SWIFTDetails replaces the stored
// one in full. Bridge accepts DestinationChargeBearer and
// DestinationSWIFTDetails only on the swift rail. Update documents the
// status handling (any 2xx is success, CD-9) and what was observed in
// sandbox on 2026-12-06 (CD-87).
//
// UpdateParams carries the destination, references and return instructions.
// Every fmt verb prints liquidationaddresses.UpdateParams{[REDACTED]} and
// slog prints the same. Its JSON encoding is the request body and is not
// redacted.
type UpdateParams struct {
	// ExternalAccountID is the new external bank account Bridge sends the
	// funds to.
	ExternalAccountID string `json:"external_account_id,omitempty"`
	// CustomDeveloperFeePercent is the new developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100.
	CustomDeveloperFeePercent *shared.Amount `json:"custom_developer_fee_percent,omitempty"`
	// Destination is the new destination currency and rail.
	Destination *UpdateDestination `json:"destination,omitempty"`
	// DestinationACHReference is the reference sent with an ACH payout.
	// shared.Null clears it.
	DestinationACHReference shared.Nullable[string] `json:"destination_ach_reference,omitzero"`
	// DestinationWireMessage is the message sent with a wire payout.
	// shared.Null clears it.
	DestinationWireMessage shared.Nullable[string] `json:"destination_wire_message,omitzero"`
	// DestinationSEPAReference is the reference sent with a SEPA payout.
	// shared.Null clears it.
	DestinationSEPAReference shared.Nullable[string] `json:"destination_sepa_reference,omitzero"`
	// DestinationSPEIReference is the reference sent with a SPEI payout.
	// shared.Null clears it.
	DestinationSPEIReference shared.Nullable[string] `json:"destination_spei_reference,omitzero"`
	// DestinationSWIFTReference is the reference sent with a SWIFT payout.
	// shared.Null clears it.
	DestinationSWIFTReference shared.Nullable[string] `json:"destination_swift_reference,omitzero"`
	// DestinationChargeBearer says which party bears the charges of each
	// SWIFT payout. shared.Null resets it to Bridge's default sha. Bridge
	// accepts it only on the swift rail.
	DestinationChargeBearer shared.Nullable[shared.ChargeBearer] `json:"destination_charge_bearer,omitzero"`
	// DestinationSWIFTDetails holds the SWIFT payout instructions, which
	// replace the stored ones in full. shared.Null or an empty SWIFTDetails
	// clears them. Bridge accepts it only on the swift rail.
	DestinationSWIFTDetails shared.Nullable[SWIFTDetails] `json:"destination_swift_details,omitzero"`
	// DestinationReference is the reference sent with the payout on any
	// rail. shared.Null clears it.
	DestinationReference shared.Nullable[string] `json:"destination_reference,omitzero"`
	// ReturnInstructions says where Bridge returns funds when a payout
	// fails.
	ReturnInstructions *ReturnInstructions `json:"return_instructions,omitempty"`
}

// isEmpty reports whether p sets no field. A Nullable counts as set when it
// is null or holds a value.
func (p UpdateParams) isEmpty() bool {
	return p.ExternalAccountID == "" && p.CustomDeveloperFeePercent == nil && p.Destination == nil &&
		p.DestinationACHReference.IsZero() && p.DestinationWireMessage.IsZero() &&
		p.DestinationSEPAReference.IsZero() && p.DestinationSPEIReference.IsZero() &&
		p.DestinationSWIFTReference.IsZero() && p.DestinationChargeBearer.IsZero() &&
		p.DestinationSWIFTDetails.IsZero() && p.DestinationReference.IsZero() && p.ReturnInstructions == nil
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with no field set as "params", a
// destination with a blank currency as "destination.currency", a
// custom_developer_fee_percent below 0 or at least 100, and
// return_instructions with a blank address as "return_instructions.address".
// Rails, currencies, the SWIFT-only fields and the reference lengths are left
// to Bridge. Error messages never contain the value. It runs before any I/O.
func (p UpdateParams) Validate() error {
	if p.isEmpty() {
		return &shared.ValidationError{Field: "params", Message: "must set at least one field"}
	}
	if p.Destination != nil && strings.TrimSpace(string(p.Destination.Currency)) == "" {
		return &shared.ValidationError{Field: "destination.currency", Message: "is required"}
	}
	if fee := p.CustomDeveloperFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "custom_developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	if p.ReturnInstructions != nil && strings.TrimSpace(p.ReturnInstructions.Address) == "" {
		return &shared.ValidationError{Field: "return_instructions.address", Message: "is required"}
	}
	return nil
}

// Update changes the liquidation address liquidationAddressID of the
// customer customerID and returns the updated address. It sends one PUT with
// no Idempotency-Key whose body holds only the fields set in params; fields
// left unset keep their stored values. It never modifies params, never
// retries and never polls.
//
// shared.Null clears a reference, resets the charge bearer to Bridge's
// default sha and clears the SWIFT details; shared.Some(SWIFTDetails{}) also
// clears them, and a set SWIFTDetails replaces the stored one in full. Bridge
// accepts the SWIFT fields only on the swift rail.
//
// Before any request, a blank customerID or liquidationAddressID, ".", ".."
// or an id containing "/" returns *shared.ValidationError for customer_id or
// liquidation_address_id, and params that fail UpdateParams.Validate return
// its *shared.ValidationError. Any 2xx is success (CD-9); a status of 300 or
// above returns *shared.APIError.
//
// On an ach address, observed in sandbox on 2026-12-06 (CD-87): an ACH
// reference, fee and return instructions were echoed, with the return
// instructions' address reported lowercased as return_address; a null ACH
// reference was cleared from the response; destination {usd, wire} moved the
// rail to wire; and a null charge bearer with null SWIFT details was accepted
// without changing the address.
func (s *Service) Update(ctx context.Context, customerID, liquidationAddressID string, params UpdateParams) (*LiquidationAddress, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	liquidationAddress, err := request.PathSegment("liquidation_address_id", liquidationAddressID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var address LiquidationAddress
	path := request.Path(pathCustomers, customer, segmentLiquidationAddresses, liquidationAddress)
	if err := s.client.Put(ctx, path, params, &address); err != nil {
		return nil, err
	}
	return &address, nil
}

// String returns liquidationaddresses.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// GoString returns liquidationaddresses.UpdateParams{[REDACTED]}.
func (p UpdateParams) GoString() string {
	return redactedUpdateParams
}

// Format writes liquidationaddresses.UpdateParams{[REDACTED]} for every verb
// and flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateParams)
}

// LogValue returns liquidationaddresses.UpdateParams{[REDACTED]} so slog
// never prints the params.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateParams)
}
