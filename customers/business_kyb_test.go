package customers_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// kybBusinessParams returns params with only the 30 fields CUS-12 added set.
func kybBusinessParams() *customers.CreateBusinessParams {
	return &customers.CreateBusinessParams{
		TransliteratedBusinessLegalName: new("Acme Inc."),
		TransliteratedBusinessTradeName: new("Acme"),
		TransliteratedRegisteredAddress: &shared.Address{
			StreetLine1: "1 Registered Way",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		TransliteratedPhysicalAddress: &shared.Address{
			StreetLine1: "3 Physical Street",
			City:        "Oakland",
			Subdivision: "CA",
			PostalCode:  "94607",
			Country:     "USA",
		},
		HasForeignTaxRegistration:      new(true),
		IsDAO:                          new(false),
		ComplianceScreeningExplanation: new("AML program"),
		BusinessIndustry:               []string{"541511"},
		PubliclyTradedListings: []customers.PubliclyTradedListing{
			{MarketIdentifierCode: "XNAS", StockNumber: "US0000000000", Ticker: "ACME"},
		},
		OwnershipThreshold:                    new(25),
		HasMaterialIntermediaryOwnership:      new(false),
		EstimatedAnnualRevenueUSD:             new(customers.EstimatedAnnualRevenue100000To999999),
		ExpectedMonthlyPaymentsUSD:            new(10000),
		ExpectedMonthlySwiftTransactionVolume: new(0),
		OperatesInProhibitedCountries:         new(false),
		AccountPurpose:                        new(customers.BusinessAccountPurposeTreasuryManagement),
		AccountPurposeOther:                   new("Cash pooling"),
		HighRiskActivities:                    []customers.HighRiskActivity{customers.HighRiskActivityNoneOfTheAbove},
		HighRiskActivitiesExplanation:         new("None"),
		SourceOfFunds:                         new(customers.BusinessSourceOfFundsSalesOfGoodsAndServices),
		SourceOfFundsDescription:              new("Product sales"),
		ConductsMoneyServices:                 new(false),
		ConductsMoneyServicesUsingBridge:      new(false),
		ConductsMoneyServicesDescription:      new("None offered"),
		RegulatedActivity: &customers.RegulatedActivity{
			RegulatedActivitiesDescription:    "Payments",
			PrimaryRegulatoryAuthorityCountry: "USA",
			PrimaryRegulatoryAuthorityName:    "FinCEN",
			LicenseNumber:                     "L-1",
		},
		ActingAsIntermediary:             new(false),
		VerifiedBusinessFormationAt:      shared.Timestamp{Time: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)},
		VerifiedBusinessRegistryAt:       shared.Timestamp{Time: time.Date(2026, time.January, 3, 4, 5, 6, 0, time.UTC)},
		VerifiedEvidenceOfGoodStandingAt: shared.Timestamp{Time: time.Date(2026, time.January, 4, 5, 6, 7, 0, time.UTC)},
		VerifiedOwnershipAt:              shared.Timestamp{Time: time.Date(2026, time.January, 5, 6, 7, 8, 0, time.UTC)},
	}
}

// kybBusinessBody is the wire body of kybBusinessParams.
const kybBusinessBody = `{
	"type": "business",
	"transliterated_business_legal_name": "Acme Inc.",
	"transliterated_business_trade_name": "Acme",
	"transliterated_registered_address": {
		"street_line_1": "1 Registered Way",
		"city": "San Francisco",
		"subdivision": "CA",
		"postal_code": "94105",
		"country": "USA"
	},
	"transliterated_physical_address": {
		"street_line_1": "3 Physical Street",
		"city": "Oakland",
		"subdivision": "CA",
		"postal_code": "94607",
		"country": "USA"
	},
	"has_foreign_tax_registration": true,
	"is_dao": false,
	"compliance_screening_explanation": "AML program",
	"business_industry": ["541511"],
	"publicly_traded_listings": [{"market_identifier_code": "XNAS", "stock_number": "US0000000000", "ticker": "ACME"}],
	"ownership_threshold": 25,
	"has_material_intermediary_ownership": false,
	"estimated_annual_revenue_usd": "100000_999999",
	"expected_monthly_payments_usd": 10000,
	"expected_monthly_swift_transaction_volume": 0,
	"operates_in_prohibited_countries": false,
	"account_purpose": "treasury_management",
	"account_purpose_other": "Cash pooling",
	"high_risk_activities": ["none_of_the_above"],
	"high_risk_activities_explanation": "None",
	"source_of_funds": "sales_of_goods_and_services",
	"source_of_funds_description": "Product sales",
	"conducts_money_services": false,
	"conducts_money_services_using_bridge": false,
	"conducts_money_services_description": "None offered",
	"regulated_activity": {
		"regulated_activities_description": "Payments",
		"primary_regulatory_authority_country": "USA",
		"primary_regulatory_authority_name": "FinCEN",
		"license_number": "L-1"
	},
	"acting_as_intermediary": false,
	"verified_business_formation_at": "2026-01-02T03:04:05Z",
	"verified_business_registry_at": "2026-01-03T04:05:06Z",
	"verified_evidence_of_good_standing_at": "2026-01-04T05:06:07Z",
	"verified_ownership_at": "2026-01-05T06:07:08Z"
}`

func TestCreateBusinessKYB(t *testing.T) {
	service, server := newService(t, createBusinessRoutes())

	if _, err := service.Create(t.Context(), kybBusinessParams(), createKey); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers", "")
	assertIdempotencyKey(t, got, createKey)
	assertJSONBody(t, got.Body, kybBusinessBody)
}

func TestBusinessKYBEnumsSpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	type enumSchema struct {
		Enum  []string `json:"enum"`
		Items struct {
			Enum []string `json:"enum"`
		} `json:"items"`
	}
	var spec struct {
		Components struct {
			Schemas struct {
				UpdateBusinessCustomerPayload struct {
					Properties map[string]enumSchema `json:"properties"`
				} `json:"UpdateBusinessCustomerPayload"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	properties := spec.Components.Schemas.UpdateBusinessCustomerPayload.Properties
	cases := map[string]struct {
		count   int
		values  func(enumSchema) []string
		isKnown func(string) bool
	}{
		"account_purpose": {13, func(schema enumSchema) []string { return schema.Enum },
			func(value string) bool { return customers.BusinessAccountPurpose(value).IsKnown() }},
		"estimated_annual_revenue_usd": {6, func(schema enumSchema) []string { return schema.Enum },
			func(value string) bool { return customers.EstimatedAnnualRevenue(value).IsKnown() }},
		"high_risk_activities": {15, func(schema enumSchema) []string { return schema.Items.Enum },
			func(value string) bool { return customers.HighRiskActivity(value).IsKnown() }},
		"source_of_funds": {11, func(schema enumSchema) []string { return schema.Enum },
			func(value string) bool { return customers.BusinessSourceOfFunds(value).IsKnown() }},
	}
	for _, property := range slices.Sorted(maps.Keys(cases)) {
		testCase := cases[property]
		t.Run(property, func(t *testing.T) {
			schema, ok := properties[property]
			values := testCase.values(schema)
			if !ok || len(values) == 0 {
				t.Fatalf("property %s or its enum not found in the spec", property)
			}
			if len(values) != testCase.count {
				t.Errorf("spec has %d values, want %d", len(values), testCase.count)
			}
			for _, value := range values {
				if !testCase.isKnown(value) {
					t.Errorf("IsKnown(%q) = false, want true", value)
				}
			}
			if testCase.isKnown("not_a_value") {
				t.Error(`IsKnown("not_a_value") = true, want false`)
			}
		})
	}
}
