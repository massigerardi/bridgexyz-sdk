# Requirements: Bridge Go SDK

**Defined:** 2026-12-01
**Core Value:** Every SDK call works against the real Bridge sandbox (`https://api.sandbox.bridge.xyz/v0`): auth, idempotency, paths and request/response shapes match what Bridge actually accepts and returns.

## Definition of Done (applies to every endpoint requirement)

The software factory builds one requirement per job. An endpoint requirement is done only when all of these hold:

1. The method and its types have godoc. Names follow the `AGENTS.md` grammar (`List` / `ListForCustomer` / `ListAcrossCustomers`, `All` iterators, `<Resource><Action>Params`, enum constants prefixed with their type).
2. An offline unit test decodes a **literal JSON fixture** (a verbatim spec example under `testdata/spec/` or a scrubbed sandbox capture under `testdata/sandbox/`) through the fake server. Method, path, query and request body bytes are asserted exactly, and the idempotency-key header is asserted present or absent per route. Tests never round-trip the SDK's own structs (no `json.Marshal(<sdk type>)` in fake-server handlers).
3. An opt-in sandbox test (`BRIDGE_SANDBOX=1`, plus `BRIDGE_SANDBOX_WRITE=1` when it changes state) passes locally against `https://api.sandbox.bridge.xyz/v0` with `.env.test` credentials. If the sandbox cannot exercise it, the reason is recorded in `docs/CONTRACT-DECISIONS.md`.
4. Any disagreement between the spec and the sandbox is recorded in `docs/CONTRACT-DECISIONS.md`, with the behaviour the SDK chose.
5. `go build ./...`, `go vet ./...`, `golangci-lint run` and `go test ./...` (offline) pass.
6. A `CHANGELOG.md` `[Unreleased]` entry is added.

## v1 Requirements

Requirements for the first public release (v0.x tag). Each one maps to a roadmap phase.

### Spec & Contract

- [x] **SPEC-01**: Maintainer can find the public Bridge OpenAPI spec vendored at `spec/bridge-openapi.json`, pinned by fetch date and SHA-256 in `spec/README.md` together with its source URL. `docs/SCHEMA-MAP.md` maps every in-scope operation to its method, path, spec component, Go package, Go method and Blinx facade method, if any.
- [x] **SPEC-02**: Maintainer can consult `docs/CONTRACT-DECISIONS.md`, a log of every spec-vs-sandbox disagreement with the chosen SDK behaviour and a "sandbox-verified" column. It is seeded with the known ones: keyless `verify`, undocumented `simulate_deposit`, `payment_rails` as an array, the simulate KYC approval response shape, the empty DELETE transfer body, the `event_type` prefix form, the malformed drain, balance and prefunded-history list schemas, the 200 vs 201 success codes, and the idempotency key retention window.
- [x] **SPEC-03**: Maintainer can run a spec drift script (`go run ./internal/cmd/specdrift` or `scripts/specdrift`). It fetches the current `latest.json`, compares it with the vendored copy by SHA-256, and reports added, removed and changed paths and schemas in the in-scope groups. It exits non-zero on drift.

### Foundations

