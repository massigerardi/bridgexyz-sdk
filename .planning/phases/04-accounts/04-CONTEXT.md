# Phase 4: Accounts - Context

**Gathered:** 2026-12-05
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 4 fills the three stub packages `externalaccounts`, `wallets` and `virtualaccounts`. The developer can:

- Create, get, list, update, delete, deactivate, reactivate and name-check external bank accounts of every spec account type (EXT-01..07).
- Create and read Bridge custodial wallets, their balances, total balances and history, and fund them in the sandbox (WAL-01..06).
- Create, read, list, update, deactivate and reactivate virtual accounts, read their deposit instructions and history, and post simulated fiat deposits in the sandbox (VAC-01..09).

Out of scope:

- Moving money between these accounts. Transfers, liquidation addresses, static memos and prefunded accounts belong to Phase 5.
- Webhooks belong to Phase 6.

Phase 4 also ships `sandboxtest.FundedWallet(t)` so that Phase 5 starts with money already in a wallet.

</domain>

<decisions>
## Implementation Decisions

Phase 3 conventions carry over unchanged (03-CONTEXT.md):

- Sealed params interfaces (D-01).
- Update params mirror create (D-04).
- `Validate()` checks structure only (D-03).
- Value-receiver redaction through `String`/`GoString`/`Format`/`LogValue` (D-07).
- `IsKnown()` on every open enum. `IsTerminal()` only where a caller would poll for an outcome (D-08/D-11).
- Raw-transport sandbox helpers cached with `sync.Once`, and no cleanup (D-12..D-14).

### External account shapes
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

### What may be printed
- **D-05:** `VirtualAccount` prints only `id`, `customer_id`, `status`, source and destination currencies, and payment rails.
  - Deposit instructions are redacted in every country variant (US, EU/IBAN and the rest): account and routing numbers, IBAN, BIC, beneficiary and holder names.
  - The destination address and memo are also redacted.
- **D-06:** `ExternalAccount` prints `id`, `customer_id`, `account_type`, `currency`, `active`, `deactivation_reason` and `last_4`.
  - Owner name, address, bank name and every number-like field (IBAN, CLABE, Pix key, BR code, sort code, SWIFT details, document numbers) are redacted.
  - The create and update params structs carry the full account number (EXT-02: "never stored or printed by the SDK"), so they redact every one of those fields as well.
- **D-07:** Wallets print `id`, `customer_id`, `chain` and `address`, since an on-chain address is public. Balances, total balances and every history amount are redacted.
  - History events print `id`, `type`, `currency` and `created_at` only. Source and destination details are redacted.
- **D-08:** Every Phase 4 list result redacts through `shared.Page[T]`'s `LogValue` (job 053). Every new item type must therefore implement `slog.LogValuer`, so that its items print their safe fields rather than `[REDACTED]`.

### Sandbox coverage depth
- **D-09:** External accounts get a sandbox create for **every** account type, both Pix forms included, on `sandboxtest.ApprovedCustomer(t)`.
  - If the sandbox refuses a type (missing endorsement, unsupported currency), that type gets a `docs/CONTRACT-DECISIONS.md` row and full offline coverage (spec-fixture round-trip plus a request-shape test) instead of a sandbox pass.
- **D-10:** Every VAC endpoint is sandbox-tested with a **USD** virtual account on `ApprovedCustomer`. Other source currencies (EUR/SEPA, MXN/SPEI, BRL/Pix, GBP/Faster Payments, COP/Bre-B) are best effort:
  - Each uses a dedicated customer whose endorsement is approved through simulate, built in test code.
  - A currency that still can't be created gets a CD row and spec-fixture coverage of its deposit-instruction variant.
- **D-11:** Wallet sandbox tests use **one EVM chain** (`base`) **plus `solana`**. Every other `shared.Chain` value is covered offline through `IsKnown()` and the request-shape test.

