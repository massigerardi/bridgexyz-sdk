package staticmemos_test

import (
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

func TestListPageLogging(t *testing.T) {
	service, _ := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID, staticmemos.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	// The deposit message, the bank account and routing numbers and the
	// destination address of the list fixture's memo.
	secrets := []string{"EXAMPLE_MEMO_MESSAGE", "X1", "X2", "0xdeadbeef"}
	if leaking := leakingOutputs(page, secrets...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}
	if leaking := leakingOutputs(*page, secrets...); len(leaking) > 0 {
		t.Errorf("page value leaks under %v", leaking)
	}
	logged := testkit.RedactionOutputs(page)["slog-json"]
	if want := "59waova4hbt1vhabj3jo7don6j1mj5peq8i8rhc5l1"; !strings.Contains(logged, want) {
		t.Errorf("slog-json output %s does not contain the item id %q", logged, want)
	}
}
