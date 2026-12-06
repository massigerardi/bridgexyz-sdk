# Changelog

All notable changes to this project are documented in this file. The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Module `github.com/massigerardi/bridge-sdk` on Go 1.26 with `shopspring/decimal` v1.6.0 as its only runtime dependency, golangci-lint config and CI on Go 1.26 and 1.27 (FND-01).
- `AGENTS.md` with the package layout, naming grammar, import direction, fixture rules and sandbox test rules, enforced by an import-direction test (FND-02).
- Vendored Bridge OpenAPI spec pinned by date and SHA-256, and `docs/SCHEMA-MAP.md` mapping every in-scope operation to its Go package and method (SPEC-01).
- `docs/CONTRACT-DECISIONS.md`, the log of spec-versus-sandbox disagreements and the SDK's chosen behaviour (SPEC-02).
- Manual spec drift check `go run ./internal/cmd/specdrift`, which exits 1 only when in-scope paths or schemas change (SPEC-03).
- Typed errors: `*shared.APIError` whose `Error()` never shows Bridge's message or body, predicates such as `IsNotFound` and `IsIdempotencyConflict`, sentinel errors, `*shared.ValidationError` and `*shared.UnreadableResponseError` (FND-04).
- `bridge.New` key/host guard (`ErrAPIKeyRequired`, `ErrKeyHostMismatch`), `bridge.Version` in the `User-Agent`, no base-URL option, redirects never followed and response bodies capped at 10 MiB (FND-03).
- Value types in `shared`: string-encoded `Amount` that keeps the caller's scale, `Timestamp`, `Date`, `Nullable[T]` and `IdempotencyKey` (FND-05).
- Open cross-service enums such as `Currency`, `PaymentRail`, `Chain` and `Endorsement` with `IsKnown()`, and a `shared.Address` that never prints its contents (FND-06).
- Path segments are validated and escaped before any request, and queries are built from `url.Values` with undefined filters omitted (FND-07).
- One transport choke point: every POST needs a caller-supplied idempotency key, the external-account verify POST never sends one, bodiless POSTs send a key and no body, and the SDK never retries (FND-08).
- `simulate_*` requests are refused on a live client with `shared.ErrSandboxOnly` before any network call (FND-09).
- Offline test harness: a fake Bridge server with its own header rules, a fixture scrub tool, a fixture leak scan and the Phase 1 error fixtures (FND-11).
- Opt-in sandbox test harness gated by `BRIDGE_SANDBOX=1` (and `BRIDGE_SANDBOX_WRITE=1` for state-changing tests), with `.env.test` loading and a committed `.env.test.example` (FND-12).
- Root `Client` pre-wired with all 12 service fields, each backed by its own package (FND-14).
- `RawJSON()` on response types gives the raw bytes for fields the SDK does not model yet, and those bytes never print (FND-16).
- `shared.Page[T]`, `shared.CursorParams` with local validation and the `pagination.All` iterator with Bridge's stop rules (FND-13).
- `Client.Do` calls any Bridge endpoint through the same guarded transport, and path segments that unescape to control characters are refused (FND-15).
- Clients, idempotency keys, errors, addresses and raw JSON never print secrets or PII under any fmt verb or slog handler, and transport errors never echo a query (FND-10).
- `ExchangeRates.Get` returns Bridge's indicative rate for a currency pair with `UpdatedAt` and `RawJSON()`, and an opt-in sandbox gate test, and `.env.test` can no longer open the sandbox gates (FX-01).
- `webhook.ParsePublicKey` reads a Bridge endpoint's public key (SPKI or PKCS#1 PEM, literal `\n` escapes accepted), and `webhook.NewVerifier` holds several keys so endpoints can rotate, failing closed without one (WHK-01).
- `Verifier.Verify` checks Bridge's `X-Webhook-Signature` (RSA PKCS#1 v1.5 over the double SHA-256 Go needs) on the raw body, proven against a real Bridge signature and an openssl vector (WHK-02).
- Deliveries whose timestamp is more than 10 minutes (configurable with `webhook.WithTolerance`) from now, in either direction, are rejected with `ErrStaleTimestamp` (WHK-03).
- `Verifier.ConstructEvent` returns a verified `*webhook.Event` with an open `Category`, the raw `Type` and `Action()`, and the event never prints its object under any fmt verb or slog handler (WHK-04).
- `webhook.DecodeObject[T]` decodes a verified event's object into an SDK resource type with `RawJSON()` attached, and its godoc maps each event category to its SDK type (WHK-05).
- `webhook/webhooktest` signs test deliveries for integrators' handler tests (`GenerateKey`, `Signature`, `NewRequest`), and its signer is checked against an openssl-generated vector (WHK-07).
- `Verifier.Handler` serves verified events to a callback, answering 401, 400, 405, 413 and 500 with generic bodies, and `webhook.WithErrorHandler` reports every rejection (WHK-06).
- `webhook.ErrNoKeys` reports a Verifier without keys: `NewVerifier` returns it for an empty key list, `Verify` for a zero Verifier, and `Verifier.Handler` answers it with 401 (WHK-06).
- `shared.KYCStatus` with every spec KYC status, `IsKnown()` and `IsTerminal()` (approved, rejected and offboarded), shared by customers and KYC links (FND-17).
- Service methods refuse an id that contains `/`, literally or percent-encoded, with `*shared.ValidationError` before any request (FND-18).
- The fixture scrub tool keeps onboarding enum values and removes personal names from messages, and the leak scan catches personal names in sandbox and error fixtures (FND-19).
- `shared.IdentifyingInformation`, `shared.Document` and `shared.PlaceOfBirth`, with every spec identification type and document purpose as constants, structural `Validate` and `shared.IsCountryCode`, shared by customers and associated persons and never printed (FND-20).
- `Customers.SimulateKYCApproval` approves a sandbox customer and returns its own result type, refused on a live client, and `sandboxtest.ApprovedCustomer` gives sandbox tests an approved customer (CUS-08).
- `KYCLinks.Create` creates a hosted KYC link and returns a `KYCLink` with typed KYC and ToS statuses that never prints its URLs (KYC-01).
- `Customers.Create` creates an individual customer from `CreateIndividualParams`, writing `type` itself, sending only the fields set and refusing malformed params before any request, and returns a `Customer` that never prints personal data (CUS-01).
- `AssociatedPersons.Create` adds an associated person to a business customer, always sending the ownership, control and signer flags, and `AssociatedPerson` never prints personal data (APR-02).
- `KYCLinks.Get` reads a KYC link by id with its KYC and ToS statuses (KYC-02).
- `Customers.List` and `Customers.All` list and iterate customers, optionally by email, with Bridge's cursor rules (CUS-03).
- `Customers.Get` returns a customer with its status, endorsements and their requirements, deprecated fields and sandbox-observed fields, and never prints its ToS link, addresses or associated persons' emails (CUS-02).
- `Customers.CreateTosLink` and `Customers.GetTosAcceptanceLink` return ToS links as a `Link` that never prints its URL (CUS-06).
- `Customers.Delete` deletes a customer and returns the deleted `Customer` (CUS-05).
- `customers.Status.IsTerminal()` reports that a customer's onboarding reached an outcome (active, rejected or offboarded), matching `shared.KYCStatus.IsTerminal()`; only `StatusActive` and `KYCStatusApproved` mean approved (CUS-09).
- `Customers.GetKYCLink` returns a customer's hosted KYC link with optional endorsement, redirect URI and dedicated parameters (CUS-07).
- `CreateIndividualParams` covers every property of Bridge's individual payload, including transliterated names and address, questionnaire answers as open enums, nationalities, place of birth, liveness selfies and verification timestamps (CUS-10).
- `AssociatedPersons.List` lists a business customer's associated persons (APR-01).
- `Customers.Create` also creates business customers from `CreateBusinessParams`, with associated persons whose ownership, control and signer flags are always sent (CUS-11).
- `AssociatedPersons.Get` and `AssociatedPersons.GetByID` read an associated person through the customer-scoped or the top-level route (APR-03).
- `AssociatedPersons.Update` and `AssociatedPersons.UpdateByID` change only the fields set in `UpdateParams`, through the customer-scoped and top-level routes, and `UpdateParams` never prints personal data (APR-04).
- `Customers.Update` updates any subset of an individual's or business's fields, never sending unset fields or `type`, and clears `middle_name` with `shared.Null` (CUS-04).
- `AssociatedPersons.Delete` and `AssociatedPersons.DeleteByID` delete an associated person through the customer-scoped or the top-level route (APR-05).
- `CreateBusinessParams` covers every property of Bridge's business payload, including KYB questionnaire answers as open enums, publicly traded listings, regulated activity and verification timestamps (CUS-12).
- `KYCLinks.List` and `KYCLinks.All` list and iterate KYC links by customer or email (KYC-03).
- List pages (`shared.Page[T]`) log their count and each item through the item's own `LogValue`, so `customers`, `associatedpersons` and `kyclinks` list pages never print PII under slog's JSON handler (T-03-48).
- The sandbox approved customer helper creates its customer with a residential address, so account sandbox tests can run on it (FND-21).
- The fixture scrub tool keeps account enum values, fee percentages and alpha-3 country codes, and the leak scan catches account owner, holder, beneficiary, sender, originator and recipient names (FND-22).
- `shared.Receipt`, `shared.DeveloperRejection` and `shared.TransferRailReference` for virtual account events and transfers, which never print amounts, hashes, URLs, bank details or reference ids, plus `shared.ChainMonad`, `shared.PaymentRailRTP` and `shared.PaymentRailPrefunded` (FND-23).
- `ExternalAccounts.Create` creates US, IBAN, SWIFT, CLABE, Pix (key and BR code), UK, Bre-B and Colombian bank transfer accounts from one typed params struct each, writes `account_type` and `currency` itself, and never prints account data (EXT-01).
- `Wallets.Create` creates a custodial wallet on a chain and returns it with balances as `Amount`, never printing them (WAL-01).
- `ExternalAccounts.Get` returns an external account with its type-specific details, `active` and `deactivation_reason`, never holding a full account number in a typed field (EXT-02).
- `ExternalAccounts.List`, `All`, `ListAcrossCustomers` and `AllAcrossCustomers` list one customer's or every customer's external accounts a page at a time or through iterators (EXT-03).
- `ExternalAccounts.Delete` deletes an external account (EXT-05).
- `ExternalAccounts.Deactivate` and `Reactivate` pause and resume an external account's use for payouts (EXT-06).
- `ExternalAccounts.Update` changes an external account's address or US account details with partial params, and `UpdateParams` never prints account or address data (EXT-04).
- `Wallets.SimulateDeposit` credits a sandbox wallet with test funds and is refused on a live client (WAL-06).
- `ExternalAccounts.Verify` starts an account name check with no key or body, returns the verification result, and reports a running check as `IsConflict` (EXT-07).
- `Wallets.Get` and `Wallets.GetByID` return a wallet with its live balances as `Amount` (WAL-02).
- `Wallets.GetTotalBalances` returns the balance per currency and chain across all wallets, never printing balances (WAL-04).
- `Wallets.List`, `All`, `ListAcrossCustomers` and `AllAcrossCustomers` list one customer's or every customer's wallets a page at a time or through iterators, never printing balances (WAL-03).
- `Wallets.ListHistory` and `AllHistory` return a wallet's deposits, withdrawals and returns with an optional time window, never printing amounts (WAL-05).
- `VirtualAccounts.Create` creates a virtual account with source currency, destination and developer fee or fee config, and returns deposit instructions for every currency without ever printing them (VAC-01).
- `VirtualAccounts.Get` returns a virtual account with its status, deposit instructions and destination (VAC-02).
- `VirtualAccounts.List`, `All`, `ListAcrossCustomers` and `AllAcrossCustomers` list one customer's or every customer's virtual accounts by status, a page at a time or through iterators (VAC-03).
