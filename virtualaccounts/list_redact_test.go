package virtualaccounts_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestListPageLogging(t *testing.T) {
	service, _ := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID, virtualaccounts.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var visible, secrets []string
	for _, item := range decodeListFixture(t).items {
		visible = append(visible, item.ID, item.Status)
		secrets = append(secrets, item.Destination.Address, item.SourceDepositInstructions.IBAN,
			item.SourceDepositInstructions.BankAccountNumber, item.SourceDepositInstructions.BankRoutingNumber)
	}
	secrets = slices.DeleteFunc(secrets, func(secret string) bool { return secret == "" })
	if len(secrets) == 0 {
		t.Fatal("fixture holds no deposit-instruction or destination value to check")
	}
	if leaking := leakingOutputs(page, secrets...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}
	if leaking := leakingOutputs(*page, secrets...); len(leaking) > 0 {
		t.Errorf("page value leaks under %v", leaking)
	}
	logged := testkit.RedactionOutputs(page)["slog-json"]
	for _, want := range visible {
		if !strings.Contains(logged, want) {
			t.Errorf("slog-json output %s does not contain %q", logged, want)
		}
	}
}
