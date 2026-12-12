package staticmemos_test

import (
	"bytes"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

const (
	createFixture = "spec/staticmemos/create.json"
	routeCreate   = "POST /customers/cus_1/static_memos"
	pathCreate    = "/customers/cus_1/static_memos"
	// addressBody is the encoding of addressParams without a fee, less its
	// closing brace.
	addressBody = `{"source":{"currency":"usd"},"destination":{"currency":"usdc","payment_rail":"base","address":"0xdeadbeef"}`
)

// createRoutes serves the create fixture with the observed status.
func createRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: createFixture}}
}

// newAmount returns a pointer to the Amount value.
func newAmount(value string) *shared.Amount {
	return &shared.Amount{Decimal: decimal.RequireFromString(value)}
}

// addressParams returns usd to usdc on base into the address 0xdeadbeef.
func addressParams() staticmemos.CreateParams {
	return staticmemos.CreateParams{
		Source:      staticmemos.Source{Currency: shared.CurrencyUSD},
		Destination: staticmemos.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "0xdeadbeef"},
	}
}

// assertBody fails unless got is exactly want, byte for byte.
func assertBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("body = %s, want exactly %s", got, want)
	}
}

func TestCreate(t *testing.T) {
	withFee := addressParams()
	withFee.DeveloperFeePercent = newAmount("0.1")
	cases := []struct {
		name   string
		params staticmemos.CreateParams
		body   string
	}{
		{name: "no fee", params: addressParams(), body: addressBody + `}`},
		{name: "developer fee percent", params: withFee, body: addressBody + `,"developer_fee_percent":"0.1"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createRoutes())

			memo, err := service.Create(t.Context(), "cus_1", testCase.params, "key-1")
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPost, pathCreate, "")
			assertIdempotencyKey(t, got, "key-1")
			assertBody(t, got.Body, testCase.body)
			assertDecodedFixture(t, memo)
		})
	}
}

// assertDecodedFixture fails unless memo holds the values of the create
// fixture.
func assertDecodedFixture(t *testing.T, memo *staticmemos.StaticMemo) {
	t.Helper()
	if memo.ID != "59waova4hbt1vhabj3jo7don6j1mj5peq8i8rhc5l1" {
		t.Errorf("ID = %q, want the fixture id", memo.ID)
	}
	instructions := memo.SourceDepositInstructions
	if instructions.Currency != shared.CurrencyUSD {
		t.Errorf("SourceDepositInstructions.Currency = %q, want %q", instructions.Currency, shared.CurrencyUSD)
	}
	if instructions.DepositMessage != "EXAMPLE_MEMO_MESSAGE" {
		t.Errorf("DepositMessage = %q, want %q", instructions.DepositMessage, "EXAMPLE_MEMO_MESSAGE")
	}
	if instructions.BankAccountNumber != "X1" || instructions.BankRoutingNumber != "X2" || instructions.BankName != "Lead Bank" {
		t.Errorf("BankAccountNumber, BankRoutingNumber, BankName = %q, %q, %q, want %q, %q, %q",
			instructions.BankAccountNumber, instructions.BankRoutingNumber, instructions.BankName, "X1", "X2", "Lead Bank")
	}
	wantRails := []shared.PaymentRail{shared.PaymentRailACHPush, shared.PaymentRailWire}
	if !slices.Equal(instructions.PaymentRails, wantRails) {
		t.Errorf("PaymentRails = %v, want %v", instructions.PaymentRails, wantRails)
	}
	if memo.Destination.Currency != shared.CurrencyUSDC || memo.Destination.PaymentRail != shared.PaymentRailPolygon {
		t.Errorf("Destination = %s on %s, want usdc on polygon", memo.Destination.Currency, memo.Destination.PaymentRail)
	}
	if memo.DeveloperFeePercent == nil || !memo.DeveloperFeePercent.Equal(decimal.RequireFromString("0.1")) {
		t.Errorf("DeveloperFeePercent = %v, want 0.1", memo.DeveloperFeePercent)
	}
	if memo.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero, want the fixture time")
	}
	if want := fixtureBytes(t, createFixture); !bytes.Equal(memo.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", memo.RawJSON(), want)
	}
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	memo, err := service.Create(t.Context(), "cus_1", addressParams(), "key-once")
	if memo != nil {
		t.Errorf("memo = %v, want nil", memo)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-once")
	assertBody(t, got.Body, addressBody+`}`)
}
