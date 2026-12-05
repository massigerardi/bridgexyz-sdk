# Phase 4: Accounts - Research

**Researched:** 2026-12-05
**Domain:** Go SDK service packages (`externalaccounts`, `wallets`, `virtualaccounts`) over the Bridge REST API, with offline fake-server tests and opt-in sandbox tests
**Confidence:** HIGH for spec shapes and repo conventions; MEDIUM for sandbox behaviour (Blinx captures, not yet re-run by this SDK); LOW where marked `[ASSUMED]`

## Summary

Phase 4 fills three stub packages using conventions that Phases 1 to 3 already built and verified. These are sealed params, `Validate()` before I/O, value-receiver redaction, `Page[T]` plus `pagination.All`, `PostBodiless`/`PostKeyless`, the `simulate_` live refusal, `sandboxtest.ApprovedCustomer`, and scrubbed Blinx captures. No new library is needed. The work is wide but shallow: 29 operations (SCHEMA-MAP rows EA-1..9, WA-1..8, VA-1..10), 9 external-account input variants, 6 deposit-instruction variants and 3 event types.

All three roadmap research questions are answered by Blinx sandbox captures I read this session:

1. **History cursors.** Wallet history pages with the event `id`, and a time filter combined with a cursor works (Blinx P60-5, P60-9b). Per-account virtual account history is documented as event-id cursors, but paging was **never exercised** in sandbox. The VAC-06 sandbox test must page with `limit=1` to prove it (CD-44 showed that KYC links did *not* page by item id).
2. **`simulate_deposit` shapes.** For a wallet: 200 with the wallet and its `balances[]`, credited immediately. For a virtual account: 200 `{success, message}` with no deposit id. EUR is refused with 422, and so is a deactivated account. CD-2 and CD-3 already record both shapes.
3. **The cursor/time-filter exclusion** applies to `GET /virtual_accounts/history` (400 "Cannot set more than one in starting_after, ending_before, updated_after_ms, updated_before_ms, created_after_ms, and created_before_ms") and **not** to wallet history. The spec and the sandbox both say wallet `starting_time`/`ending_time` combine with cursors. Per-account VA history has no time filters.

The biggest planning risk is not in the three services. **`sandboxtest.ApprovedCustomer` makes a customer with no address and only the `base` endorsement.** Blinx saw every external-account create fail with `400 missing_address_data` on a customer without an address. The fiat capabilities stayed `pending` until an address was added. D-09 and D-10 put every EA and USD VA sandbox test on that customer, so the plan needs a prerequisite that gives `ApprovedCustomer` a residential address (and probably the fiat endorsements) before EXT-01/VAC-01 sandbox runs. Three more prerequisites sit outside a service job's file set, as in Phase 3 (FND-17..20):
- the scrub tool erases `account_type` and the other Phase 4 enum values;
- `shared.Chain` lacks the wallet chain `monad`;
- spec example fixtures trip the root-package leak scan.

**Primary recommendation:** Copy Phase 3's shape. One wave-1 plan on `main` registers the prerequisites (address-bearing `ApprovedCustomer`, scrub keys, shared enum additions, wording fixes for WAL-06/VAC-07/VAC-09). After that, run one factory job per requirement, with EXT-01, WAL-01 and VAC-01 as the package openers. Build every offline test on scrubbed Blinx captures wherever one exists.

## User Constraints (from CONTEXT.md)

<user_constraints>

### Locked Decisions

Phase 3 conventions carry over unchanged (03-CONTEXT.md):

- Sealed params interfaces (D-01).
- Update params mirror create (D-04).
- `Validate()` checks structure only (D-03).
- Value-receiver redaction through `String`/`GoString`/`Format`/`LogValue` (D-07).
- `IsKnown()` on every open enum. `IsTerminal()` only where a caller would poll for an outcome (D-08/D-11).
- Raw-transport sandbox helpers cached with `sync.Once`, and no cleanup (D-12..D-14).

#### External account shapes
- **D-01:** `externalaccounts.CreateParams` is a sealed interface with one struct per spec input:
  - The nine structs are `USParams`, `IBANParams`, `SWIFTParams`, `CLABEParams`, `PixKeyParams`, `PixBRCodeParams`, `GBParams`, `BreBParams` and `COBankTransferParams`. Pix gets two structs, one per spec input (key and BR code), both sending `account_type: "pix"`.
  - The SDK writes `account_type` from the struct. The caller never sets it.
  - Each struct's `Validate()` checks that type's required fields before any network call.
  - — **Reversibility:** costly — this is the public create API for every account type. Collapsing to one struct later touches every caller, although breaking changes are allowed before v1.0.0.
- **D-02:** The response is one `ExternalAccount` struct, not an interface:
  - It holds the shared fields (`id`, `customer_id`, `account_type`, `currency`, `active`, `deactivation_reason`, `last_4`, owner and address data, timestamps).
  - `AccountType` is an open enum with `IsKnown()`.
  - Each spec variant gets a detail pointer (for example `US *USAccount`, `IBAN *IBANAccount`), and only the pointer matching `account_type` is set.
  - An unknown `account_type` still decodes the shared fields, and the full body stays reachable through `shared.Raw`.
  - — **Reversibility:** costly — callers switch on `AccountType` and read the detail pointers.
- **D-03:** For `us`, only the nested `account.*` object is sendable. The deprecated top-level `account_number`/`routing_number` are left out of the params, so there is no deprecated surface to remove later.
- **D-04 (carried, not discussed):** Update params follow the spec's `UpdateExternalAccountInput` (`address` plus the US `account` update object). Every field is optional and unset fields are never sent (Phase 3 D-04 convention).

#### What may be printed
- **D-05:** `VirtualAccount` prints only `id`, `customer_id`, `status`, source and destination currencies, and payment rails.
  - Deposit instructions are redacted in every country variant (US, EU/IBAN and the rest): account and routing numbers, IBAN, BIC, beneficiary and holder names.
  - The destination address and memo are also redacted.
- **D-06:** `ExternalAccount` prints `id`, `customer_id`, `account_type`, `currency`, `active`, `deactivation_reason` and `last_4`.
  - Owner name, address, bank name and every number-like field (IBAN, CLABE, Pix key, BR code, sort code, SWIFT details, document numbers) are redacted.
  - The create and update params structs carry the full account number (EXT-02: "never stored or printed by the SDK"), so they redact every one of those fields as well.
- **D-07:** Wallets print `id`, `customer_id`, `chain` and `address`, since an on-chain address is public. Balances, total balances and every history amount are redacted.
  - History events print `id`, `type`, `currency` and `created_at` only. Source and destination details are redacted.
- **D-08:** Every Phase 4 list result redacts through `shared.Page[T]`'s `LogValue` (job 053). Every new item type must therefore implement `slog.LogValuer`, so that its items print their safe fields rather than `[REDACTED]`.

#### Sandbox coverage depth
- **D-09:** External accounts get a sandbox create for **every** account type, both Pix forms included, on `sandboxtest.ApprovedCustomer(t)`.
  - If the sandbox refuses a type (missing endorsement, unsupported currency), that type gets a `docs/CONTRACT-DECISIONS.md` row and full offline coverage (spec-fixture round-trip plus a request-shape test) instead of a sandbox pass.
- **D-10:** Every VAC endpoint is sandbox-tested with a **USD** virtual account on `ApprovedCustomer`. Other source currencies (EUR/SEPA, MXN/SPEI, BRL/Pix, GBP/Faster Payments, COP/Bre-B) are best effort:
  - Each uses a dedicated customer whose endorsement is approved through simulate, built in test code.
  - A currency that still can't be created gets a CD row and spec-fixture coverage of its deposit-instruction variant.
- **D-11:** Wallet sandbox tests use **one EVM chain** (`base`) **plus `solana`**. Every other `shared.Chain` value is covered offline through `IsKnown()` and the request-shape test.

#### Funded-account helper
- **D-12:** `sandboxtest.FundedWallet(t)` ships in Phase 4, alongside WAL-06, as the Phase 5 gate:
  - It is built on raw transport calls (`sandboxtest` may not import `wallets`).
  - It creates **one** wallet per test binary (`sync.Once`) on `ApprovedCustomer`'s customer and funds it with `simulate_deposit`.
  - It returns the customer id and the wallet id.
  - Like `ApprovedCustomer`, it caches the first failure and does no cleanup.
- **D-13:** No `FundedVirtualAccount(t)` helper. VAC sandbox tests create and fund their own virtual accounts. Phase 5 adds one only if a transfer flow really needs a fiat start.
- **D-14:** Settling is a **bounded poll in test code only**. After `simulate_deposit`, the helper and the `SimulateDeposit` sandbox tests poll (GET wallet for wallets, history for virtual accounts):
  - Short interval, hard timeout of about 60 s, then fail with a clear message.
  - The SDK methods themselves never wait or retry (no-retry rule).
  - The observed settle time goes in a CD row, and the poll bounds are set from it, as `ApprovedCustomer`'s attempts were set from Blinx's observation.

