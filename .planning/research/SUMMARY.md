# Project Research Summary

**Project:** Bridge Go SDK (`github.com/massigerardi/bridge-sdk`, package `bridge`)
**Domain:** Open-source Go client SDK for a money-moving REST API (Bridge stablecoin orchestration, `/v0`): KYC/KYB customers, external accounts, wallets, virtual accounts, transfers, liquidation addresses, static memos, webhooks
**Researched:** 2026-12-01
**Confidence:** HIGH (most wire behaviour is sandbox-verified by Blinx; toolchain claims were executed on go1.26.11 and go1.27.3)

## Executive Summary

This is a hand-written, stdlib-first Go API client for an API whose public spec is often wrong. Bridge republishes its OpenAPI spec almost daily, ships enum values without notice, documents malformed list schemas, returns 200 or 201 inconsistently, and has undocumented behaviour (keyless `verify`, `simulate_deposit`, empty-body DELETE) that only Blinx's sandbox probes reveal. Expert practice here is the stripe-go ergonomic bar (context-first calls, `iter.Seq2` pagination, a webhook verifier with signing test helpers, a raw escape hatch) **minus** stripe-go's auto-retries and auto-generated idempotency keys, which are unsafe for money movement. No official or credible typed Bridge SDK exists in any language, so correctness against the sandbox is the whole differentiator.

The recommended approach: Go 1.26 floor, one runtime dependency (`shopspring/decimal` v1.6.0 behind an SDK-owned string-encoded `Amount`), sub-packages per documentation group (as the sibling `yellowcard-sdk` actually shipped), and **one transport choke point** (`internal/transport.Send`) that enforces every safety rule: key/host guard fixed by a `sandbox bool` (no base URL anywhere, even internally), required named-type idempotency key on POST, an anchored keyless-POST allowlist, `simulate_*` refused on live, path-segment validation, redirect refusal, a 10 MiB response cap and typed errors. Services stay thin and path-owning. Inbound webhook verification lives in a client-free `webhook` package that imports only `shared`. Phase 1 pre-seeds `shared` enums and pre-wires all 12 `Client` fields so the factory can then run service jobs in parallel without merge conflicts.

The key risks are tests that agree with the code instead of with Bridge (the yellowcard-sdk bug class: fixtures produced from SDK structs, symmetric sign/verify tests), the Go-specific webhook double hash (`rsa.VerifyPKCS1v15` does not hash, so Go must pass `sha256(sha256("<t>."+raw))`), Go's strict decoding failing a whole response on one drifted field, and Go zero-value semantics corrupting PUT merges and idempotent replays. Mitigation: literal JSON fixtures only (spec examples and scrubbed sandbox captures), golden request bodies, an independent webhook vector (captured real delivery plus an openssl vector), open string enums, pointer/`Nullable[T]` request fields, and an opt-in sandbox test for every endpoint.

## Key Findings

### Recommended Stack

Pure stdlib plus one decimal library. Everything needed exists at Go 1.26; several sibling recommendations (stdlib `uuid`, `httptest.NewTestServer`, `synctest.Sleep`, `encoding/json/v2`) are 1.27-only and break the 1.26 CI row. `go vet` (stdversion) catches them; `go build` on 1.27 does not. Details: STACK.md.

**Core technologies:**
- **Go `go 1.26`** (CI matrix 1.26.x + 1.27.x, no `toolchain` line): `iter.Seq2`, `errors.AsType`, `new(expr)`, `testing/synctest` all available.
- **shopspring/decimal v1.6.0**, wrapped as `shared.Amount`: lossless, zero deps. The wrapper always marshals a quoted string (Bridge types every amount/rate as `string`) and is immune to the process-global `MarshalJSONWithoutQuotes`. Keep the caller's scale (`StringFixed(-exp)`); never round.
- **`encoding/json` v1 API**: ignores unknown fields (forward compatible). Never `DisallowUnknownFields` in library code.
- **`crypto/rsa` + `sha256` + `x509` + `pem` + `base64.StdEncoding.Strict()`**: RSA PKCS#1 v1.5 webhook verification, SPKI PEM keys with PKCS#1 fallback and literal-`\n` unescaping.
- **Tooling**: golangci-lint v2.15.0 (config verified, incl. `forbidigo` bans on `http.DefaultClient` and decimal globals, `modernize` `omitzero` disabled), govulncheck v1.10.0 via `go run`, actions v7, no test-only deps (no testify/go-cmp/godotenv), Keep a Changelog + annotated tags, no goreleaser.

