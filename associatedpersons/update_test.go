package associatedpersons_test

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	updateFixture    = "spec/associatedpersons/update.json"
	updateCustomerID = "cus_u1"
	updatePersonID   = "ap_u1"
	updatePath       = "/customers/" + updateCustomerID + "/associated_persons/" + updatePersonID
	updateByIDPath   = "/associated_persons/" + updatePersonID
	routeUpdate      = "PUT " + updatePath
	routeUpdateByID  = "PUT " + updateByIDPath
	updateFixtureID  = "associated_person_1234567890"
	updateTitleBody  = `{"title":"CFO","has_control":false}`
)

// updateTitleParams returns params that set only Title and HasControl.
func updateTitleParams() *associatedpersons.UpdateParams {
	return &associatedpersons.UpdateParams{Title: new("CFO"), HasControl: new(false)}
}

// assertUpdated fails unless server recorded one keyless PUT to path with
// body updateTitleBody and person is the decoded fixture.
func assertUpdated(t *testing.T, server *fakeserver.Server, path string, person *associatedpersons.AssociatedPerson) {
	t.Helper()
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, path, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, updateTitleBody)
	if person.ID != updateFixtureID {
		t.Errorf("ID = %q, want %q", person.ID, updateFixtureID)
	}
	if !bytes.Equal(person.RawJSON(), fixtureBytes(t, updateFixture)) {
		t.Error("RawJSON() differs from the fixture bytes")
	}
}

func TestUpdate(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdate: {Status: 200, Fixture: updateFixture},
	})

	person, err := service.Update(t.Context(), updateCustomerID, updatePersonID, updateTitleParams())
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertUpdated(t, server, updatePath, person)
}

func TestUpdateByID(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdateByID: {Status: 200, Fixture: updateFixture},
	})

	person, err := service.UpdateByID(t.Context(), updatePersonID, updateTitleParams())
	if err != nil {
		t.Fatalf("UpdateByID: %v", err)
	}
	assertUpdated(t, server, updateByIDPath, person)
}

func TestUpdateEmpty(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdate: {Status: 200, Fixture: updateFixture},
	})

	if _, err := service.Update(t.Context(), updateCustomerID, updatePersonID, &associatedpersons.UpdateParams{}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertJSONBody(t, onlyRequest(t, server).Body, `{}`)
}

func TestUpdateLeavesParamsUnchanged(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdate: {Status: 200, Fixture: updateFixture},
	})
	params := &associatedpersons.UpdateParams{
		FirstName:           new("Ada"),
		Title:               new("CFO"),
		HasOwnership:        new(true),
		OwnershipPercentage: new(30),
		ResidentialAddress:  &shared.Address{StreetLine1: "123 Main St", City: "San Francisco", Country: "USA"},
		Nationalities:       []string{"USA"},
	}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := service.Update(t.Context(), updateCustomerID, updatePersonID, params); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params changed: before %s, after %s", before, after)
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	if !bytes.Equal(recorded[0].Body, recorded[1].Body) {
		t.Errorf("bodies differ: %s and %s", recorded[0].Body, recorded[1].Body)
	}
}

// updateRefusal is one row of TestValidateUpdate: the ids and params sent,
// the field and message the refusal must name, and whether the row applies
// to Update only because it refuses the customer id.
type updateRefusal struct {
	customerID string
	personID   string
	params     *associatedpersons.UpdateParams
	field      string
	message    string
	scopedOnly bool
}

