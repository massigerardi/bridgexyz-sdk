package customers_test

import (
	"fmt"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// observedSentinels are the values of the fields CUS-02 added that no
// formatted Customer output may contain.
var observedSentinels = []string{
	"TOS-LINK-SENTINEL", "PHYSICAL-STREET-SENTINEL", "REGISTERED-CITY-SENTINEL",
	"PERSON-EMAIL-SENTINEL", "REASON-SENTINEL", "DEVELOPER-REASON-SENTINEL",
}

func TestRedactCustomerObservedFields(t *testing.T) {
	sentinelFields := customers.Customer{
		TosLinkURL:        "TOS-LINK-SENTINEL",
		PhysicalAddress:   &shared.Address{StreetLine1: "PHYSICAL-STREET-SENTINEL", Country: "USA"},
		RegisteredAddress: &shared.Address{City: "REGISTERED-CITY-SENTINEL", Country: "USA"},
		AssociatedPersons: []customers.AssociatedPersonRef{{ID: "ap_1", Email: "PERSON-EMAIL-SENTINEL"}},
		RejectionReasons: []customers.RejectionReason{
			{DeveloperReason: "DEVELOPER-REASON-SENTINEL", Reason: "REASON-SENTINEL"},
		},
	}
	customer := sentinelFields
	customer.ID = "cus_redact"
	customer.Type = customers.TypeBusiness
	customer.Status = customers.StatusActive
	customer.HasAcceptedTermsOfService = true
	customer.Endorsements = []customers.Endorsement{
		{Name: shared.EndorsementBase, Status: customers.EndorsementStatusApproved},
	}
	assertNoLeaks(t, map[string]any{
		"value":           customer,
		"pointer":         &customer,
		"zero-sentinels":  sentinelFields,
		"zero-sentinels*": &sentinelFields,
	}, observedSentinels)
	assertNestedLeaksOnlySlogJSON(t, struct{ C customers.Customer }{C: customer}, observedSentinels)

	want := "customers.Customer{ID: cus_redact, Type: business, Status: active, HasAcceptedTermsOfService: true, Endorsements: [base:approved]}"
	if got := customer.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}

	person := customers.AssociatedPersonRef{ID: "ap_1", Email: "PERSON-EMAIL-SENTINEL"}
	if got, want := fmt.Sprintf("%v", person), "customers.AssociatedPersonRef{ID: ap_1}"; got != want {
		t.Errorf("%%v of AssociatedPersonRef = %q, want %q", got, want)
	}
	reason := customers.RejectionReason{DeveloperReason: "DEVELOPER-REASON-SENTINEL", Reason: "REASON-SENTINEL"}
	if got, want := fmt.Sprintf("%v", reason), "customers.RejectionReason{[REDACTED]}"; got != want {
		t.Errorf("%%v of RejectionReason = %q, want %q", got, want)
	}
	assertNoLeaks(t, map[string]any{
		"person":         person,
		"person pointer": &person,
		"reason":         reason,
		"reason pointer": &reason,
	}, observedSentinels)
}