### Expected Features

81 in-scope operations across 12 groups (FEATURES.md section 1 inventory, row ids CU/AP/KL/EA/WA/VA/TR/LA/SM/PA/FX/WH). Every Blinx facade method (41 methods, 40 endpoints) maps to an in-scope row.

**Must have (table stakes):**
- `bridge.New(apiKey, opts...)`, `WithSandbox`, `WithHTTPClient`; ctx-first methods; one method per endpoint grouped by service.
- Typed request/response structs tolerant of unknown fields and new enum values; 9-variant external-account oneOf (incl. new SWIFT).
- Required idempotency key on every POST, keyless `verify`, no key on GET/PUT/DELETE; no SDK retries.
- `Page[T]{Count, Data}` with cursor params (no `HasMore`: it does not exist).
- `*APIError` decoding three envelope shapes, `*ValidationError`, `Is*` predicates.
- Webhook signature verification with key rotation and staleness check.
- Open status enums, sandbox simulate helpers, redaction of keys and PII, godoc + example per service.

**Should have (differentiators):**
- Sandbox-verified quirks encoded with regression tests and per-endpoint opt-in sandbox tests (README "verified" column).
- Separate `Transfers.DryRun` returning `DryRunResult{State, Notes}`, never `*Transfer`.
- `All` iterators (`iter.Seq2`) on cursor lists only; verifying `http.Handler`; `DecodeObject[T]` typed events; `webhooktest` signing helpers.
- `IsTerminal()`/`IsKnown()` on status types; guarded `Client.Do` escape hatch; spec drift script.

**Defer (v0.x later / post v0.x):**
- Static templates (CU-11, TR-8); raw-JSON accessor on responses; `lists/*`, `api_keys/whoami` (via `Client.Do`); cards, Plaid, fees, rewards, RFIs, travel rule, etc.
- Anti-features (never): retries, auto keys, base-URL override, OpenAPI code generation, closed enums, invented `has_more` / `webhooks.Get`, polling helpers, flow helpers, built-in logging/telemetry.

### Architecture Approach

Sub-package layout: root `bridge` (wiring only: `Client` with 12 service fields, `New`, options, `Do`, redaction), leaf `shared` (errors, `Amount`, `Timestamp`, `IdempotencyKey`, `Page[T]`, pre-seeded cross-service enums, `Address`), `internal/{transport, request, pagination, fakeserver, sandboxtest, testkit, dotenv}`, 12 service packages named after doc groups, plus `webhook` and `webhook/webhooktest`. Strict dependency direction: `root -> services -> internal -> shared`; `webhook -> shared` only. No state after `New`. Details: ARCHITECTURE.md.

**Major components:**
1. **`internal/transport.Send`**: the single choke point: guard, route-policy tables (keyless POST, sandbox-only, bodiless keyed POST), marshal once, headers, no redirects, size cap, `APIError` building. Verbs `Post(key)`, `PostKeyless`, `Put`, `Delete` make misuse unwritable.
2. **Service packages**: exact paths, `XxxParams.Validate()` before I/O, response types, status enums; `List`/`All` naming grammar (`ListForCustomer`, `ListAcrossCustomers`) recorded in `AGENTS.md`.
3. **`internal/pagination.All[T]`**: sends `limit` explicitly (100), stops on `len(data) < limit`, detects stalled cursors, refuses mixed cursor/time filters.
4. **`webhook`**: `Verifier` (multi-key, multi-`v0`, tolerance), `ConstructEvent`, `Handler`, `DecodeObject[T]`; never imports services.
5. **Test harness**: `fakeserver` (host-rewriting RoundTripper that asserts the real Bridge host, literal fixtures, independent header-rule checks), `sandboxtest` (env gating, `ApprovedCustomer(t)` via raw transport).

### Critical Pitfalls