### Funded-account helper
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

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Bridge API contract
- `spec/bridge-openapi.json`:
  - The `CreateExternalAccount*Input` variants (9, discriminated by `account_type`), the `ExternalAccount` oneOf (8, `last_4`, `account_number` writeOnly) and `UpdateExternalAccountInput`.
  - The Bridge wallet schemas (`BridgeWalletChain`, `BridgeWalletEventResponse`).
  - The virtual account schemas (the deposit instructions' six country variants, `VirtualAccountSourcePaymentRails`, `EndorsementType`).
- `docs/CONTRACT-DECISIONS.md`: every spec-vs-sandbox disagreement gets a row. CD-45 is the highest row so far. New rows are expected for the `simulate_deposit` response shapes, history cursor fields, refused account types and settle time.
- `docs/SCHEMA-MAP.md`: maps spec schemas to SDK types. Phase 4 types must be added.

### Prior decisions and conventions
- `.planning/phases/03-onboarding/03-CONTEXT.md`: D-01..D-15, the patterns this phase reuses (sealed params, redaction, enums, sandbox helper).
- `AGENTS.md`: package import rules, the redaction rule (PII types implement `LogValue`, `shared.Page` included), the `shared` package rule and validation commands.
- `.claude/CLAUDE.md` ("Key Patterns"): `Amount` (string-encoded, never `omitzero`), `Timestamp`, pagination (`List` plus `All` via `iter.Seq2`) and the sandbox test gating.

### Requirements and roadmap
- `.planning/REQUIREMENTS.md`: EXT-01..07, WAL-01..06, VAC-01..09 (exact endpoints, keyed/keyless/bodiless rules, filters).
- `.planning/ROADMAP.md` (Phase 4): success criteria, the factory queue (`EXT-01 →`, `WAL-01 →`, `VAC-01 →`, `VAC-06 → VAC-07`) and the open research questions.

### Real-behaviour evidence
- `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/remote-client/`: Blinx's production TypeScript Bridge client. Its sandbox probe notes rank above the public spec (external accounts, virtual accounts, wallets, and the keyless `verify` POST).

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `externalaccounts/`, `wallets/`, `virtualaccounts/`: stub packages with `Service` plus `NewService(client)`, already wired into `bridge.Client`.
- `internal/transport/verbs.go`: `Get`, `Post` (keyed), `PostBodiless` (deactivate/reactivate), `PostKeyless` (EXT-07 `verify`), `Put`, `Delete`.
- `internal/transport/policy.go` `hasSimulateSegment`: already refuses `simulate_` paths on a live client, `/wallets/w/simulate%5Fdeposit` included (pinned in `simulate_test.go`).
- `internal/pagination.All`, `shared.CursorParams`, `shared.Page[T]` (with `LogValue`): list methods plus `All` iterators.
- `shared.Amount`, `shared.Timestamp`, `shared.Raw`/`AttachRawJSON`, `shared.Address` (redacting).
- `shared.Currency`, `shared.Chain`, `shared.Endorsement`, `shared.PaymentRail`, `shared.CoBankTransferDocumentType`, `shared.VirtualAccountActivationStatus`: existing open enums, with `IsKnown()`, to reuse rather than redefine.
- `request.PathSegment`: checks every customer, external account, wallet and virtual account id before it goes into a path.
- `internal/sandboxtest`: `Client`, `RequireWrite`, `IdempotencyKey`, `UniqueEmail` and `ApprovedCustomer`, which is the template for `FundedWallet` (`sync.Once`, cached error, bounded `awaitActive`-style poll).
- `internal/testkit/redact.go`: the redaction test helpers used by every Phase 3 `*_redact_test.go`.

### Established Patterns
- Sealed params: an unexported marker method on each params struct, and a single `Create(ctx, customerID, params, key)` method.
- Redaction: value-receiver `Format`/`String`/`GoString`/`LogValue` that print allow-listed fields only, tested for `%v`, `%+v`, `%#v` and slog JSON.
- Sandbox tests: `sandbox_*_test.go`, gated by `BRIDGE_SANDBOX`/`BRIDGE_SANDBOX_WRITE`, run serially with `-count=1 -p 1`.
- Offline tests: an in-memory round-tripper or `internal/fakeserver`, plus spec fixtures in `testdata/spec/`.

### Integration Points
- `bridge.Client.ExternalAccounts`, `.Wallets` and `.VirtualAccounts` already exist. Methods are added to the stub `Service`s.
- `FundedWallet` sits on top of `ApprovedCustomer`, and Phase 5 consumes it.
- Virtual account destinations can point at a Bridge wallet (`bridge_wallet_id`) or a prefunded account. The prefunded account type itself is Phase 5. Phase 4 only sends the id.

</code_context>

<specifics>
## Specific Ideas

- Open research questions from the roadmap, to settle in `gsd-phase-researcher` or early sandbox probes:
  - Which field wallet and virtual account history cursors take (an item `id` or an event id).
  - The `simulate_deposit` response shapes for wallet and virtual account.
  - Whether the rule against mixing cursors and time filters (VAC-07) also applies to wallet history (`starting_time`/`ending_time`).
- EXT-07 `verify` must stay keyless and bodiless by construction (`PostKeyless`). Per the CLAUDE.md net/http replay note, it is never auto-replayed.
- `GET /wallets/total_balances` returns a bare JSON array, not the `{count, data}` envelope.

</specifics>

<deferred>
## Deferred Ideas

- `sandboxtest.FundedVirtualAccount(t)`: considered and not chosen for Phase 4 (D-13). Phase 5 adds it if a fiat-start transfer flow needs it.

</deferred>

---

*Phase: 04-accounts*
*Context gathered: 2026-12-05*
