# Bridge Go SDK

A Go client library for the [Bridge API](https://bridge.xyz), the stablecoin
orchestration platform. Every call is built and tested against the Bridge
sandbox, `https://api.sandbox.bridge.xyz/v0`: authentication, idempotency
keys, paths, and request and response shapes follow what the sandbox accepts
and returns. The SDK is pre-1.0 (v0.x), so its API may still change between
minor versions.

## Installation

```bash
go get github.com/massigerardi/bridgexyz-sdk
```

Requires Go 1.26 or later. The only runtime dependency is
`github.com/shopspring/decimal`.

The module path ends in `bridgexyz-sdk`, but the package name is `bridge`. Value
types and enums live in `shared`, and each Bridge service has its own package:

```go
import (
	"github.com/massigerardi/bridgexyz-sdk"        // used as bridge
	"github.com/massigerardi/bridgexyz-sdk/shared" // Currency, Amount, IdempotencyKey, errors
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)
```

## Quickstart

This program reads a sandbox key from `BRIDGE_API_KEY`, reads the USD to MXN
exchange rate and creates a terms of service link with an idempotency key.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/massigerardi/bridgexyz-sdk"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func main() {
	ctx := context.Background()

	client, err := bridge.New(os.Getenv("BRIDGE_API_KEY"), bridge.WithSandbox())
	if err != nil {
		log.Fatal(err)
	}

	rate, err := client.ExchangeRates.Get(ctx, shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("USD to MXN midmarket rate:", rate.MidmarketRate)

	// Derive the key from your own business identifier, so a retry of the
	// same operation sends the same key.
	signupID := "signup-2026-0001"
	key := shared.IdempotencyKey("tos-link-" + signupID)

	link, err := client.Customers.CreateTosLink(ctx, key)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("terms of service link created:", link.URL != "")
}
```

`bridge.New` returns `shared.ErrAPIKeyRequired` when `BRIDGE_API_KEY` is
unset. The link URL works like a bearer token, so the program reports only
that it exists.

## Idempotency and retries

- Every POST takes a caller-owned `shared.IdempotencyKey`. Derive it
  deterministically from the business operation, such as your own transfer or
  signup id, so the same operation always gets the same key. The SDK never
  generates a key; a POST with a blank key returns
  `shared.ErrIdempotencyKeyRequired` before any request.
- The SDK never retries. To retry a POST, send it again with the same key and
  a byte-identical body: Bridge de-duplicates by key. Go's `net/http` may itself
  re-send a keyed POST when a dead keep-alive connection fails it before any
  response, which is safe for the same reason.
- Reusing a key with a different body is refused with an error that
  `shared.IsIdempotencyConflict` matches (422 `Bad Idempotency Key`, CD-14).
  After a conflict, read the resource back before using a new key.
- Bridge does not document how long it keeps keys, so do not rely on any
  retention window (CD-10).
- The external account verify POST, `client.ExternalAccounts.Verify`, takes no
  key. GET, PUT and DELETE requests never carry one.

The `CD-n` ids refer to rows of
[`docs/CONTRACT-DECISIONS.md`](docs/CONTRACT-DECISIONS.md).

## Sandbox

- Sandbox API keys start with `sk-test` and go with `bridge.WithSandbox()`.
  Other keys go without it, and their requests go to the live API.
- `bridge.New` refuses a key that does not match the host with
  `shared.ErrKeyHostMismatch`, and a blank key with `shared.ErrAPIKeyRequired`,
  before any network call.
- The sandbox-only `simulate_` endpoints, such as
  `client.Customers.SimulateKYCApproval`, are refused on a live client with
  `shared.ErrSandboxOnly` before any network call.

### Running the SDK's sandbox tests

`go test ./...` runs offline: it needs no credentials and makes no network
call. The sandbox tests are opt-in:

1. Copy `.env.test.example` to `.env.test` and set `BRIDGE_API_KEY` to an
   `sk-test` key. Never commit `.env.test`. A `BRIDGE_API_KEY` in the
   environment wins over the file.
2. Run the read-only sandbox tests:

   ```bash
   BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox ./...
   ```

3. Run the state-changing sandbox tests as well:

   ```bash
   BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...
   ```

Always pass `-count=1`: the test cache cannot see remote state.

## Coverage

Every in-scope Bridge endpoint, its SDK method and whether it was verified in
the sandbox. The tables mirror the operations table of
[`docs/SCHEMA-MAP.md`](docs/SCHEMA-MAP.md) row for row. `POST /transfers`
appears twice, once for `Create` and once for `DryRun`. The two
`SimulateDeposit` routes (wallets and virtual accounts) are undocumented by
Bridge and sandbox-only.

`yes` means a 2xx response from that endpoint was observed in sandbox by the
SDK's opt-in sandbox tests; dates and details are in
[`docs/CONTRACT-DECISIONS.md`](docs/CONTRACT-DECISIONS.md). `no (CD-n)` means
no 2xx was observed in sandbox, and the linked contract decision records why.
Neither is a guarantee about live behaviour. For cursor lists, the table names
both the page method and its `All` iterator.

### Exchange rates (`exchangerates`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| GET | `/exchange_rates` | `client.ExchangeRates.Get` | yes |

### Customers (`customers`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers` | `client.Customers.Create` | yes |
| GET | `/customers` | `client.Customers.List` / `client.Customers.All` | yes |
| GET | `/customers/{customerID}` | `client.Customers.Get` | yes |
| PUT | `/customers/{customerID}` | `client.Customers.Update` | yes |
| DELETE | `/customers/{customerID}` | `client.Customers.Delete` | yes |
| POST | `/customers/tos_links` | `client.Customers.CreateTosLink` | yes |
| GET | `/customers/{customerID}/tos_acceptance_link` | `client.Customers.GetTosAcceptanceLink` | yes |
| GET | `/customers/{customerID}/kyc_link` | `client.Customers.GetKYCLink` | yes |
| POST | `/customers/{customerID}/simulate_kyc_approval` | `client.Customers.SimulateKYCApproval` | yes |

### Associated persons (`associatedpersons`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| GET | `/customers/{customerID}/associated_persons` | `client.AssociatedPersons.List` | yes |
| POST | `/customers/{customerID}/associated_persons` | `client.AssociatedPersons.Create` | yes |
| GET | `/customers/{customerID}/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.Get` | yes |
| PUT | `/customers/{customerID}/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.Update` | yes |
| DELETE | `/customers/{customerID}/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.Delete` | yes |
| GET | `/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.GetByID` | yes |
| PUT | `/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.UpdateByID` | yes |
| DELETE | `/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.DeleteByID` | yes |

### KYC links (`kyclinks`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/kyc_links` | `client.KYCLinks.Create` | yes |
| GET | `/kyc_links` | `client.KYCLinks.List` / `client.KYCLinks.All` | yes |
| GET | `/kyc_links/{kycLinkID}` | `client.KYCLinks.Get` | yes |

### External accounts (`externalaccounts`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers/{customerID}/external_accounts` | `client.ExternalAccounts.Create` | yes |
| GET | `/customers/{customerID}/external_accounts` | `client.ExternalAccounts.List` / `client.ExternalAccounts.All` | yes |
| GET | `/external_accounts` | `client.ExternalAccounts.ListAcrossCustomers` / `client.ExternalAccounts.AllAcrossCustomers` | yes |
| GET | `/customers/{customerID}/external_accounts/{externalAccountID}` | `client.ExternalAccounts.Get` | yes |
| PUT | `/customers/{customerID}/external_accounts/{externalAccountID}` | `client.ExternalAccounts.Update` | yes |
| DELETE | `/customers/{customerID}/external_accounts/{externalAccountID}` | `client.ExternalAccounts.Delete` | yes |
| POST | `/customers/{customerID}/external_accounts/{externalAccountID}/deactivate` | `client.ExternalAccounts.Deactivate` | yes |
| POST | `/customers/{customerID}/external_accounts/{externalAccountID}/reactivate` | `client.ExternalAccounts.Reactivate` | yes |
| POST | `/customers/{customerID}/external_accounts/{externalAccountID}/verify` | `client.ExternalAccounts.Verify` | yes |

### Wallets (`wallets`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers/{customerID}/wallets` | `client.Wallets.Create` | yes |
| GET | `/customers/{customerID}/wallets` | `client.Wallets.List` / `client.Wallets.All` | yes |
| GET | `/wallets` | `client.Wallets.ListAcrossCustomers` / `client.Wallets.AllAcrossCustomers` | yes |
| GET | `/customers/{customerID}/wallets/{bridgeWalletID}` | `client.Wallets.Get` | yes |
| GET | `/wallets/{bridgeWalletID}` | `client.Wallets.GetByID` | yes |
| GET | `/wallets/total_balances` | `client.Wallets.GetTotalBalances` | yes |
| GET | `/wallets/{bridgeWalletID}/history` | `client.Wallets.ListHistory` / `client.Wallets.AllHistory` | yes |
| POST | `/customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit` | `client.Wallets.SimulateDeposit` | yes |

### Virtual accounts (`virtualaccounts`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers/{customerID}/virtual_accounts` | `client.VirtualAccounts.Create` | yes |
| GET | `/customers/{customerID}/virtual_accounts` | `client.VirtualAccounts.List` / `client.VirtualAccounts.All` | yes |
| GET | `/virtual_accounts` | `client.VirtualAccounts.ListAcrossCustomers` / `client.VirtualAccounts.AllAcrossCustomers` | yes |
| GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}` | `client.VirtualAccounts.Get` | yes |
| PUT | `/customers/{customerID}/virtual_accounts/{virtualAccountID}` | `client.VirtualAccounts.Update` | yes |
| POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate` | `client.VirtualAccounts.Deactivate` | yes |
| POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate` | `client.VirtualAccounts.Reactivate` | yes |
| GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/history` | `client.VirtualAccounts.ListHistory` / `client.VirtualAccounts.AllHistory` | yes |
| GET | `/virtual_accounts/history` | `client.VirtualAccounts.ListHistoryAcrossCustomers` / `client.VirtualAccounts.AllHistoryAcrossCustomers` | yes |
| POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/simulate_deposit` | `client.VirtualAccounts.SimulateDeposit` | yes |

### Transfers (`transfers`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| GET | `/transfers` | `client.Transfers.List` / `client.Transfers.All` | yes |
| POST | `/transfers` | `client.Transfers.Create` | yes |
| POST | `/transfers` | `client.Transfers.DryRun` | yes |
| GET | `/transfers/{transferID}` | `client.Transfers.Get` | yes |
| PUT | `/transfers/{transferID}` | `client.Transfers.Update` | yes |
| DELETE | `/transfers/{transferID}` | `client.Transfers.Delete` | yes |
| POST | `/transfers/{transferID}/execute` | `client.Transfers.Execute` | no ([CD-84](docs/CONTRACT-DECISIONS.md)) |
| GET | `/transfers/pending` | `client.Transfers.ListPending` / `client.Transfers.AllPending` | yes |
| GET | `/customers/{customerID}/transfers` | `client.Transfers.ListForCustomer` / `client.Transfers.AllForCustomer` | yes |

### Liquidation addresses (`liquidationaddresses`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers/{customerID}/liquidation_addresses` | `client.LiquidationAddresses.Create` | yes |
| GET | `/customers/{customerID}/liquidation_addresses` | `client.LiquidationAddresses.List` / `client.LiquidationAddresses.All` | yes |
| GET | `/liquidation_addresses` | `client.LiquidationAddresses.ListAcrossCustomers` / `client.LiquidationAddresses.AllAcrossCustomers` | yes |
| GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}` | `client.LiquidationAddresses.Get` | yes |
| PUT | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}` | `client.LiquidationAddresses.Update` | yes |
| GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/balances` | `client.LiquidationAddresses.GetBalances` | no ([CD-90](docs/CONTRACT-DECISIONS.md)) |
| GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains` | `client.LiquidationAddresses.ListDrains` / `client.LiquidationAddresses.AllDrains` | yes |
| GET | `/liquidation_addresses/drains` | `client.LiquidationAddresses.ListDrainsAcrossCustomers` / `client.LiquidationAddresses.AllDrainsAcrossCustomers` | yes |
| GET | `/liquidation_addresses/drains/pending` | `client.LiquidationAddresses.ListPendingDrains` / `client.LiquidationAddresses.AllPendingDrains` | yes |
| POST | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute` | `client.LiquidationAddresses.ExecuteDrain` | no ([CD-93](docs/CONTRACT-DECISIONS.md)) |

### Static memos (`staticmemos`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/customers/{customerID}/static_memos` | `client.StaticMemos.Create` | yes |
| GET | `/customers/{customerID}/static_memos` | `client.StaticMemos.List` / `client.StaticMemos.All` | yes |
| GET | `/static_memos` | `client.StaticMemos.ListAcrossCustomers` / `client.StaticMemos.AllAcrossCustomers` | yes |
| GET | `/customers/{customerID}/static_memos/{staticMemoID}` | `client.StaticMemos.Get` | yes |
| PUT | `/customers/{customerID}/static_memos/{staticMemoID}` | `client.StaticMemos.Update` | yes |
| GET | `/customers/{customerID}/static_memos/{staticMemoID}/history` | `client.StaticMemos.ListHistory` / `client.StaticMemos.AllHistory` | yes |
| GET | `/static_memos/history` | `client.StaticMemos.ListHistoryAcrossCustomers` / `client.StaticMemos.AllHistoryAcrossCustomers` | yes |