1. **Round-trip tests (yellowcard-sdk bug class)**: fixtures must be literal JSON files (spec examples, scrubbed sandbox captures); request assertions compare exact bytes, path and query; ban `Encode(<sdk type>)` in test handlers (review lens + CI grep).
2. **Webhook double hash in Go**: `outer := sha256(sha256("<t>."+raw))`, verify over raw bytes; `t` is milliseconds; strict base64; split on the first `=`; test against a captured real delivery and an openssl vector, plus negative vectors (single hash, seconds timestamp, re-serialised body).
3. **Idempotency rules per route**: `verify` refuses a key (422), every other POST incl. dry run requires one; a reused key with a drifted body is a permanent 422 (key held at least 128 h in sandbox, not 24 h). Enforce in the transport; add `IsIdempotencyConflict` (keyed on `error: "Bad Idempotency Key"`, no `code`); pin golden request bodies so SDK upgrades do not change bytes silently.
4. **Strict decoding vs shape drift**: `payment_rails` is an array, `source.key` is an object or string, simulate endpoints return their own shapes, DELETE transfer returns an empty body, verification fields are `null`. Use union types, pointers for optional response fields, open enums, empty-2xx tolerance, and types built from sandbox fixtures, not the spec alone.
5. **Zero values and PUT merges**: `omitempty` cannot send `false`, `"0"`, `[]` or `null`; reusing create structs for PUT wipes stored KYB data. Separate all-optional update types, pointers, a narrowly used `Nullable[T]`, golden tests for each tri-state field.

Also critical: path validation beyond escaping (`..`, blank ids, no `url.JoinPath`), secrets via `%+v`/`*url.Error`/redirect-forwarded `Api-Key`, iterator 400 on page 2 when cursors mix with time filters.

## Cross-File Conflicts (resolve in requirements)

| Topic | Positions | Recommendation |
|-------|-----------|----------------|
| **Dry-run / create key collision direction** | PROJECT.md: the real create could replay the dry-run response. PITFALLS (sandbox Q10b): a create reusing a dry-run key **creates a real transfer**; Bridge does not store dry runs. The reverse (dry run after create, same key) is unprobed and could replay the real 201 transfer. | Keep separate keys. Correct PROJECT.md and godoc rationale to "the reverse order is unprobed and behaviour may change". `DryRun` copies params, never mutates them. |
| **Package layout** | STACK/FEATURES assume a single `bridge` package (`client.Customers.ListAll`, `bridgetest.SignWebhook`, free `VerifySignature(...)`). ARCHITECTURE: sub-packages per group, `All`, `webhook/webhooktest`, `Verifier` struct. | Adopt ARCHITECTURE (sibling shipped it; parallel factory jobs need separate directories). Iterator name is `All`, not `ListAll`. Keep `Verifier.Verify(header, body)` usable from any router. |
| **Which lists paginate** | All agree on cursor lists and on non-cursor `{data}` lists: AP-1, PA-1, WH-2, WH-5, WH-6 (WH-6 also has `count`). WA-6 is a bare array. Spec schemas are malformed for LA-6 balances, LA-7 drains and PA-3 prefunded history. WH-8 is ascending. | `All` only on cursor rows; LA-7 and PA-3 modelled as cursor lists pending sandbox confirmation; LA-6 marked deprecated. |
| **Cursor + time filters** | ARCHITECTURE: `All` refuses exclusive filters. PITFALLS: alternatively page by an `updated_after_ms` watermark. Wallet history allows `starting_time`/`ending_time` with `starting_after` (ending exclusive). | v0.x: `All` refuses the exclusive set on transfers and VA history (cursor-only paging); per-endpoint rule recorded in each service; watermark paging deferred. Whether exclusion applies to drains is unverified. |
| **Open enums vs `IsTerminal()`** | FEATURES terminal set includes `error` and excludes `returned`. PITFALLS: Bridge says `error` is **not** terminal; `canceled`, `returned` need doc check. All agree unknown values must decode and return false. | Open string types + constants (union of all sources). Decide `error` and `returned` explicitly in requirements; lean on Bridge docs (`error` non-terminal). `IsTerminal` has no `default: true`. |
| **`Amount` and omission** | STACK: never `omitzero` on `Amount`; optional amounts are `*Amount` + `omitempty`. PITFALLS: `Amount{d, set bool}` whose `IsZero()` means unset so `omitzero` works. | Pick one in Foundations. STACK's `*Amount` is simpler, verified, and consistent with the `modernize` lint setting. |
| **`APIError.Error()` content** | ARCHITECTURE/PITFALLS: method, path, status, code, request id only; `Message` stays a field (it echoes submitted data). FEATURES lists `Message` but takes no position. | Exclude Bridge's message from `Error()` (security constraint); record the debuggability trade-off as a decision. |
| **Webhook handler status codes** | STACK: 400 on stale or bad signature. ARCHITECTURE: 401 bad/malformed, 400 stale, 413 oversize, 500 on handler error. | Adopt ARCHITECTURE mapping. |
| **Sandbox webhook delivery** | FEATURES (spec text): sandbox delivers no events. PITFALLS (sandbox Q1/P60-8): it delivers after `PUT status: active`. | Trust the sandbox capture; endpoints start disabled. Sandbox tests still should not wait on deliveries. |
| **Bodiless POSTs** | PITFALLS correction: `deactivate`, `reactivate`, `simulate_kyc_approval`, `tos_links`, `execute` are bodiless but keyed. | Transport needs a "keyed, `http.NoBody`" form as well as keyless. |
| **Date fields** | PITFALLS adds `yyyy-mm-dd` (`birth_date` etc.); STACK covers only `Timestamp`. | Add a `shared.Date` type in Foundations. |

