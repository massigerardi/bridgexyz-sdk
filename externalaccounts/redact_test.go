package externalaccounts_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// assertRedacted fails if value, pointer or zero leaks any of secrets, or if
// a struct holding value leaks one anywhere but slog-json. slog's JSON
// handler encodes a container without LogValue through json.Marshal, which is
// the unredacted wire format (AGENTS.md Redaction).
func assertRedacted(t *testing.T, value, pointer, zero, nested any, secrets ...string) {
	t.Helper()
	values := map[string]any{"value": value, "pointer": pointer, "zero": zero}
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

// assertLogKeys fails unless value is a slog group with exactly keys, in
// order.
func assertLogKeys(t *testing.T, value slog.Value, keys ...string) {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", value.Kind())
	}
	var got []string
	for _, attr := range value.Group() {
		got = append(got, attr.Key)
	}
	if !slices.Equal(got, keys) {
		t.Errorf("LogValue() keys = %v, want %v", got, keys)
	}
}

// assertText fails unless String and GoString both return want.
func assertText(t *testing.T, stringText, goStringText, want string) {
	t.Helper()
	if stringText != want {
		t.Errorf("String() = %q, want %q", stringText, want)
	}
	if goStringText != want {
		t.Errorf("GoString() = %q, want %q", goStringText, want)
	}
}

// redactedType is a type that prints only a constant.
type redactedType interface {
	fmt.Stringer
	fmt.GoStringer
	slog.LogValuer
}

// assertConstantRedaction fails unless value leaks no secret in any output
// of value, its pointer, its zero value or a struct holding it, and String,
// GoString and LogValue all give externalaccounts.<name>{[REDACTED]}.
func assertConstantRedaction[T redactedType](t *testing.T, name string, value T, secrets ...string) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		var zero T
		assertRedacted(t, value, &value, zero, struct{ V T }{V: value}, secrets...)
		want := "externalaccounts." + name + "{[REDACTED]}"
		assertText(t, value.String(), value.GoString(), want)
		if got := value.LogValue(); got.Kind() != slog.KindString || got.String() != want {
			t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), want)
		}
	})
}

func TestRedactExternalAccount(t *testing.T) {
	account := externalaccounts.ExternalAccount{
		ID:                  "ea_redact",
		CustomerID:          "cus_redact",
		AccountType:         externalaccounts.AccountTypeIBAN,
		Currency:            shared.CurrencyEUR,
		Active:              false,
		DeactivationReason:  externalaccounts.DeactivationReasonDeletedByDeveloper,
		DeactivationDetails: "DETAILS-SENTINEL",
		AccountOwnerName:    "OWNER-SENTINEL",
		AccountOwnerType:    externalaccounts.OwnerTypeIndividual,
		FirstName:           "FIRST-SENTINEL",
		LastName:            "LAST-SENTINEL",
		BusinessName:        "BUSINESS-SENTINEL",
		AccountOwnerCountry: "COUNTRY-SENTINEL",
		BankName:            "BANK-SENTINEL",
		Address:             &shared.Address{StreetLine1: "STREET-SENTINEL", City: "CITY-SENTINEL", Country: "DEU"},
		Last4:               "3391",
	}
	if !shared.AttachRawJSON(&account, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&account) = false, want true")
	}
	sentinels := []string{
		"DETAILS-SENTINEL", "OWNER-SENTINEL", "FIRST-SENTINEL", "LAST-SENTINEL", "BUSINESS-SENTINEL",
		"COUNTRY-SENTINEL", "BANK-SENTINEL", "STREET-SENTINEL", "CITY-SENTINEL", "RAW-SENTINEL",
	}
	nested := struct {
		A externalaccounts.ExternalAccount
	}{A: account}
	assertRedacted(t, account, &account, externalaccounts.ExternalAccount{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[externalaccounts.ExternalAccount]{Count: 1, Data: []externalaccounts.ExternalAccount{account}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}

	want := "externalaccounts.ExternalAccount{ID: ea_redact, CustomerID: cus_redact, AccountType: iban, Currency: eur, " +
		"Active: false, DeactivationReason: deleted_by_developer, Last4: 3391}"
	assertText(t, account.String(), account.GoString(), want)
	if got := fmt.Sprintf("%+v", account); got != want {
		t.Errorf("%%+v = %q, want %q", got, want)
	}
	assertLogKeys(t, account.LogValue(), "id", "customer_id", "account_type", "currency", "active", "deactivation_reason", "last_4")
}

// sentinelOwner and sentinelAddress fill the owner and address of every
// params struct in TestRedactParams.
var (
	sentinelOwner = externalaccounts.OwnerDetails{
		AccountOwnerType: "OWNER-TYPE-SENTINEL", FirstName: "FIRST-SENTINEL", LastName: "LAST-SENTINEL", BusinessName: "BUSINESS-SENTINEL",
	}
	sentinelAddress = &shared.Address{StreetLine1: "STREET-SENTINEL", City: "CITY-SENTINEL", Country: "DEU"}
	ownerSentinels  = []string{
		"OWNER-NAME-SENTINEL", "BANK-SENTINEL", "STREET-SENTINEL", "CITY-SENTINEL",
		"OWNER-TYPE-SENTINEL", "FIRST-SENTINEL", "LAST-SENTINEL", "BUSINESS-SENTINEL",
	}
)

// withOwner returns secrets plus the owner and address sentinels.
func withOwner(secrets ...string) []string {
	return append(slices.Clone(ownerSentinels), secrets...)
}

func TestListLogsSafely(t *testing.T) {
	service, _ := newService(t, listRoutes(listFixture))
	page, err := service.List(t.Context(), listCustomerID, externalaccounts.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var output bytes.Buffer
	slog.New(slog.NewJSONHandler(&output, nil)).Info("listed", "page", page)
	logged := output.String()
	for _, item := range decodeListFixture(t).items {
		for _, shown := range []string{`"id":"` + item.ID + `"`, `"account_type":"` + item.AccountType + `"`} {
			if !strings.Contains(logged, shown) {
				t.Errorf("log does not show %s", shown)
			}
		}
		hidden := []string{item.AccountOwnerName, item.BusinessName}
		if item.Address != nil {
			hidden = append(hidden, item.Address.StreetLine1)
		}
		for _, value := range hidden {
			// Scrubbed values such as X2 are substrings of scrubbed ids such
			// as bridge_id_X22, so match them as whole JSON strings.
			if value != "" && strings.Contains(logged, strconv.Quote(value)) {
				t.Errorf("log shows the fixture value %q", value)
			}
		}
	}
}
