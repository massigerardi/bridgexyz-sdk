package wallets_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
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

// sentinelBalance returns a balance whose amount and contract address are
// sentinels.
func sentinelBalance() wallets.Balance {
	return wallets.Balance{
		Balance:         shared.Amount{Decimal: decimal.RequireFromString("123.456789")},
		Currency:        shared.CurrencyUSDC,
		Chain:           shared.ChainBase,
		ContractAddress: "CONTRACT-SENTINEL",
	}
}

func TestRedactWallet(t *testing.T) {
	wallet := wallets.Wallet{
		ID:         "wal_1",
		CustomerID: "cus_1",
		Chain:      shared.ChainBase,
		Address:    "0xabc",
		Name:       "NAME-SENTINEL",
		Tags:       []string{"TAG-SENTINEL"},
		Balances:   []wallets.Balance{sentinelBalance()},
	}
	if !shared.AttachRawJSON(&wallet, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&wallet) = false, want true")
	}
	sentinels := []string{"NAME-SENTINEL", "TAG-SENTINEL", "123.456789", "CONTRACT-SENTINEL", "RAW-SENTINEL"}
	nested := struct{ W wallets.Wallet }{W: wallet}
	assertRedacted(t, wallet, &wallet, wallets.Wallet{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[wallets.Wallet]{Count: 1, Data: []wallets.Wallet{wallet}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "wallets.Wallet{ID: wal_1, CustomerID: cus_1, Chain: base, Address: 0xabc}"
	for verb, got := range map[string]string{
		"String": wallet.String(), "GoString": wallet.GoString(),
		"%v": fmt.Sprintf("%v", wallet), "%#v": fmt.Sprintf("%#v", wallet),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, wallet.LogValue(), "id", "customer_id", "chain", "address")

	balance := sentinelBalance()
	assertRedacted(t, balance, &balance, wallets.Balance{}, struct{ B wallets.Balance }{B: balance},
		"123.456789", "CONTRACT-SENTINEL")
	wantBalance := "wallets.Balance{[REDACTED]}"
	if got := fmt.Sprintf("%v", balance); got != wantBalance {
		t.Errorf("%%v = %q, want %q", got, wantBalance)
	}
	if got := balance.LogValue(); got.Kind() != slog.KindString || got.String() != wantBalance {
		t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), wantBalance)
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

func TestListLogsSafely(t *testing.T) {
	service, _ := newService(t, listRoutes(listFixture))
	page, err := service.List(t.Context(), listCustomerID, wallets.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	var output bytes.Buffer
	slog.New(slog.NewJSONHandler(&output, nil)).Info("listed", "page", page)
	logged := output.String()
	for _, key := range []string{`"balances"`, `"balance"`} {
		if strings.Contains(logged, key) {
			t.Errorf("log contains the key %s", key)
		}
	}
	for _, item := range decodeListFixture(t, listFixture).items {
		for _, shown := range []string{`"id":"` + item.ID + `"`, `"chain":"` + item.Chain + `"`} {
			if !strings.Contains(logged, shown) {
				t.Errorf("log does not show %s", shown)
			}
		}
		for _, balance := range item.Balances {
			// Scrubbed values such as X2 are substrings of scrubbed ids such
			// as bridge_id_X22, so match them as whole JSON strings.
			if strings.Contains(logged, strconv.Quote(balance.ContractAddress)) {
				t.Errorf("log shows the contract address %q", balance.ContractAddress)
			}
		}
	}
}