## Open Scope Questions for Requirements

1. **4 GAP endpoints**: FEATURES recommends adding top-level `GET/PUT/DELETE /associated_persons/{id}` (AP-6..8) and `GET /static_memos/history` (SM-7). Low cost, reuse existing types. Recommend: include. Defer CU-11 and TR-8 (static templates).
2. **`APIError.Error()`** with or without Bridge's message. Recommend: without.
3. **Is transfer state `error` terminal?** (also `returned`, `missing_return_policy`). Recommend: `error` not terminal per Bridge docs; document it.
4. **`POST /webhooks/{id}/send` idempotency key**: spec declares none; Blinx sends one (unit-tested only). Probe in the webhook management phase; if refused, add to the keyless allowlist. Until then the transport requires a key (fails closed).
5. **Live key prefix** unknown: guard only on `sk-test` vs not.
6. **PROJECT.md corrections**: dry-run rationale, idempotency window (do not promise 24 h), bodiless keyed POST list.

## Implications for Roadmap

Follow ARCHITECTURE's build order; it matches the factory's one-requirement-per-job model. Sandbox tests ship with each service, not in a separate phase.

### Phase 1: Foundations
**Rationale:** The transport is the single point of failure; every service depends on it, and pre-seeding/pre-wiring removes merge hotspots for parallel jobs.
**Delivers:** Repo skeleton, `go.mod`, `AGENTS.md` (naming grammar, import and fixture rules), vendored spec pinned by SHA-256, schema map; `shared` (errors incl. `IsIdempotencyConflict`/`IsDeveloperLimitsExceeded`, `UnreadableResponseError`, `Amount`, `Timestamp`, `Date`, `IdempotencyKey`, `Page[T]`, `Nullable[T]`, all cross-service enums, `Address`); `internal/request`; `internal/transport` with full policy; root `Client` pre-wired with 12 stub services, `Do`, redaction; test harness; `internal/pagination`; CI + lint. **Gate:** `exchangerates.Get` end to end plus a real sandbox smoke.
**Addresses:** Foundations, Idempotency, Extras (`Client.Do`, iterator core), Exchange Rates.
**Avoids:** P1, P4, P5, P7, P8, P9, P11, P12, P14, P15, P16, P17, P18.

### Phase 2: Inbound Webhooks
**Rationale:** Pure, depends only on `shared`; fills idle factory capacity during Phase 1's sequential tail.
**Delivers:** `ParsePublicKey`, `Verifier.Verify` (golden real delivery + openssl vector + negatives), `Event`/`ConstructEvent`/`DecodeObject[T]`, `Handler`, `webhooktest`.
**Avoids:** P2, P3, P21, P25.

### Phase 3: Onboarding (Customers, Associated Persons, KYC Links)
**Rationale:** Almost every other sandbox test needs a KYC-approved customer; `SimulateKYCApproval` and `sandboxtest.ApprovedCustomer(t)` gate later phases.
**Delivers:** CU-1..CU-9 (CU-10 lives with transfers), AP-1..AP-5 (+AP-6..8 if accepted), KL-1..KL-3.
**Avoids:** P9, P10 (separate all-optional update types; partial AP PUT), P12 (PII redaction on params), P27.

### Phase 4: Accounts (External Accounts, Wallets, Virtual Accounts)
**Rationale:** Parallel after Phase 3; wallets + `simulate_deposit` are the proven sandbox money source for transfers.
**Delivers:** EA-1..EA-9 (9-variant oneOf, keyless `Verify`, 409 semantics), WA-1..WA-8, VA-1..VA-10 (history per account and global).
**Avoids:** P4 (keyless verify), P7 (`payment_rails` array, simulate shapes), P13 (VA history exclusive filters, wallet-history window).

