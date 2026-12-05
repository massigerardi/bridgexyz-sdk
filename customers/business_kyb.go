package customers

import (
	"fmt"
	"io"
	"log/slog"
)

// redactedRegulatedActivity is what fmt prints for a RegulatedActivity.
const redactedRegulatedActivity = "customers.RegulatedActivity{[REDACTED]}"

// PubliclyTradedListing is a public exchange listing of a business. Bridge
// requires all three fields.
type PubliclyTradedListing struct {
	// MarketIdentifierCode is the Market Identifier Code (MIC, ISO 10383) of
	// the venue where the business is listed and traded.
	MarketIdentifierCode string `json:"market_identifier_code"`
	// StockNumber is the business's International Securities Identification
	// Number (ISIN), without dashes.
	StockNumber string `json:"stock_number"`
	// Ticker is the ticker of the listing.
	Ticker string `json:"ticker"`
}

// RegulatedActivity describes a business's licensed activities and its
// primary regulator. Bridge requires all four fields.
//
// A RegulatedActivity identifies the business's regulator file: every fmt
// verb prints customers.RegulatedActivity{[REDACTED]} and slog prints
// [REDACTED].
type RegulatedActivity struct {
	// RegulatedActivitiesDescription describes the regulated activities the
	// business is licensed to conduct.
	RegulatedActivitiesDescription string `json:"regulated_activities_description"`
	// PrimaryRegulatoryAuthorityCountry is the regulator's country, an ISO
	// 3166-1 alpha-3 code such as "USA".
	PrimaryRegulatoryAuthorityCountry string `json:"primary_regulatory_authority_country"`
	// PrimaryRegulatoryAuthorityName is the name of the primary regulator.
	PrimaryRegulatoryAuthorityName string `json:"primary_regulatory_authority_name"`
	// LicenseNumber is the license or registration number the primary
	// regulator assigned to the business.
	LicenseNumber string `json:"license_number"`
}

// Format writes customers.RegulatedActivity{[REDACTED]} for every verb and
// flag, so no verb can show any field.
func (a RegulatedActivity) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedRegulatedActivity)
}

// String returns customers.RegulatedActivity{[REDACTED]}. It never shows any
// field.
func (a RegulatedActivity) String() string {
	return redactedRegulatedActivity
}

// LogValue returns [REDACTED] so slog never shows any field.
func (a RegulatedActivity) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
