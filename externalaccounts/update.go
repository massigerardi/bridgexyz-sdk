package externalaccounts

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// What fmt and slog print for the update params.
const (
	redactedUpdateParams    = "externalaccounts.UpdateParams{[REDACTED]}"
	redactedUSAccountUpdate = "externalaccounts.USAccountUpdate{[REDACTED]}"
)

// UpdateParams is a partial update of an external account, from the spec
// schema UpdateExternalAccountInput. Every field is optional and only the
// fields set are sent; fields left unset keep their stored values. At least
// one field must be set. Account applies to us accounts (D-04).
//
// UpdateParams carries PII. Every fmt verb prints
// externalaccounts.UpdateParams{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type UpdateParams struct {
	// Address is the beneficiary's new address. When set, street line 1,
	// city and the alpha-3 country are checked.
	Address *shared.Address `json:"address,omitempty"`
	// Account holds the new details of a us account.
	Account *USAccountUpdate `json:"account,omitempty"`
}

// USAccountUpdate is the account of an UpdateParams, from the spec schema
// UsBankAccountUpdate. It applies to us accounts. Only the fields set are
// sent, and at least one must be set. Every fmt verb prints
// externalaccounts.USAccountUpdate{[REDACTED]}.
type USAccountUpdate struct {
	// CheckingOrSavings is the new account kind.
	CheckingOrSavings CheckingOrSavings `json:"checking_or_savings,omitempty"`
	// RoutingNumber is the new 9-character bank routing number.
	RoutingNumber string `json:"routing_number,omitempty"`
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with neither field set as
// "params", a set address without street_line_1 or city or with a country
// that is not alpha-3, an account with neither field set as "account", and a
// set routing number that is not 9 characters as "account.routing_number".
// Error messages never contain the value.
func (p UpdateParams) Validate() error {
	if p.Address == nil && p.Account == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if p.Address != nil {
		if err := validateUSAddress(p.Address); err != nil {
			return err
		}
	}
	if p.Account == nil {
		return nil
	}
	if p.Account.CheckingOrSavings == "" && p.Account.RoutingNumber == "" {
		return &shared.ValidationError{Field: "account", Message: messageRequired}
	}
	if p.Account.RoutingNumber != "" {
		return requireLength("account.routing_number", p.Account.RoutingNumber, 9)
	}
	return nil
}

// Update changes the external account externalAccountID of the customer
// customerID and returns the updated account. It sends one PUT with no
// Idempotency-Key whose body holds only the fields set in params, never
// modifies params and never retries.
//
// Before any request, a blank customerID or externalAccountID, ".", ".." or
// an id containing "/" returns *shared.ValidationError for customer_id or
// external_account_id, and params that fail UpdateParams.Validate return its
// *shared.ValidationError. Any 2xx is success (CD-9); a status of 300 or
// above returns *shared.APIError.
//
// Observed in sandbox on 2026-12-05 (CD-52): an address update of an iban
// account answered 200 with the same id, but neither that response nor a
// later Get carried an address key, so the stored address couldn't be read
// back. A checking_or_savings update of a us account answered 200 with the
// new kind in Account.
func (s *Service) Update(ctx context.Context, customerID, externalAccountID string, params UpdateParams) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	accountSegment, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var account ExternalAccount
	if err := s.client.Put(ctx, request.Path(pathCustomers, customer, segmentExternalAccounts, accountSegment), params, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// String returns externalaccounts.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// GoString returns externalaccounts.UpdateParams{[REDACTED]}.
func (p UpdateParams) GoString() string {
	return redactedUpdateParams
}

// Format writes externalaccounts.UpdateParams{[REDACTED]} for every verb and
// flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedUpdateParams)
}

// LogValue returns externalaccounts.UpdateParams{[REDACTED]} so slog never
// prints its fields.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateParams)
}

// String returns externalaccounts.USAccountUpdate{[REDACTED]}.
func (a USAccountUpdate) String() string {
	return redactedUSAccountUpdate
}

// GoString returns externalaccounts.USAccountUpdate{[REDACTED]}.
func (a USAccountUpdate) GoString() string {
	return redactedUSAccountUpdate
}

// Format writes externalaccounts.USAccountUpdate{[REDACTED]} for every verb
// and flag.
func (a USAccountUpdate) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedUSAccountUpdate)
}

// LogValue returns externalaccounts.USAccountUpdate{[REDACTED]} so slog never
// prints its fields.
func (a USAccountUpdate) LogValue() slog.Value {
	return slog.StringValue(redactedUSAccountUpdate)
}