- [x] **FND-01**: The module `github.com/massigerardi/bridgexyz-sdk` declares `go 1.26` and depends on `github.com/shopspring/decimal` v1.6.0 as its only runtime dependency. Build, vet and offline tests pass on Go 1.26 and 1.27. `.golangci.yml` (v2.15) bans `http.DefaultClient` and the decimal package's global settings.
- [x] **FND-02**: Factory agents can read a tracked `AGENTS.md` with the package layout (one package per Bridge docs group, plus `shared`, `internal/*`, `webhook`), the naming grammar, the import direction (`root → services → internal → shared`, `webhook → shared` only), the fixture rules and the sandbox test rules.
- [x] **FND-03**: Developer creates a client with `bridge.New(apiKey, opts...) (*Client, error)`. `WithSandbox()` targets `https://api.sandbox.bridge.xyz/v0`, and the live host is the default. There is no base-URL option anywhere, even internally. `New` refuses, before any network call, a blank key, an `sk-test` key on the live host, or a non-`sk-test` key on the sandbox host. `WithHTTPClient` copies the caller's client. The default client has a timeout. The SDK sends `Api-Key` and a versioned `User-Agent`, never follows redirects (so `Api-Key` cannot leak to another host), and caps response bodies at 10 MiB.
- [x] **FND-04**: Developer gets `*shared.APIError{StatusCode, Code, Message, Source, RequestID, RetryAfter, RawBody, Method, Path}` for HTTP ≥ 400. It decodes all of Bridge's error envelope shapes (including `source.key` as an object or a string). `Error()` includes the method, path, status, code and request id, and **never** Bridge's message or the body. Developer also gets `*shared.ValidationError` for local validation failures and `*shared.UnreadableResponseError` when a 2xx/5xx body cannot be read (the write may have landed). Predicates `IsNotFound`, `IsUnauthorized`, `IsConflict`, `IsRateLimited`, `IsValidation` and `IsIdempotencyConflict` (Bridge's `Bad Idempotency Key` 422) work on wrapped errors.
- [x] **FND-05**: Developer works with SDK-owned value types in `shared`. `Amount` wraps `decimal.Decimal`, always encodes as a JSON string that keeps the caller's scale, decodes strings and numbers, and is unaffected by the decimal package's global settings. `Timestamp` decodes RFC 3339 and Unix-millisecond values. `Date` handles `yyyy-mm-dd`. `Nullable[T]` can send an explicit `null` for fields documented as clearable. Optional request amounts use `*Amount`.
- [x] **FND-06**: Every cross-service enum (`Currency`, `PaymentRail`, `Chain`, `Endorsement`, account and status types used by more than one group) and the `Address` type are pre-seeded in `shared` from the schema map. Every status type is an open string type with type-prefixed constants. Unknown values decode without error, and `IsKnown()` reports them.
- [x] **FND-07**: Every caller-supplied path segment goes through one validator that refuses blank, `.` and `..` ids with a `*ValidationError` before any network call, and escapes the rest. Paths are never built with `url.JoinPath`. Queries are built with `url.Values` (array queries such as `deposit_ids[]` included). Undefined filters are omitted.
- [x] **FND-08**: Every request goes through one transport function. A POST requires a caller-supplied `shared.IdempotencyKey`, and a blank key is refused before any network call. POSTs on an anchored keyless allowlist (`/customers/{id}/external_accounts/{id}/verify`) can never send one. Bodiless keyed POSTs (`deactivate`, `reactivate`, `simulate_kyc_approval`, `tos_links`, `execute`) send a key and no body. GET, PUT and DELETE never send a key. The SDK has no retry loop. The godoc states that Go's `net/http` may re-send a keyed POST on a dead keep-alive connection.
- [x] **FND-09**: Any request whose path contains a `simulate_*` segment is refused synchronously on a live-host client, before any network call. This holds for service methods and for `Client.Do` alike.
- [x] **FND-10**: `Client`, `IdempotencyKey`-bearing params and every type carrying credentials or PII (API key, identity data, bank and account numbers, addresses) never print it through `%v`, `%+v`, `%#v`, `slog` or a wrapped `*url.Error`. A test checks each formatter for each such type.
- [x] **FND-11**: Offline test harness: `internal/fakeserver` serves literal JSON fixtures through an `http.RoundTripper` that rewrites the host (and asserts it was the real Bridge host). It checks the header rules (Api-Key, Idempotency-Key present or absent per route, no body on bodiless POSTs) with its own independent rule table. The pattern is documented in `AGENTS.md`.
- [x] **FND-12**: Sandbox test harness: `internal/dotenv` loads `.env.test`, and variables already set in the environment win. Sandbox tests run only with `BRIDGE_SANDBOX=1` (state-changing tests also need `BRIDGE_SANDBOX_WRITE=1`) and skip with a clear message otherwise. Helpers generate unique idempotency keys and emails. `.env.test.example` is committed and `.env.test` is gitignored.
- [x] **FND-13**: Developer gets list responses as `shared.Page[T]{Count, Data}` (no `HasMore`: Bridge has none) with cursor params (`Limit`, `StartingAfter`, `EndingBefore`, mutually exclusive cursors validated locally). `internal/pagination.All[T]` yields an `iter.Seq2[T, error]`. It sends `limit` explicitly, stops on a short or empty page, detects a stalled cursor, and refuses filters that Bridge forbids combining with cursors on that endpoint.
- [x] **FND-14**: The root `Client` is pre-wired with all 12 service fields (`Customers`, `AssociatedPersons`, `KYCLinks`, `ExternalAccounts`, `Wallets`, `VirtualAccounts`, `Transfers`, `LiquidationAddresses`, `StaticMemos`, `PrefundedAccounts`, `ExchangeRates`, `Webhooks`), each backed by a stub package, so later service jobs never edit `bridge.go`.
- [x] **FND-15**: Developer can call any endpoint through `Client.Do(ctx, method, path, body, idempotencyKey, out)`. It goes through the same transport, so the host guard, idempotency rules, keyless allowlist, simulate refusal and path validation all apply.
- [x] **FND-16**: Developer can read the raw JSON bytes of any decoded response (for example through a `RawJSON()` accessor on response types, or a `shared.Raw` field). This gives access to fields the SDK does not model yet, and those bytes are never included in `Error()` or any formatter output.
- [x] **FND-17**: Developer can check a KYC status with `shared.KYCStatus`, an open string enum with the ten spec `KycStatus` values as type-prefixed constants, `IsKnown()` and `IsTerminal()` (true for `approved`, `rejected` and `offboarded`; `paused` and `deposits_restricted` are not terminal). `customers` and `kyclinks` share it, and the customer and KYC terminal sets are recorded in `CONTRACT-DECISIONS.md`.
- [x] **FND-18**: `request.PathSegment` also refuses, with a `*ValidationError` before any network call, an id that contains `/` literally or once percent-decoded, so no service method can be pointed at another path (01-SECURITY residual R1).
- [x] **FND-19**: The fixture scrub tool keeps onboarding enum values (endorsement names, ToS status, capability states, requirement names) and replaces personal names inside `message` text. `TestFixtureLeakScan` also fails on personal names in name fields and messages under `testdata/sandbox/` and `testdata/errors/`, and allowlists with reasons the verbatim spec examples the onboarding services use (01-SECURITY residual R5).
- [x] **FND-20**: Developer builds the identity inputs customers and associated persons share from `shared` types: `IdentifyingInformation` with the open `IdentificationType` enum (every spec value as a constant), `Document` with the open `DocumentPurpose` enum, and `PlaceOfBirth`. Each checks its required parts and never prints its contents through any fmt verb or slog.
- [x] **FND-21**: `sandboxtest.ApprovedCustomer(t)` creates its individual with a residential address (`1 Test Street`, `San Francisco`, subdivision `CA`, `94105`, `USA`, the shape Phase 3 proved in the sandbox) and still reaches `active` after the simulated approval, so external account and virtual account sandbox tests are not refused for missing address data. No endorsement beyond `base` is added, and the changed body is recorded in `CONTRACT-DECISIONS.md`.
- [x] **FND-22**: The fixture scrub tool keeps the account enum values Phase 4 tests assert on (`account_type`, `account_owner_type`, `checking_or_savings`, `deactivation_reason`, `match_level` and `document_type` as lowercase identifiers, `*_percent` values, and ISO alpha-3 `country` codes) and still replaces every account number, IBAN, name and address. `TestFixtureLeakScan` also fails on account owner, holder, beneficiary, sender, originator and recipient names under `testdata/sandbox/` and `testdata/errors/`, and allowlists with reasons the verbatim spec examples `spec/externalaccounts/create_us.json` and `spec/virtualaccounts/create_gb.json`.
- [x] **FND-23**: Developer finds the account-phase shared types in `shared`: `ChainMonad`, `PaymentRailRTP` and `PaymentRailPrefunded` (the `prefunded` rail comes from a field description, not an enum), with `docs/SCHEMA-MAP.md` rows for `BridgeWalletChain` and the virtual account rail schemas; and `Receipt`, `TransferRailReference` and `DeveloperRejection`, which virtual account events and Phase 5 transfers share, decoded with `Amount` fields and never printing amounts, hashes, URLs, bank details or reference ids through any fmt verb or slog.

### Exchange Rates

- [x] **FX-01**: Developer can get the indicative exchange rate for a currency pair (`GET /exchange_rates?from=&to=`), with `midmarket_rate`, `buy_rate` and `sell_rate` as `Amount` and `updated_at` as `Timestamp`. A sandbox test proves the full transport path end to end. This is the foundations gate.

### Webhooks: Incoming

- [x] **WHK-01**: Developer can parse a webhook endpoint's public key with `webhook.ParsePublicKey` (SPKI PEM, with PKCS#1 fallback and literal-`\n` unescaping) and build a `webhook.Verifier` that holds several keys, for rotation.
- [x] **WHK-02**: `Verifier.Verify(header, rawBody)` parses `X-Webhook-Signature: t=<ms>,v0=<base64>` (split on the first `=`, several `v0` values allowed, strict base64). It checks RSA PKCS#1 v1.5 over `SHA256(SHA256("<t>." + rawBody))`, the double hash Go needs. It verifies the committed real-Bridge signature in `testdata/webhook/golden.json` over its committed digest (body withheld, D-01), accepts an openssl-generated vector through `Verify`, and rejects negative vectors: a single hash, a seconds timestamp, a re-serialized body, a wrong key.
- [x] **WHK-03**: `Verify` rejects deliveries whose `t` is outside a tolerance window (default 10 minutes, configurable), using an injectable clock.
- [x] **WHK-04**: Developer can decode a verified delivery into `*webhook.Event` (`event_id`, `event_sequence`, `event_category`, `event_type`, `event_object_id`, `event_object_status`, `event_object` as raw JSON, `event_object_changes`, `event_created_at`) with `ConstructEvent`. The event type is exposed both raw and with the `<category>.` prefix stripped, and never with a closed enum.
- [x] **WHK-05**: Developer can decode `event_object` into a resource type with `webhook.DecodeObject[T]`. Godoc maps each event category to its SDK type. The `webhook` package imports only `shared`.
- [x] **WHK-06**: Developer can mount `Verifier.Handler(func(context.Context, *webhook.Event) error)` as an `http.Handler`. It answers 401 for a missing or bad signature, 400 for a stale one, 413 for an oversize body, 500 when the callback returns an error, and 200 otherwise (405 for a non-POST, 400 for an undecodable verified envelope; `WithErrorHandler` reports every non-200).
- [x] **WHK-07**: Developer can sign test deliveries with `webhook/webhooktest` (`GenerateKey` for a cached throwaway 2048-bit key and its public PEM, `Signature(key, at, body)` for the header, `NewRequest` for a signed request). Its signer reproduces the committed openssl vector byte for byte, so it is not checked only against the SDK's own verifier.

### Customers

- [x] **CUS-01**: Developer can create an individual customer (`POST /customers`, required idempotency key) through `Customers.Create`, which takes any `CreateParams` and writes `type` itself. `CreateIndividualParams` covers names, email, phone, residential address, birth date, `signed_agreement_id`, endorsements, `has_accepted_terms_of_service`, identifying information, documents and `client_reference_id`. `Validate()` runs before any network call, and the returned `Customer` decodes its id, type, status, names, email, endorsements and timestamps.
- [x] **CUS-02**: Developer can get a customer by id (`GET /customers/{id}`) with its status, endorsements and requirements decoded.
- [x] **CUS-03**: Developer can list customers with an optional `email` filter and cursor params (`GET /customers`), and iterate all of them with `All`.
- [x] **CUS-04**: Developer can update any subset of a customer's fields (`PUT /customers/{id}`) with update params that are separate from create params and all optional, so unset fields are never sent. `middle_name` can be cleared with an explicit `null`.
- [x] **CUS-05**: Developer can delete a customer (`DELETE /customers/{id}`).
- [x] **CUS-06**: Developer can create a ToS link for a new customer (`POST /customers/tos_links`, bodiless and keyed) and get the ToS acceptance link of an existing customer (`GET /customers/{id}/tos_acceptance_link`).
- [x] **CUS-07**: Developer can get a customer's hosted KYC link (`GET /customers/{id}/kyc_link`) with the optional `endorsement`, `redirect_uri` and `dedicated` query params.
- [x] **CUS-08**: Developer can approve a customer's KYC in the sandbox (`POST /customers/{id}/simulate_kyc_approval`, bodiless and keyed, sandbox only), getting the `{success, customer_id, kyc_status, message}` response, not a `Customer`. A `sandboxtest.ApprovedCustomer(t)` helper, built on raw transport calls, gives later sandbox tests an approved customer.
- [x] **CUS-09**: Developer can check customer and KYC statuses with `IsKnown()` and `IsTerminal()`. `customers.Status` is terminal for `active`, `rejected` and `offboarded`, and `shared.KYCStatus` for `approved`, `rejected` and `offboarded`. Terminal means the onboarding outcome is reached, not that it is permanent. Both sets are recorded in `CONTRACT-DECISIONS.md`.
- [x] **CUS-10**: Developer can send every remaining property of the spec's individual payload with `CreateIndividualParams`: transliterated names and residential address, `account_purpose` and `account_purpose_other`, `employment_status`, `expected_monthly_payments_usd`, `acting_as_intermediary`, `most_recent_occupation`, `source_of_funds`, `nationality`, `nationalities`, `place_of_birth`, `liveness_check_selfies` and the `verified_database_at`, `verified_govid_at` and `verified_selfie_at` timestamps, with open enums for the listed values and structural checks in `Validate()`.
- [x] **CUS-11**: Developer can create a business customer through the same `Create` with `CreateBusinessParams`: legal and trade names, description, email, phone, business type, websites, registered and physical addresses, `signed_agreement_id`, endorsements, `has_accepted_terms_of_service`, identifying information, documents, incorporation date, `client_reference_id` and associated persons, whose ownership, control and signer flags are always sent (`false` included). `Validate()` runs before any network call.
- [x] **CUS-12**: Developer can send every remaining property of the spec's business payload with `CreateBusinessParams`: transliterated names and addresses, industry, publicly traded listings, ownership threshold, foreign tax registration, DAO and material intermediary ownership flags, revenue and payment estimates, prohibited-country and money-services answers, account purpose, high-risk activities, source of funds, compliance screening explanation, regulated activity, acting as intermediary and the verification timestamps, with open enums for the listed values and structural checks in `Validate()`.

### Associated Persons

- [x] **APR-01**: Developer can list a business customer's associated persons (`GET /customers/{id}/associated_persons`, a `{data}` envelope with no cursor).
- [x] **APR-02**: Developer can create an associated person (`POST /customers/{id}/associated_persons`, required key) with ownership, control and signer flags. `false` booleans are always sent.
- [x] **APR-03**: Developer can get an associated person, either scoped to a customer (`GET /customers/{id}/associated_persons/{apId}`) or by id alone (`GET /associated_persons/{apId}`).
- [x] **APR-04**: Developer can update any subset of an associated person's fields, either customer-scoped or top-level (`PUT /customers/{id}/associated_persons/{apId}`, `PUT /associated_persons/{apId}`). The update type is partial even though the spec reuses the full schema, because the sandbox accepts partial updates.
- [x] **APR-05**: Developer can delete an associated person, either customer-scoped or top-level (`DELETE /customers/{id}/associated_persons/{apId}`, `DELETE /associated_persons/{apId}`).

### KYC Links

- [x] **KYC-01**: Developer can create a KYC link (`POST /kyc_links`, required key) with email, type, endorsements, redirect URI and transliterated names, getting the KYC and ToS URLs and statuses.
- [x] **KYC-02**: Developer can get a KYC link by id (`GET /kyc_links/{id}`).
- [x] **KYC-03**: Developer can list KYC links filtered by `customer_id` or `email` with cursor params (`GET /kyc_links`), and iterate them with `All`.

### External Accounts

- [x] **EXT-01**: Developer can create an external account (`POST /customers/{id}/external_accounts`, required key) for every account type in the current spec: `us`, `iban`, `swift`, `clabe`, `pix` (key or BR code), `gb`, `bre_b`, `co_bank_transfer`. Each type has its own params, and `Validate()` checks the per-type required fields.
- [x] **EXT-02**: Developer can get an external account (`GET /customers/{id}/external_accounts/{eaId}`), with `active` and `deactivation_reason` decoded and full account numbers never stored or printed by the SDK.
- [x] **EXT-03**: Developer can list a customer's external accounts and all external accounts across customers with cursor params (`GET /customers/{id}/external_accounts`, `GET /external_accounts`), with `All` iterators.
- [x] **EXT-04**: Developer can update an external account's account and address details (`PUT /customers/{id}/external_accounts/{eaId}`) with partial update params.
- [x] **EXT-05**: Developer can delete an external account (`DELETE /customers/{id}/external_accounts/{eaId}`).
- [x] **EXT-06**: Developer can deactivate and reactivate an external account (`POST …/deactivate`, `POST …/reactivate`, both bodiless and keyed).
- [x] **EXT-07**: Developer can ask for an external account name check (`POST …/verify`), which is keyless and bodiless by construction. A 409 while a check is running surfaces as `IsConflict`.

### Wallets

- [x] **WAL-01**: Developer can create a Bridge custodial wallet for a customer on a chain (`POST /customers/{id}/wallets` with exactly `{chain}`, required key).
- [x] **WAL-02**: Developer can get a wallet with its live balances, either customer-scoped (`GET /customers/{id}/wallets/{wId}`) or by wallet id alone (`GET /wallets/{wId}`). Balances decode as `Amount`.
- [x] **WAL-03**: Developer can list a customer's wallets and all wallets with cursor params (`GET /customers/{id}/wallets`, `GET /wallets`), with `All` iterators.
- [x] **WAL-04**: Developer can get total balances across all wallets (`GET /wallets/total_balances`, a bare JSON array).
- [x] **WAL-05**: Developer can get a wallet's history of deposits, withdrawals and returns (`GET /wallets/{wId}/history`) with an optional `starting_time`/`ending_time` window and cursor params. The event `type` is an open enum.
- [x] **WAL-06**: Developer can simulate a deposit into a wallet in the sandbox (`POST /customers/{id}/wallets/{wId}/simulate_deposit` with `{amount, currency}`, required key, sandbox only) and gets the wallet back. Godoc flags it as undocumented by Bridge. A `sandboxtest.FundedWallet(t)` helper, built on raw transport calls, gives later sandbox tests a funded `base` wallet and its customer.

### Virtual Accounts

- [x] **VAC-01**: Developer can create a virtual account (`POST /customers/{id}/virtual_accounts`, required key) with source currency, destination (currency, payment rail, address or Bridge wallet or prefunded account, memo) and optional developer fee. The deposit instructions are returned.
- [x] **VAC-02**: Developer can get a virtual account (`GET /customers/{id}/virtual_accounts/{vaId}`).
- [x] **VAC-03**: Developer can list a customer's virtual accounts and all virtual accounts, filtered by `status`, with cursor params (`GET /customers/{id}/virtual_accounts`, `GET /virtual_accounts`), with `All` iterators.
- [x] **VAC-04**: Developer can update a virtual account's destination, developer fee and fee config (`PUT /customers/{id}/virtual_accounts/{vaId}`) with partial update params.
- [x] **VAC-05**: Developer can deactivate and reactivate a virtual account (`POST …/deactivate`, `POST …/reactivate`, both bodiless and keyed).
- [x] **VAC-06**: Developer can get a virtual account's activity history (`GET /customers/{id}/virtual_accounts/{vaId}/history`) filtered by `deposit_id`, `deposit_ids[]`, `tx_hash` or `event_type`, with cursor params. The event `type` is an open enum, including `funds_below_threshold`.
- [x] **VAC-07**: Developer can get every customer's virtual account activity (`GET /virtual_accounts/history`) with the VAC-06 filters plus `updated_after_ms` / `updated_before_ms`. Bridge accepts at most one of `starting_after`, `ending_before`, `updated_after_ms` and `updated_before_ms`, so `Validate()` refuses more than one and `All` refuses the time filters.
- [x] **VAC-08**: Developer can simulate a fiat deposit into a virtual account in the sandbox (`POST …/simulate_deposit` with `{currency, amount}`, required key, sandbox only). Godoc flags it as undocumented, and the response shape is taken from a sandbox capture.
- [x] **VAC-09**: Developer can check virtual account status (`shared.VirtualAccountActivationStatus`: `activated`, `deactivated`) and the thirteen spec event types (`virtualaccounts.EventType`, `funds_below_threshold` included) with `IsKnown()`; unknown values decode without error.

### Transfers

- [x] **TRF-01**: Developer can create a transfer (`POST /transfers`, required key) with `on_behalf_of`, a typed source and destination (currency, payment rail, wallet, external account or address, references, SWIFT details), an optional amount, developer fee, features, return instructions and client reference id.
- [x] **TRF-02**: Developer can dry-run a transfer with `Transfers.DryRun`. It copies the params with `dry_run: true` (never changing the caller's value) and returns `DryRunResult{State, Notes}`, never a `*Transfer`. Godoc says the dry-run key must differ from the real create's key, because the reverse order (dry run after create) has not been tested in the sandbox.
- [x] **TRF-03**: Developer can get a transfer by id (`GET /transfers/{id}`), with `receipt`, `source_deposit_instructions` and the state decoded.
- [x] **TRF-04**: Developer can list transfers (`GET /transfers`) filtered by `tx_hash`, `state`, `template_id` and `updated_after_ms` / `updated_before_ms`, with cursor params. `All` refuses to combine cursors with the time filters (Bridge answers 400 on page 2).
- [x] **TRF-05**: Developer can list a customer's transfers (`GET /customers/{id}/transfers`) with the same filters and an `All` iterator.
- [x] **TRF-06**: Developer can update an `awaiting_funds` transfer's amount, developer fee or return instructions (`PUT /transfers/{id}`, which answers 201) with partial update params.
- [x] **TRF-07**: Developer can cancel an `awaiting_funds` transfer (`DELETE /transfers/{id}`). An empty 200 body is tolerated.
- [x] **TRF-08**: Developer can execute a transfer with a pending trade (`POST /transfers/{id}/execute`, bodiless and keyed).
- [x] **TRF-09**: Developer can list transfers with pending trades (`GET /transfers/pending`) with cursor params and an `All` iterator.
- [x] **TRF-10**: Developer can check `TransferState.IsTerminal()` and `IsKnown()` over the union of states from the spec, the docs and real webhook payloads. The terminal set follows Bridge's transfer-states docs (`error` is not terminal) and is recorded in `CONTRACT-DECISIONS.md`. Unknown states return `false` for both.

### Liquidation Addresses

- [x] **LIQ-01**: Developer can create a liquidation address (`POST /customers/{id}/liquidation_addresses`, required key) with chain, currency and a destination (external account, Bridge wallet, prefunded account or address), destination rail and currency, references, SWIFT details, developer fee and return address.
- [x] **LIQ-02**: Developer can get a liquidation address (`GET /customers/{id}/liquidation_addresses/{laId}`).
- [x] **LIQ-03**: Developer can list a customer's liquidation addresses and all of them with cursor params (`GET /customers/{id}/liquidation_addresses`, `GET /liquidation_addresses`), with `All` iterators.
- [x] **LIQ-04**: Developer can update a liquidation address's destination, fee, references and return instructions (`PUT /customers/{id}/liquidation_addresses/{laId}`) with partial params. SWIFT details and charge bearer can be reset with an explicit `null`.
- [x] **LIQ-05**: Developer can get a liquidation address's balances (`GET …/{laId}/balances`). It is marked `// Deprecated:` per the spec (callers use the drains route, LIQ-06). Its shape follows the spec example, because the sandbox refuses the route with 401 `not_allowed` (CD-90).
- [x] **LIQ-06**: Developer can list a liquidation address's drains (`GET …/{laId}/drains`) filtered by `tx_hash`, `drain_id` and updated time, with cursor params. The list shape is confirmed in the sandbox, because the spec schema is malformed.
- [x] **LIQ-07**: Developer can list drains across all liquidation addresses and pending drains (`GET /liquidation_addresses/drains`, `GET /liquidation_addresses/drains/pending`) with filters, cursor params and `All` iterators.
- [x] **LIQ-08**: Developer can execute a drain (`POST …/{laId}/drains/{drainId}/execute`, bodiless and keyed).
- [x] **LIQ-09**: Developer can check liquidation address state and `DrainState.IsTerminal()` / `IsKnown()` (open enums, terminal set recorded in `CONTRACT-DECISIONS.md`).

### Static Memos

- [x] **MEM-01**: Developer can create a static memo (`POST /customers/{id}/static_memos`, required key) with source and destination, getting the deposit instructions.
- [x] **MEM-02**: Developer can get a static memo (`GET /customers/{id}/static_memos/{smId}`).
- [x] **MEM-03**: Developer can list a customer's static memos and all static memos, filtered by `status`, with cursor params (`GET /customers/{id}/static_memos`, `GET /static_memos`), with `All` iterators.
- [x] **MEM-04**: Developer can update a static memo's destination and developer fee (`PUT /customers/{id}/static_memos/{smId}`) with partial params.
- [x] **MEM-05**: Developer can get a static memo's activity history and every customer's static memo history (`GET /customers/{id}/static_memos/{smId}/history`, `GET /static_memos/history`) filtered by deposit ids, tx hash and event type, with cursor params. The event type is an open enum.

### Prefunded Accounts

- [x] **PFA-01**: Developer can list prefunded accounts (`GET /prefunded_accounts`, a `{data}` envelope with no cursor), with `available_balance` as `Amount`.
- [x] **PFA-02**: Developer can get a prefunded account (`GET /prefunded_accounts/{paId}`).
- [x] **PFA-03**: Developer can get a prefunded account's funding history (`GET /prefunded_accounts/{paId}/history`) with cursor params. The list shape is confirmed in the sandbox, because the spec schema is malformed, and the event type is an open enum that allows values containing spaces (`refunded transfer`).

### Webhooks: Management

- [x] **WHM-01**: Developer can create a webhook endpoint (`POST /webhooks`, required key) with an https URL, event epoch and event categories, getting its `public_key` PEM. It feeds straight into `webhook.ParsePublicKey`.
- [x] **WHM-02**: Developer can list webhook endpoints (`GET /webhooks`, a `{data}` envelope with no cursor). There is no single-endpoint get, because Bridge has none.
- [x] **WHM-03**: Developer can update a webhook endpoint's URL, status (`active`, `disabled`) and event categories (`PUT /webhooks/{id}`). An empty category list is sent as `[]`, not omitted.
- [x] **WHM-04**: Developer can delete a webhook endpoint (`DELETE /webhooks/{id}`).
- [x] **WHM-05**: Developer can see a webhook endpoint's upcoming events and recent delivery logs (`GET /webhooks/{id}/events`, `GET /webhooks/{id}/logs`).
- [x] **WHM-06**: Developer can redeliver one event to a webhook endpoint (`POST /webhooks/{id}/send` with `{event_id}`). Whether Bridge accepts or refuses an idempotency key there is probed in the sandbox. The transport requires a key until the probe says otherwise, and the outcome is recorded in `CONTRACT-DECISIONS.md`.
- [x] **WHM-07**: Developer can list webhook events across endpoints (`GET /webhook_events`) filtered by category, with cursor params and an `All` iterator that respects the ascending `event_sequence` order.

### Release

- [x] **REL-01**: GitHub Actions CI runs build, vet, `go test -race` (offline), golangci-lint, govulncheck and an example build on Go 1.26 and 1.27 for every push and PR.
- [x] **REL-02**: Developer can run one example per service under `examples/<group>/` against the sandbox using `.env.test`.
- [x] **REL-03**: Developer can read a README with installation, a quickstart, the idempotency and sandbox guidance, and a coverage table listing every endpoint with its SDK method and sandbox-verified status.
- [x] **REL-04**: Every exported identifier has godoc. Sandbox observations are phrased as "observed in sandbox on <date>", never as guarantees about live behaviour.
- [x] **REL-05**: The repo has `CHANGELOG.md` (Keep a Changelog), `CONTRIBUTING.md` (with how to bootstrap sandbox tests), `LICENSE` and a version constant used in the `User-Agent`.
- [x] **REL-06**: Maintainer can read `docs/BLINX-PARITY.md`, which maps every Blinx facade method (41 methods, 40 endpoints) to its Go SDK method, with any semantic differences noted, so the TypeScript-to-Go port needs no SDK changes.
- [x] **REL-07**: Before the first public push, a leak scan confirms that no fixture under `testdata/` carries real customer data, keys or unredacted ids. The scan is allowlist-based and runs in CI. Then the v0.1.0 annotated tag is cut.

## v2 Requirements

Deferred to later releases. Tracked but not in the current roadmap.

### Remaining API surface

- **V2-01**: Static templates (`GET /transfers/static_templates`, `GET /customers/{id}/transfers/static_templates`)
- **V2-02**: Reference lists (`GET /lists/countries`, `GET /lists/occupation_codes`) and `GET /api_keys/whoami`
- **V2-03**: Cards (card accounts, cardholders, authorizations, transactions, withdrawals, statements, mobile wallet provisioning)
- **V2-04**: Developer fees and fee configurations (`/dev_fee_configs`, `/developer/*`, `/fees/configurations`, per-customer dev fee configs)
- **V2-05**: Plaid link requests and public-token exchange
- **V2-06**: Rewards, RFIs, travel rule data, crypto return policies, batch settlement schedules, fiat payout configuration, funds requests
- **V2-07**: Watermark-based paging (`updated_after_ms`) for endpoints where cursors and time filters are mutually exclusive

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| Automatic retries, rate limiting, caching | A transport-level retry cannot know whether a write landed. Callers retry with the same idempotency key, `ctx` and their own `*http.Client` |
| Auto-generated idempotency keys | Replays are safe only with deterministic, caller-owned keys |
| Base-URL override option | Would bypass the key/host guard. Tests inject an `http.RoundTripper` instead |
| OpenAPI code generation | The spec is often wrong (malformed lists, wrong enums, missing endpoints). A hand-written SDK built from sandbox evidence is the product |
| Closed enums | Bridge adds enum values without notice, and a closed enum would break decoding |
| Invented endpoints/fields (`has_more`, `GET /webhooks/{id}`) | They don't exist in Bridge's API |
| Polling or flow helpers (e.g. "wait until transfer completes") | Domain logic belongs to the caller. Webhooks are the event mechanism |
| Built-in logging or telemetry | A thin SDK does not emit logs. Callers wrap the `http.Client` |
| Live-host verification | No live key is available. Live behaviour is never asserted, only sandbox observations |
| A v1.0.0 stability promise | The first release is v0.x, while the remaining sections are still to come |

## Intra-phase Dependencies

Explicit for the factory queue (`A → B` means B needs A):

- `FND-01 → FND-02 → {SPEC-01, FND-04, FND-05, FND-07}`
- `SPEC-01 → FND-06` (enums are pre-seeded from the schema map); `FND-05 → FND-06`
- `{FND-04, FND-05, FND-07} → FND-08 → {FND-09, FND-10, FND-14, FND-11}`
- `FND-11 → FND-12`; `{FND-05, FND-11} → FND-13`; `FND-08 → {FND-15, FND-16}`
- `{FND-12, FND-14} → FX-01` (foundations gate); `FX-01 → every service requirement`
- `SPEC-01 → SPEC-02, SPEC-03`
- `{FND-04, FND-05} → WHK-01 → WHK-02 → {WHK-03, WHK-07}`; `WHK-02 → WHK-04 → WHK-05 → WHK-06`
- `{FND-17, FND-18, FND-19} → CUS-08 → {CUS-01, APR-02, KYC-01}`; `FND-17 → FND-20 → {CUS-01, APR-02}`; `CUS-01 → {CUS-02, CUS-03, CUS-05, CUS-06, CUS-09, CUS-10, CUS-11}`; `CUS-06 → CUS-07`; `{CUS-01, CUS-11} → CUS-04`; `CUS-11 → CUS-12`; `APR-02 → {APR-01, APR-03, APR-04, APR-05}`; `KYC-01 → {KYC-02, KYC-03}`
- `{FND-21, FND-22} → EXT-01 → {EXT-02, EXT-03, EXT-04, EXT-05, EXT-06}`; `EXT-02 → EXT-07`; `{FND-22, FND-23} → WAL-01 → WAL-06 → {WAL-02, WAL-03, WAL-04, WAL-05}`; `{FND-21, FND-22, FND-23} → VAC-01 → {VAC-02, VAC-03, VAC-04, VAC-05, VAC-08, VAC-09}`; `{VAC-08, VAC-09} → VAC-06 → VAC-07`
- `CUS-08 → sandbox tests of EXT-*, WAL-*, VAC-*, TRF-*, LIQ-*, MEM-*`
- `WAL-06 → TRF sandbox tests` (`sandboxtest.FundedWallet`, built on the simulated wallet deposit, is the proven money source); `EXT-01 → TRF off-ramp and LIQ-01 sandbox tests`
- `FND-13 → every List/All requirement`
- `WHM-01 → WHK end-to-end sample using a real endpoint public key` (optional)
- `REL-01..05 → REL-06 → REL-07` (tag last)

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| SPEC-01 | Phase 1 | Complete |
| SPEC-02 | Phase 1 | Complete |
| SPEC-03 | Phase 1 | Complete |
| FND-01 | Phase 1 | Complete |
| FND-02 | Phase 1 | Complete |
| FND-03 | Phase 1 | Complete |
| FND-04 | Phase 1 | Complete |
| FND-05 | Phase 1 | Complete |
| FND-06 | Phase 1 | Complete |
| FND-07 | Phase 1 | Complete |
| FND-08 | Phase 1 | Complete |
| FND-09 | Phase 1 | Complete |
| FND-10 | Phase 1 | Complete |
| FND-11 | Phase 1 | Complete |
| FND-12 | Phase 1 | Complete |
| FND-13 | Phase 1 | Complete |
| FND-14 | Phase 1 | Complete |
| FND-15 | Phase 1 | Complete |
| FND-16 | Phase 1 | Complete |
| FND-17 | Phase 3 | Complete |
| FND-18 | Phase 3 | Complete |
| FND-19 | Phase 3 | Complete |
| FND-20 | Phase 3 | Complete |
| FND-21 | Phase 4 | Complete |
| FND-22 | Phase 4 | Complete |
| FND-23 | Phase 4 | Complete |
| FX-01 | Phase 1 | Complete |
| WHK-01 | Phase 2 | Complete |
| WHK-02 | Phase 2 | Complete |
| WHK-03 | Phase 2 | Complete |
| WHK-04 | Phase 2 | Complete |
| WHK-05 | Phase 2 | Complete |
| WHK-06 | Phase 2 | Complete |
| WHK-07 | Phase 2 | Complete |
| CUS-01 | Phase 3 | Complete |
| CUS-02 | Phase 3 | Complete |
| CUS-03 | Phase 3 | Complete |
| CUS-04 | Phase 3 | Complete |
| CUS-05 | Phase 3 | Complete |
| CUS-06 | Phase 3 | Complete |
| CUS-07 | Phase 3 | Complete |
| CUS-08 | Phase 3 | Complete |
| CUS-09 | Phase 3 | Complete |
| CUS-10 | Phase 3 | Complete |
| CUS-11 | Phase 3 | Complete |
| CUS-12 | Phase 3 | Complete |
| APR-01 | Phase 3 | Complete |
| APR-02 | Phase 3 | Complete |
| APR-03 | Phase 3 | Complete |
| APR-04 | Phase 3 | Complete |
| APR-05 | Phase 3 | Complete |
| KYC-01 | Phase 3 | Complete |
| KYC-02 | Phase 3 | Complete |
| KYC-03 | Phase 3 | Complete |
| EXT-01 | Phase 4 | Complete |
| EXT-02 | Phase 4 | Complete |
| EXT-03 | Phase 4 | Complete |
| EXT-04 | Phase 4 | Complete |
| EXT-05 | Phase 4 | Complete |
| EXT-06 | Phase 4 | Complete |
| EXT-07 | Phase 4 | Complete |
| WAL-01 | Phase 4 | Complete |
| WAL-02 | Phase 4 | Complete |
| WAL-03 | Phase 4 | Complete |
| WAL-04 | Phase 4 | Complete |
| WAL-05 | Phase 4 | Complete |
| WAL-06 | Phase 4 | Complete |
| VAC-01 | Phase 4 | Complete |
| VAC-02 | Phase 4 | Complete |
| VAC-03 | Phase 4 | Complete |
| VAC-04 | Phase 4 | Complete |
| VAC-05 | Phase 4 | Complete |
| VAC-06 | Phase 4 | Complete |
| VAC-07 | Phase 4 | Complete |
| VAC-08 | Phase 4 | Complete |
| VAC-09 | Phase 4 | Complete |
| TRF-01 | Phase 5 | Complete |
| TRF-02 | Phase 5 | Complete |
| TRF-03 | Phase 5 | Complete |
| TRF-04 | Phase 5 | Complete |
| TRF-05 | Phase 5 | Complete |
| TRF-06 | Phase 5 | Complete |
| TRF-07 | Phase 5 | Complete |
| TRF-08 | Phase 5 | Complete |
| TRF-09 | Phase 5 | Complete |
| TRF-10 | Phase 5 | Complete |
| LIQ-01 | Phase 5 | Complete |
| LIQ-02 | Phase 5 | Complete |
| LIQ-03 | Phase 5 | Complete |
| LIQ-04 | Phase 5 | Complete |
| LIQ-05 | Phase 5 | Complete |
| LIQ-06 | Phase 5 | Complete |
| LIQ-07 | Phase 5 | Complete |
| LIQ-08 | Phase 5 | Complete |
| LIQ-09 | Phase 5 | Complete |
| MEM-01 | Phase 5 | Complete |
| MEM-02 | Phase 5 | Complete |
| MEM-03 | Phase 5 | Complete |
| MEM-04 | Phase 5 | Complete |
| MEM-05 | Phase 5 | Complete |
| PFA-01 | Phase 5 | Complete |
| PFA-02 | Phase 5 | Complete |
| PFA-03 | Phase 5 | Complete |
| WHM-01 | Phase 6 | Complete |
| WHM-02 | Phase 6 | Complete |
| WHM-03 | Phase 6 | Complete |
| WHM-04 | Phase 6 | Complete |
| WHM-05 | Phase 6 | Complete |
| WHM-06 | Phase 6 | Complete |
| WHM-07 | Phase 6 | Complete |
| REL-01 | Phase 7 | Complete |
| REL-02 | Phase 7 | Complete |
| REL-03 | Phase 7 | Complete |
| REL-04 | Phase 7 | Complete |
| REL-05 | Phase 7 | Complete |
| REL-06 | Phase 7 | Complete |
| REL-07 | Phase 7 | Complete |

**Coverage:**
- v1 requirements: 117 total
- Mapped to phases: 117
- Unmapped: 0

---
*Requirements defined: 2026-12-01*
*Last updated: 2026-12-05 after Phase 4 planning (FND-21..FND-23 added; WAL-06, VAC-07 and VAC-09 reworded)*