### Prefunded accounts (`prefundedaccounts`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| GET | `/prefunded_accounts` | `client.PrefundedAccounts.List` | yes |
| GET | `/prefunded_accounts/{prefundedAccountID}` | `client.PrefundedAccounts.Get` | no ([CD-97](docs/CONTRACT-DECISIONS.md)) |
| GET | `/prefunded_accounts/{prefundedAccountID}/history` | `client.PrefundedAccounts.ListHistory` / `client.PrefundedAccounts.AllHistory` | no ([CD-98](docs/CONTRACT-DECISIONS.md)) |

### Webhooks (`webhooks`)

| Method | Path | SDK method | Sandbox verified |
|---|---|---|---|
| POST | `/webhooks` | `client.Webhooks.Create` | yes |
| GET | `/webhooks` | `client.Webhooks.List` | yes |
| PUT | `/webhooks/{webhookID}` | `client.Webhooks.Update` | yes |
| DELETE | `/webhooks/{webhookID}` | `client.Webhooks.Delete` | yes |
| GET | `/webhooks/{webhookID}/events` | `client.Webhooks.ListUpcomingEvents` | yes |
| GET | `/webhooks/{webhookID}/logs` | `client.Webhooks.ListLogs` | yes |
| POST | `/webhooks/{webhookID}/send` | `client.Webhooks.Send` | yes |
| GET | `/webhook_events` | `client.Webhooks.ListEvents` / `client.Webhooks.AllEvents` | yes |

## License

MIT. See [`LICENSE`](LICENSE).
