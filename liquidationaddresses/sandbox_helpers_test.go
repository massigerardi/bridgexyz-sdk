package liquidationaddresses_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// sharedAccountNumber is the US account number of the external account
// sandboxExternalAccount creates.
const sharedAccountNumber = "1234567890"

var (
	// externalAccountMutex guards externalAccounts.
	externalAccountMutex sync.Mutex
	// externalAccounts caches, per customer id, the first attempt's external
	// account id or failure.
	externalAccounts = map[string]externalAccountResult{}
)

// externalAccountResult is the cached outcome of one external account
// create.
type externalAccountResult struct {
	id  string
	err error
}

// usAccount is the account of usExternalAccountBody.
type usAccount struct {
	AccountNumber     string `json:"account_number"`
	RoutingNumber     string `json:"routing_number"`
	CheckingOrSavings string `json:"checking_or_savings"`
}

// usExternalAccountBody is the body of a US external account create, as in
// the externalaccounts "us" case.
type usExternalAccountBody struct {
	AccountType      string         `json:"account_type"`
	Currency         string         `json:"currency"`
	AccountOwnerName string         `json:"account_owner_name"`
	BankName         string         `json:"bank_name"`
	Address          shared.Address `json:"address"`
	Account          usAccount      `json:"account"`
}

// createdExternalAccount holds the only external account field the helper
// reads.
type createdExternalAccount struct {
	ID string `json:"id"`
}

// sandboxService skips the test unless sandbox reads and writes are enabled,
// and returns a Service backed by the sandbox client. The read gate runs
// first, so without any flag the skip message names BRIDGE_SANDBOX=1.
func sandboxService(t *testing.T) *liquidationaddresses.Service {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	return liquidationaddresses.NewService(client)
}

// sandboxExternalAccount returns the id of a usd US external account of
// customerID, created on first use. There is one per customer per test
// binary; a failed first attempt is cached and fails every caller.
func sandboxExternalAccount(t *testing.T, customerID string) string {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	externalAccountMutex.Lock()
	defer externalAccountMutex.Unlock()
	result, cached := externalAccounts[customerID]
	if !cached {
		result.id, result.err = createUSExternalAccount(t.Context(), client, customerID, sharedAccountNumber, sandboxtest.IdempotencyKey(t))
		externalAccounts[customerID] = result
	}
	if result.err != nil {
		t.Fatalf("sandbox test: external account of %s: %v", customerID, result.err)
	}
	t.Logf("sandbox test: external account %s of customer %s", result.id, customerID)
	return result.id
}

// createUSExternalAccount creates a usd US external account with
// accountNumber for customerID with key and returns its id. Errors never
// contain the account number or the key.
func createUSExternalAccount(ctx context.Context, client *transport.Client, customerID, accountNumber string, key shared.IdempotencyKey) (string, error) {
	body := usExternalAccountBody{
		AccountType: "us", Currency: "usd", AccountOwnerName: "Sandbox Tester", BankName: "JPMorgan Chase",
		Address: shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"},
		Account: usAccount{AccountNumber: accountNumber, RoutingNumber: "021000021", CheckingOrSavings: "checking"},
	}
	var created createdExternalAccount
	if err := client.Post(ctx, "/customers/"+url.PathEscape(customerID)+"/external_accounts", key, body, &created); err != nil {
		return "", fmt.Errorf("create: %w", err)
	}
	if created.ID == "" {
		return "", errors.New("create returned no id")
	}
	return created.ID, nil
}

// externalAccountSandboxParams returns usdc on chain paid out by ach in usd
// to the external account externalAccountID. Bridge refuses a second address
// with the same external account, chain, currency and rail for one customer
// (CD-80), so each test that shares the customer's external account uses its
// own chain.
func externalAccountSandboxParams(externalAccountID string, chain shared.Chain) liquidationaddresses.CreateParams {
	return liquidationaddresses.CreateParams{
		Chain: chain, Currency: shared.CurrencyUSDC, ExternalAccountID: externalAccountID,
		DestinationPaymentRail: shared.PaymentRailACH, DestinationCurrency: shared.CurrencyUSD,
	}
}
