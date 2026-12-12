package virtualaccounts_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// activatedStatus is the status line of createUSDFixture.
const activatedStatus = `"status": "activated"`

// decodeWithStatus decodes createUSDFixture with its status line replaced by
// status, and fails the test if the fixture has no activatedStatus line.
func decodeWithStatus(t *testing.T, status string) virtualaccounts.VirtualAccount {
	t.Helper()
	fixture := fixtureBytes(t, createUSDFixture)
	if !bytes.Contains(fixture, []byte(activatedStatus)) {
		t.Fatalf("fixture %s has no %s line", createUSDFixture, activatedStatus)
	}
	replaced := bytes.Replace(fixture, []byte(activatedStatus), []byte(`"status": "`+status+`"`), 1)
	var account virtualaccounts.VirtualAccount
	if err := json.Unmarshal(replaced, &account); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return account
}

func TestStatusKnown(t *testing.T) {
	for _, want := range []shared.VirtualAccountActivationStatus{
		shared.VirtualAccountActivationStatusActivated,
		shared.VirtualAccountActivationStatusDeactivated,
	} {
		account := decodeWithStatus(t, string(want))
		if account.Status != want || !account.Status.IsKnown() {
			t.Errorf("Status = %q (known %v), want known %q", account.Status, account.Status.IsKnown(), want)
		}
	}
}

func TestStatusUnknown(t *testing.T) {
	account := decodeWithStatus(t, "suspended")
	if account.Status != "suspended" || account.Status.IsKnown() {
		t.Errorf("Status = %q (known %v), want unknown %q", account.Status, account.Status.IsKnown(), "suspended")
	}
}
