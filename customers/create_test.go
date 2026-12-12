package customers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	createFixture = "spec/customers/create_individual.json"
	routeCreate   = "POST /customers"
	createKey     = shared.IdempotencyKey("key-create")
)

// fullIndividualParams returns params with all 13 fields set.
func fullIndividualParams() *customers.CreateIndividualParams {
	return &customers.CreateIndividualParams{
		FirstName:  new("Ada"),
		MiddleName: shared.Some("B"),
		LastName:   new("Lovelace"),
		Email:      new("ada@example.com"),
		Phone:      new("+12223334444"),
		ResidentialAddress: &shared.Address{
			StreetLine1: "1 Test Street",
			City:        "Testville",
			Subdivision: "NY",
			PostalCode:  "10001",
			Country:     "USA",
		},
		BirthDate:                 shared.Date{Time: time.Date(1990, time.January, 2, 0, 0, 0, 0, time.UTC)},
		SignedAgreementID:         new("agreement-1"),
		Endorsements:              []shared.Endorsement{shared.EndorsementBase, shared.EndorsementSEPA},
		HasAcceptedTermsOfService: new(true),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypePassport, IssuingCountry: "USA", Number: "N1"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: "data:application/pdf;base64,AAA"},
		},
		ClientReferenceID: new("ref-1"),
	}
}

// fullIndividualBody is the wire body of fullIndividualParams.
const fullIndividualBody = `{
	"type": "individual",
	"first_name": "Ada",
	"middle_name": "B",
	"last_name": "Lovelace",
	"email": "ada@example.com",
	"phone": "+12223334444",
	"residential_address": {
		"street_line_1": "1 Test Street",
		"city": "Testville",
		"subdivision": "NY",
		"postal_code": "10001",
		"country": "USA"
	},
	"birth_date": "1990-01-02",
	"signed_agreement_id": "agreement-1",
	"endorsements": ["base", "sepa"],
	"has_accepted_terms_of_service": true,
	"identifying_information": [{"type": "passport", "issuing_country": "USA", "number": "N1"}],
	"documents": [{"purposes": ["proof_of_address"], "file": "data:application/pdf;base64,AAA"}],
	"client_reference_id": "ref-1"
}`

// createRoutes serves the create fixture on POST /customers.
func createRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: createFixture}}
}

func TestCreateIndividual(t *testing.T) {
	service, server := newService(t, createRoutes())

	customer, err := service.Create(t.Context(), fullIndividualParams(), createKey)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers", "")
	assertIdempotencyKey(t, got, createKey)
	assertJSONBody(t, got.Body, fullIndividualBody)

	if customer.ID != "00000000-0000-0000-0000-000000000000" {
		t.Errorf("ID = %q", customer.ID)
	}
	if customer.Type != customers.TypeIndividual {
		t.Errorf("Type = %q, want %q", customer.Type, customers.TypeIndividual)
	}
	if customer.Status != customers.StatusActive {
		t.Errorf("Status = %q, want %q", customer.Status, customers.StatusActive)
	}
	if customer.FirstName != "John" || customer.LastName != "Doe" || customer.Email != "johndoe@example.com" {
		t.Errorf("names and email = %q %q %q, want the fixture's", customer.FirstName, customer.LastName, customer.Email)
	}
	if !customer.HasAcceptedTermsOfService {
		t.Error("HasAcceptedTermsOfService = false, want true")
	}
	if customer.ClientReferenceID != "your_internal_id_123" {
		t.Errorf("ClientReferenceID = %q", customer.ClientReferenceID)
	}
	wantEndorsements := []customers.Endorsement{
		{Name: shared.EndorsementBase, Status: customers.EndorsementStatusApproved},
		{Name: shared.EndorsementSEPA, Status: customers.EndorsementStatusApproved},
	}
	if len(customer.Endorsements) != len(wantEndorsements) {
		t.Fatalf("Endorsements = %d items, want %d", len(customer.Endorsements), len(wantEndorsements))
	}
	for index, want := range wantEndorsements {
		if got := customer.Endorsements[index]; got.Name != want.Name || got.Status != want.Status {
			t.Errorf("Endorsements[%d] = %s:%s, want %s:%s", index, got.Name, got.Status, want.Name, want.Status)
		}
	}
	if want := time.Date(2025, time.November, 19, 21, 14, 58, 328000000, time.UTC); !customer.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %v, want %v", customer.CreatedAt.Time, want)
	}
	if want := time.Date(2025, time.November, 19, 21, 16, 2, 894000000, time.UTC); !customer.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", customer.UpdatedAt.Time, want)
	}
	if want := fixtureBytes(t, createFixture); !bytes.Equal(customer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", customer.RawJSON(), want)
	}
}

func TestCreateIndividualSendsOnlySetFields(t *testing.T) {
	cases := []struct {
		name   string
		params *customers.CreateIndividualParams
		want   string
	}{
		{
			name:   "email only",
			params: &customers.CreateIndividualParams{Email: new("ada@example.com")},
			want:   `{"type":"individual","email":"ada@example.com"}`,
		},
		{
			name:   "middle name null",
			params: &customers.CreateIndividualParams{Email: new("ada@example.com"), MiddleName: shared.Null[string]()},
			want:   `{"type":"individual","email":"ada@example.com","middle_name":null}`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createRoutes())

			if _, err := service.Create(t.Context(), testCase.params, createKey); err != nil {
				t.Fatalf("Create: %v", err)
			}
			assertJSONBody(t, onlyRequest(t, server).Body, testCase.want)
		})
	}
}

func TestCreateIndividualLeavesParamsUnchanged(t *testing.T) {
	service, _ := newService(t, createRoutes())
	params := fullIndividualParams()
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal before: %v", err)
	}

	if _, err := service.Create(t.Context(), params, createKey); err != nil {
		t.Fatalf("Create: %v", err)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal after: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params changed: before %s, after %s", before, after)
	}
}

func TestCustomerEnumsIsKnown(t *testing.T) {
	statuses := []customers.Status{
		customers.StatusActive, customers.StatusAwaitingQuestionnaire, customers.StatusAwaitingUBO,
		customers.StatusDepositsRestricted, customers.StatusIncomplete, customers.StatusNotStarted,
		customers.StatusOffboarded, customers.StatusPaused, customers.StatusRejected, customers.StatusUnderReview,
	}
	wantStatuses := []string{
		"active", "awaiting_questionnaire", "awaiting_ubo", "deposits_restricted", "incomplete",
		"not_started", "offboarded", "paused", "rejected", "under_review",
	}
	if len(statuses) != len(wantStatuses) {
		t.Fatalf("%d statuses, want %d", len(statuses), len(wantStatuses))
	}
	for index, status := range statuses {
		if string(status) != wantStatuses[index] || !status.IsKnown() {
			t.Errorf("Status %q (IsKnown %v), want %q and known", status, status.IsKnown(), wantStatuses[index])
		}
	}
	for _, value := range []string{"individual", "business"} {
		if !customers.Type(value).IsKnown() {
			t.Errorf("Type(%q).IsKnown() = false, want true", value)
		}
	}
	for _, value := range []string{"incomplete", "approved", "revoked"} {
		if !customers.EndorsementStatus(value).IsKnown() {
			t.Errorf("EndorsementStatus(%q).IsKnown() = false, want true", value)
		}
	}
	for _, value := range []string{"", "ACTIVE", "zzz"} {
		if customers.Status(value).IsKnown() || customers.Type(value).IsKnown() || customers.EndorsementStatus(value).IsKnown() {
			t.Errorf("IsKnown(%q) = true for some enum, want false for all", value)
		}
	}
}
