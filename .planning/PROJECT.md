# Bridge Go SDK

## What This Is

An open-source Go client library (`github.com/massigerardi/bridgexyz-sdk`, package `bridge`) for the Bridge API (bridge.xyz), the stablecoin orchestration platform. It is for Go developers who use Bridge for customer onboarding (KYC/KYB), fiat on-ramp through virtual accounts, off-ramp to external bank accounts, custodial wallets, transfers and webhooks. The first public release (v0.x) covers the surface that Blinx's production TypeScript integration uses today, plus the obvious gaps around it, so that the Blinx integration can later be ported to Go on top of this SDK.

## Core Value

Every SDK call works against the real Bridge sandbox (`https://api.sandbox.bridge.xyz/v0`): auth, idempotency, paths and request/response shapes match what Bridge actually accepts and returns. Wide coverage is worth nothing if the calls don't work.

## Requirements

### Validated

- ✓ **Foundations**: client with `New(apiKey, opts...)` and functional options, `Api-Key` auth, sandbox/live host chosen only by option (no base-URL override; tests inject `*http.Client`), key/host guard (an `sk-test` key on the live host, or a non-test key on the sandbox host, is refused before any network), typed `*APIError` / `*ValidationError`, decimal `Amount` type, tolerant timestamp type, path-segment escaping that refuses blank and dot-segment ids, response body size limit, secrets never leaked through `%v` or logs — Phase 1
- ✓ **Idempotency**: every POST takes a required caller-supplied idempotency key (refused when blank, before any network), except the documented keyless POSTs (external account `verify`), which cannot send one. Bodiless POSTs (`deactivate`, `reactivate`, `simulate_kyc_approval`, `tos_links`, `execute`) still carry a key. GET/PUT/DELETE never send one. No retry loop in the SDK — Phase 1
- ✓ **Exchange Rates**: get rate for a currency pair — Phase 1
- ✓ **Webhooks (incoming)**: `webhook` package (imports only `shared`) verifies `X-Webhook-Signature: t=<ms>,v0=<base64>` with RSA PKCS#1 v1.5 over `SHA256(SHA256("<t>." + raw body))`, several keys for rotation, a configurable freshness window (10 min default), typed `Event` with redaction, `DecodeObject[T]`, a verifying `http.Handler` with `WithErrorHandler`, and `webhook/webhooktest` signing helpers — Phase 2
- ✓ **Customers**: individual and business create through one sealed `Create` (every spec payload field, `Validate()` before any request), get with endorsements and requirements, list and `All` by email, partial update (`middle_name` clearable with `null`), delete, ToS link and ToS acceptance link, hosted KYC link (`endorsement`, `redirect_uri`, `dedicated`), sandbox-only `SimulateKYCApproval` and `sandboxtest.ApprovedCustomer`, `Status`/`KYCStatus` with `IsKnown`/`IsTerminal` — Phase 3
- ✓ **Associated Persons**: list, create (false ownership/control/signer flags always sent), get, partial update and delete, on both the customer-scoped and the top-level paths — Phase 3
- ✓ **KYC Links**: create, get, list and `All` by `customer_id` or `email` (cursor is a customer id, CD-44) — Phase 3

### Active

<!-- v0.x scope. Hypotheses until verified against the sandbox. -->

- [ ] **External Accounts**: create, get, list (customer-scoped and global), update, delete, deactivate, reactivate, keyless `verify`
- [ ] **Wallets**: create, get (with balances), list (customer-scoped and global), total balances, history; sandbox-only `simulate_deposit` (undocumented by Bridge, flagged in godoc)
- [ ] **Virtual Accounts**: create, get, list (customer-scoped and global), update, deactivate, reactivate, history (per-account and global); sandbox-only `simulate_deposit` (undocumented by Bridge, flagged in godoc)
- [ ] **Transfers**: create, dry run (with its own idempotency key, never shared with the real create), get, list (global and per-customer), update, cancel (`DELETE`), execute, pending
- [ ] **Liquidation Addresses**: create, get, list (customer-scoped and global), update, balances, drains (list, global, pending, execute)
- [ ] **Static Memos**: create, get, list (customer-scoped and global), update, history
- [ ] **Prefunded Accounts**: list, get, history
- [ ] **Webhooks (management)**: create, list, update, delete, logs, events, redeliver an event (`send`), global webhook events
- [ ] **Extras**: `iter.Seq2` auto-pagination over Bridge cursor lists, `Client.Do` escape hatch (still enforces the host guard and idempotency rules), typed status enums with `IsTerminal()` (transfers, KYC, virtual accounts, drains). *(Phase 1 shipped the pagination engine and `Client.Do`; per-service iterators and `IsTerminal()` remain.)*
- [ ] Opt-in sandbox integration tests for every in-scope endpoint, with credentials from `.env.test`
- [ ] Open-source release quality: GitHub Actions CI, a runnable example per service, full godoc, README with a coverage table, CHANGELOG and CONTRIBUTING, and a v0.x tag

