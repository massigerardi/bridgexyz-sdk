package customers_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// customerSentinels are the personal and raw-byte values no formatted
// Customer output may contain.
var customerSentinels = []string{
	"FIRST-SENTINEL", "MIDDLE-SENTINEL", "LAST-SENTINEL", "EMAIL-SENTINEL", "REFERENCE-SENTINEL", "RAW-SENTINEL",
}

// paramsSentinels are the values no formatted CreateIndividualParams output
// may contain.
var paramsSentinels = []string{
	"FIRST-SENTINEL", "MIDDLE-SENTINEL", "LAST-SENTINEL", "EMAIL-SENTINEL", "PHONE-SENTINEL",
	"AGREEMENT-SENTINEL", "REFERENCE-SENTINEL", "STREET-SENTINEL", "CITY-SENTINEL",
	"NUMBER-SENTINEL", "FILE-SENTINEL",
}

// assertNoLeaks fails when any of values leaks one of secrets.
func assertNoLeaks(t *testing.T, values map[string]any, secrets []string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], secrets...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
}

// assertNestedLeaksOnlySlogJSON fails when nested leaks one of secrets under
// any output other than slog-json.
func assertNestedLeaksOnlySlogJSON(t *testing.T, nested any, secrets []string) {
	t.Helper()
	leaking := slices.DeleteFunc(leakingOutputs(nested, secrets...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

func TestRedactCustomer(t *testing.T) {
	customer := customers.Customer{
		ID:                        "cus_redact",
		Type:                      customers.TypeIndividual,
		Status:                    customers.StatusActive,
		FirstName:                 "FIRST-SENTINEL",
		MiddleName:                "MIDDLE-SENTINEL",
		LastName:                  "LAST-SENTINEL",
		Email:                     "EMAIL-SENTINEL",
		HasAcceptedTermsOfService: true,
		ClientReferenceID:         "REFERENCE-SENTINEL",
		Endorsements: []customers.Endorsement{
			{Name: shared.EndorsementBase, Status: customers.EndorsementStatusApproved},
			{Name: shared.EndorsementSEPA, Status: customers.EndorsementStatusIncomplete},
		},
	}
	if !shared.AttachRawJSON(&customer, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&customer) = false, want true")
	}
	assertNoLeaks(t, map[string]any{
		"value":   customer,
		"pointer": &customer,
		"zero":    customers.Customer{},
	}, customerSentinels)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[customers.Customer]{Count: 1, Data: []customers.Customer{customer}}
	assertNoLeaks(t, map[string]any{"page": page, "page pointer": &page}, customerSentinels)

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which includes the names but never the raw bytes, as for
	// SimulateKYCApprovalResult.
	nested := struct{ C customers.Customer }{C: customer}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}
	assertNestedLeaksOnlySlogJSON(t, nested, customerSentinels)

	want := "customers.Customer{ID: cus_redact, Type: individual, Status: active, HasAcceptedTermsOfService: true, Endorsements: [base:approved sepa:incomplete]}"
	if got := customer.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got := customer.GoString(); got != want {
		t.Errorf("GoString() = %q, want %q", got, want)
	}
	logValue := customer.LogValue()
	if logValue.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", logValue.Kind())
	}
	var keys []string
	for _, attr := range logValue.Group() {
		keys = append(keys, attr.Key)
	}
	if wantKeys := []string{"id", "type", "status", "has_accepted_terms_of_service", "endorsements"}; !slices.Equal(keys, wantKeys) {
		t.Errorf("LogValue() keys = %v, want %v", keys, wantKeys)
	}
}

func TestRedactCreateIndividualParams(t *testing.T) {
	params := customers.CreateIndividualParams{
		FirstName:  new("FIRST-SENTINEL"),
		MiddleName: shared.Some("MIDDLE-SENTINEL"),
		LastName:   new("LAST-SENTINEL"),
		Email:      new("EMAIL-SENTINEL"),
		Phone:      new("PHONE-SENTINEL"),
		ResidentialAddress: &shared.Address{
			StreetLine1: "STREET-SENTINEL",
			City:        "CITY-SENTINEL",
			Country:     "USA",
		},
		SignedAgreementID: new("AGREEMENT-SENTINEL"),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypePassport, IssuingCountry: "USA", Number: "NUMBER-SENTINEL"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: "FILE-SENTINEL"},
		},
		ClientReferenceID: new("REFERENCE-SENTINEL"),
	}
	assertNoLeaks(t, map[string]any{
		"value":   params,
		"pointer": &params,
		"zero":    customers.CreateIndividualParams{},
	}, paramsSentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nested := struct {
		P customers.CreateIndividualParams
	}{P: params}
	assertNestedLeaksOnlySlogJSON(t, nested, paramsSentinels)

	want := "customers.CreateIndividualParams{[REDACTED]}"
	if got := fmt.Sprint(params); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", params); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
}

func TestRedactListParams(t *testing.T) {
	params := customers.ListParams{Email: "EMAIL-SENTINEL"}
	sentinels := []string{"EMAIL-SENTINEL"}
	assertNoLeaks(t, map[string]any{
		"value":   params,
		"pointer": &params,
		"zero":    customers.ListParams{},
	}, sentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nested := struct{ P customers.ListParams }{P: params}
	assertNestedLeaksOnlySlogJSON(t, nested, sentinels)

	want := "customers.ListParams{[REDACTED]}"
	if got := fmt.Sprint(customers.ListParams{Email: "x@example.com"}); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", params); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
}
