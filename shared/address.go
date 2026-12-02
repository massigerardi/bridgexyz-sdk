package shared

import (
	"fmt"
	"io"
	"log/slog"
)

// redactedAddress is what fmt prints for an Address.
const redactedAddress = "shared.Address{" + redacted + "}"

// Address is a postal address. It covers the spec schemas Address,
// ExternalAccountAddress, Address2025WinterRefresh and TravelRuleAddress
// (docs/SCHEMA-MAP.md, shared types).
//
// An Address is PII. Every fmt verb prints shared.Address{[REDACTED]} and
// slog prints [REDACTED]. Read the fields directly.
//
// Its JSON encoding is the request-body wire format and is not redacted.
// slog's JSON handler encodes a value without LogValue through json.Marshal,
// so a type that contains an Address must implement its own LogValue to stay
// redacted there.
type Address struct {
	// StreetLine1 is the first street line.
	StreetLine1 string `json:"street_line_1"`
	// StreetLine2 is the optional second street line.
	StreetLine2 string `json:"street_line_2,omitempty"`
	// City is the city.
	City string `json:"city"`
	// State is the ISO 3166-2 subdivision code, used by Address,
	// ExternalAccountAddress and TravelRuleAddress.
	State string `json:"state,omitempty"`
	// Subdivision is the ISO 3166-2 subdivision code, used by
	// Address2025WinterRefresh.
	Subdivision string `json:"subdivision,omitempty"`
	// PostalCode is the postal or ZIP code.
	PostalCode string `json:"postal_code,omitempty"`
	// Country is the ISO 3166-1 alpha-3 country code, such as "USA".
	Country string `json:"country"`
}

// Format writes shared.Address{[REDACTED]} for every verb and flag.
func (a Address) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedAddress)
}

// String returns shared.Address{[REDACTED]}.
func (a Address) String() string {
	return redactedAddress
}

// LogValue returns [REDACTED] so slog never prints the address.
func (a Address) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