### Claude's Discretion
- The exact return shape of `FundedWallet(t)` (a small struct, or two strings) and the funded amount and currency, provided the amount covers a few Phase 5 transfers. The research confirms which currency `simulate_deposit` accepts on a `base` wallet.
- The names of the per-type detail structs and of the history event types.
- The poll interval and timeout within the "about 60 s" bound.
- Whether to give wallet and virtual account history event `type`s separate enum types or a shared one. The roadmap's queue notes a shared history event type between VAC-06 and VAC-07.

### Deferred Ideas (OUT OF SCOPE)
- `sandboxtest.FundedVirtualAccount(t)`: considered and not chosen for Phase 4 (D-13). Phase 5 adds it if a fiat-start transfer flow needs it.

</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| EXT-01 | Create an external account of every spec type, per-type params, `Validate()` | §External account create (required-field table), Pattern 1 (sealed params, SDK writes `account_type` and `currency`), Pitfalls 1, 2, 3 |
| EXT-02 | Get with `active`/`deactivation_reason`; never store or print a full number | Pattern 2 (custom `UnmarshalJSON`: the `account` key is shared by 5 variants), D-06 redaction, Pitfall 4 (`last_4` placement) |
| EXT-03 | List per customer and across customers, `All` | Pattern 4; the cursor is the EA id (spec), to be proven with a `limit=1` sandbox page |
| EXT-04 | Partial update (`PUT`, address + US `account`) | `UpdateExternalAccountInput` = `{address, account: {checking_or_savings, routing_number}}` |
| EXT-05 | Delete | Response is `ExternalAccountResponse`. Sandbox semantics unobserved (A4) |
| EXT-06 | Deactivate/reactivate, bodiless keyed | `PostBodiless`. Reactivate on an active account → 400 "External account already active" (spec example) |
| EXT-07 | Verify: keyless, bodiless, 409 → `IsConflict` | `PostKeyless` (CD-1). Only `iban, gb, pix, clabe, bre_b, co_bank_transfer` are supported. The sandbox 200 body is the EA (Pitfall 6) |
| WAL-01 | Create wallet with exactly `{chain}` | CD-9 (any 2xx). The sandbox create already returns `balances[]`, `customer_id`, `name`, `tags` |
| WAL-02 | Get with balances as `Amount`, customer-scoped or by id | `Get` / `GetByID` (SCHEMA-MAP WA-4/5) |
| WAL-03 | List per customer and all, `All` | `List`/`All`, `ListAcrossCustomers`/`AllAcrossCustomers` (WA-2/3) |
| WAL-04 | Total balances, a bare JSON array | `GetTotalBalances` returns `[]TotalBalance`; attach Raw per element (Pitfall 9) |
| WAL-05 | History with a `starting_time`/`ending_time` window and cursors; open event type | Cursor = event id, and filters + cursor combine (Blinx P60-5/P60-9). `starting_time` < `ending_time` is required (P60-9e) |
| WAL-06 | Sandbox `simulate_deposit {amount, currency}` | CD-2: returns the wallet. Plus `sandboxtest.FundedWallet` (D-12) |
| VAC-01 | Create VA with source, destination, developer fee; deposit instructions returned | Pattern 5 (`DepositInstructions` union, tolerant `payment_rails`, CD-4). Pitfall 7 (`bridge_wallet_id` not echoed) |
| VAC-02 | Get VA | Same `VirtualAccount` type |
| VAC-03 | List per customer and all, filter `status` | `shared.VirtualAccountActivationStatus` already exists |
| VAC-04 | Partial update of destination, developer fee, fee config | `UpdateVirtualAccount`. `fee_config` is by-request only (A7) |
| VAC-05 | Deactivate/reactivate, bodiless keyed | A repeat deactivate → 200 (Blinx P60-7) |
| VAC-06 | Per-account history with `deposit_id`, `deposit_ids[]`, `tx_hash`, `event_type` filters | `deposit_id` XOR `deposit_ids` (spec). CD-28 encoding unverified. Cursor paging unproven (Pitfall 5) |
| VAC-07 | All-customer history with `updated_after_ms`/`updated_before_ms`; `All` refuses cursors with time filters | Blinx P60-5 400 message: **at most one** of the six cursor/time params (Pitfall 8) |
| VAC-08 | Sandbox `simulate_deposit {currency, amount}` | CD-3 `{success, message}`. USD only. Settle timing in Pitfall 10 |
| VAC-09 | Status and event types `IsKnown()` | `VirtualAccountEventType` has 13 values. Queue order fix in Pitfall 12 |
</phase_requirements>

## Project Constraints (from CLAUDE.md and AGENTS.md)

These are binding, with the same authority as locked decisions:

