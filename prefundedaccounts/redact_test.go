package prefundedaccounts_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
)

func TestRedactPrefundedAccount(t *testing.T) {
	service, _ := newService(t, listRoutes(200, listFixture))
	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	account := page.Data[0]
	sentinels := []string{"my_account", "134.12"}

	values := map[string]any{"value": account, "pointer": &account, "page": page}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], sentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which is the unredacted wire format (AGENTS.md
	// Redaction).
	nested := struct {
		A prefundedaccounts.PrefundedAccount
	}{A: account}
	leaking := slices.DeleteFunc(leakingOutputs(nested, sentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}

	want := "prefundedaccounts.PrefundedAccount{ID: " + account.ID + ", Currency: usd}"
	for verb, got := range map[string]string{
		"String": account.String(), "GoString": account.GoString(),
		"%v": fmt.Sprintf("%v", account), "%#v": fmt.Sprintf("%#v", account),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, account.LogValue(), "id", "currency")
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