### Out of Scope

- Cards (card accounts, cardholders, statements, mobile wallet provisioning): not used by Blinx and a separate product line. Comes after v0.x
- Plaid link requests and public-token exchange: not used, needs a browser flow
- Developer fees and fee configurations (`/dev_fee_configs`, `/developer/*`, `/fees/configurations`), rewards, RFIs, travel rule data, crypto return policies, batch settlement schedules, fiat payout configuration, funds requests: not used. Added in later releases
- Reference lists (`/lists/countries`, `/lists/occupation_codes`) and `api_keys` / `whoami`: considered and left out of v0.x by choice. Reachable through `Client.Do`
- Retries, rate limiting and caching inside the SDK: a transport-level retry cannot know whether a write landed. Callers control retries with idempotency keys, `ctx` and `WithHTTPClient`
- Auto-generated idempotency keys: the caller must own deterministic keys so a replay is safe. That lesson cost Blinx real effort
- A base-URL override option: it would bypass the key/host guard. Tests inject the HTTP client instead
- A v1.0.0 stability promise: the first release is v0.x, while the remaining sections are still to come

## Context

- **Greenfield.** Empty repository, initialized 2026-12-01.
- **Reference implementation.** Blinx's production TypeScript integration at `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/` (about 16.8k lines). `remote-client/index.ts` is the endpoint facade (9 groups, about 40 endpoints). `remote-client/client.ts` is the transport (host/key guard, prepared requests, keyless POST allowlist). `webhooks/signature.ts` handles signature verification. Its comments record sandbox-verified behaviour that the public docs get wrong or leave out, and the Go SDK should inherit it:
  - `POST /customers/{c}/external_accounts/{e}/verify` answers 422 when an `Idempotency-Key` is set, and 200 without one. A repeat while a check is running answers 409.
  - The webhook signature covers SHA256(SHA256(`"<t>." + raw`)). Verifying the raw string fails every real delivery.
  - `simulate_deposit` on wallets and virtual accounts exists in the sandbox but is not in the public OpenAPI spec.
  - The transfer dry run is `POST /transfers` with `dry_run: true`, and it requires a key. In the sandbox, a real create that reused a dry-run key created a real transfer (Bridge does not store dry runs). The reverse order (a dry run after a create, with the same key) has not been tested and could replay the real transfer, so the two must use separate keys.
  - Reusing a key with a different body answers a permanent 422 (`Bad Idempotency Key`). The sandbox held keys for at least 128 h, not the documented 24 h.
  - Sandbox keys start with `sk-test`. The live prefix is unverified.
  - `encodeURIComponent` alone lets `..` and blank ids rewrite paths, so ids must be validated as well as escaped.
- **Future consumer.** Blinx's Bridge integration may be ported to Go. The SDK must cover everything the Blinx facade calls, with compatible semantics.
- **Spec source.** The current public OpenAPI spec, at `https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json` (linked from `apidocs.bridge.xyz/llms.txt`). Its version field is always `"1"`, so it is pinned by date and SHA-256 (fetched 2026-12-01, saved at `.planning/research/bridge-openapi.json`). Blinx's copy (`blinx/service/docs/bridge/openapi.json`) has the same paths but older types (no SWIFT). The sandbox is the final word when the spec and the sandbox disagree.
- **API conventions.** Base path `/v0`. `Api-Key` header. `Idempotency-Key` header on POST. Decimal amounts are sent as strings. Lists use cursor pagination (`limit`, `starting_after`, `ending_before`).
- **Sibling pattern.** This mirrors `/Users/massi/Projects/ambulando/yellowcard-sdk`: the same layout conventions, opt-in sandbox test gating, typed errors, redaction, and release process.
- **Execution model.** Work is built by the software factory (`factory` skill). `/factory from-gsd <phase>` queues each phase's requirements, one requirement per job, and each job goes through spec → build → 4-lens review → approve → merge to `main`. Requirements must therefore be atomic, independently buildable and reviewable, with explicit cross-requirement dependencies.
- **Agent guidance.** Factory agents read a tracked `AGENTS.md`. `CLAUDE.md` stays gitignored and private.

## Constraints