### Phase 5: Money Movement (Transfers, Liquidation Addresses, Static Memos, Prefunded Accounts)
**Rationale:** Transfers need funded wallets (Phase 4) and external accounts; LA/SM/PA are parallel siblings.
**Delivers:** TR-1..TR-7 + DryRun + CU-10, `TransferState.IsTerminal`; LA-1..LA-10 incl. drains; SM-1..SM-6 (+SM-7); PA-1..PA-3.
**Avoids:** P6, P8 (2-dp limits, echo canonicalisation in godoc), P20, P23, P26 (cancel within seconds of auto-advance).

### Phase 6: Webhook Management
**Rationale:** Small and independent; feeds `public_key` into the Phase 2 verifier; must probe the `/send` key rule.
**Delivers:** WH-1..WH-8 (created disabled, max 5, ascending global events).
**Avoids:** P22, P9 (`event_categories: []`).

### Phase 7: Release
**Rationale:** Needs full coverage for the README table and per-endpoint verification status.
**Delivers:** README coverage table, godoc pass ("observed in sandbox on <date>" wording), examples per service, CONTRIBUTING sandbox bootstrap, CHANGELOG, optional spec-drift script, v0.1.0 tag.
**Avoids:** P27, P28 (allowlist fixture redaction + leak scan), P29.

### Phase Ordering Rationale

- Dependencies: skeleton -> shared/request -> transport -> root/harness -> pagination -> smoke gate -> every service; shared -> webhook; customers gate sandbox tests for all customer-scoped services; wallets gate transfers.
- Grouping mirrors Bridge doc groups and keeps each factory job inside one package directory.
- Every safety rule lands in Phase 1's choke point, so later phases cannot regress it and `Client.Do` inherits it.

### Research Flags

Phases likely needing deeper research or sandbox probes during planning:
- **Phase 4:** wallet/VA history cursor field, `simulate_deposit` response shapes, whether the exclusive-filter rule applies beyond transfers/VA history.
- **Phase 5:** real list shapes for LA-7 drains, PA-3 prefunded history and LA-6 balances; `IsTerminal` set; dry-run reverse-order behaviour; acceptance of more than 2 decimals per route.
- **Phase 6:** `/webhooks/{id}/send` idempotency-key behaviour.

Phases with standard patterns (skip research-phase):
- **Phase 1:** fully specified by STACK/ARCHITECTURE and the sibling SDK.
- **Phase 2:** scheme verified three ways; Blinx golden delivery available.
- **Phases 3 and 7:** Blinx captures and the sibling release process cover them.

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | Executed on go1.26.11 and go1.27.3; versions read from proxy.golang.org and GitHub releases API. |
| Features | HIGH | Inventory read from Bridge's official spec (pinned by SHA-256), cross-checked against Blinx. SDK-norm survey MEDIUM/LOW. |
| Architecture | HIGH | Ports decisions shipped by the sibling SDK and Blinx's production transport. |
| Pitfalls | HIGH | Bridge wire behaviour sandbox-verified; Go traps MEDIUM until exercised here; rate limits LOW. |

**Overall confidence:** HIGH

### Gaps to Address

- Live key prefix and live-only behaviour (minimums, key expiry, wallet-history shape): never assert; phrase as sandbox observations.
- History-endpoint cursors and malformed list schemas: confirm with sandbox captures before finalising types.
- Whether Bridge sends `""` amounts or accepts more than 2 decimals: decide on evidence, not in advance.
- Rate limits undocumented: expose `RetryAfter`/`IsRateLimited` only.
- Blinx fixtures must be re-scanned (allowlist redaction) before committing to a public repo.

## Sources

### Primary (HIGH confidence)
- Bridge OpenAPI `latest.json`, vendored at `.planning/research/bridge-openapi.json` (SHA-256 `a5a7e14b...6b50`, fetched 2026-12-01).
- Blinx sandbox probes (`PROBES.md` Q1-Q14, P1-P60), transport/facade/signature source, 160 sandbox capture fixtures.
- Local execution on go1.26.11 / go1.27.3; `$GOROOT/api`; proxy.golang.org; GitHub releases API.
- Sibling `yellowcard-sdk` shipped code and CONCERNS.md post-mortem.

### Secondary (MEDIUM confidence)
- Bridge docs (webhook signature, idempotence, pagination, transfer states), cross-checked with the sandbox.
- stripe-go README and v82/v85 release notes; Hookdeck Bridge webhook guide.

### Tertiary (LOW confidence)
- Community SDKs (`@idh/bridge-sdk`, `bridgerton`) via npm metadata; rate-limit searches (no Bridge source found).

---
*Research completed: 2026-12-01*
*Ready for roadmap: yes*
