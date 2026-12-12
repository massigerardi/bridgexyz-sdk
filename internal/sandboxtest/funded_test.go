package sandboxtest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	fundCreateKey   = shared.IdempotencyKey("key-wallet-create")
	fundSimulateKey = shared.IdempotencyKey("key-wallet-simulate")
	// fundCustomerID is the customer id in the wallet create fixture.
	fundCustomerID = "bridge_customer_id_X5"
	// fundWalletID is the wallet id in the create and list fixtures.
	fundWalletID         = "bridge_id_X6"
	pathFundWallets      = "/customers/" + fundCustomerID + "/wallets"
	pathFundWallet       = pathFundWallets + "/" + fundWalletID
	pathFundSimulate     = pathFundWallet + "/simulate_deposit"
	routeFundCreate      = "POST " + pathFundWallets
	routeFundList        = "GET " + pathFundWallets
	routeFundSimulate    = "POST " + pathFundSimulate
	routeFundGetWallet   = "GET " + pathFundWallet
	walletCreateFixture  = "sandbox/wallets/create_base.json"
	walletDepositFixture = "sandbox/wallets/simulate_deposit.json"
	walletListFixture    = "sandbox/wallets/list.json"
	// fundAmount is covered by the deposit fixture's usdc balance of 25.0.
	fundAmount = "25.0"
)

// fundRoutes returns the simulate route plus a GET of the wallet serving
// getFixture.
func fundRoutes(getFixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		routeFundCreate:    {Status: 201, Fixture: walletCreateFixture},
		routeFundSimulate:  {Status: 200, Fixture: walletDepositFixture},
		routeFundGetWallet: {Status: 200, Fixture: getFixture},
	}
}

// depositAmount returns fundAmount as an Amount.
func depositAmount() shared.Amount {
	return shared.Amount{Decimal: decimal.RequireFromString(fundAmount)}
}

// assertBytes fails unless got is exactly want, byte for byte.
func assertBytes(t *testing.T, name string, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("%s body = %s, want exactly %s", name, got, want)
	}
}

func TestFundCreatesAndFunds(t *testing.T) {
	client, server := fakeClient(t, fundRoutes(walletDepositFixture))

	wallet, err := fund(t.Context(), client, fundCustomerID, depositAmount(), fundCreateKey, fundSimulateKey, 3, 0)
	if err != nil {
		t.Fatalf("fund: %v", err)
	}
	if wallet != (Wallet{CustomerID: fundCustomerID, ID: fundWalletID}) {
		t.Errorf("wallet = %+v, want CustomerID %q, ID %q", wallet, fundCustomerID, fundWalletID)
	}
	recorded := server.Recorded()
	if len(recorded) != 3 {
		t.Fatalf("recorded %d requests, want 3", len(recorded))
	}
	assertRequest(t, recorded[0], http.MethodPost, pathFundWallets, fundCreateKey)
	assertRequest(t, recorded[1], http.MethodPost, pathFundSimulate, fundSimulateKey)
	assertRequest(t, recorded[2], http.MethodGet, pathFundWallet, "")
	assertBytes(t, "create", recorded[0].Body, `{"chain":"base"}`)
	assertBytes(t, "simulate", recorded[1].Body, `{"amount":"`+fundAmount+`","currency":"usdc"}`)
}

func TestFundReusesBaseWallet(t *testing.T) {
	routes := fundRoutes(walletDepositFixture)
	routes[routeFundCreate] = fakeserver.Route{Status: 400, Fixture: "errors/400_invalid_parameters_key_string.json"}
	routes[routeFundList] = fakeserver.Route{Status: 200, Fixture: walletListFixture}
	client, server := fakeClient(t, routes)

	wallet, err := fund(t.Context(), client, fundCustomerID, depositAmount(), fundCreateKey, fundSimulateKey, 3, 0)
	if err != nil {
		t.Fatalf("fund: %v", err)
	}
	if wallet.ID != fundWalletID {
		t.Errorf("ID = %q, want the listed base wallet %q", wallet.ID, fundWalletID)
	}
	recorded := server.Recorded()
	if len(recorded) != 4 {
		t.Fatalf("recorded %d requests, want 4", len(recorded))
	}
	assertRequest(t, recorded[1], http.MethodGet, pathFundWallets, "")
	if recorded[1].RawQuery != "limit=100" {
		t.Errorf("list RawQuery = %q, want %q", recorded[1].RawQuery, "limit=100")
	}
	assertRequest(t, recorded[2], http.MethodPost, pathFundSimulate, fundSimulateKey)
	assertRequest(t, recorded[3], http.MethodGet, pathFundWallet, "")
}

func TestFundNeverCredited(t *testing.T) {
	client, server := fakeClient(t, fundRoutes(walletCreateFixture))

	wallet, err := fund(t.Context(), client, fundCustomerID, depositAmount(), fundCreateKey, fundSimulateKey, 3, 0)
	if err == nil {
		t.Fatalf("fund = %+v, want an error", wallet)
	}
	text := err.Error()
	if !strings.HasPrefix(text, "bridge: sandbox funded wallet:") {
		t.Errorf("error %q lacks the prefix %q", text, "bridge: sandbox funded wallet:")
	}
	if !strings.Contains(text, "3 reads") {
		t.Errorf("error %q does not state the read count", text)
	}
	for _, secret := range []string{string(fundCreateKey), string(fundSimulateKey)} {
		if strings.Contains(text, secret) {
			t.Errorf("error %q contains %q", text, secret)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 5 {
		t.Fatalf("recorded %d requests, want 5", len(recorded))
	}
	for _, got := range recorded[2:] {
		assertRequest(t, got, http.MethodGet, pathFundWallet, "")
	}
}

func TestFundedWalletSkipsWithoutWrite(t *testing.T) {
	t.Setenv("BRIDGE_SANDBOX", "1")
	t.Setenv("BRIDGE_SANDBOX_WRITE", "")
	t.Setenv("BRIDGE_API_KEY", "sk-test-unit")
	assertSkipped(t, func(t *testing.T) { FundedWallet(t) })
}
