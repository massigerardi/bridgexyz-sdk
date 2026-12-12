package associatedpersons_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// personSentinels are the personal and raw-byte values no formatted output of
// an AssociatedPerson may contain.
var personSentinels = []string{"EMAIL-SENTINEL", "FIRST-SENTINEL", "LAST-SENTINEL", "TITLE-SENTINEL", "RAW-SENTINEL"}

// paramsSentinels are the personal values no formatted output of a
// CreateParams may contain.
var paramsSentinels = []string{
	"FIRST-SENTINEL", "MIDDLE-SENTINEL", "LAST-SENTINEL",
	"TFIRST-SENTINEL", "TMIDDLE-SENTINEL", "TLAST-SENTINEL",
	"EMAIL-SENTINEL", "PHONE-SENTINEL", "TITLE-SENTINEL",
	"STREET-SENTINEL", "CITY-SENTINEL", "TSTREET-SENTINEL", "TCITY-SENTINEL",
	"IDNUMBER-SENTINEL", "FILE-SENTINEL", "BIRTHCITY-SENTINEL",
}

// assertNoLeaks fails when the value, pointer or zero entry of values leaks
// any of secrets, or when a struct containing value leaks under any output
// but slog-json. slog's JSON handler encodes a container without LogValue
// through json.Marshal, which is the unredacted wire format (AGENTS.md
// Redaction).
func assertNoLeaks(t *testing.T, values map[string]any, nested any, secrets ...string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], secrets...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, secrets...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

func TestRedactPerson(t *testing.T) {
	person := associatedpersons.AssociatedPerson{
		ID:           "ap_1",
		Email:        "EMAIL-SENTINEL",
		FirstName:    "FIRST-SENTINEL",
		LastName:     "LAST-SENTINEL",
		Title:        "TITLE-SENTINEL",
		HasOwnership: new(true),
		HasControl:   new(false),
	}
	if !shared.AttachRawJSON(&person, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&person) = false, want true")
	}
	values := map[string]any{"value": person, "pointer": &person, "zero": associatedpersons.AssociatedPerson{}}
	nested := struct {
		P associatedpersons.AssociatedPerson
	}{P: person}
	assertNoLeaks(t, values, nested, personSentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[associatedpersons.AssociatedPerson]{Count: 1, Data: []associatedpersons.AssociatedPerson{person}}
	pages := map[string]any{"page": page, "page pointer": &page}
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		if leaking := leakingOutputs(pages[name], personSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}

	want := "associatedpersons.AssociatedPerson{ID: ap_1, HasOwnership: true, HasControl: false, IsSigner: unset}"
	if got := person.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if person.GoString() != want {
		t.Errorf("GoString() = %q, want %q", person.GoString(), want)
	}
	logValue := person.LogValue()
	if logValue.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", logValue.Kind())
	}
	var keys []string
	for _, attr := range logValue.Group() {
		keys = append(keys, attr.Key)
	}
	if wantKeys := []string{"id", "has_ownership", "has_control", "is_signer"}; !slices.Equal(keys, wantKeys) {
		t.Errorf("LogValue() keys = %v, want %v", keys, wantKeys)
	}
}

func TestRedactCreateParams(t *testing.T) {
	params := associatedpersons.CreateParams{
		FirstName:                "FIRST-SENTINEL",
		MiddleName:               "MIDDLE-SENTINEL",
		LastName:                 "LAST-SENTINEL",
		TransliteratedFirstName:  "TFIRST-SENTINEL",
		TransliteratedMiddleName: "TMIDDLE-SENTINEL",
		TransliteratedLastName:   "TLAST-SENTINEL",
		Email:                    "EMAIL-SENTINEL",
		Phone:                    "PHONE-SENTINEL",
		Title:                    "TITLE-SENTINEL",
		ResidentialAddress:       shared.Address{StreetLine1: "STREET-SENTINEL", City: "CITY-SENTINEL", Country: "USA"},
		TransliteratedResidentialAddress: &shared.Address{
			StreetLine1: "TSTREET-SENTINEL", City: "TCITY-SENTINEL", Country: "USA",
		},
		BirthDate:    shared.Date{Time: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
		PlaceOfBirth: &shared.PlaceOfBirth{Country: "USA", City: "BIRTHCITY-SENTINEL"},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "IDNUMBER-SENTINEL"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: "FILE-SENTINEL"},
		},
	}
	values := map[string]any{"value": params, "pointer": &params, "zero": associatedpersons.CreateParams{}}
	nested := struct {
		P associatedpersons.CreateParams
	}{P: params}
	assertNoLeaks(t, values, nested, paramsSentinels...)

	want := "associatedpersons.CreateParams{[REDACTED]}"
	if got := fmt.Sprint(params); got != want {
		t.Errorf("fmt.Sprint = %q, want %q", got, want)
	}
	if got := params.LogValue().String(); got != "[REDACTED]" {
		t.Errorf("LogValue() = %q, want %q", got, "[REDACTED]")
	}
}
