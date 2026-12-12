package associatedpersons_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	createFixture               = "sandbox/associatedpersons/create.json"
	createNoAttestationsFixture = "sandbox/associatedpersons/create_no_attestations.json"
	createCustomerID            = "cus_b1"
	createPath                  = "/customers/" + createCustomerID + "/associated_persons"
	routeCreate                 = "POST " + createPath
)

// fixtureCreatedAt is the created_at of createFixture.
var fixtureCreatedAt = time.Date(2026, 10, 30, 15, 58, 54, 252_000_000, time.UTC)

// validParams returns params holding every required field, with all three
// flags false.
func validParams() *associatedpersons.CreateParams {
	return &associatedpersons.CreateParams{
		FirstName: "Ada",
		LastName:  "Owner",
		Email:     "ada@example.com",
		ResidentialAddress: shared.Address{
			StreetLine1: "123 Main St",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		BirthDate: shared.Date{Time: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "123-45-6789"},
		},
	}
}

func TestCreatePerson(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 201, Fixture: createFixture},
	})
	params := validParams()
	params.HasOwnership = true
	params.OwnershipPercentage = new(50)
	params.Title = "Director"

	person, err := service.Create(t.Context(), createCustomerID, params, "key-create")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, createPath, "")
	assertIdempotencyKey(t, got, "key-create")
	assertJSONBody(t, got.Body, `{
		"first_name": "Ada",
		"last_name": "Owner",
		"email": "ada@example.com",
		"residential_address": {
			"street_line_1": "123 Main St",
			"city": "San Francisco",
			"subdivision": "CA",
			"postal_code": "94105",
			"country": "USA"
		},
		"birth_date": "1980-01-01",
		"has_ownership": true,
		"has_control": false,
		"is_signer": false,
		"title": "Director",
		"ownership_percentage": 50,
		"identifying_information": [
			{"type": "ssn", "issuing_country": "USA", "number": "123-45-6789"}
		]
	}`)

	if person.ID != "bridge_id_X3" {
		t.Errorf("ID = %q, want %q", person.ID, "bridge_id_X3")
	}
	flags := map[string]*bool{"HasOwnership": person.HasOwnership, "HasControl": person.HasControl, "IsSigner": person.IsSigner}
	for name, flag := range flags {
		if flag == nil || !*flag {
			t.Errorf("%s = %v, want non-nil true", name, flag)
		}
	}
	if !person.CreatedAt.Equal(fixtureCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", person.CreatedAt, fixtureCreatedAt)
	}
	if want := fixtureBytes(t, createFixture); string(person.RawJSON()) != string(want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", person.RawJSON(), want)
	}
}

func TestCreatePersonSendsFalseFlags(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 201, Fixture: createFixture},
	})

	if _, err := service.Create(t.Context(), createCustomerID, validParams(), "key-false"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(onlyRequest(t, server).Body, &body); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	for _, key := range []string{"has_control", "has_ownership", "is_signer"} {
		value, present := body[key]
		if !present {
			t.Errorf("body has no %q, want false", key)
			continue
		}
		if value != false {
			t.Errorf("body[%q] = %v, want false", key, value)
		}
	}
}

func TestCreatePersonNullFlags(t *testing.T) {
	service, _ := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 201, Fixture: createNoAttestationsFixture},
	})
	params := validParams()
	params.HasOwnership = true

	person, err := service.Create(t.Context(), createCustomerID, params, "key-null")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if person.HasOwnership == nil || !*person.HasOwnership {
		t.Errorf("HasOwnership = %v, want non-nil true", person.HasOwnership)
	}
	if person.HasControl != nil {
		t.Errorf("HasControl = %v, want nil", *person.HasControl)
	}
	if person.IsSigner != nil {
		t.Errorf("IsSigner = %v, want nil", *person.IsSigner)
	}
}

func TestPersonTimestamps(t *testing.T) {
	bodies := map[string]struct {
		body []byte
		want time.Time
	}{
		"rfc3339 fixture": {fixtureBytes(t, createFixture), fixtureCreatedAt},
		"integer ms":      {[]byte(`{"id":"x","created_at":1761839934252}`), time.UnixMilli(1761839934252)},
	}
	for _, name := range slices.Sorted(maps.Keys(bodies)) {
		body := bodies[name]
		t.Run(name, func(t *testing.T) {
			var person associatedpersons.AssociatedPerson
			if err := json.Unmarshal(body.body, &person); err != nil {
				t.Fatalf("Unmarshal error = %v, want nil", err)
			}
			if !person.CreatedAt.Equal(body.want) {
				t.Errorf("CreatedAt = %v, want %v", person.CreatedAt, body.want)
			}
		})
	}
}

func TestCreatePersonLeavesParamsUnchanged(t *testing.T) {
	service, _ := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 201, Fixture: createFixture},
	})
	params := validParams()
	params.IsDirector = new(true)
	params.Nationalities = []string{"USA"}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Marshal before: %v", err)
	}

	if _, err := service.Create(t.Context(), createCustomerID, params, "key-unchanged"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("Marshal after: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("params after Create = %s, want unchanged %s", after, before)
	}
}