- Go `go 1.26` floor; CI on 1.26.x and 1.27.x. **Do not use** stdlib `uuid`, `httptest.NewTestServer`, `synctest.Sleep` or `encoding/json/v2` (1.27-only). Run `GOTOOLCHAIN=go1.26.11 go vet ./...` as the floor guard.
- No runtime dependency beyond `shopspring/decimal`. No testify, go-cmp or godotenv.
- Money is `shared.Amount` (a JSON string). Optional amounts are `*Amount` with `omitempty`, **never `omitzero`**. Compare decimals with `.Equal()`.
- Times are `shared.Timestamp`. Query params that take ms are `time.Time` in params, formatted with `request.SetMillis`.
- No base URL anywhere, no retries, redirects refused, 10 MiB response cap. All of this is already in the transport.
- Every caller-supplied path segment goes through `request.PathSegment`, and paths are joined with `request.Path`.
- A POST needs a caller key and the SDK never generates one. The only keyless POST is EA verify (`PostKeyless`). Keyed bodiless POSTs use `PostBodiless`.
- Top-level response types (the method's return value and each `Page[T].Data` item) embed `shared.Raw`. Nested ones don't.
- Redaction: PII- and credential-bearing types implement value-receiver `Format`/`String`/`GoString` and `LogValue`. Wire-encoded PII types implement their own `LogValue`. A `TestRedact*` per type goes through `testkit.RedactionOutputs` and `testkit.ContainsSecret`.
- A service job touches only `<service>/`, `testdata/{spec,sandbox}/<service>/`, its `CHANGELOG.md` line and appended CD rows. A new `shared` type is a separately queued requirement. `docs/CONTRACT-DECISIONS.md`, `CHANGELOG.md` and `testdata/README.md` are append-only (`merge=union`).
- Naming: `Service`/`NewService`, `path<Thing>` constants, `(ctx, path IDs…, params, key)`, `List`/`All`, `ListAcrossCustomers`/`AllAcrossCustomers`, `GetByID`, `<Action>Params` for the main resource and `<Resource><Action>Params` for secondary ones. Enum constants are type-prefixed. Initialisms are `ID`, `URL`, `API`, `KYC`.
- Files under 300 lines, one thing per function, godoc on every exported identifier. Error messages start `bridge:` and never echo bodies or keys.
- Tests: the fake server with literal JSON fixtures, asserting method, path, query, body bytes and the presence or absence of `Idempotency-Key`. Never marshal an SDK type to build a fixture. Never assert JSON error text. Resolve files with `testkit.Path`.
- Sandbox tests: env-gated (`BRIDGE_SANDBOX`, `BRIDGE_SANDBOX_WRITE`), run with `-count=1`, serial. They log only statuses and ids. Godoc phrases observations as "observed in sandbox on <date>".
- Git: never push, never add `Co-Authored-By`/AI trailers. Factory jobs never edit `.planning/`. Never run `/gsd-execute-phase` on a factory-built phase.

## Architectural Responsibility Map

The usual web tiers don't apply to an SDK. These are the SDK's layers:

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Per-type required-field checks, conditional owner rules | Service params (`Validate()`) | — | D-03: structure only, before any I/O |
| `account_type`/`currency` discriminator on the wire | Service params (`createBody()`) | — | D-01: the caller can't mismatch |
| Keyless verify, bodiless keyed actions, simulate refusal | `internal/transport` policy | Service picks the verb | Already enforced in `transport.Send` (CD-1, CD-26) |
| Path escaping and id checks | `internal/request` | — | `PathSegment` is the only id gate |
| Cursor iteration, refusing cursor+filter combos | `internal/pagination` + service `All` | — | `pagination.Fail` for forbidden combos (CD-25) |
| Variant decoding (EA `account` key, VA instructions) | Service response types (`UnmarshalJSON`) | `shared.Raw` | Only the service knows `account_type` |
| Redaction of numbers, names, balances | Service types (`Format`/`LogValue`) | `shared.Page[T].LogValue` | D-05..D-08 |
| Funded sandbox wallet | `internal/sandboxtest` | Raw transport only | D-12. `sandboxtest` may not import `wallets` |
| Spec-vs-sandbox record | `docs/CONTRACT-DECISIONS.md` | Godoc "observed in sandbox on" | AGENTS.md rules |

## Standard Stack

### Core (all already in the repo; nothing new enters `go.mod`)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go stdlib (`encoding/json`, `iter`, `net/url`, `log/slog`, `fmt`, `time`) | go 1.26 floor; local go1.27.4 and go1.26.11 present | Wire types, iterators, redaction | Project constraint |
| `github.com/shopspring/decimal` via `shared.Amount` | v1.6.0 (already required) | Balances, amounts, fee percents | Project's only runtime dep |
| `internal/transport` verbs | in repo | `Get`, `Post`, `PostBodiless`, `PostKeyless`, `Put`, `Delete` | [VERIFIED: internal/transport/verbs.go:12-55] |
| `internal/pagination` | in repo | `All[T](ctx, limit, fetch, idOf)`, `Fail[T](err)` | [VERIFIED: internal/pagination/pagination.go:25-74] |
| `internal/request` | in repo | `PathSegment`, `Path`, `SetString`, `SetInt`, `SetMillis`, `SetCursorParams`, `AddStrings` | [VERIFIED: internal/request/query.go:12-61] |

### Supporting (test only)
| Library | Purpose | When to Use |
|---------|---------|-------------|
| `internal/fakeserver` | Offline routes with literal fixtures | Every offline method test |
| `internal/testkit` (`RedactionOutputs`, `ContainsSecret`, `Path`) | Redaction harness, module-root paths | Every `TestRedact*` |
| `internal/sandboxtest` (`Client`, `RequireWrite`, `IdempotencyKey`, `UniqueEmail`, `ApprovedCustomer`) | Opt-in sandbox tests | Every `sandbox_*_test.go` |
| `go run ./internal/cmd/scrubfixtures -in <capture> -out <file>` | Port Blinx captures | Every `testdata/sandbox/<group>/` fixture |

**Installation:** none. `go mod tidy -diff` must stay clean.

## Package Legitimacy Audit

This phase installs no external packages: no new `go.mod` requirement, runtime or test.

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| (none) | — | — | — | — | — | — |

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Answers to the Roadmap Research Questions

| Question | Answer | Evidence | Confidence |
|---|---|---|---|
| Wallet history cursor field | The event `id` (`bwe_…`/item id). `starting_after=<item id>` with `starting_time` and `limit=1` returned the next older row with no overlap. With limit 7 there were 5 pages, no duplicates, and it ended on a short page | [CITED: Blinx PROBES.md P60-5, P60-9b, 2026-11-09/20]; spec `BridgeWalletHistoryStartingAfterParameter`: "This is a bridge wallet event id" [VERIFIED: spec/bridge-openapi.json components.parameters] | HIGH |
| VA per-account history cursor field | Spec: "This is an event id" (`EventStartingAfterParameter`). **Never paged in sandbox:** both of Blinx's deposits fit on one page | [VERIFIED: spec components.parameters.EventStartingAfterParameter]; [CITED: Blinx P60-5 "Its `starting_after` paging is doc-derived and was not exercised"] | MEDIUM — the VAC-06 sandbox test must page with `limit=1` |
| VA all-customer history cursor | Event id. But see the next row: it can't be combined with time filters | spec `EventStartingAfterParameter` | MEDIUM |
| Wallet `simulate_deposit` response | 200, the full wallet `{id, customer_id, chain, address, name, tags, created_at, updated_at, balances[]}`, with the balance credited **in the response itself**. `usdc` and `eurc` are accepted on a base wallet | [CITED: Blinx P13; capture `p60-wallet-simulate-direct.json`, `e59-simulate-deposit.json`]; CD-2 | HIGH |
| VA `simulate_deposit` response | 200 `{"success": true, "message": "Simulated fiat deposit created. Event will auto-advance in sandbox."}`, no deposit id. EUR → 422 `{code: "unprocessable_entity", message: "This virtual account does not support simulated deposits."}`. Deactivated → 422 "The virtual account is not active." | [CITED: Blinx P60-4, P60-7; captures `p60-va-simulate-usd.json`, `p60-va-simulate-eur.json`, `p60-va-simulate-deactivated.json`]; CD-3 | HIGH |
| Does the cursor/time-filter exclusion go beyond transfers and VA history? | **VA all-customer history: yes**, 400 "Cannot set more than one in starting_after, ending_before, updated_after_ms, updated_before_ms, created_after_ms, and created_before_ms. Please set at most one". **Wallet history: no.** The spec says time filters "Can be combined … with an event ID cursor", and the sandbox confirms it (P60-5, P60-9b). **Per-account VA history** has no time filters, so the question doesn't arise. **EA, wallet and VA lists** have no time filters | [CITED: Blinx capture `p60-va-history-all-two-filters.json`]; [VERIFIED: spec `BridgeWalletHistoryStartingTimeParameter` description] | HIGH |

## Architecture Patterns

### System Architecture Diagram

```
caller ──► Service method (externalaccounts | wallets | virtualaccounts)
             │ 1. nil/Validate() ── fail ──► *shared.ValidationError (no I/O)
             │ 2. request.PathSegment(ids) ── bad id ──► *shared.ValidationError
             │ 3. build body (createBody: + account_type/currency) / query (url.Values)
             ▼
         transport verb ── Get | Post(key) | PostBodiless(key) | PostKeyless | Put | Delete
             │ policy: path check → method → body rules → simulate_ refusal on live → idempotency
             │            (verify path = keyless allowlist; simulate_deposit on live = ErrSandboxOnly)
             ▼
         api.sandbox.bridge.xyz/v0  or  api.bridge.xyz/v0   (host from WithSandbox only)
             │ status ≥ 300 ──► *shared.APIError (IsConflict for verify 409)
             ▼
         json.Unmarshal into response type ──► custom UnmarshalJSON (EA variant detail / VA payment_rails)
             │                                └─► shared.AttachRawJSON (top-level and Page items)
             ▼
         *T | *shared.Page[T] | []TotalBalance ──► caller
                     │
         All(): pagination.All(fetch=List with cursor, idOf=item.ID) ── refuses cursor/time combos via pagination.Fail
```

### Recommended Project Structure (each file < 300 lines)
```
externalaccounts/
├── externalaccounts.go      # Service, NewService (exists)
├── paths.go                 # pathCustomers, pathExternalAccounts, pathExternalAccountsRoot, action segments
├── params.go                # CreateParams interface, shared owner fields, createBody wrapper
├── params_<type>.go         # 9 structs + their Validate (split across ~3-4 files)
├── account.go               # ExternalAccount + enums (AccountType, DeactivationReason, OwnerType, CheckingOrSavings)
├── account_details.go       # USAccount, IBANAccount, … + UnmarshalJSON dispatch
├── verification.go          # AccountVerification (+ redaction)
├── create.go get.go list.go update.go delete.go actions.go verify.go
├── redact*.go               # Format/String/GoString/LogValue for account, params, update params
└── *_test.go, sandbox_*_test.go, sandbox_helpers_test.go, helpers_test.go
wallets/
├── wallets.go paths.go wallet.go (Wallet, Balance, TotalBalance) create.go get.go list.go
├── totalbalances.go history.go (Event, EventType, PaymentRoute) simulate.go redact.go
internal/sandboxtest/
└── funded.go                # FundedWallet (D-12), modelled on approved.go
virtualaccounts/
├── virtualaccounts.go paths.go account.go (VirtualAccount, Destination) instructions.go (DepositInstructions, rails decode)
├── params.go update_params.go fee.go create.go get.go list.go update.go actions.go
├── event.go (Event, EventType, EventSource) history.go history_all.go simulate.go redact*.go
testdata/{sandbox,spec}/{externalaccounts,wallets,virtualaccounts}/*.json
```

### Pattern 1: Sealed create params that write their own discriminators
**What:** The same shape as `customers.CreateParams` [VERIFIED: customers/customers.go:22-55]: an interface with `Validate() error` and an unexported `createBody() any`, plus one `Create(ctx, customerID, params, key)`.
**Recommendation (discretion, beyond D-01's text):** `createBody()` writes **both** `account_type` and `currency`. Every create input's `currency` is a single-value enum, so letting the caller set it only adds a way to send a mismatch:

> [VERIFIED: spec/bridge-openapi.json, flattened this session] `CreateExternalAccountUsInput` `account_type enum=['us']`, `currency enum=['usd']`; `…IbanInput` `['iban']`/`['eur']`; `…SwiftInput` `['swift']`/`['usd']`; `…ClabeInput` `['clabe']`/`['mxn']`; `…PixKeyInput` and `…BrCodeInput` `['pix']`/`['brl']`; `…FPSInput` `['gb']`/`['gbp']`; `…BreBInput` `['bre_b']`/`['cop']`; `…CoBankTransferInput` `['co_bank_transfer']`/`['cop']`.

```go
// Source: pattern of customers/customers.go:22-55 (verified); values from the spec quote above.
type CreateParams interface {
	Validate() error
	createBody() any
}

// createBody wraps the caller's struct and adds the discriminators the SDK owns.
func (p *IBANParams) createBody() any {
	return struct {
		*IBANParams
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
	}{p, AccountTypeIBAN, shared.CurrencyEUR}
}
```
Embedding a pointer in an anonymous struct promotes the JSON fields. The wrapper must not carry the params' `String`/`Format` methods into `json.Marshal`. That holds because only `MarshalJSON` affects encoding, and the params define none. Check that the wrapper's `%v` is never printed (the transport never prints bodies).

### Pattern 2: One `ExternalAccount` struct, variant detail chosen by `account_type`
**What:** The JSON key `account` means a different shape for `us`, `swift`, `gb`, `bre_b` and `co_bank_transfer`. `iban`, `clabe`, `pix_key`/`br_code` use their own keys. A plain struct tag can't route `account` to five types, so `ExternalAccount` needs a custom `UnmarshalJSON`:
1. Decode the shared fields through an alias type, which avoids recursion.
2. Switch on `AccountType` and decode `account`, `iban`, `clabe`, `pix_key`, `br_code` and `beneficiary_details` into the matching detail pointer.
3. On an unknown type, leave all detail pointers nil.

`shared.AttachRawJSON` is still called by the transport and `Page` after this.

```go
// Source: discretion design over the spec shapes quoted in Pitfall 4.
func (a *ExternalAccount) UnmarshalJSON(data []byte) error {
	type plain ExternalAccount // drops methods, so no recursion
	var wire struct {
		plain
		Account json.RawMessage `json:"account"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*a = ExternalAccount(wire.plain)
	return a.decodeAccount(wire.Account) // fills a.US / a.SWIFT / a.GB / a.BreB / a.COBankTransfer by a.AccountType
}
```
**Warning:** an embedded `shared.Raw` in `plain` is copied by value. That is harmless because Raw is attached after decode, but keep `AttachRawJSON` out of `UnmarshalJSON`. `iban`, `clabe`, `pix_key` and `br_code` can stay ordinary tagged pointer fields because their keys are unique.

### Pattern 3: Keyless, bodiless, keyed action routes
- `Verify(ctx, customerID, externalAccountID)`: `s.client.PostKeyless(ctx, path, &out)`. There is **no key parameter** in the signature, which makes it keyless and bodiless by construction. The transport allowlist pattern is `^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$` [VERIFIED: internal/transport/policy.go:17-19].
- `Deactivate` and `Reactivate` (EA and VA): `PostBodiless(ctx, path, key, &out)`.
- `SimulateDeposit` (wallet and VA): `Post(ctx, path, key, body, &out)`. A live client refuses it with `shared.ErrSandboxOnly` in the transport (CD-26). Don't re-check in the service.

### Pattern 4: Lists and `All`
Copy `kyclinks/list.go` [VERIFIED: kyclinks/list.go:1-80]: `List` validates and builds `url.Values` with `request.SetCursorParams` plus filters. `All` refuses a caller-set `StartingAfter`/`EndingBefore`, plus any filter Bridge forbids with a cursor, through `pagination.Fail`. The fetch closure copies the params and overwrites `CursorParams`. `idOf` returns the item `ID` for every Phase 4 list (EA, wallet, VA, wallet event, VA event). Bridge sends no `has_more` and `count` is the page size (CD-25).

Per endpoint:
- `wallets.AllHistory`: **keeps** `StartingTime`/`EndingTime` across pages (sandbox-proven combinable).
- `virtualaccounts.AllHistory`: keeps `deposit_id`/`deposit_ids[]`/`tx_hash`/`event_type`. They are not in Bridge's "at most one" list.
- `virtualaccounts.AllHistoryAcrossCustomers`: returns `pagination.Fail` when `UpdatedAfter` or `UpdatedBefore` is set, because `All` sets `starting_after` from page 2.

### Pattern 5: Deposit instructions as one union struct with tolerant `payment_rails`
`VirtualAccountSourceDepositInstructions` is a `oneOf` of 6 currency variants with mostly disjoint fields. Use **one** `DepositInstructions` struct holding the union of fields:
- `currency`, `payment_rails`, deprecated `payment_rail`;
- `bank_name`, `bank_address`, `bank_beneficiary_name`, `bank_beneficiary_address`;
- `bank_account_number`, `bank_routing_number`;
- `iban`, `bic`, `account_holder_name`;
- `clabe`, `br_code`, `account_number`, `sort_code`, `bre_b_key`.

Callers switch on `Currency`.

`payment_rails` gets a small named slice type with an `UnmarshalJSON` that accepts **an array or a bare string**:
- The spec's EU and GB variants say string: `"payment_rails": {"type": "string", "enum": ["sepa"]}` and `{"type": "string", "enum": ["faster_payments"]}` [VERIFIED: spec VirtualAccountSourceDepositInstructionsEu/Gb].
- The sandbox sent `["sepa"]` [CITED: Blinx P60-1].
- GBP was never observed.

This keeps CD-4's "decode as a list" without failing a whole VA decode if live ever sends the string. A whole-VA decode failure would surface as `UnreadableResponseError`.

### Pattern 6: Sandbox helper `FundedWallet` (D-12)
Model it on `approved.go` [VERIFIED: internal/sandboxtest/approved.go:16-34, 56-121]: package-level `sync.Once`, a cached id and a cached error, a `context.WithTimeout`, raw `client.Post`/`client.Get` into tiny local structs, and errors that start `bridge: sandbox funded wallet:` and never contain keys.

Recommended shape (discretion):
```go
// FundedWallet returns ApprovedCustomer's customer id and the id of a base
// wallet funded with fundedAmount USDC, created once per test binary.
type Wallet struct{ CustomerID, ID string }
func FundedWallet(t *testing.T) Wallet
```
1. `ApprovedCustomer(t)`.
2. `POST /customers/{c}/wallets {"chain":"base"}`.
3. `POST …/simulate_deposit {"amount":"100.00","currency":"usdc"}`.
4. Bounded poll `GET /customers/{c}/wallets/{w}` until the `usdc` balance is ≥ the funded amount.

The poll will normally succeed on the first read, because simulate already returns the credited wallet [CITED: Blinx P13]. Recommend 100.00 USDC: well above the $1.00 route minimums Blinx found for Phase 5 [CITED: Blinx Q9], and 2 decimals stays inside the "more than 2 decimals is refused on several routes" rule (CD-18).

### Anti-Patterns to Avoid
- **One params struct with an `AccountType` field.** D-01 forbids it, and it lets callers send a mismatching `account_type`/`currency`.
- **Requiring response-only fields in `Validate()`.** See Pitfall 1.
- **Decoding `total_balances` into `shared.Page`.** It is a bare array (Pitfall 9).
- **Retrying or sleeping inside `SimulateDeposit` or any SDK method.** Polling lives only in test code (D-14).
- **Importing `wallets` from `virtualaccounts` tests to get a destination wallet.** It couples the factory queues. Use a raw transport POST in a VA sandbox helper (Pattern 7, Code Examples).
- **Asserting on scrubbed placeholder values (`"X3"`) as if they were enums.** Extend the scrub tool first (Pitfall 11).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Cursor iteration | A `for` loop with `starting_after` | `pagination.All` + `pagination.Fail` | Handles limit defaulting, the stall check (`ErrCursorStalled`), ctx and short-page stop |
| Id escaping and validation | `url.PathEscape` + `strings.Join` | `request.PathSegment` + `request.Path` | Refuses `/`, `%2F`, `.`, `..`, control chars (FND-07/18) |
| Keyless or simulate rules | Service-level checks | Transport policy | Already enforced and tested (CD-1, CD-26). Duplicates drift |
| Array query `deposit_ids[]` | Manual `&deposit_ids[]=` concatenation | `request.AddStrings(query, "deposit_ids[]", ids)` | CD-28 encoding is pinned and tested |
| Epoch-ms filters | `strconv.FormatInt(t.UnixMilli())` inline | `request.SetMillis` | Zero time adds nothing |
| Decimal strings | `float64` or `string` balance fields | `shared.Amount` | Lossless, string-encoded, immune to decimal globals |
| Raw body access | Storing bytes yourself | Embed `shared.Raw` (top-level and Page items only) | CD-23 mechanism; `Page.UnmarshalJSON` attaches per item |
| Redaction tests | Custom fmt checks | `testkit.RedactionOutputs` + `ContainsSecret` | 9 outputs, hex/base64/decimal-byte matching |
| Capture porting | Hand-editing Blinx JSON | `go run ./internal/cmd/scrubfixtures` | D-09 rule; the leak scan backs it |

**Key insight:** the transport, request and pagination layers already enforce every cross-cutting rule. A Phase 4 method is "validate, escape, pick a verb, decode". The only real new logic is variant decoding (EA `account`, VA `payment_rails`) and per-type validation.

## External Account Create: Required Fields per Type

The spec puts **response-only** fields in the `required` arrays of shared request/response schemas (`UsBankAccount.required = ['account_number','last_4','routing_number']`, `PixKeyBankAccount.required = ['account_preview','pix_key']`) [VERIFIED: spec, flattened this session]. `Validate()` must require only the caller-supplied ones:

| Struct | Top-level required (besides SDK-written `account_type`/`currency`) | Nested required | Spec length/format constraints worth checking |
|---|---|---|---|
| `USParams` | `account_owner_name`, `address`, `account` | `account.account_number`, `account.routing_number`; `address.street_line_1`, `city`, `country` | `routing_number` minLen 9 maxLen 9; `checking_or_savings` ∈ `['checking','savings']` |
| `IBANParams` | `account_owner_name`, `iban`; `account_owner_type` ("Required when the `account_type` is `iban`") | `iban.account_number`, `iban.country` (alpha-3) | individual → `first_name`+`last_name`; business → `business_name`; `bic` pattern `^[A-Za-z]{4}[A-Za-z]{2}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$` |
| `SWIFTParams` | `account_owner_name`, `account_owner_type`, `account` | `account.account_number`, `account.bic`, `account.country` | owner-type name rule as IBAN; `beneficiary_details.legal_identifier` 4..35 |
| `CLABEParams` | `account_owner_name`, `clabe` | `clabe.account_number` | minLen 18 maxLen 18 |
| `PixKeyParams` | `account_owner_name`, `pix_key` | `pix_key.pix_key` | `document_number` all numerals if set |
| `PixBRCodeParams` | `account_owner_name`, `br_code` | `br_code.br_code` | as above |
| `GBParams` | `account_owner_name`, `account` | `account.account_number`, `account.sort_code` | 8 and 6 chars |
| `BreBParams` | `account_owner_name`, `account` | `account.bre_b_key` | — |
| `COBankTransferParams` | `account_owner_name`, `account` | `account.account_number`, `bank_code`, `account_type` (`['checking','savings','electronic_deposit']`), `document_type` (`shared.CoBankTransferDocumentType`), `document_number`, `phone_number` | `bank_code` is `ColombianBankCode`, a 50-value enum |

Sources: [VERIFIED: spec/bridge-openapi.json `CreateExternalAccount*Input`, `UsBankAccount`, `IbanBankAccount`, `SwiftBankAccount`, `SwiftBeneficiaryDetails`, `ClabeBankAccount`, `PixKeyBankAccount`, `BrCodeBankAccount`, `GbBankAccount`, `BreBBankAccount`, `CoBankTransferBankAccount`, `ExternalAccountBaseWithOwnerInfo` descriptions].

Open enums in `externalaccounts`:
- `AccountType` (8 values).
- `DeactivationReason`: `['plaid_item_error', 'deactivated_due_to_bounceback', 'deleted_by_developer', 'requested_by_developer', 'invalid_account_number', 'invalid_bank_validation', 'rejected_by_bank_provider']`.
- `OwnerType`: `['individual', 'business']`.
- `CheckingOrSavings`: `['checking', 'savings']`.
- `COAccountType`: `['checking', 'savings', 'electronic_deposit']`.
- `ColombianBankCode`.

For `ColombianBankCode`, recommend an open string type whose `IsKnown()` is backed by an unexported set of the 50 codes. That satisfies D-08 without 50 exported constants (discretion).

Sandbox-observed response details [CITED: Blinx `s05-ea-*.json`, `s05-ea-list.json`]:
- Extra keys `account_name` (null) and `bank_name` null.
- `address.state` comes back normalised ("SP" → "São Paulo").
- `account_verification` appears on list/get after a check starts.
- `beneficiary_address_valid` is `true` only on US.
- Top-level `last_4` is present **only on US** (Pitfall 4).

## Common Pitfalls

### Pitfall 1: Spec `required` includes response-only fields
**What goes wrong:** `Validate()` refuses every real create because `last_4` or `account_preview` is "missing".
**Why:** the spec uses one schema for request and response (`UsBankAccount`, `IbanBankAccount`, `PixKeyBankAccount` …), and `required` lists read-only fields.
**How to avoid:** use the table above. Don't generate validation from `required`.
**Warning signs:** an offline test that builds a minimal valid params struct fails `Validate()`.

### Pitfall 2: `ApprovedCustomer` lacks an address and the fiat endorsements
**What goes wrong:** every EXT create sandbox test fails `400 missing_address_data` "Customer is missing required address data." [CITED: Blinx PROBES setup facts, capture `s05-ea-us.json`]. USD VA create may also be refused while `payin_fiat` is `pending` [CITED: Blinx Q8: fiat capabilities "became `active` only after a full address (S04) and ToS acceptance"].
**Why:** the helper body is exactly `approvedCustomerBody{Type: "individual", FirstName: "Sandbox", LastName: "Tester", Email: email, Endorsements: []string{"base"}}` [VERIFIED: internal/sandboxtest/approved.go:78], with no `residential_address`. Blinx's evidence is for a business customer; for an individual the same refusal is `[ASSUMED]` (A1).
**How to avoid:** add a prerequisite requirement (wave 1, queued before EXT-01 and VAC-01). It adds a `residential_address` to the D-13 body, using the shape Phase 3 already proved in sandbox: `{street_line_1: "1 Test Street", city: "San Francisco", subdivision: "CA", postal_code: "94105", country: "USA"}` [VERIFIED: customers/sandbox_create_test.go:22-28; CD-35 records that `NY` was refused as "Unsupported subdivision"]. Then re-run `TestSandboxApprovedCustomer` and append a CD row, since CD-34's verified body changes. Whether to also request `sepa`, `spei`, `pix`, `faster_payments` and `cop` endorsements is open (Open Question 1). D-09 then turns any per-type refusal into a CD row.
**Warning signs:** `IsValidation`/APIError `Code == "missing_address_data"` on the first EXT-01 sandbox run.

### Pitfall 3: Scrubbed captures lose every Phase 4 enum value
**What goes wrong:** a scrubbed `s05-ea-iban.json` reads `"account_type": "X7"`, so a test asserting `AccountTypeIBAN` fails. The same happens to `account_owner_type`, `deactivation_reason`, `checking_or_savings`, `developer_fee_percent`, `match_level`, `country`, `bank_code` and `document_type`.
**Why:** only these keys survive:
> [VERIFIED: internal/cmd/scrubfixtures/scrub.go:15-23] `keptKeys = "amount", "available_balance", "balance", "currency", "payment_rail", "payment_rails", "chain", "state", "status", "type", "code", "error", "location", "event_type", "event_category", "kyc_status", "success", "count", "last_4", "endorsement", "endorsements"`; `keptSuffixes = "_amount", "_rate", "_balance", "_currency", "_at"`.

Wallet `address`, `contract_address`, `tx_hash`, `deposit_id` and `iban` *should* be scrubbed, and they are.
**How to avoid:** a prerequisite requirement (the FND-19 precedent) adds `account_type`, `account_owner_type`, `checking_or_savings`, `deactivation_reason`, `match_level`, `document_type` and `country` to the kept identifiers (`keptIdentifierKeys` keeps only lowercase identifiers, which suits these), and `developer_fee_percent`/`fee_percent` as kept keys or a `_percent` suffix. It needs a scrub test per key.
**Warning signs:** the `X<n>` placeholder appears in an enum field of a committed fixture.

### Pitfall 4: `last_4` lives in different places per type
**What goes wrong:** `ExternalAccount.Last4` is empty for every non-US account, and redaction tests "pass" on an empty value.
**Why:** the sandbox sends `account.last_4` (us, gb, bre_b), `clabe.last_4`, `iban.last_4`, and for Pix only `pix_key.account_preview`. Top-level `last_4` appears only on US [CITED: Blinx `s05-ea-list.json`]. The spec marks the top-level one `DEPRECATED` on `ExternalAccountUs` [VERIFIED: spec].
**How to avoid:** keep `Last4` (top-level, US, deprecated in godoc) as D-02 says, and give every detail struct its own `Last4` (or `AccountPreview` for Pix). The `String`/`LogValue` print of `last_4` (D-06) should read the detail's value when the top-level one is empty. That is a discretion detail: document it in godoc.

### Pitfall 5: VA history cursor not proven
**What goes wrong:** `virtualaccounts.AllHistory` loops or skips if Bridge expects a different cursor. CD-44 already caught a list (`GET /kyc_links`) whose cursor is not the item id.
**How to avoid:** the VAC-06 sandbox test simulates one deposit, which produces 3 events (`funds_received`, `payment_submitted`, `payment_processed`) [CITED: Blinx P60-4]. After they appear, it ranges `AllHistory` with `Limit: 1` and asserts 3 distinct ids. If that fails, record a CD row and change `idOf`. Do the same for `List`/`All` on EAs, wallets and VAs with `Limit: 1` over ≥ 2 items.

### Pitfall 6: Verify's 200 body is the external account in sandbox, not the spec's `{account_type, account_verification}`
**Evidence:**
- Spec 200 schema: `{account_type, account_verification}` [VERIFIED: spec path verify].
- Sandbox: "Without one it answered 200 with the external account, whose gb/iban `account_verification.<gb|iban>.match_level` was 'pending'" [CITED: Blinx PROBES setup facts].
- Supported types per the spec description: "`iban` (EUR), `gb` (GBP), `pix` (BRL), `clabe` (MXN), `bre_b` (COP), and `co_bank_transfer`". No `us`, no `swift`.
- The sandbox starts the check itself on clabe, pix and bre_b at create (CD-1), so a first `Verify` on those may already answer 409.

**How to avoid:** return `*ExternalAccount`. Both shapes share `account_type` and `account_verification`, so one type decodes both. Godoc says only `AccountType` and `AccountVerification` are guaranteed. Append a CD row.

The EXT-07 sandbox test:
1. Create an `iban` or `gb` account.
2. Call `Verify`, expecting 200.
3. Call it again immediately, expecting `shared.IsConflict(err)`.
4. If the second call returns 200 (the check already finished), log it, record the timing in the CD row, and don't fail.

### Pitfall 7: VA destination: `bridge_wallet_id` is not echoed
The VA response echoes `destination: {currency, payment_rail, address: <the wallet's on-chain address>}`, with no `bridge_wallet_id` [CITED: Blinx P60-1]. The sandbox VA create answered **201** while the spec says 200, which is harmless (CD-9). Tests must not assert `Destination.BridgeWalletID` on a response.

### Pitfall 8: All-customer VA history: "at most one" of six params
The sandbox 400 message names six mutually exclusive params, the two `created_*_ms` included, which no spec lists: "Cannot set more than one in starting_after, ending_before, updated_after_ms, updated_before_ms, created_after_ms, and created_before_ms. Please set at most one" [CITED: Blinx `p60-va-history-all-two-filters.json`]. So **`updated_after_ms` + `updated_before_ms` together (a window) is refused too** `[ASSUMED from the message text; the pair itself was not sent]` (A5).
**How to avoid:** `HistoryAcrossCustomersListParams.Validate()` refuses more than one of {StartingAfter, EndingBefore, UpdatedAfter, UpdatedBefore}. `All` refuses any time filter (`pagination.Fail`). Amend VAC-07's wording in REQUIREMENTS.md to say "at most one". The VAC-07 sandbox test proves the pair refusal through a raw `sandboxtest.Client(t).Get` with both params (the SDK refuses it locally) and records the CD row. Don't model `created_*_ms`: they're undocumented.

### Pitfall 9: `GET /wallets/total_balances` is a bare array
`schema: {type: array, items: BridgeWalletTotalBalance}` [VERIFIED: spec path]. `transport.Send` calls `AttachRawJSON(out, body)` only on the top-level target [VERIFIED: internal/transport/send.go:100-107], so a `[]TotalBalance` gets no per-item Raw. Either give `TotalBalance` no Raw (it's not a Page item, so the AGENTS rule doesn't strictly require it) or decode `[]json.RawMessage` and attach per element, as `Page.UnmarshalJSON` does [VERIFIED: shared/page.go:57-75]. **Recommend** per-element Raw for consistency with list items. No sandbox capture exists of this route (A6).

### Pitfall 10: VA settle time vs D-14's 60 s bound
**Evidence:** after a USD `simulate_deposit`:
- `funds_received` appeared +0.8 s on Bridge's clock (+13 s wall clock with a 10 s poll).
- `payment_submitted`/`payment_processed` came +47 s to +78 s later. First observation was +56 s and +89 s wall clock in the two runs [CITED: Blinx P60-4].

**What goes wrong:** a test that waits for `payment_processed` with a ~60 s timeout flakes.
**How to avoid:** the VAC-08 test (and VAC-06/07's data setup) polls history every 2 s for the first `funds_received` on the fresh VA, with a 60 s timeout. That satisfies D-14. Tests that need the full 3-event sequence (Pitfall 5's paging) poll up to 120 s for 3 events. That exceeds D-14's "about 60 s", so the planner confirms it with the user or keeps paging over the single `funds_received` plus any `activation`/`account_update` events (Open Question 3). Record observed times in a CD row.

Wallets: no settle wait. The balance is in the simulate response.

### Pitfall 11: Leak scan vs verbatim spec examples
**Patterns that apply to every folder** [VERIFIED: fixtures_leak_test.go:49-58]:
- `"digit string"`: `"[0-9]{6,17}"`
- `"wallet address"`: `0x[0-9A-Fa-f]{40}`
- `uuid`
- `email`

**Phase 4 spec examples that would trip it:**
- `CreateAchExternalAccountRequest`, `SuccessfulExternalAccountResponse`, `CreatePixExternalAccountRequest` (digit, email), `CreateBrCodeExternalAccountRequest` (digit, uuid).
- `DirectDepositBridgeWalletEvent`, `CardSpendBridgeWalletEvent`, `CardRefundBridgeWalletEvent` (wallet).
- The inline VA create examples for `us` (`"123456789"`) and `gb` (digits and a uuid id).

All of these were checked this session.

**How to avoid:**
- Prefer scrubbed Blinx captures. They exist for EA us/iban/clabe/pix/gb/bre_b, the wallet create/get/list/simulate/history, and the VA create/get/list/deactivate/reactivate/history/history-all/simulate.
- Use spec examples where no capture exists and none trips the scan: `SuccessfulIbanExternalAccountResponse`, `SuccessfulCoBankTransferExternalAccountResponse`, `SuccessfulBreBExternalAccountResponse`, `SuccessfulClabeExternalAccountResponse`, `SuccessfulPixKeyExternalAccountResponse`, `SuccessfulBrCodeExternalAccountResponse`, `SuccessfulTotalBalancesResponse`, `VirtualAccountHistoryExample`, and the non-direct wallet events.
- SWIFT has **no** spec response example, so use a `schema-derived` fixture (allowed by `testdata/README.md`).
- Any allowlist entry goes in `fixtures_leak_test.go` (root package), which is outside a service job's file set, so it belongs in the scrub prerequisite requirement.

### Pitfall 12: Factory queue: VAC-09 needs the event type
**What goes wrong:** the roadmap queue is `VAC-01 → {…, VAC-09}` and `VAC-06 → VAC-07` (the "shared history event type"). VAC-09 asks for event types with `IsKnown()`, but `EventType` is introduced by VAC-06, so a VAC-09 job running before VAC-06 has nothing to test.
**How to avoid:** let **VAC-09 own `virtualaccounts.EventType`** (13 constants and `IsKnown`) plus the status checks, and queue `VAC-09 → VAC-06 → VAC-07`. The alternative is `VAC-06 → VAC-09`. Either way, amend the roadmap queue line in the wave-1 plan.

### Pitfall 13: Chain and rail enums don't cover the wallet and VA schemas
- `BridgeWalletChain` = `['arbitrum', 'base', 'ethereum', 'linea', 'monad', 'optimism', 'polygon', 'solana', 'stellar', 'tempo', 'tron', 'xdc']` [VERIFIED: spec].
- `shared.Chain` names `arbitrum` … `xdc` (13 constants, `ChainArbitrum Chain = "arbitrum"` to `ChainXDC Chain = "xdc"`) with **no `monad`** [VERIFIED: shared/enums.go:67-91].
- `VirtualAccountEventPaymentRails` adds `rtp` [VERIFIED: spec], which `shared.PaymentRail` lacks (`PaymentRailACH` … `PaymentRailXDC`, no RTP) [VERIFIED: shared/rails.go:15-67].
- `VirtualAccountDestination.prefunded_account_id`'s description says "Use 'prefunded' as the payment rail" [VERIFIED: spec], but no enum lists `prefunded`.

**How to avoid:** a small prerequisite `shared` requirement adds `ChainMonad`, `PaymentRailRTP` and probably `PaymentRailPrefunded` (with godoc saying it comes from a description, not an enum). It also updates the SCHEMA-MAP shared-types rows (`BridgeWalletChain` → `shared.Chain`). D-11's offline `IsKnown()` coverage of "every other `shared.Chain` value" then includes `monad`.

### Pitfall 14: `payment_route.type` and the event type enums disagree with the examples
- `BridgeWalletEventResponse.payment_route.type` enum: `['transfer', 'liquidation_address', 'virtual_account', 'card_spend']`. The spec's own examples use `drain`, `static_memo_event` and `virtual_account_event` [VERIFIED: spec examples].
- In sandbox, a VA delivery to a wallet shows as `type: "direct_deposit"` with **no** `payment_route` [CITED: Blinx P60-6].
- Blinx's TS type also lists a VA event type `refunded`, which is not in `VirtualAccountEventType` (StaticMemoEvent has it).

**How to avoid:** make `PaymentRouteType` an open enum whose constants are the **union** (enum + examples). Keep VA `EventType` to the 13 spec values, and let unknowns decode (`IsKnown() == false`). One CD row covers the drift.

## Code Examples

### Customer-scoped get with two ids (pattern for EA/VA/wallet Get)
```go
// Source: pattern of associatedpersons get + request helpers
// (internal/request/request.go:19,32 verified signatures).
func (s *Service) Get(ctx context.Context, customerID, externalAccountID string) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	account, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	var out ExternalAccount
	if err := s.client.Get(ctx, request.Path(pathCustomers, customer, pathExternalAccounts, account), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

### Verify: keyless by signature
```go
// Source: transport.PostKeyless (internal/transport/verbs.go:38-42, verified).
// Verify asks Bridge to check the account owner name. It sends no
// Idempotency-Key and no body (CD-1). A check already running answers 409:
// shared.IsConflict(err) is true.
func (s *Service) Verify(ctx context.Context, customerID, externalAccountID string) (*ExternalAccount, error) {
	// ... PathSegment both ids ...
	var out ExternalAccount
	if err := s.client.PostKeyless(ctx, request.Path(pathCustomers, customer, pathExternalAccounts, account, pathVerify), &out); err != nil {
		return nil, err
	}
	return &out, nil
}
```

### Wallet history query with an ISO window (no shared helper exists)
```go
// Source: request.SetString/SetCursorParams (internal/request/query.go:12,47, verified).
// time format matches Blinx's sent value "2026-11-09T18:21:30.144Z" (capture p60-wallet-history-page-1.json).
const historyTimeLayout = "2006-01-02T15:04:05.000Z07:00"

func historyQuery(params HistoryListParams) url.Values {
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	if !params.StartingTime.IsZero() {
		request.SetString(query, "starting_time", params.StartingTime.UTC().Format(historyTimeLayout))
	}
	if !params.EndingTime.IsZero() {
		request.SetString(query, "ending_time", params.EndingTime.UTC().Format(historyTimeLayout))
	}
	return query
}
```
`Validate()` refuses `!StartingTime.Before(EndingTime)` when both are set: Bridge answers 400 for equal or reversed bounds [CITED: Blinx P60-9e]. Godoc: `starting_time` inclusive, `ending_time` exclusive [CITED: Blinx P60-9d; spec descriptions].

### VA all-customer history: refusing combos
```go
// Source: pagination.Fail (internal/pagination/pagination.go:66-74, verified); request.SetMillis (query.go:38).
func (p HistoryAcrossCustomersListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	set := 0
	for _, isSet := range []bool{p.StartingAfter != "", p.EndingBefore != "", !p.UpdatedAfter.IsZero(), !p.UpdatedBefore.IsZero()} {
		if isSet {
			set++
		}
	}
	if set > 1 {
		return &shared.ValidationError{Field: "updated_after_ms", Message: "Bridge accepts at most one of starting_after, ending_before, updated_after_ms and updated_before_ms"}
	}
	return p.historyFilters.Validate() // deposit_id XOR deposit_ids
}
```

### Sandbox: raw wallet for a VA destination (keeps the queues independent)
```go
// Source: transport.Post (verbs.go:23-28, verified), sandboxtest helpers.
func sandboxDestinationWalletID(t *testing.T, client *transport.Client, customerID string) string {
	t.Helper()
	var wallet struct {
		ID string `json:"id"`
	}
	path := "/customers/" + url.PathEscape(customerID) + "/wallets"
	if err := client.Post(t.Context(), path, sandboxtest.IdempotencyKey(t), map[string]string{"chain": "base"}, &wallet); err != nil {
		t.Fatalf("create destination wallet: %v", err)
	}
	return wallet.ID
}
```
(Then `Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, BridgeWalletID: id}`. Blinx used `bridge_wallet_id` for every VA create [CITED: P60-1].)

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| US EA top-level `account_number`/`routing_number` | Nested `account.{account_number, routing_number}` | Spec marks top-level `DEPRECATED` | D-03: only the nested form is sendable |
| VA deposit instructions `payment_rail` (single) | `payment_rails` (list) | Spec marks `payment_rail` deprecated on US | Decode both; prefer `PaymentRails` |
| `developer_fee_percent` | `fee_config` (by request) | Spec: providing `fee_config` clears `developer_fee_percent`; both together are refused | `Validate()` refuses both set on create and update |

**Deprecated/outdated:**
- `ExternalAccountUs.last_4` (top level): deprecated, US only (Pitfall 4).

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | An *individual* customer without `residential_address` also gets `400 missing_address_data` on EA create (evidence is for a business) | Pitfall 2 | Low. If wrong, the address prerequisite is harmless extra data |
| A2 | Adding a `residential_address` (and possibly fiat endorsements) to the D-13 body still yields `active` after `simulate_kyc_approval` | Pitfall 2 | Medium. `ApprovedCustomer` is the Phases 4–5 gate. Re-run `TestSandboxApprovedCustomer` in the prerequisite job |
| A3 | Wallet and USD VA creation succeed on `ApprovedCustomer` (individual, `base`, no human ToS click). Blinx's evidence is a business with ToS clicked | WAL-01/VAC-01 sandbox | High for VAC. If refused (`has_not_accepted_tos`, fiat capability pending), D-10 needs a different customer. Settle on the first VAC-01 sandbox run |
| A4 | EA `DELETE` is soft (the account stays readable with `deactivation_reason: deleted_by_developer`), or it 404s afterwards. Not observed | EXT-05 | Low. The sandbox test records what happens |
| A5 | `updated_after_ms` + `updated_before_ms` together are refused on `/virtual_accounts/history` | Pitfall 8 | Medium. If accepted, the SDK refuses a valid window. Verify in the VAC-07 sandbox test before locking `Validate()` |
| A6 | `GET /wallets/total_balances` returns a bare array in sandbox as in the spec. No capture exists | Pitfall 9 | Low. CONTEXT already asserts it. The WAL-04 sandbox test confirms |
| A7 | `fee_config` on VA create/update is refused for a developer without the feature (the spec says "by request only") | VAC-01/VAC-04 | Low. Offline coverage plus a CD row if the sandbox refuses |
| A8 | A second `base` wallet on the same customer is allowed (WAL-01's test wallet plus `FundedWallet`'s wallet, same binary). Blinx only had one wallet per chain | Pattern 6 | Medium. If refused, `FundedWallet` lists first and reuses an existing funded or unfunded base wallet. Record a CD row |
| A9 | Simulated EA types beyond Blinx's six (`swift`, `co_bank_transfer`) are creatable on an approved individual | D-09 | Low. D-09 already routes refusals to CD rows |

## Open Questions (RESOLVED)

1. **Should `ApprovedCustomer` also request `sepa, spei, pix, faster_payments, cop`?**
   - What we know: Blinx's probe customer requested all of them through KYC, and simulate approval approved all 8 [CITED: Q8]. `co_bank_transfer` "Requires `cop` endorsement" [VERIFIED: spec].
   - What's unclear: whether a bare individual requesting them still reaches `active`, and whether EA creates need the endorsement at all.
   - **RESOLVED:** the address prerequisite adds the address only. The EXT-01 sandbox job tries every type. If a type is refused for a missing endorsement, a **test-local** customer with that endorsement is built per D-10's pattern, and CD rows record the rest. `ApprovedCustomer`'s CD-34 proof stays as close to its verified body as possible.
2. **Receipt and developer-rejection types (VA events) are shared with Phase 5 transfers.**
   - What we know: the spec `Receipt` is used by `TransferResponse` and `VirtualAccountEvent`, and `DeveloperRejectionDetails` by StaticMemo, Transfer and VA events [VERIFIED: spec $ref scan].
   - **RESOLVED:** add `shared.Receipt` and `shared.DeveloperRejection` to the wave-1 shared prerequisite, so Phase 5 does not duplicate them. The fallback is a package-local `virtualaccounts.Receipt`, moved to shared in Phase 5.
3. **The VA full-sequence wait exceeds D-14's "about 60 s".**
   - **RESOLVED (provisional):** settle on `funds_received` (60 s bound, inside D-14). Paging proof uses whatever ≥ 2 events exist after 60 s. If only one exists, the paging assertion uses 2 sequential deposits on the same VA (each `funds_received` arrives in seconds). Record observed timings in a CD row. No user change to D-14 is needed.
4. **`travel_rule_data` on VA create.** It is in the spec but not in VAC-01's text, and no shared `TravelRuleData` type exists.
   - **RESOLVED:** out of scope for Phase 4. Integrators use `Client.Do`. Note it in VAC-01's godoc, and let the Phase 5 travel-rule work add the shared type.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain (current) | build/test | ✓ | go1.27.4 | — |
| Go 1.26 floor toolchain | floor check | ✓ | go1.26.11 (via `GOTOOLCHAIN`) | — |
| golangci-lint | lint | ✓ (not on PATH) | v2.15.0 at `~/go/bin/golangci-lint` | Call by full path or add `~/go/bin` to PATH |
| `.env.test` with an `sk-test` key | sandbox tests | ✓ file present (contents not read: a secret-read guard blocks it) | — | Without it, sandbox tests skip cleanly |
| Bridge sandbox reachability | sandbox tests | not probed this session (the guard blocked reading the key) | — | Offline coverage only, plus CD rows |
| Offline suite | baseline | ✓ `go test ./...` green on 2026-12-05 | — | — |

**Missing dependencies with no fallback:** none.
**Missing dependencies with fallback:** golangci-lint is not on `PATH`. Factory agents must call `~/go/bin/golangci-lint`.

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (go1.27.4 / go1.26.11), `internal/fakeserver`, `internal/testkit`, `internal/sandboxtest` |
| Config file | none. `.golangci.yml` for lint |
| Quick run command | `go test ./externalaccounts/... ./wallets/... ./virtualaccounts/... ./internal/sandboxtest/...` |
| Full suite command | `go build ./... && go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./... && ~/go/bin/golangci-lint run ./... && go mod tidy -diff` |
| Sandbox (opt-in) | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -p 1 -run Sandbox ./externalaccounts/ ./wallets/ ./virtualaccounts/ ./internal/sandboxtest/` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| EXT-01 | 9 structs: request body bytes (with `account_type`/`currency`), key present, `Validate` refusals with zero requests | unit | `go test ./externalaccounts -run 'TestCreate\|TestValidate' -count=1` | ❌ Wave 0 |
| EXT-01 | every type created on `ApprovedCustomer` (or CD row) | sandbox | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test ./externalaccounts -run TestSandboxCreate -count=1` | ❌ |
| EXT-02 | detail pointer per type, unknown type keeps shared fields, redaction (9 outputs) for account/params/update params | unit | `go test ./externalaccounts -run 'TestGet\|TestDecode\|TestRedact' -count=1` | ❌ |
| EXT-03 | list query bytes, `All` paging + refusals | unit + sandbox (`Limit: 1`) | `go test ./externalaccounts -run 'TestList\|TestAll' -count=1` | ❌ |
| EXT-04 | PUT body has only set fields, no key | unit + sandbox | `go test ./externalaccounts -run TestUpdate -count=1` | ❌ |
| EXT-05 | DELETE, no key, no body | unit + sandbox | `go test ./externalaccounts -run TestDelete -count=1` | ❌ |
| EXT-06 | bodiless keyed POSTs (`ExpectEmptyBody`) | unit + sandbox | `go test ./externalaccounts -run 'TestDeactivate\|TestReactivate' -count=1` | ❌ |
| EXT-07 | no key, no body; 409 → `IsConflict` (`testdata/errors/409_resource_state_conflict.json`) | unit + sandbox | `go test ./externalaccounts -run TestVerify -count=1` | ❌ (error fixture ✅) |
| WAL-01 | body exactly `{"chain":"base"}`, key present | unit + sandbox (base, solana) | `go test ./wallets -run TestCreate -count=1` | ❌ |
| WAL-02 | `Get`/`GetByID`, balances `Amount.Equal` | unit + sandbox | `go test ./wallets -run TestGet -count=1` | ❌ |
| WAL-03 | `List`/`All`/`ListAcrossCustomers`/`AllAcrossCustomers` | unit + sandbox | `go test ./wallets -run 'TestList\|TestAll' -count=1` | ❌ |
| WAL-04 | bare array decode, per-item Raw | unit + sandbox | `go test ./wallets -run TestTotalBalances -count=1` | ❌ |
| WAL-05 | `starting_time`/`ending_time` format, window validation, `All` keeps filters | unit + sandbox | `go test ./wallets -run 'TestHistory\|TestAllHistory' -count=1` | ❌ |
| WAL-06 | simulate body, live refusal (`ErrSandboxOnly`), `FundedWallet` once-only and cached error | unit + sandbox | `go test ./wallets ./internal/sandboxtest -run 'TestSimulate\|TestFunded' -count=1` | ❌ |
| VAC-01 | create body, instructions decode for 6 variants, `payment_rails` string/array | unit + sandbox (USD) | `go test ./virtualaccounts -run 'TestCreate\|TestInstructions' -count=1` | ❌ |
| VAC-02/03/04/05 | get, list `status` query, partial PUT, bodiless actions | unit + sandbox | `go test ./virtualaccounts -run 'TestGet\|TestList\|TestAll\|TestUpdate\|TestDeactivate\|TestReactivate' -count=1` | ❌ |
| VAC-06 | filter query bytes (`deposit_ids%5B%5D=`), `deposit_id` XOR `deposit_ids`, `All` paging | unit + sandbox | `go test ./virtualaccounts -run 'TestHistory\|TestAllHistory' -count=1` | ❌ |
| VAC-07 | at-most-one refusal, `All` refuses time filters | unit + sandbox | `go test ./virtualaccounts -run TestHistoryAcrossCustomers -count=1` | ❌ |
| VAC-08 | simulate body, `{success, message}` decode, live refusal | unit + sandbox | `go test ./virtualaccounts -run TestSimulateDeposit -count=1` | ❌ |
| VAC-09 | `IsKnown` true for every constant, false for an unknown/uppercase value | unit | `go test ./virtualaccounts -run 'TestEventType\|TestStatus' -count=1` | ❌ |

### Sampling Rate
- **Per task commit:** the quick run command for the touched package plus `go vet ./...`.
- **Per wave merge:** the full suite command.
- **Phase gate:** full suite green plus the sandbox command, with every refusal recorded as a CD row, before `/gsd-verify-work`.

### Wave 0 Gaps
- [ ] `externalaccounts/helpers_test.go`, `wallets/helpers_test.go`, `virtualaccounts/helpers_test.go`: `newService`, `onlyRequest`, `assertRoute`, `assertIdempotencyKey`, `assertJSONBody`, `assertValidation`, created by each package's opener job (EXT-01/WAL-01/VAC-01), copied from `associatedpersons/helpers_test.go`.
- [ ] `*/sandbox_helpers_test.go` per package (VA: raw destination wallet; EXT: per-type valid params).
- [ ] `testdata/sandbox/{externalaccounts,wallets,virtualaccounts}/` scrubbed captures, **after** the scrub-keys prerequisite.
- [ ] Prerequisites (wave 1, not service jobs): the `ApprovedCustomer` address, scrub kept keys plus leak allowances, `shared` enum additions (and `Receipt`/`DeveloperRejection` if Open Question 2 is taken).

## Security Domain

### Applicable ASVS Categories (Level 1)

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (API key) | Already in transport: key/host guard, never logged. Nothing new |
| V3 Session Management | no | — |
| V4 Access Control | partly | `simulate_deposit` refused on a live client (CD-26) |
| V5 Input Validation | yes | `Validate()` before I/O, `request.PathSegment` on every id, `url.Values` for queries, `request.AddStrings` for arrays |
| V6 Cryptography | no | — |
| V7 Error Handling and Logging | yes | `bridge:` errors never echo bodies. Redaction of account numbers, names, addresses, balances, instructions (D-05..D-08), including params structs and `Page[T]` items |
| V8 Data Protection | yes | Full account numbers exist only in params (write-only on the wire). Fixtures scrubbed, leak scan |

### Known Threat Patterns for this stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Account number, IBAN, CLABE, Pix key leaking through `%v`/slog on params or responses | Information disclosure | Value-receiver `Format`/`String`/`GoString`/`LogValue`. `TestRedact*` on value, pointer and containing struct with sentinels |
| `slog` JSON handler marshalling a wire struct with PII | Information disclosure | Own `LogValue` on every wire-encoded PII type (AGENTS rule), including `Destination`, `DepositInstructions`, `EventSource`, `AccountVerification` (`validated_account_owner_name`) |
| Path injection through ids (`../`, `%2F`) redirecting a POST, for example onto the keyless verify route | Tampering, elevation | `request.PathSegment` plus the anchored keyless regex on the escaped path |
| Simulated deposits against production | Tampering | Transport `simulate_` refusal before I/O (CD-26). Godoc flags the endpoints as undocumented |
| PII in committed fixtures | Information disclosure | `scrubfixtures` plus `TestFixtureLeakScan`. Extend kept keys only for enum identifiers, never names or numbers |
| Wallet address treated as secret or not | — | D-07: on-chain addresses are public and printable. Balances are not |

## Sources

### Primary (HIGH confidence)
- `spec/bridge-openapi.json` (vendored, SHA-256 pinned), read and flattened this session: all `CreateExternalAccount*Input`, nested bank-account schemas, `ExternalAccount*`, `UpdateExternalAccountInput`, `BridgeWallet*`, `BridgeWalletChain`, `BridgeWalletEventResponse`, the `VirtualAccount*` schemas, `FeeConfig*`, the query parameter components and the path responses/examples.
- Repo files read this session: `AGENTS.md`, `internal/transport/{verbs,policy,send}.go`, `internal/pagination/pagination.go`, `internal/request/query.go`, `shared/{cursor,page,enums,rails,address,raw}.go`, `internal/sandboxtest/{approved,sandboxtest}.go`, `internal/cmd/scrubfixtures/scrub.go`, `fixtures_leak_test.go`, `customers/{customers,simulate}.go`, `kyclinks/list.go`, `associatedpersons/*_test.go`, `docs/CONTRACT-DECISIONS.md` (CD-1..CD-45), `docs/SCHEMA-MAP.md` (EA/WA/VA rows, shared types).
- `go test ./...`: offline suite green, 2026-12-05.

### Secondary (MEDIUM confidence: real sandbox evidence from Blinx, not yet re-run by this SDK)
- `/Users/massi/Projects/blinx/service/.planning/workstreams/bridge/PROBES.md`: setup facts (address, ToS, verify), Q8, Q9, P6, P8, P13, P60-1..P60-9.
- Blinx captures `test/fixtures/bridge/`: `s05-ea-{us,iban,pix,gb,bre-b,clabe,list}.json`, `p06-wallet-*.json`, `p08-wallet-get.json`, `e59-*.json`, `p60-va-*.json`, `p60-wallet-*.json`.
- Blinx `remote-client/{index,types,client}.ts`.

### Tertiary (LOW confidence)
- https://apidocs.bridge.xyz/platform/wallets/sandbox (WebFetch): documents wallet `simulate_deposit` `{amount, currency}` (example `ousd`) and fake sandbox addresses. No response shape.
- Web search: no Bridge documentation of VA `simulate_deposit` exists.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. Nothing new; every helper was read in-repo.
- Architecture: HIGH. These are Phase 3 patterns; the variant-decode design is discretion over verified spec shapes.
- Pitfalls: MEDIUM-HIGH. The spec quirks are verified. The sandbox behaviours are Blinx-cited, and the `ApprovedCustomer` fitness (A2, A3) is the main unknown.

**Research date:** 2026-12-05
**Valid until:** 2027-01-04 (the spec is republished almost daily; re-check SHA drift with `go run ./internal/cmd/specdrift` before planning if more than a week passes)
