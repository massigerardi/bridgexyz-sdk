package associatedpersons_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Messages the SDK writes for a refused value. None quotes the value.
const (
	messageRequired    = "is required"
	messageCountryCode = "must be an ISO 3166-1 alpha-3 code"
)

// refusal is one row of TestValidatePerson: the customer id and params sent,
// and the field and message the refusal must name.
type refusal struct {
	customerID string
	params     *associatedpersons.CreateParams
	field      string
	message    string
}

// changed returns valid params with change applied.
func changed(change func(*associatedpersons.CreateParams)) *associatedpersons.CreateParams {
	params := validParams()
	change(params)
	return params
}

func TestValidatePerson(t *testing.T) {
	rows := map[string]refusal{
		"nil params": {params: nil, field: "params", message: messageRequired},
		"blank first name": {
			params: changed(func(p *associatedpersons.CreateParams) { p.FirstName = " " }),
			field:  "first_name", message: messageRequired,
		},
		"blank last name": {
			params: changed(func(p *associatedpersons.CreateParams) { p.LastName = "" }),
			field:  "last_name", message: messageRequired,
		},
		"blank email": {
			params: changed(func(p *associatedpersons.CreateParams) { p.Email = "" }),
			field:  "email", message: messageRequired,
		},
		"zero birth date": {
			params: changed(func(p *associatedpersons.CreateParams) { p.BirthDate = shared.Date{} }),
			field:  "birth_date", message: messageRequired,
		},
		"no identifying information": {
			params: changed(func(p *associatedpersons.CreateParams) { p.IdentifyingInformation = nil }),
			field:  "identifying_information", message: "must list at least one item",
		},
		"identifying information without issuing country": {
			params: changed(func(p *associatedpersons.CreateParams) {
				p.IdentifyingInformation = []shared.IdentifyingInformation{{Type: shared.IdentificationTypeSSN}}
			}),
			field: "identifying_information[0].issuing_country", message: messageRequired,
		},
		"address country us": {
			params: changed(func(p *associatedpersons.CreateParams) { p.ResidentialAddress.Country = "us" }),
			field:  "residential_address.country", message: messageCountryCode,
		},
		"address street line abc": {
			params: changed(func(p *associatedpersons.CreateParams) { p.ResidentialAddress.StreetLine1 = "abc" }),
			field:  "residential_address.street_line_1", message: "must be at least 4 characters",
		},
		"address blank city": {
			params: changed(func(p *associatedpersons.CreateParams) { p.ResidentialAddress.City = "" }),
			field:  "residential_address.city", message: messageRequired,
		},
		"nationalities De": {
			params: changed(func(p *associatedpersons.CreateParams) { p.Nationalities = []string{"De"} }),
			field:  "nationalities[0]", message: messageCountryCode,
		},
		"nationality de": {
			params: changed(func(p *associatedpersons.CreateParams) { p.Nationality = "de" }),
			field:  "nationality", message: messageCountryCode,
		},
		"place of birth country x": {
			params: changed(func(p *associatedpersons.CreateParams) { p.PlaceOfBirth = &shared.PlaceOfBirth{Country: "x"} }),
			field:  "place_of_birth.country", message: messageCountryCode,
		},
		"ownership percentage 101": {
			params: changed(func(p *associatedpersons.CreateParams) { p.OwnershipPercentage = new(101) }),
			field:  "ownership_percentage", message: "must be 0 to 100",
		},
		"document without purposes": {
			params: changed(func(p *associatedpersons.CreateParams) {
				p.Documents = []shared.Document{{File: "data:application/pdf;base64,AAAA"}}
			}),
			field: "documents[0].purposes", message: "must list at least one purpose",
		},
		"customer id a/b": {customerID: "a/b", params: validParams(), field: "customer_id", message: "must not contain /"},
	}
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		row := rows[name]
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			customerID := row.customerID
			if customerID == "" {
				customerID = createCustomerID
			}

			person, err := service.Create(t.Context(), customerID, row.params, "key-refused")
			if person != nil {
				t.Errorf("person = %v, want nil", person)
			}
			assertValidation(t, err, row.field)
			assertNoRequests(t, server)
			// The exact text proves the refusal never echoes the value.
			if want := "bridge: invalid " + row.field + ": " + row.message; err.Error() != want {
				t.Errorf("Error() = %q, want %q", err.Error(), want)
			}
		})
	}
}