// updateRefusals returns the rows of TestValidateUpdate by name.
func updateRefusals() map[string]updateRefusal {
	return map[string]updateRefusal{
		"nil params":       {params: nil, field: "params", message: messageRequired},
		"blank first name": {params: &associatedpersons.UpdateParams{FirstName: new(" ")}, field: "first_name", message: messageRequired},
		"empty email":      {params: &associatedpersons.UpdateParams{Email: new("")}, field: "email", message: messageRequired},
		"address country us": {
			params: &associatedpersons.UpdateParams{
				ResidentialAddress: &shared.Address{StreetLine1: "123 Main St", City: "San Francisco", Country: "us"},
			},
			field: "residential_address.country", message: messageCountryCode,
		},
		"nationalities de": {
			params: &associatedpersons.UpdateParams{Nationalities: []string{"de"}},
			field:  "nationalities[0]", message: messageCountryCode,
		},
		"ownership percentage -1": {
			params: &associatedpersons.UpdateParams{OwnershipPercentage: new(-1)},
			field:  "ownership_percentage", message: "must be 0 to 100",
		},
		"empty identifying information": {
			params: &associatedpersons.UpdateParams{IdentifyingInformation: []shared.IdentifyingInformation{{}}},
			field:  "identifying_information[0].type", message: messageRequired,
		},
		"document without purposes": {
			params: &associatedpersons.UpdateParams{Documents: []shared.Document{{File: "data:application/pdf;base64,AAAA"}}},
			field:  "documents[0].purposes", message: "must list at least one purpose",
		},
		"customer id a/b": {
			customerID: "a/b", params: &associatedpersons.UpdateParams{},
			field: "customer_id", message: "must not contain /", scopedOnly: true,
		},
		"person id a/b": {
			personID: "a/b", params: &associatedpersons.UpdateParams{},
			field: "associated_person_id", message: "must not contain /",
		},
	}
}

func TestValidateUpdate(t *testing.T) {
	rows := updateRefusals()
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		row := rows[name]
		customerID := cmp.Or(row.customerID, updateCustomerID)
		personID := cmp.Or(row.personID, updatePersonID)
		calls := map[string]func(*associatedpersons.Service) (*associatedpersons.AssociatedPerson, error){
			"Update": func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.Update(t.Context(), customerID, personID, row.params)
			},
		}
		if !row.scopedOnly {
			calls["UpdateByID"] = func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.UpdateByID(t.Context(), personID, row.params)
			}
		}
		for _, method := range slices.Sorted(maps.Keys(calls)) {
			t.Run(name+"/"+method, func(t *testing.T) {
				service, server := newService(t, map[string]fakeserver.Route{})

				person, err := calls[method](service)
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
}

func TestRedactUpdateParams(t *testing.T) {
	params := associatedpersons.UpdateParams{
		FirstName:                new("FIRST-SENTINEL"),
		MiddleName:               new("MIDDLE-SENTINEL"),
		LastName:                 new("LAST-SENTINEL"),
		TransliteratedFirstName:  new("TFIRST-SENTINEL"),
		TransliteratedMiddleName: new("TMIDDLE-SENTINEL"),
		TransliteratedLastName:   new("TLAST-SENTINEL"),
		Email:                    new("EMAIL-SENTINEL"),
		Phone:                    new("PHONE-SENTINEL"),
		Title:                    new("TITLE-SENTINEL"),
		ResidentialAddress:       &shared.Address{StreetLine1: "STREET-SENTINEL", City: "CITY-SENTINEL", Country: "USA"},
		TransliteratedResidentialAddress: &shared.Address{
			StreetLine1: "TSTREET-SENTINEL", City: "TCITY-SENTINEL", Country: "USA",
		},
		PlaceOfBirth: &shared.PlaceOfBirth{Country: "USA", City: "BIRTHCITY-SENTINEL"},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "IDNUMBER-SENTINEL"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: "FILE-SENTINEL"},
		},
	}
	values := map[string]any{"value": params, "pointer": &params, "zero": associatedpersons.UpdateParams{}}
	nested := struct {
		P associatedpersons.UpdateParams
	}{P: params}
	assertNoLeaks(t, values, nested, paramsSentinels...)

	want := "associatedpersons.UpdateParams{[REDACTED]}"
	if got := fmt.Sprint(params); got != want {
		t.Errorf("fmt.Sprint = %q, want %q", got, want)
	}
	if got := params.LogValue().String(); got != "[REDACTED]" {
		t.Errorf("LogValue() = %q, want %q", got, "[REDACTED]")
	}
}
