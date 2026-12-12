package customers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

const (
	getAfterApprovalFixture = "sandbox/customers/get_after_approval.json"
	getNotStartedFixture    = "sandbox/customers/get_not_started.json"
	getRejectedFixture      = "spec/customers/get_rejected.json"
)

// getCustomer serves fixture on GET /customers/customerID, calls Get and
// fails unless exactly one GET with an empty query, no Idempotency-Key and
// no body was sent.
func getCustomer(t *testing.T, customerID, fixture string) *customers.Customer {
	t.Helper()
	service, server := newService(t, map[string]fakeserver.Route{
		"GET /customers/" + customerID: {Status: 200, Fixture: fixture},
	})
	customer, err := service.Get(t.Context(), customerID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/"+customerID, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	return customer
}

func TestGet(t *testing.T) {
	customer := getCustomer(t, "cus_get1", getAfterApprovalFixture)

	if customer.Status != customers.StatusActive {
		t.Errorf("Status = %q, want %q", customer.Status, customers.StatusActive)
	}
	if len(customer.Endorsements) == 0 || customer.Endorsements[0].Requirements == nil {
		t.Fatalf("Endorsements = %v, want a first endorsement with Requirements", customer.Endorsements)
	}
	requirements := customer.Endorsements[0].Requirements
	var stringLeaves, objectLeaves int
	for _, leaf := range requirements.Complete {
		switch {
		case bytes.HasPrefix(leaf, []byte(`"`)):
			stringLeaves++
		case bytes.HasPrefix(leaf, []byte(`{`)):
			objectLeaves++
		}
	}
	if stringLeaves == 0 || objectLeaves == 0 {
		t.Errorf("Complete has %d string and %d object leaves, want at least one of each", stringLeaves, objectLeaves)
	}
	if string(requirements.Missing) != "null" {
		t.Errorf("Missing = %q, want the bytes null", requirements.Missing)
	}
	if want := fixtureBytes(t, getAfterApprovalFixture); !bytes.Equal(customer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", customer.RawJSON(), want)
	}
}

func TestGetEndorsementLegacyAndFutureRequirements(t *testing.T) {
	customer := getCustomer(t, "cus_get2", getNotStartedFixture)

	found := false
	for _, endorsement := range customer.Endorsements {
		if endorsement.Status != customers.EndorsementStatusIncomplete || len(endorsement.AdditionalRequirements) == 0 {
			continue
		}
		if endorsement.Requirements == nil || !bytes.HasPrefix(endorsement.Requirements.Missing, []byte(`{`)) {
			t.Errorf("endorsement %s: Requirements = %v, want Missing starting with {", endorsement.Name, endorsement.Requirements)
		}
		found = true
	}
	if !found {
		t.Error("no incomplete endorsement with AdditionalRequirements")
	}

	var endorsement customers.Endorsement
	body := `{"name":"sepa","status":"incomplete","future_requirements":[{"effective_date":"2027-01-01","verification_stage":"kyc","pending":[],"missing":null,"issues":[]}]}`
	if err := json.Unmarshal([]byte(body), &endorsement); err != nil {
		t.Fatalf("Unmarshal error = %v, want nil", err)
	}
	if len(endorsement.FutureRequirements) != 1 || !bytes.HasPrefix(endorsement.FutureRequirements[0], []byte(`{`)) {
		t.Errorf("FutureRequirements = %q, want one item starting with {", endorsement.FutureRequirements)
	}
}

func TestGetRefusals(t *testing.T) {
	for _, customerID := range []string{"", "..", "a/b"} {
		t.Run("id "+customerID, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			customer, err := service.Get(t.Context(), customerID)
			if customer != nil {
				t.Errorf("customer = %v, want nil", customer)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}

func TestGetObservedFields(t *testing.T) {
	customer := getCustomer(t, "cus_get1", getAfterApprovalFixture)

	if customer.PersonaInquiryType == "" {
		t.Error("PersonaInquiryType is empty, want the fixture's value")
	}
	if len(customer.AssociatedPersons) != 2 {
		t.Fatalf("len(AssociatedPersons) = %d, want 2", len(customer.AssociatedPersons))
	}
	for index, person := range customer.AssociatedPersons {
		if person.ID == "" || person.Email == "" {
			t.Errorf("AssociatedPersons[%d] = %v, want an id and an email", index, person)
		}
	}
	if customer.Capabilities == nil {
		t.Fatal("Capabilities = nil, want the fixture's capabilities")
	}
	capabilities := customer.Capabilities
	for name, state := range map[string]customers.CapabilityState{
		"PayinCrypto": capabilities.PayinCrypto, "PayoutCrypto": capabilities.PayoutCrypto,
		"PayinFiat": capabilities.PayinFiat, "PayoutFiat": capabilities.PayoutFiat,
	} {
		if !state.IsKnown() {
			t.Errorf("%s = %q, want a known state", name, state)
		}
	}
	if len(customer.RequirementsDue) != 1 || customer.RequirementsDue[0] != "external_account" {
		t.Errorf("RequirementsDue = %q, want [external_account]", customer.RequirementsDue)
	}
	if customer.PhysicalAddress == nil || customer.RegisteredAddress == nil {
		t.Fatalf("PhysicalAddress, RegisteredAddress = %v, %v, want both non-nil", customer.PhysicalAddress, customer.RegisteredAddress)
	}
	for name, address := range map[string]string{
		"PhysicalAddress.StreetLine1":   customer.PhysicalAddress.StreetLine1,
		"PhysicalAddress.City":          customer.PhysicalAddress.City,
		"RegisteredAddress.StreetLine1": customer.RegisteredAddress.StreetLine1,
		"RegisteredAddress.City":        customer.RegisteredAddress.City,
	} {
		if address != "" {
			t.Errorf("%s = %q, want empty for an absent part", name, address)
		}
	}
	if customer.PhysicalAddress.Country == "" || customer.RegisteredAddress.Country == "" {
		t.Error("address Country is empty, want the fixture's country")
	}
}

func TestGetRejected(t *testing.T) {
	customer := getCustomer(t, "cus_get3", getRejectedFixture)

	if customer.Status != customers.StatusRejected {
		t.Errorf("Status = %q, want %q", customer.Status, customers.StatusRejected)
	}
	if len(customer.RejectionReasons) != 2 {
		t.Fatalf("len(RejectionReasons) = %d, want 2", len(customer.RejectionReasons))
	}
	for index, reason := range customer.RejectionReasons {
		if reason.Reason == "" || reason.CreatedAt.IsZero() {
			t.Errorf("RejectionReasons[%d]: Reason empty %v, CreatedAt zero %v, want neither", index, reason.Reason == "", reason.CreatedAt.IsZero())
		}
	}
	if len(customer.Endorsements) == 0 {
		t.Fatal("Endorsements is empty, want the fixture's endorsements")
	}
	for _, endorsement := range customer.Endorsements {
		if len(endorsement.AdditionalRequirements) == 0 {
			t.Errorf("endorsement %s: AdditionalRequirements is empty", endorsement.Name)
		}
	}
	if customer.Type != customers.TypeIndividual {
		t.Errorf("Type = %q, want %q", customer.Type, customers.TypeIndividual)
	}
	if customer.PersonaInquiryType != "gov_id_db" {
		t.Errorf("PersonaInquiryType = %q, want %q", customer.PersonaInquiryType, "gov_id_db")
	}
}

func TestCapabilityStateIsKnown(t *testing.T) {
	for _, state := range []customers.CapabilityState{
		customers.CapabilityStatePending, customers.CapabilityStateActive,
		customers.CapabilityStateInactive, customers.CapabilityStateRejected,
	} {
		if !state.IsKnown() {
			t.Errorf("CapabilityState(%q).IsKnown() = false, want true", state)
		}
	}
	for _, state := range []customers.CapabilityState{"bogus", "Active"} {
		if state.IsKnown() {
			t.Errorf("CapabilityState(%q).IsKnown() = true, want false", state)
		}
	}
}
