package customers_test

import (
	"fmt"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// updateSentinels are the values no formatted update params output may
// contain.
var updateSentinels = []string{
	"FIRST-SENTINEL", "MIDDLE-SENTINEL", "LAST-SENTINEL", "EMAIL-SENTINEL", "PHONE-SENTINEL",
	"STREET-SENTINEL", "CITY-SENTINEL", "NUMBER-SENTINEL", "REFERENCE-SENTINEL",
	"LEGAL-SENTINEL", "TRADE-SENTINEL",
}

// updateSentinelAddress returns an address holding the street and city sentinels.
func updateSentinelAddress() *shared.Address {
	return &shared.Address{StreetLine1: "STREET-SENTINEL", City: "CITY-SENTINEL", Country: "USA"}
}

func TestRedactUpdateParams(t *testing.T) {
	individual := customers.UpdateIndividualParams{
		FirstName:          new("FIRST-SENTINEL"),
		MiddleName:         shared.Some("MIDDLE-SENTINEL"),
		LastName:           new("LAST-SENTINEL"),
		Email:              new("EMAIL-SENTINEL"),
		Phone:              new("PHONE-SENTINEL"),
		ResidentialAddress: updateSentinelAddress(),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "NUMBER-SENTINEL"},
		},
		ClientReferenceID: new("REFERENCE-SENTINEL"),
	}
	business := customers.UpdateBusinessParams{
		BusinessLegalName: new("LEGAL-SENTINEL"),
		BusinessTradeName: new("TRADE-SENTINEL"),
		Email:             new("EMAIL-SENTINEL"),
		Phone:             new("PHONE-SENTINEL"),
		RegisteredAddress: updateSentinelAddress(),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeEIN, IssuingCountry: "USA", Number: "NUMBER-SENTINEL"},
		},
		ClientReferenceID: new("REFERENCE-SENTINEL"),
	}
	assertNoLeaks(t, map[string]any{
		"individual value":   individual,
		"individual pointer": &individual,
		"individual zero":    customers.UpdateIndividualParams{},
		"business value":     business,
		"business pointer":   &business,
		"business zero":      customers.UpdateBusinessParams{},
	}, updateSentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	assertNestedLeaksOnlySlogJSON(t, struct {
		P customers.UpdateIndividualParams
	}{P: individual}, updateSentinels)
	assertNestedLeaksOnlySlogJSON(t, struct {
		P customers.UpdateBusinessParams
	}{P: business}, updateSentinels)

	wants := map[string]any{
		"customers.UpdateIndividualParams{[REDACTED]}": individual,
		"customers.UpdateBusinessParams{[REDACTED]}":   business,
	}
	for want, value := range wants {
		if got := fmt.Sprint(value); got != want {
			t.Errorf("Sprint = %q, want %q", got, want)
		}
		if got := fmt.Sprintf("%#v", value); got != want {
			t.Errorf("%%#v = %q, want %q", got, want)
		}
	}
}
