package customers_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateBusinessKYB(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	params := &customers.CreateBusinessParams{
		BusinessLegalName: new("Sandbox KYB Business LLC"),
		Email:             new(sandboxtest.UniqueEmail(t)),
		BusinessType:      new(customers.BusinessTypeLLC),
		RegisteredAddress: sandboxAddress(),
		Endorsements:      []shared.Endorsement{shared.EndorsementBase},
		AssociatedPersons: []customers.BusinessAssociatedPerson{{
			FirstName:          "Sandbox",
			LastName:           "Owner",
			Email:              sandboxtest.UniqueEmail(t),
			ResidentialAddress: *sandboxAddress(),
			BirthDate:          shared.Date{Time: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
			IdentifyingInformation: []shared.IdentifyingInformation{
				{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "123-45-6789"},
			},
			HasOwnership: true,
		}},
		EstimatedAnnualRevenueUSD:     new(customers.EstimatedAnnualRevenue100000To999999),
		ExpectedMonthlyPaymentsUSD:    new(10000),
		AccountPurpose:                new(customers.BusinessAccountPurposeTreasuryManagement),
		SourceOfFunds:                 new(customers.BusinessSourceOfFundsSalesOfGoodsAndServices),
		HighRiskActivities:            []customers.HighRiskActivity{customers.HighRiskActivityNoneOfTheAbove},
		OperatesInProhibitedCountries: new(false),
		ConductsMoneyServices:         new(false),
		OwnershipThreshold:            new(25),
		PubliclyTradedListings: []customers.PubliclyTradedListing{
			{MarketIdentifierCode: "XNAS", StockNumber: "US0378331005", Ticker: "SBXT"},
		},
		RegulatedActivity: &customers.RegulatedActivity{
			RegulatedActivitiesDescription:    "Money transmission",
			PrimaryRegulatoryAuthorityCountry: "USA",
			PrimaryRegulatoryAuthorityName:    "FinCEN",
			LicenseNumber:                     "SANDBOX-1",
		},
	}
	customer, err := customers.NewService(client).Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created business customer %s status %s", customer.ID, customer.Status)
	if customer.ID == "" {
		t.Error("ID is empty")
	}
}
