package customers_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Messages the SDK writes for a refused KYB number. None quotes the value.
const (
	refusalOwnershipThreshold = "must be 5 to 25"
	refusalNegative           = "must not be negative"
)

// withRegulatedActivity returns business params holding a well-formed
// regulated activity with change applied.
func withRegulatedActivity(change func(*customers.RegulatedActivity)) *customers.CreateBusinessParams {
	activity := customers.RegulatedActivity{
		RegulatedActivitiesDescription:    "Payments",
		PrimaryRegulatoryAuthorityCountry: "USA",
		PrimaryRegulatoryAuthorityName:    "FinCEN",
		LicenseNumber:                     "L-1",
	}
	change(&activity)
	return &customers.CreateBusinessParams{RegulatedActivity: &activity}
}

func TestValidateBusinessKYB(t *testing.T) {
	cases := map[string]struct {
		params  customers.CreateParams
		field   string
		message string
	}{
		"account purpose blank": {
			params: &customers.CreateBusinessParams{AccountPurpose: new(customers.BusinessAccountPurpose(""))},
			field:  "account_purpose", message: refusalBlank,
		},
		"business industry item blank": {
			params: &customers.CreateBusinessParams{BusinessIndustry: []string{" "}},
			field:  "business_industry[0]", message: refusalRequired,
		},
		"estimated annual revenue blank": {
			params: &customers.CreateBusinessParams{EstimatedAnnualRevenueUSD: new(customers.EstimatedAnnualRevenue(" "))},
			field:  "estimated_annual_revenue_usd", message: refusalBlank,
		},
		"expected monthly payments negative": {
			params: &customers.CreateBusinessParams{ExpectedMonthlyPaymentsUSD: new(-1)},
			field:  "expected_monthly_payments_usd", message: refusalNegative,
		},
		"expected monthly swift volume negative": {
			params: &customers.CreateBusinessParams{ExpectedMonthlySwiftTransactionVolume: new(-1)},
			field:  "expected_monthly_swift_transaction_volume", message: refusalNegative,
		},
		"high risk activity item blank": {
			params: &customers.CreateBusinessParams{HighRiskActivities: []customers.HighRiskActivity{""}},
			field:  "high_risk_activities[0]", message: refusalRequired,
		},
		"listing without market identifier code": {
			params: &customers.CreateBusinessParams{PubliclyTradedListings: []customers.PubliclyTradedListing{{Ticker: "ACME"}}},
			field:  "publicly_traded_listings[0].market_identifier_code", message: refusalRequired,
		},
		"listing without ticker": {
			params: &customers.CreateBusinessParams{PubliclyTradedListings: []customers.PubliclyTradedListing{
				{MarketIdentifierCode: "XNAS", StockNumber: "US0000000000"},
			}},
			field: "publicly_traded_listings[0].ticker", message: refusalRequired,
		},
		"ownership threshold 26": {
			params: &customers.CreateBusinessParams{OwnershipThreshold: new(26)},
			field:  "ownership_threshold", message: refusalOwnershipThreshold,
		},
		"ownership threshold 4": {
			params: &customers.CreateBusinessParams{OwnershipThreshold: new(4)},
			field:  "ownership_threshold", message: refusalOwnershipThreshold,
		},
		"regulated activity country alpha-2": {
			params: withRegulatedActivity(func(a *customers.RegulatedActivity) { a.PrimaryRegulatoryAuthorityCountry = "us" }),
			field:  "regulated_activity.primary_regulatory_authority_country", message: refusalCountryCode,
		},
		"regulated activity without license number": {
			params: withRegulatedActivity(func(a *customers.RegulatedActivity) { a.LicenseNumber = "" }),
			field:  "regulated_activity.license_number", message: refusalRequired,
		},
		"source of funds description blank": {
			params: &customers.CreateBusinessParams{SourceOfFundsDescription: new("")},
			field:  "source_of_funds_description", message: refusalBlank,
		},
		"transliterated legal name blank": {
			params: &customers.CreateBusinessParams{TransliteratedBusinessLegalName: new(" ")},
			field:  "transliterated_business_legal_name", message: refusalBlank,
		},
		"transliterated physical address country invalid": {
			params: &customers.CreateBusinessParams{TransliteratedPhysicalAddress: validAddress(func(a *shared.Address) { a.Country = "x" })},
			field:  "transliterated_physical_address.country", message: refusalCountryCode,
		},
		"transliterated registered address street line 1 short": {
			params: &customers.CreateBusinessParams{TransliteratedRegisteredAddress: validAddress(func(a *shared.Address) { a.StreetLine1 = "ab" })},
			field:  "transliterated_registered_address.street_line_1", message: "must be at least 4 characters",
		},
	}
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		testCase := cases[name]
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			customer, err := service.Create(t.Context(), testCase.params, "key-refused")
			if customer != nil {
				t.Errorf("customer = %v, want nil", customer)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
			// The exact text proves the refusal never echoes the value.
			if want := "bridge: invalid " + testCase.field + ": " + testCase.message; err.Error() != want {
				t.Errorf("Error() = %q, want %q", err.Error(), want)
			}
		})
	}
}

func TestValidateBusinessKYBAcceptsUnknownEnums(t *testing.T) {
	params := &customers.CreateBusinessParams{
		EstimatedAnnualRevenueUSD:  new(customers.EstimatedAnnualRevenue("future_range")),
		AccountPurpose:             new(customers.BusinessAccountPurpose("future_purpose")),
		HighRiskActivities:         []customers.HighRiskActivity{"future_activity"},
		SourceOfFunds:              new(customers.BusinessSourceOfFunds("future_source")),
		OwnershipThreshold:         new(5),
		ExpectedMonthlyPaymentsUSD: new(0),
	}
	if err := params.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
