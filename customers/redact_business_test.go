package customers_test

import (
	"fmt"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// businessSentinels are the values no formatted CreateBusinessParams output
// may contain.
var businessSentinels = []string{
	"LEGAL-SENTINEL", "TRADE-SENTINEL", "DESCRIPTION-SENTINEL", "EMAIL-SENTINEL", "PHONE-SENTINEL",
	"WEBSITE-SENTINEL", "OTHER-WEBSITE-SENTINEL", "REGISTERED-STREET-SENTINEL", "REGISTERED-CITY-SENTINEL",
	"PHYSICAL-STREET-SENTINEL", "PHYSICAL-CITY-SENTINEL", "AGREEMENT-SENTINEL", "NUMBER-SENTINEL",
	"FILE-SENTINEL", "REFERENCE-SENTINEL",
}

// personSentinels are the values no formatted BusinessAssociatedPerson
// output may contain.
var personSentinels = []string{
	"PERSON-FIRST-SENTINEL", "PERSON-LAST-SENTINEL", "PERSON-EMAIL-SENTINEL", "PERSON-PHONE-SENTINEL",
	"PERSON-STREET-SENTINEL", "PERSON-CITY-SENTINEL", "PERSON-NUMBER-SENTINEL", "PERSON-TITLE-SENTINEL",
}

// sentinelPerson returns an associated person holding personSentinels.
func sentinelPerson() customers.BusinessAssociatedPerson {
	return customers.BusinessAssociatedPerson{
		FirstName: "PERSON-FIRST-SENTINEL",
		LastName:  "PERSON-LAST-SENTINEL",
		Email:     "PERSON-EMAIL-SENTINEL",
		Phone:     "PERSON-PHONE-SENTINEL",
		ResidentialAddress: shared.Address{
			StreetLine1: "PERSON-STREET-SENTINEL",
			City:        "PERSON-CITY-SENTINEL",
			Country:     "USA",
		},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "PERSON-NUMBER-SENTINEL"},
		},
		HasOwnership: true,
		Title:        "PERSON-TITLE-SENTINEL",
	}
}

func TestRedactCreateBusinessParams(t *testing.T) {
	person := sentinelPerson()
	params := customers.CreateBusinessParams{
		BusinessLegalName:   new("LEGAL-SENTINEL"),
		BusinessTradeName:   new("TRADE-SENTINEL"),
		BusinessDescription: new("DESCRIPTION-SENTINEL"),
		Email:               new("EMAIL-SENTINEL"),
		Phone:               new("PHONE-SENTINEL"),
		PrimaryWebsite:      new("WEBSITE-SENTINEL"),
		OtherWebsites:       []string{"OTHER-WEBSITE-SENTINEL"},
		RegisteredAddress: &shared.Address{
			StreetLine1: "REGISTERED-STREET-SENTINEL",
			City:        "REGISTERED-CITY-SENTINEL",
			Country:     "USA",
		},
		PhysicalAddress: &shared.Address{
			StreetLine1: "PHYSICAL-STREET-SENTINEL",
			City:        "PHYSICAL-CITY-SENTINEL",
			Country:     "USA",
		},
		SignedAgreementID: new("AGREEMENT-SENTINEL"),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeEIN, IssuingCountry: "USA", Number: "NUMBER-SENTINEL"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeBusinessFormation}, File: "FILE-SENTINEL"},
		},
		AssociatedPersons: []customers.BusinessAssociatedPerson{person},
		ClientReferenceID: new("REFERENCE-SENTINEL"),
	}
	allSentinels := append(append([]string{}, businessSentinels...), personSentinels...)
	assertNoLeaks(t, map[string]any{
		"value":   params,
		"pointer": &params,
		"zero":    customers.CreateBusinessParams{},
	}, allSentinels)
	assertNoLeaks(t, map[string]any{
		"person value":   person,
		"person pointer": &person,
	}, personSentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nestedParams := struct {
		P customers.CreateBusinessParams
	}{P: params}
	assertNestedLeaksOnlySlogJSON(t, nestedParams, allSentinels)
	nestedPerson := struct {
		P customers.BusinessAssociatedPerson
	}{P: person}
	assertNestedLeaksOnlySlogJSON(t, nestedPerson, personSentinels)

	wants := map[string]any{
		"customers.CreateBusinessParams{[REDACTED]}":     params,
		"customers.BusinessAssociatedPerson{[REDACTED]}": person,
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
