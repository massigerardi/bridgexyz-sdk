# Blinx facade parity

This document maps the Blinx TypeScript facade (`remote-client/index.ts` in
Blinx's Bridge integration) to the Go SDK. Each facade method is listed with
the Go SDK method that replaces it and the differences a port has to handle.
Every facade method has a Go SDK method, so the port needs no SDK changes.

The facade has 41 methods over 40 endpoints: `transfers.dryRun` shares
`POST /transfers` with `transfers.create`. 38 of the endpoints are in the
public spec. The 2 `simulate_deposit` routes (wallets and virtual accounts)
are undocumented by Bridge.

The `Blinx` column of the operations table in
[`docs/SCHEMA-MAP.md`](SCHEMA-MAP.md) is the source this document must
match. The HTTP method, path and Go method of every row below equal the
`docs/SCHEMA-MAP.md` row with the same `Blinx` value. Go SDK methods are named as in the README
coverage table: `client.<Field>.<Method>`, with both the page method and its
`All` iterator for a cursor list.

Differences shared by every method are listed once, under
[Cross-cutting differences](#cross-cutting-differences). The tables note
only what is specific to one method.

## customers

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `customers.get` | GET | `/customers/{customerID}` | `client.Customers.Get` | — |
| `customers.list` | GET | `/customers` | `client.Customers.List` / `client.Customers.All` | Go takes `customers.ListParams` (cursor params plus `Email`) and adds the `All` iterator, which pages for you and refuses a starting cursor ([CD-25](CONTRACT-DECISIONS.md)). |
| `customers.simulateKycApproval` | POST | `/customers/{customerID}/simulate_kyc_approval` | `client.Customers.SimulateKYCApproval` | TS types the result as `BridgeCustomer`. Go returns `*customers.SimulateKYCApprovalResult` with `Success`, `CustomerID`, `KYCStatus` and `Message`, not a customer ([CD-5](CONTRACT-DECISIONS.md)). Its `KYCStatus` was `active`, observed in sandbox on 2026-12-05, which `shared.KYCStatus` does not name ([CD-33](CONTRACT-DECISIONS.md)): read the customer back for its status. Go refuses the call on a live client with `shared.ErrSandboxOnly` before any request ([CD-26](CONTRACT-DECISIONS.md)); the TS facade does not. |
| `customers.create` | POST | `/customers` | `client.Customers.Create` | The TS facade sends only the minimal business shape (`BridgeBusinessCustomerCreateRequest`). Go `customers.CreateParams` is an interface implemented by `*customers.CreateBusinessParams` and `*customers.CreateIndividualParams`, covering the spec's business and individual payloads. Go writes `"type"` from the params type. |
| `customers.update` | PUT | `/customers/{customerID}` | `client.Customers.Update` | TS takes the business update shape. Go `customers.UpdateParams` is an interface implemented by `*customers.UpdateBusinessParams` and `*customers.UpdateIndividualParams`. Only set fields are sent, and `"type"` never is. |
| `customers.tosAcceptanceLink` | GET | `/customers/{customerID}/tos_acceptance_link` | `client.Customers.GetTosAcceptanceLink` | Go returns `*customers.Link` (TS: `BridgeTosLink`). |
| `customers.createTosLink` | POST | `/customers/tos_links` | `client.Customers.CreateTosLink` | Go returns `*customers.Link` (TS: `BridgeTosLink`). |

## kycLinks

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `kycLinks.create` | POST | `/kyc_links` | `client.KYCLinks.Create` | Go takes `*kyclinks.CreateParams` and returns `*kyclinks.KYCLink`. |
| `kycLinks.get` | GET | `/kyc_links/{kycLinkID}` | `client.KYCLinks.Get` | — |

## externalAccounts

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `externalAccounts.create` | POST | `/customers/{customerID}/external_accounts` | `client.ExternalAccounts.Create` | — |
| `externalAccounts.list` | GET | `/customers/{customerID}/external_accounts` | `client.ExternalAccounts.List` / `client.ExternalAccounts.All` | The TS facade takes no query. Go takes `externalaccounts.ListParams` (cursor params) and adds the `All` iterator ([CD-25](CONTRACT-DECISIONS.md)). Pass a zero `ListParams` for the TS behaviour. |
| `externalAccounts.get` | GET | `/customers/{customerID}/external_accounts/{externalAccountID}` | `client.ExternalAccounts.Get` | — |
| `externalAccounts.verify` | POST | `/customers/{customerID}/external_accounts/{externalAccountID}/verify` | `client.ExternalAccounts.Verify` | TS returns `unknown`. Go returns `*externalaccounts.ExternalAccount`; observed in sandbox on 2026-12-05, only `AccountType` and `AccountVerification` were set ([CD-55](CONTRACT-DECISIONS.md)). Both send no key and no body ([CD-1](CONTRACT-DECISIONS.md)): the Go method takes no key parameter. A 409 means a check is already running; `shared.IsConflict` reports it. |

## associatedPersons

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `associatedPersons.list` | GET | `/customers/{customerID}/associated_persons` | `client.AssociatedPersons.List` | Go returns `*shared.Page[associatedpersons.AssociatedPerson]`, with no cursor and no `All`, as in TS. |
| `associatedPersons.create` | POST | `/customers/{customerID}/associated_persons` | `client.AssociatedPersons.Create` | TS takes and returns `BridgeAssociatedPerson`. Go takes `*associatedpersons.CreateParams` and returns `*associatedpersons.AssociatedPerson`. |
| `associatedPersons.update` | PUT | `/customers/{customerID}/associated_persons/{associatedPersonID}` | `client.AssociatedPersons.Update` | TS takes `Partial<BridgeAssociatedPerson>`. Go takes `*associatedpersons.UpdateParams`, sends only the set fields and refuses nil params. Partial bodies were accepted, observed in sandbox on 2026-12-05 ([CD-42](CONTRACT-DECISIONS.md)). |

## wallets

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `wallets.create` | POST | `/customers/{customerID}/wallets` | `client.Wallets.Create` | TS takes a bare `chain` string. Go takes `wallets.CreateParams{Chain: shared.Chain}`, which sends the same `{"chain":...}` body and refuses a blank chain ([CD-56](CONTRACT-DECISIONS.md)). |
| `wallets.list` | GET | `/customers/{customerID}/wallets` | `client.Wallets.List` / `client.Wallets.All` | The TS facade takes no query. Go takes `wallets.ListParams` (cursor params) and adds the `All` iterator ([CD-25](CONTRACT-DECISIONS.md)). Pass a zero `ListParams` for the TS behaviour. |
| `wallets.get` | GET | `/customers/{customerID}/wallets/{bridgeWalletID}` | `client.Wallets.Get` | TS returns `BridgeWalletWithBalances`. Go returns `*wallets.Wallet`, one type for every wallet route: the balances are in its `Balances` field, a `[]wallets.Balance` whose `Balance` is a `shared.Amount` that keeps Bridge's scale ([CD-56](CONTRACT-DECISIONS.md)). Balances never print. |
| `wallets.simulateDeposit` | POST | `/customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit` | `client.Wallets.SimulateDeposit` | Undocumented route ([CD-2](CONTRACT-DECISIONS.md), [CD-57](CONTRACT-DECISIONS.md)). TS takes `{amount: string, currency: string}`; Go takes `wallets.SimulateDepositParams` with a `shared.Amount` and a `shared.Currency`, and refuses an amount that is not positive. Go returns `*wallets.Wallet` with its `Balances` (TS: `BridgeWalletWithBalances`). On a live client Go returns `shared.ErrSandboxOnly` before any request ([CD-26](CONTRACT-DECISIONS.md)), where TS throws a `TypeError`. |
| `wallets.history` | GET | `/wallets/{bridgeWalletID}/history` | `client.Wallets.ListHistory` / `client.Wallets.AllHistory` | Go takes `wallets.HistoryListParams` (cursor params plus `StartingTime` and `EndingTime` as `time.Time`, sent in UTC) and adds the `AllHistory` iterator. Go refuses an `EndingTime` not after `StartingTime` locally ([CD-60](CONTRACT-DECISIONS.md)). |

## virtualAccounts

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `virtualAccounts.create` | POST | `/customers/{customerID}/virtual_accounts` | `client.VirtualAccounts.Create` | — |
| `virtualAccounts.list` | GET | `/customers/{customerID}/virtual_accounts` | `client.VirtualAccounts.List` / `client.VirtualAccounts.All` | Go takes `virtualaccounts.ListParams` (cursor params plus the status filter) and adds the `All` iterator ([CD-25](CONTRACT-DECISIONS.md)). |
| `virtualAccounts.get` | GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}` | `client.VirtualAccounts.Get` | — |
| `virtualAccounts.deactivate` | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate` | `client.VirtualAccounts.Deactivate` | — |
| `virtualAccounts.reactivate` | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate` | `client.VirtualAccounts.Reactivate` | — |
| `virtualAccounts.history` | GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/history` | `client.VirtualAccounts.ListHistory` / `client.VirtualAccounts.AllHistory` | Go takes `virtualaccounts.HistoryListParams` and adds the `AllHistory` iterator. |
| `virtualAccounts.historyAll` | GET | `/virtual_accounts/history` | `client.VirtualAccounts.ListHistoryAcrossCustomers` / `client.VirtualAccounts.AllHistoryAcrossCustomers` | Go takes `virtualaccounts.HistoryAcrossCustomersListParams`, whose `UpdatedAfter` and `UpdatedBefore` are `time.Time` sent as `updated_after_ms` and `updated_before_ms` (TS: numbers in ms). Go refuses more than one of `starting_after`, `ending_before`, `updated_after_ms` and `updated_before_ms` locally ([CD-69](CONTRACT-DECISIONS.md)). |
| `virtualAccounts.simulateDeposit` | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/simulate_deposit` | `client.VirtualAccounts.SimulateDeposit` | Undocumented route ([CD-3](CONTRACT-DECISIONS.md)). TS returns `unknown`. Go returns `*virtualaccounts.SimulateDepositResult` with `Success` and `Message` and no deposit id; read the history for the `funds_received` event ([CD-67](CONTRACT-DECISIONS.md)). Go takes `virtualaccounts.SimulateDepositParams` and refuses an amount that is not positive. On a live client Go returns `shared.ErrSandboxOnly` before any request ([CD-26](CONTRACT-DECISIONS.md)), where TS throws a `TypeError`. |

## transfers

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `transfers.create` | POST | `/transfers` | `client.Transfers.Create` | — |
| `transfers.dryRun` | POST | `/transfers` | `client.Transfers.DryRun` | TS returns `unknown`. Go returns `*transfers.DryRunResult` (`State` and `Notes`), not a transfer; an invalid route returns `*shared.APIError` ([CD-76](CONTRACT-DECISIONS.md)). Both add `"dry_run":true` to a copy of the params. Both need a key separate from the real create's: the SDK cannot enforce it ([CD-76](CONTRACT-DECISIONS.md)). |
| `transfers.get` | GET | `/transfers/{transferID}` | `client.Transfers.Get` | — |
| `transfers.list` | GET | `/transfers` | `client.Transfers.List` / `client.Transfers.All` | Go takes `transfers.ListParams` (cursor params plus filters) and adds the `All` iterator ([CD-25](CONTRACT-DECISIONS.md)). `UpdatedAfter` and `UpdatedBefore` are `time.Time`, sent as `updated_after_ms` and `updated_before_ms` (TS: numbers in ms). Go refuses more than one of `starting_after`, `ending_before`, `updated_after_ms` and `updated_before_ms` locally ([CD-77](CONTRACT-DECISIONS.md)). |
| `transfers.delete` | DELETE | `/transfers/{transferID}` | `client.Transfers.Delete` | TS returns `BridgeTransfer` or `undefined`, `undefined` on an empty body. Go always returns a non-nil `*transfers.Transfer` on success: on an empty body or `{}` it has zero fields and its `RawJSON()` is empty or `{}` ([CD-6](CONTRACT-DECISIONS.md), [CD-82](CONTRACT-DECISIONS.md)). The body `{}` was observed in sandbox on 2026-12-06, also on a repeated delete ([CD-82](CONTRACT-DECISIONS.md)): call `Get` for the state. |

## webhooks

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `webhooks.create` | POST | `/webhooks` | `client.Webhooks.Create` | Go takes `webhooks.CreateParams` and refuses a URL that is not an absolute https URL with a host before any request. |
| `webhooks.update` | PUT | `/webhooks/{webhookID}` | `client.Webhooks.Update` | Go takes `webhooks.UpdateParams` and refuses params with no field set. A nil `EventCategories` is not sent; a non-nil empty one is sent as `[]` (WHM-03), which Bridge refused, observed in sandbox on 2026-12-11 ([CD-101](CONTRACT-DECISIONS.md)). |
| `webhooks.list` | GET | `/webhooks` | `client.Webhooks.List` | No cursor and no `All` in Go. Bridge sent no `count`, observed in sandbox on 2026-12-11, so `Count` is 0 ([CD-100](CONTRACT-DECISIONS.md)). |
| `webhooks.logs` | GET | `/webhooks/{webhookID}/logs` | `client.Webhooks.ListLogs` | Go returns `*shared.Page[webhooks.DeliveryLog]`, with no cursor and no `All` ([CD-103](CONTRACT-DECISIONS.md)). |
| `webhooks.send` | POST | `/webhooks/{webhookID}/send` | `client.Webhooks.Send` | TS passes a bare `eventId` and returns `unknown`. Go takes `webhooks.SendParams{EventID}`, refuses a blank event id, and returns `*webhooks.SendResult` with Bridge's `Message`, which does not confirm delivery. The key is required: observed in sandbox on 2026-12-12, the route refused a request without one ([CD-104](CONTRACT-DECISIONS.md)). |
| `webhooks.delete` | DELETE | `/webhooks/{webhookID}` | `client.Webhooks.Delete` | TS returns `BridgeWebhookEndpoint` or `undefined`, `undefined` on an empty body. Go always returns a non-nil `*webhooks.Endpoint` on success, with zero fields on an empty body. Observed in sandbox on 2026-12-11, Bridge answered the deleted endpoint with status `deleted` ([CD-102](CONTRACT-DECISIONS.md)). |

## exchangeRates

| Blinx method | HTTP method | Path | Go SDK method | Semantic differences |
|---|---|---|---|---|
| `exchangeRates.get` | GET | `/exchange_rates` | `client.ExchangeRates.Get` | TS takes `from, to` strings. Go takes `shared.Currency` values (`shared.CurrencyUSD`, ...) and returns `*exchangerates.Rate` with `shared.Amount` rates. Go checks no pair and refuses only a blank currency ([CD-20](CONTRACT-DECISIONS.md)). |

## Cross-cutting differences

These hold for every method above and are not repeated in the rows.

- **Arguments.** Every Go method takes a `context.Context` first, then the
  path ids, then the params. A POST takes its key last, as a typed
  `shared.IdempotencyKey` (TS: a string). The SDK never generates a key;
  build it as the facade's `bridgeIdempotencyKey` does. A blank key returns
  `shared.ErrIdempotencyKeyRequired` before any request. GET, PUT, DELETE and
  `externalAccounts.verify` take no key, as in TS.
- **Params.** Request bodies and queries are Go params structs (or params
  interfaces for customers), not object literals. Their `Validate` runs
  before any request. Params naming is recorded in
  [CD-29](CONTRACT-DECISIONS.md).
- **Errors.** Go returns errors; it never throws. A local refusal returns a
  `*shared.ValidationError` or a sentinel (`shared.ErrSandboxOnly`,
  `shared.ErrIdempotencyKeyRequired`, and at construction
  `shared.ErrAPIKeyRequired` and `shared.ErrKeyHostMismatch`) before any
  I/O. A status of 300 or above returns `*shared.APIError`
  ([CD-11](CONTRACT-DECISIONS.md), [CD-15](CONTRACT-DECISIONS.md)). A 2xx or
  5xx body that cannot be read or decoded returns
  `*shared.UnreadableResponseError`. The TS facade throws a `BridgeApiError`
  for HTTP errors, an unparseable body and the constructor's key checks, and
  a `TypeError` for local refusals.
- **Path segments.** Both refuse a blank id, `.` and `..`. Go also refuses
  an id containing `/`, literally or percent-encoded, with a
  `*shared.ValidationError`, and its transport refuses a segment that
  unescapes to a control character. The TS `seg` lets both through,
  percent-encoded.
- **Lists.** Lists return `*shared.Page[T]` with `Count` and `Data` only.
  There is no `has_more`, and `Count` is the page size, not a total
  ([CD-25](CONTRACT-DECISIONS.md)). Unlike the TS `BridgeList`, the page
  keeps no other envelope keys.
- **Query order.** Queries are built from `url.Values`, so parameters are
  encoded sorted by key, not in TS insertion order.
- **Sandbox only.** Every `simulate_*` path is refused on a live client with
  `shared.ErrSandboxOnly` before any request
  ([CD-26](CONTRACT-DECISIONS.md)). The TS facade checks only the two
  `simulateDeposit` methods.
- **Escape hatch.** `Client.Do` calls any endpoint the SDK does not wrap,
  through the same guarded transport ([CD-24](CONTRACT-DECISIONS.md)).

## Conclusion

Every one of the 41 facade methods has a Go SDK method, and no facade method
has a gap. The port needs no SDK changes: it adapts call sites to the
differences above.
