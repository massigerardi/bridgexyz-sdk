package customers_test

import (
	"fmt"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// regulatedActivitySentinels are the values no formatted RegulatedActivity
// output may contain.
var regulatedActivitySentinels = []string{
	"ACTIVITY-SENTINEL", "AUTHORITY-COUNTRY-SENTINEL", "AUTHORITY-NAME-SENTINEL", "LICENSE-SENTINEL",
}

// kybSentinels are the values of the other CUS-12 fields no formatted
// CreateBusinessParams output may contain.
var kybSentinels = []string{
	"TLEGAL-SENTINEL", "TTRADE-SENTINEL", "TREGISTERED-STREET-SENTINEL", "TREGISTERED-CITY-SENTINEL",
	"TPHYSICAL-STREET-SENTINEL", "TPHYSICAL-CITY-SENTINEL", "SCREENING-SENTINEL", "INDUSTRY-SENTINEL",
	"MIC-SENTINEL", "ISIN-SENTINEL", "TICKER-SENTINEL", "REVENUE-SENTINEL", "BPURPOSE-SENTINEL",
	"BPURPOSE-OTHER-SENTINEL", "RISK-SENTINEL", "RISK-EXPLANATION-SENTINEL", "BFUNDS-SENTINEL",
	"BFUNDS-DESCRIPTION-SENTINEL", "MONEY-SERVICES-SENTINEL",
}

// sentinelRegulatedActivity returns a regulated activity holding
// regulatedActivitySentinels.
func sentinelRegulatedActivity() customers.RegulatedActivity {
	return customers.RegulatedActivity{
		RegulatedActivitiesDescription:    "ACTIVITY-SENTINEL",
		PrimaryRegulatoryAuthorityCountry: "AUTHORITY-COUNTRY-SENTINEL",
		PrimaryRegulatoryAuthorityName:    "AUTHORITY-NAME-SENTINEL",
		LicenseNumber:                     "LICENSE-SENTINEL",
	}
}

func TestRedactBusinessKYBFields(t *testing.T) {
	activity := sentinelRegulatedActivity()
	params := customers.CreateBusinessParams{
		TransliteratedBusinessLegalName: new("TLEGAL-SENTINEL"),
		TransliteratedBusinessTradeName: new("TTRADE-SENTINEL"),
		TransliteratedRegisteredAddress: &shared.Address{
			StreetLine1: "TREGISTERED-STREET-SENTINEL",
			City:        "TREGISTERED-CITY-SENTINEL",
			Country:     "USA",
		},
		TransliteratedPhysicalAddress: &shared.Address{
			StreetLine1: "TPHYSICAL-STREET-SENTINEL",
			City:        "TPHYSICAL-CITY-SENTINEL",
			Country:     "USA",
		},
		ComplianceScreeningExplanation: new("SCREENING-SENTINEL"),
		BusinessIndustry:               []string{"INDUSTRY-SENTINEL"},
		PubliclyTradedListings: []customers.PubliclyTradedListing{
			{MarketIdentifierCode: "MIC-SENTINEL", StockNumber: "ISIN-SENTINEL", Ticker: "TICKER-SENTINEL"},
		},
		EstimatedAnnualRevenueUSD:        new(customers.EstimatedAnnualRevenue("REVENUE-SENTINEL")),
		AccountPurpose:                   new(customers.BusinessAccountPurpose("BPURPOSE-SENTINEL")),
		AccountPurposeOther:              new("BPURPOSE-OTHER-SENTINEL"),
		HighRiskActivities:               []customers.HighRiskActivity{"RISK-SENTINEL"},
		HighRiskActivitiesExplanation:    new("RISK-EXPLANATION-SENTINEL"),
		SourceOfFunds:                    new(customers.BusinessSourceOfFunds("BFUNDS-SENTINEL")),
		SourceOfFundsDescription:         new("BFUNDS-DESCRIPTION-SENTINEL"),
		ConductsMoneyServicesDescription: new("MONEY-SERVICES-SENTINEL"),
		RegulatedActivity:                &activity,
	}
	allSentinels := append(append([]string{}, kybSentinels...), regulatedActivitySentinels...)
	assertNoLeaks(t, map[string]any{
		"value":   params,
		"pointer": &params,
	}, allSentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nestedParams := struct {
		P customers.CreateBusinessParams
	}{P: params}
	assertNestedLeaksOnlySlogJSON(t, nestedParams, allSentinels)

	assertNoLeaks(t, map[string]any{
		"activity value":   activity,
		"activity pointer": &activity,
		"activity zero":    customers.RegulatedActivity{},
	}, regulatedActivitySentinels)

	nested := struct{ A customers.RegulatedActivity }{A: activity}
	assertNestedLeaksOnlySlogJSON(t, nested, regulatedActivitySentinels)

	want := "customers.RegulatedActivity{[REDACTED]}"
	if got := fmt.Sprint(activity); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", activity); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
}