- **Tech stack**: Go, minimum `go 1.26` (CI on 1.26 and 1.27). Standard library plus one decimal library for money. No other runtime dependencies without a recorded decision
- **Testability**: Every in-scope endpoint must be testable against `https://api.sandbox.bridge.xyz/v0`. Sandbox tests are gated by environment variables (read and write gated separately), not build tags, and skip cleanly when `.env.test` is absent, so `go test ./...` stays offline. `.env.test` is never committed
- **API shape**: Services mirror Bridge's documentation resource groups (Customers, Associated Persons, KYC Links, External Accounts, Wallets, Virtual Accounts, Transfers, Liquidation Addresses, Static Memos, Prefunded Accounts, Exchange Rates, Webhooks)
- **Compatibility**: Every endpoint and behaviour the Blinx facade relies on must be covered, so the TypeScript-to-Go port needs no SDK changes
- **Breaking changes**: Allowed freely before v1.0.0
- **Git**: Planning lives in `.planning/` on `main`. Factory jobs branch from `main` and merge into it. Never push without being asked. **Never add `Co-Authored-By` or AI-attribution trailers to commits.**
- **Security**: Secrets are never logged or echoed. Types that carry credentials or PII (API keys, customer identity data, bank details) must not leak them through `%v`. Path segments are validated and escaped. Response bodies are size-limited. Simulate endpoints refuse to run on a live client

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Module `github.com/massigerardi/bridgexyz-sdk`, package `bridge` | User's personal GitHub namespace for the public release | ✓ Good — module path renamed from `bridge-sdk` to match the GitHub repo `massigerardi/bridgexyz-sdk` (2026-12-12), before the first tag |
| v0.x scope = Blinx facade + completion of its 9 groups + liquidation addresses + static memos + prefunded accounts | Real usage defines the core, and the gaps integrators expect come with it. Cards/Plaid/fees etc. come later | — Pending |
| Required caller-supplied idempotency key on every POST, with a keyless allowlist | A replay is only safe when the key is deterministic. Blinx proved `verify` refuses a key | ✓ Good — enforced in `transport.Send` before any I/O (Phase 1, FND-08) |
| Key/host guard and no base-URL override | Prevents sending a sandbox key to live or a live key to the sandbox. An override would bypass the guard | ✓ Good — guard + AST test; tests use an in-memory RoundTripper (Phase 1, FND-03/11) |
| Sandbox-only `simulate_*` methods refuse a live client synchronously | Prevents fake money movement calls against production | ✓ Good — refused in transport for services and `Client.Do` (Phase 1, FND-09) |
| Keep undocumented `simulate_deposit` endpoints, flagged in godoc | Essential for end-to-end sandbox tests. Blinx verified they work | — Pending |
| Public Bridge OpenAPI spec as the contract source, with the sandbox as the final word | The public spec is the current, citable source for an open-source SDK | — Pending |
| No retry loop in the SDK | A transport retry cannot know whether a write landed. Callers retry with the same idempotency key | ✓ Good — single attempt, tested (Phase 1) |
| Extras in v0.x: webhook handler and test helpers, iterators, `Client.Do`, status helpers | Same full first release as yellowcard-sdk | — Pending |
| Execute through the software factory, one requirement per job | Each change gets a spec, a 4-lens review and an approval gate | ✓ Good — Phase 1's 20 requirements shipped this way; GSD SUMMARY.md files are written retroactively from factory jobs |
| Golden webhook proof is digest-only (header, inner digest, public PEM; body withheld) | The real delivery body carries account identifiers and must never be committed | ✓ Good — TestGolden + leak scan with empty allowlist; UAT 21 confirmed no identifiers reached the repo (Phase 2, D-01) |
| The private webhook test key is never committed (overrides D-03) | Only the public half is needed in CI; the encoded-message comparison stands in for the byte-for-byte check | ✓ Accepted in Phase 2 UAT (test 16) |
| A Verifier without keys answers 401, with exported `webhook.ErrNoKeys` | Integrators can tell misconfiguration from forgery via `errors.Is` while the status stays an auth failure | ✓ Accepted in Phase 2 UAT (test 17, gap G-02-17 closed by 02-09) |
| `IdempotencyKey` refuses JSON encoding | Keys must never leak via slog JSON or be silently replaced by a constant placeholder | ✓ Accepted in Phase 1 UAT |
| Every SDK type holding a `shared.Address` implements its own `LogValue`; caller structs are the caller's responsibility | Address JSON is Bridge's request body, so it cannot be redacted at the JSON level | ✓ Accepted in Phase 1 UAT |
| Resource ids stay in error text; queries and Bridge message/body never do | Ids are needed for debugging and are not treated as PII | ✓ Accepted in Phase 1 UAT |
| `KYCLinks.All` pages by the last item's `customer_id` | Bridge's `/kyc_links` cursor takes a customer id and refuses a link id (sandbox, CD-44) | ✓ Accepted in Phase 3 UAT (test 23) as a known limit: links of one customer can be skipped at a page boundary |
| An empty customer update sends `{}`; `UpdateBusinessParams` keeps `associated_persons` for Bridge to reject | Update params alias the create params so every spec field is sendable; no client-side refusal of a valid no-op | ✓ Accepted in Phase 3 UAT (test 22) |
| `shared.Page[T]` implements `LogValue` (count plus each item's own LogValue, `[REDACTED]` fallback) | List pages are SDK-owned containers, so the caller-container slog limit (AR-3) must not apply to them | ✓ Good — security audit finding T-03-48 fixed by factory job 053 (Phase 3) |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-12-05 after Phase 3*
