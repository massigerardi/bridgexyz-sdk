package externalaccounts_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
)

// setDetails returns, in field order, the names of account's detail pointers
// that are not nil.
func setDetails(account *externalaccounts.ExternalAccount) []string {
	details := []struct {
		name string
		set  bool
	}{
		{"US", account.US != nil},
		{"IBAN", account.IBAN != nil},
		{"SWIFT", account.SWIFT != nil},
		{"BeneficiaryDetails", account.BeneficiaryDetails != nil},
		{"CLABE", account.CLABE != nil},
		{"PixKey", account.PixKey != nil},
		{"BRCode", account.BRCode != nil},
		{"GB", account.GB != nil},
		{"BreB", account.BreB != nil},
		{"COBankTransfer", account.COBankTransfer != nil},
	}
	var set []string
	for _, detail := range details {
		if detail.set {
			set = append(set, detail.name)
		}
	}
	return set
}

// decodeAccount decodes data into an ExternalAccount and fails the test on
// an error.
func decodeAccount(t *testing.T, data []byte) *externalaccounts.ExternalAccount {
	t.Helper()
	var account externalaccounts.ExternalAccount
	if err := json.Unmarshal(data, &account); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return &account
}

func TestDecodeEveryType(t *testing.T) {
	cases := []struct {
		fixture, detail string
		hasLast4        bool
	}{
		{"spec/externalaccounts/create_us.json", "US", true},
		{"sandbox/externalaccounts/create_iban.json", "IBAN", true},
		{"spec/externalaccounts/create_swift.json", "SWIFT", true},
		{"sandbox/externalaccounts/create_clabe.json", "CLABE", true},
		{"sandbox/externalaccounts/create_pix_key.json", "PixKey", false},
		{"spec/externalaccounts/create_br_code.json", "BRCode", false},
		{"sandbox/externalaccounts/create_gb.json", "GB", true},
		{"sandbox/externalaccounts/create_bre_b.json", "BreB", true},
		{"spec/externalaccounts/create_co_bank_transfer.json", "COBankTransfer", true},
	}
	for _, testCase := range cases {
		t.Run(testCase.detail, func(t *testing.T) {
			account := decodeAccount(t, fixtureBytes(t, testCase.fixture))
			if set := setDetails(account); !slices.Equal(set, []string{testCase.detail}) {
				t.Errorf("detail pointers set = %v, want [%s]", set, testCase.detail)
			}
			if hasLast4 := account.Last4 != ""; hasLast4 != testCase.hasLast4 {
				t.Errorf("Last4 = %q, want non-empty %v", account.Last4, testCase.hasLast4)
			}
		})
	}
}

func TestDecodeDeactivated(t *testing.T) {
	account := decodeAccount(t, []byte(`{"id":"ea_2","customer_id":"cus_2","account_type":"iban","currency":"eur",`+
		`"active":false,"deactivation_reason":"requested_by_developer","iban":{"last_4":"3391","bic":"DEUTDEFF","country":"DEU"}}`))
	if account.Active {
		t.Error("Active = true, want false")
	}
	if account.DeactivationReason != externalaccounts.DeactivationReasonRequestedByDeveloper {
		t.Errorf("DeactivationReason = %q, want %q", account.DeactivationReason, externalaccounts.DeactivationReasonRequestedByDeveloper)
	}
}

func TestDecodeUnknownType(t *testing.T) {
	account := decodeAccount(t, []byte(`{"id":"ea_9","customer_id":"cus_9","account_type":"zzz_new","currency":"usd",`+
		`"active":false,"deactivation_reason":"zzz_reason","account":{"x":1}}`))
	if account.ID != "ea_9" || account.CustomerID != "cus_9" {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", account.ID, account.CustomerID, "ea_9", "cus_9")
	}
	if account.AccountType.IsKnown() || account.DeactivationReason.IsKnown() {
		t.Errorf("AccountType.IsKnown, DeactivationReason.IsKnown = %v, %v, want false, false",
			account.AccountType.IsKnown(), account.DeactivationReason.IsKnown())
	}
	if set := setDetails(account); len(set) > 0 {
		t.Errorf("detail pointers set = %v, want none", set)
	}
}

func TestDecodeNullAccount(t *testing.T) {
	account := decodeAccount(t, []byte(`{"id":"ea_3","customer_id":"cus_3","account_type":"us","currency":"usd","active":true,"account":null}`))
	if set := setDetails(account); len(set) > 0 {
		t.Errorf("detail pointers set = %v, want none", set)
	}
}

func TestDetailsHaveNoFullNumbers(t *testing.T) {
	forbidden := []string{
		"account_number", "iban", "clabe", "pix_key", "br_code", "bre_b_key",
		"legal_identifier", "document_number", "phone_number", "local_bank_correspondent_account_number",
	}
	details := []any{
		externalaccounts.USAccount{}, externalaccounts.IBANAccount{}, externalaccounts.SWIFTAccount{},
		externalaccounts.SWIFTBeneficiary{}, externalaccounts.CLABEAccount{}, externalaccounts.PixKeyAccount{},
		externalaccounts.BRCodeAccount{}, externalaccounts.GBAccount{}, externalaccounts.BreBAccount{},
		externalaccounts.COBankTransferAccount{},
	}
	for _, detail := range details {
		detailType := reflect.TypeOf(detail)
		for field := range detailType.Fields() {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if slices.Contains(forbidden, name) {
				t.Errorf("%s.%s has the full-number json tag %q", detailType.Name(), field.Name, name)
			}
		}
	}
}
