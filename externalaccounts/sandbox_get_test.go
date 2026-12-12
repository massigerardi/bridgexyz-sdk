package externalaccounts_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

// sandboxIBAN is the full IBAN the sandbox IBAN creates send.
const sandboxIBAN = "DE89370400440532013000"

func TestSandboxGet(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: sandboxIBAN, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	account, err := service.Get(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("got external account %s: account_type %s, active %v", account.ID, account.AccountType, account.Active)
	if account.ID != created.ID || account.CustomerID != customerID {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", account.ID, account.CustomerID, created.ID, customerID)
	}
	if account.AccountType != externalaccounts.AccountTypeIBAN || !account.Active {
		t.Errorf("AccountType, Active = %q, %v, want %q, true", account.AccountType, account.Active, externalaccounts.AccountTypeIBAN)
	}
	if account.IBAN == nil {
		t.Fatal("IBAN = nil, want the iban detail")
	}
	if len(account.IBAN.Last4) != 4 || account.Last4 != account.IBAN.Last4 {
		t.Errorf("IBAN.Last4 has %d characters, Last4 equal %v, want 4 and true", len(account.IBAN.Last4), account.Last4 == account.IBAN.Last4)
	}
	outputs := testkit.RedactionOutputs(account)
	for _, key := range slices.Sorted(maps.Keys(outputs)) {
		if testkit.ContainsSecret(outputs[key], sandboxIBAN) {
			t.Errorf("output %s holds the full IBAN", key)
		}
	}
	logRawShape(t, account.RawJSON())
}

// logRawShape logs the top-level and iban keys of the raw Get body and
// whether it holds the full IBAN, never a value (CD-50).
func logRawShape(t *testing.T, raw []byte) {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode raw body: %v", err)
	}
	var iban map[string]json.RawMessage
	if err := json.Unmarshal(body["iban"], &iban); err != nil {
		t.Fatalf("decode raw iban: %v", err)
	}
	t.Logf("raw keys %v; iban keys %v; full IBAN in raw body %v",
		slices.Sorted(maps.Keys(body)), slices.Sorted(maps.Keys(iban)), bytes.Contains(raw, []byte(sandboxIBAN)))
}
