# Roadmap: Bridge Go SDK

## Overview

The first public release (v0.x) builds a Go SDK whose every call is proven against the real Bridge sandbox. Phase 1 lays the one transport choke point that enforces every safety rule (key/host guard, required idempotency keys with a keyless allowlist, `simulate_*` refusal on live, path validation, response size cap, typed errors), the shared money and time types, the spec contract files and both test harnesses. It also pre-wires all 12 service fields, so later jobs never edit shared files. It ends at a hard gate: a real exchange-rate GET against the sandbox. Inbound webhook verification depends only on the shared error and value types, so it runs alongside the second half of Phase 1. After the gate, the services are built as Bridge documentation groups: onboarding first (it supplies the KYC-approved sandbox customer every later sandbox test needs), then accounts (whose simulated wallet deposit is the sandbox money source), then money movement. Webhook management runs in its own lane. The release phase adds CI, examples, docs, the Blinx parity map, a fixture leak scan and the `v0.1.0` tag.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Foundations** - Contract files, the transport choke point with every safety rule, shared types, test harnesses and a pre-wired client; the gate is a real sandbox exchange-rate GET (completed 2026-12-02)
- [x] **Phase 2: Inbound Webhooks** - Signature verification with the Go double hash, staleness check, typed events, a verifying handler and signing test helpers (completed 2026-12-04)
- [x] **Phase 3: Onboarding** - Customers, associated persons and KYC links, plus the sandbox KYC approval every later sandbox test builds on (completed 2026-12-05)
- [x] **Phase 4: Accounts** - External accounts (including keyless `verify`), custodial wallets and virtual accounts, with sandbox deposits (completed 2026-12-06)
- [x] **Phase 5: Money Movement** - Transfers with dry run, liquidation addresses and drains, static memos and prefunded accounts (completed 2026-12-07)
- [x] **Phase 6: Webhook Management** - Endpoint management, events, logs, redelivery and global events, feeding each endpoint's public key to the verifier (completed 2026-12-12)
- [x] **Phase 7: Release** - CI, examples, README coverage table, godoc pass, Blinx parity map, fixture leak scan and the `v0.1.0` tag (completed 2026-12-12; `v0.1.0` tagged on 675c343 and pushed)

## Dependencies

`Depends on` lists only **direct** dependencies (the transitive reduction). This matters to the factory: `factory/bin/gsd backlog` makes every requirement of a phase wait on every unticked requirement of each phase named in its `Depends on` line, so naming extra phases would serialize work that can run in parallel. Cross-phase waits narrower than a whole phase are given as requirement IDs and queued with `--after`.

| Phase | Depends on | Why |
|-------|------------|-----|
| 1 Foundations | Nothing | Transport, shared types and harnesses; every service call relies on them |
| 2 Inbound Webhooks | FND-04, FND-05 only (requirement level) | Pure verification and decoding over `shared` errors and value types, with no transport. Naming Phase 1 would make all 7 jobs wait on all 20 Foundations requirements. Queue with `--after WHK-01=FND-04,FND-05` |
| 3 Onboarding | 1 | Needs the FX-01 gate, the stub packages (FND-14), pagination (FND-13) and the sandbox harness (FND-12) |
| 4 Accounts | 3 | Every sandbox test needs a KYC-approved customer from `sandboxtest.ApprovedCustomer(t)` (CUS-08) |
| 5 Money Movement | 4 | Transfer sandbox tests use the simulated wallet deposit (WAL-06) as the money source and an external account (EXT-01) for off-ramps; LIQ-01 uses an external account as its destination (reaches 3 through 4) |
| 6 Webhook Management | 1, 2 | Needs the transport gate; WHM-01's `public_key` must parse with WHK-01's `webhook.ParsePublicKey` |
| 7 Release | 5, 6 | The coverage table, examples and parity map need every service (reaches all phases through 5 and 6) |

Parallel lanes: Phase 1 starts alone with a mostly sequential spine. Once FND-04 and FND-05 merge, **2** runs alongside the rest of Phase 1. Once Phase 1 has merged, two lanes run: **3 → 4 → 5**, and **6** (which also needs 2). Inside a phase, separate services run in parallel (for example wallets, external accounts and virtual accounts in Phase 4). Phase 7 runs last. Critical path: 1 → 3 → 4 → 5 → 7.

## Rules for Every Service Phase

These apply to every requirement in Phases 3 to 6 and are not repeated in each phase:

- The **Definition of Done** in `REQUIREMENTS.md` applies: godoc, a literal-fixture offline test with exact method, path, query, body and idempotency-header assertions, an opt-in sandbox test (`BRIDGE_SANDBOX=1`, plus `BRIDGE_SANDBOX_WRITE=1` when it changes state), every spec-versus-sandbox disagreement in `docs/CONTRACT-DECISIONS.md`, clean build/vet/lint/offline tests, and a `CHANGELOG.md` `[Unreleased]` line.
- A service job touches only `<service>/`, `testdata/{spec,sandbox}/<service>/` and its `CHANGELOG.md` line. A service that needs a new `shared` type gets a separately queued requirement, not an inline edit.
- Every type that carries credentials or PII gets a formatter test (FND-10). Every cursor list gets an `All` iterator on `internal/pagination.All` (FND-13); `{data}` envelopes and bare arrays get none. Every caller-supplied id goes through the path validator (FND-07).
- Within each service, the create requirement goes first, because it defines the resource type and creates the sandbox resources the other tests need. Each phase's **Factory queue** line lists these waits for `/factory from-gsd`.

## Phase Details

### Phase 1: Foundations
**Goal**: Every request the SDK sends is authenticated, sent to the right host, idempotency-checked, validated and decoded correctly, proven by one real GET against the Bridge sandbox, and every service can then be built in its own package without touching shared files.
**Depends on**: Nothing (first phase)
**Requirements**: SPEC-01, SPEC-02, SPEC-03, FND-01, FND-02, FND-03, FND-04, FND-05, FND-06, FND-07, FND-08, FND-09, FND-10, FND-11, FND-12, FND-13, FND-14, FND-15, FND-16, FX-01
**Success Criteria** (what must be TRUE):
  1. With `.env.test` and `BRIDGE_SANDBOX=1`, `client.ExchangeRates.Get` for a currency pair succeeds against `https://api.sandbox.bridge.xyz/v0` and returns `midmarket_rate`, `buy_rate` and `sell_rate` as `Amount` and `updated_at` as `Timestamp`. This is the foundations gate. Without the flag, `go test ./...` makes no network calls and every sandbox test skips with a clear message.
  2. Each of these is refused before any network call, through a service method and through `Client.Do` alike: `bridge.New` with a blank key, an `sk-test` key on the live host or a non-`sk-test` key on the sandbox host; a POST with a blank idempotency key; a blank, `.` or `..` path id; any `simulate_*` path on a live client. The external account `verify` POST never sends an idempotency key, bodiless keyed POSTs send a key and no body, and GET, PUT and DELETE never send a key.
  3. A Bridge error response surfaces as a `*shared.APIError` whose `Error()` shows the method, path, status, code and request id, but never Bridge's message or the body. `IsNotFound`, `IsConflict`, `IsRateLimited`, `IsIdempotencyConflict` and the other predicates work on wrapped errors. Developer can read the raw JSON of any decoded response, and those bytes never appear in `Error()` or formatter output. Printing the `Client` or any credential- or PII-bearing type with `%v`, `%+v`, `%#v`, `slog` or a wrapped `*url.Error` never shows the secret.
  4. `Amount` always encodes as a JSON string that keeps the caller's scale, whatever the decimal package's global settings. `Timestamp` decodes RFC 3339 and Unix milliseconds. Unknown enum values decode without error and report `IsKnown() == false`. `pagination.All` iterates a cursor list, stops on a short or empty page, detects a stalled cursor and refuses filter combinations Bridge forbids with cursors.
  5. Maintainer finds the vendored spec pinned by date and SHA-256, `docs/SCHEMA-MAP.md` covering every in-scope operation, the seeded `docs/CONTRACT-DECISIONS.md`, and a drift script that exits non-zero on drift. A factory agent finds the layout, naming, import and fixture rules in `AGENTS.md`, a root `Client` already wired with all 12 service fields, and a fake server that rejects requests breaking its independent header rules. The module builds, vets and passes offline tests on Go 1.26 and 1.27 with `shopspring/decimal` as its only runtime dependency.
**Gate**: FX-01. Every later service phase reaches this phase through its dependencies, so no service requirement starts before the foundations have merged.
**Factory queue**: `FND-01 → FND-02 → {SPEC-01, FND-04, FND-05, FND-07}`; `SPEC-01 → {SPEC-02, SPEC-03}`; `{SPEC-01, FND-05} → FND-06`; `FND-04 → FND-03`*; `{FND-03*, FND-04, FND-05, FND-07} → FND-08 → {FND-09, FND-10, FND-11, FND-14, FND-15, FND-16}`; `FND-11 → FND-12`; `{FND-05, FND-11} → FND-13`; `{FND-06*, FND-12, FND-14, FND-16*} → FX-01`. Items marked * are roadmap additions to the `REQUIREMENTS.md` list: FND-03 (`New`, options, host guard) is missing there and sits between the error types and the transport policy; FX-01 also waits on the shared enums and the raw-JSON accessor, so the gate's types need no retrofit.
**Note**: The Definition of Done asks every job, from the first, to add a `CHANGELOG.md` `[Unreleased]` entry, so FND-01's job should create `CHANGELOG.md`. REL-05 completes it.
**Research**: Not needed. STACK.md and ARCHITECTURE.md specify it in full, and the sibling SDK shipped the same layout.
**Plans:** 21/21 plans complete in 10 waves

Plans:
**Wave 1**
- [x] 01-01-PLAN.md — Tracer (New → transport → ExchangeRates.Get, offline) + module (FND-01)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 01-02-PLAN.md — Lint config, CI matrix, CHANGELOG.md with merge=union, root package doc (FND-01)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 01-03-PLAN.md — AGENTS.md, import-direction test, testkit.Root (FND-02)

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 01-04-PLAN.md — Vendored spec pinned by SHA-256, docs/SCHEMA-MAP.md, schemamap parser (SPEC-01)
- [x] 01-05-PLAN.md — APIError (D-04..D-08), predicates, sentinels, envelope decoder (FND-04)
- [x] 01-06-PLAN.md — Amount hardening, Timestamp, Date, Nullable[T] (FND-05)
- [x] 01-07-PLAN.md — IdempotencyKey with validation and redaction (FND-05)

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 01-08-PLAN.md — PathSegment, Path, url.Values query helpers (FND-07)
- [x] 01-09-PLAN.md — CONTRACT-DECISIONS CD-1..CD-30 and the manual specdrift tool (SPEC-02, SPEC-03)
- [x] 01-10-PLAN.md — Cross-service open enums and redacted Address (FND-06)
- [x] 01-11-PLAN.md — Key/host guard, copied client, no redirects, 10 MiB cap, typed errors in Send, options (FND-03)

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 01-12-PLAN.md — Send policy choke point, typed verbs, simulate refusal (FND-08, FND-09)

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 01-13-PLAN.md — Fake server, scrubfixtures, fixture leak scan, testdata rules (FND-11)
- [x] 01-15-PLAN.md — 12 stub service packages pre-wired on Client (FND-14)
- [x] 01-16-PLAN.md — shared.Raw / RawJSON and Client.Do (FND-16, FND-15)

**Wave 8** *(blocked on Wave 7 completion)*
- [x] 01-14-PLAN.md — D-10 error fixtures ported with the scrub tool, decode test (FND-11)
- [x] 01-17-PLAN.md — dotenv, sandboxtest gating and helpers, .env.test.example (FND-12)
- [x] 01-18-PLAN.md — Page[T], CursorParams, pagination.All (FND-13)
- [x] 01-19-PLAN.md — Redaction harness and formatter tests for every secret- or PII-bearing type (FND-10)

**Wave 9** *(blocked on Wave 8 completion)*
- [x] 01-20-PLAN.md — FX-01 complete offline and sandbox gate tests (FX-01)

**Wave 10** *(blocked on Wave 9 completion)*
- [x] 01-21-PLAN.md — Human creates .env.test; real sandbox gate run; record verified decisions (FX-01)

Each plan appends its own requirement's `CHANGELOG.md` `[Unreleased]` line (Definition of Done item 6); `.gitattributes` marks CHANGELOG.md `merge=union` so parallel jobs merge their lines cleanly.

### Phase 2: Inbound Webhooks
**Goal**: Developer can accept Bridge webhook deliveries and act only on authentic, fresh, typed events, using a `webhook` package that needs no API client.
**Depends on**: Nothing at the phase level. WHK-01 waits on FND-04 and FND-05 only (requirement level, see Dependencies)
**Requirements**: WHK-01, WHK-02, WHK-03, WHK-04, WHK-05, WHK-06, WHK-07
**Success Criteria** (what must be TRUE):
  1. The committed real-Bridge signature in `testdata/webhook/golden.json` verifies over its committed digest (and fails as a single hash), `Verifier.Verify` accepts the openssl vector, and it rejects a single-hash signature, a seconds timestamp, a re-serialized body and a wrong key. A `Verifier` built from two public keys (SPKI or PKCS#1 PEM, literal `\n` unescaped) accepts a delivery signed by either, so keys can rotate.
  2. A delivery whose `t` lies outside the tolerance window (10 minutes by default, configurable) is rejected, shown by tests driven by an injected clock.
  3. Developer turns a verified delivery into a `webhook.Event` with the event type available both raw and with its `<category>.` prefix stripped, and decodes `event_object` into an SDK resource type with `DecodeObject[T]`. An unknown event type decodes without error, and the `webhook` package imports only `shared`.
  4. Developer mounts `Verifier.Handler` and gets 401 for a missing or bad signature, 400 for a stale one, 413 for an oversize body, 500 when the callback returns an error (405 for a non-POST, 400 for an undecodable envelope) and 200 otherwise.
  5. Developer signs test deliveries with `webhook/webhooktest` and the handler accepts them. The `webhooktest` signer reproduces the openssl vector byte for byte, so it is not checked only against the SDK's own verifier.
**Factory queue**: `{FND-04, FND-05} → WHK-01 → WHK-02 → {WHK-03, WHK-04, WHK-07}`; `{WHK-04, SPEC-01*} → WHK-05 → WHK-06`; `WHK-03 → WHK-06`*. Queue with `--after WHK-01=FND-04,FND-05` plus these waits. Items marked * are roadmap additions: WHK-05's godoc maps each event category to the service type named in `docs/SCHEMA-MAP.md`, and the handler's 400-for-stale answer needs the staleness check.
**Research**: Done (02-RESEARCH.md). Only a minimal proof of the golden delivery is committed (header, inner digest, public PEM; body withheld, D-01), and `TestFixtureLeakScan` passes on `testdata/webhook/` with no allowlist entry. The category-to-type godoc names types that land in Phases 3 to 6; REL-04's godoc pass confirms them.
**Plans:** 9/9 plans complete (8 in 5 waves, plus gap closure 02-09)

Plans:
**Wave 1**
- [x] 02-01-PLAN.md — Tracer: openssl-signed delivery verified through ParsePublicKey, NewVerifier and Verify; key formats, rotation, concurrency (WHK-01, WHK-02 core)
- [x] 02-02-PLAN.md — Reword WHK-02/04/06/07, Phase 2 criteria 1, 4, 5 and the Research line per D-04 and D-11 (`.planning/` only; run on main before `/factory from-gsd 2`)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 02-03-PLAN.md — Digest-only golden proof (D-01, D-02), header grammar table, negative vectors (WHK-02)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 02-04-PLAN.md — WithTolerance, window boundaries, overflow, synctest default clock (WHK-03)
- [x] 02-05-PLAN.md — ConstructEvent, *Event, open Category, Action, Event redaction, CD-31 (WHK-04)
- [x] 02-06-PLAN.md — webhooktest GenerateKey, Signature (byte-identical to openssl), NewRequest (WHK-07)

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 02-07-PLAN.md — DecodeObject[T] with RawJSON and the category-to-type godoc (WHK-05)

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 02-08-PLAN.md — Verifier.Handler status mapping, WithErrorHandler, concurrency, package usage doc (WHK-06)

**Gap closure** *(run alone with `/gsd-execute-phase 02 --gaps-only`; 02-01 and 02-03..02-08 are factory-built and have no SUMMARY.md)*
- [x] 02-09-PLAN.md — G-02-17: a Verifier without keys answers 401, and the exported `webhook.ErrNoKeys` reaches the error handler (WHK-06)

### Phase 3: Onboarding
**Goal**: Developer can onboard individual and business customers end to end (create, inspect, update and delete them, manage associated persons, issue KYC and ToS links), and every later sandbox test can get a KYC-approved customer.
**Depends on**: Phase 1
**Requirements**: FND-17, FND-18, FND-19, FND-20, CUS-01, CUS-02, CUS-03, CUS-04, CUS-05, CUS-06, CUS-07, CUS-08, CUS-09, CUS-10, CUS-11, CUS-12, APR-01, APR-02, APR-03, APR-04, APR-05, KYC-01, KYC-02, KYC-03
**Success Criteria** (what must be TRUE):
  1. Developer creates an individual or business customer with typed params (invalid params fail in `Validate()` before any network call), gets it with its status, endorsements and requirements, lists and iterates customers by email, updates any subset of fields (unset fields are never sent, and `middle_name` can be cleared with `null`), and deletes it.
  2. Developer gets a ToS link for a new customer and the ToS acceptance link of an existing one, gets a customer's hosted KYC link with `endorsement`, `redirect_uri` and `dedicated`, and creates, gets, lists and iterates KYC links by `customer_id` or `email`.
  3. In the sandbox, `SimulateKYCApproval` approves a customer and returns `{success, customer_id, kyc_status, message}`, not a `Customer`. On a live client it is refused before any network call. Later sandbox tests get an approved customer from `sandboxtest.ApprovedCustomer(t)`. `customers.Status` answers `IsKnown()` and `IsTerminal()` (terminal: `active`, `rejected`, `offboarded`), and so does `shared.KYCStatus` (terminal: `approved`, `rejected`, `offboarded`); both sets are recorded in `docs/CONTRACT-DECISIONS.md`.
  4. Developer lists, creates (with `false` ownership, control and signer flags sent), gets, partially updates and deletes a business customer's associated persons, through both the customer-scoped and the top-level paths.
  5. Every endpoint in this phase passes its opt-in sandbox test against `https://api.sandbox.bridge.xyz/v0`.
**Gate**: CUS-08. `sandboxtest.ApprovedCustomer(t)` underpins the sandbox tests of associated persons, KYC links and Phases 4 and 5. It uses raw transport calls and has no intra-phase wait, so queue it first.
**Factory queue**: `{FND-17, FND-18, FND-19} → CUS-08 → {CUS-01, APR-02, KYC-01}`; `FND-17 → FND-20 → {CUS-01, APR-02}`; `CUS-01 → {CUS-02, CUS-03, CUS-05, CUS-06, CUS-09, CUS-10, CUS-11}`; `CUS-06 → CUS-07`; `{CUS-01, CUS-11} → CUS-04`; `CUS-11 → CUS-12`; `APR-02 → {APR-01, APR-03, APR-04, APR-05}`; `KYC-01 → {KYC-02, KYC-03}`. CUS-08 precedes CUS-01 because it creates `customers/paths.go` and the package's shared test helpers. Queue with `factory/bin/gsd backlog 3 --force --after CUS-08=FND-17,FND-18,FND-19 --after FND-20=FND-17 --after CUS-01=CUS-08,FND-20 --after APR-02=CUS-08,FND-20 --after KYC-01=CUS-08 --after CUS-02=CUS-01 --after CUS-03=CUS-01 --after CUS-05=CUS-01 --after CUS-06=CUS-01 --after CUS-09=CUS-01 --after CUS-10=CUS-01 --after CUS-11=CUS-01 --after CUS-07=CUS-06 --after CUS-04=CUS-01,CUS-11 --after CUS-12=CUS-11 --after APR-01=APR-02 --after APR-03=APR-02 --after APR-04=APR-02 --after APR-05=APR-02 --after KYC-02=KYC-01 --after KYC-03=KYC-01` (`--force` because plan 03-01 ran through GSD first).
**Research**: Done (03-RESEARCH.md). Blinx's sandbox captures cover about half the endpoints; the rest rely on spec examples and each requirement's sandbox test. The only evidence of a sandbox approval is for business customers, so CUS-08's first sandbox run settles the approved customer's shape (CD-34).
**Plans:** 27/27 plans complete in 7 waves (03-01 runs on main through GSD; 03-02..03-26 run as one factory job per requirement, and the CUS-01 job carries both 03-07 and 03-26)

Plans:
**Wave 1**
- [x] 03-01-PLAN.md — Register FND-17..FND-20 and CUS-10..CUS-12, reword CUS-01 and CUS-09, roadmap queue, union merge for `docs/CONTRACT-DECISIONS.md` and `testdata/README.md` (`.planning/`, `.gitattributes`, AGENTS.md; run before `/factory from-gsd 3`)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 03-02-PLAN.md — `shared.KYCStatus` with IsKnown and IsTerminal, CD-32 terminal sets (FND-17)
- [x] 03-03-PLAN.md — `request.PathSegment` refuses `/`, raw or percent-encoded (FND-18, residual R1)
- [x] 03-04-PLAN.md — Scrub tool keeps onboarding enums and drops names in messages; leak-scan name patterns and spec allowances (FND-19, residual R5)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 03-05-PLAN.md — Shared identity inputs: IdentifyingInformation (145 types), Document, PlaceOfBirth (FND-20)
- [x] 03-06-PLAN.md — Tracer for customers: SimulateKYCApproval, `sandboxtest.ApprovedCustomer`, customers test helpers, CD-33, CD-34 (CUS-08, the gate)

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 03-07-PLAN.md — Create individual customer, sealed CreateParams, Customer, enums, redaction (CUS-01, part 1 of 2)
- [x] 03-08-PLAN.md — Create associated person with false flags always sent, CD-39, CD-40 (APR-02)
- [x] 03-09-PLAN.md — Create KYC link, KYCLink, TosStatus, CD-43 (KYC-01)

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 03-10-PLAN.md — Get customer with endorsement requirements and every spec and sandbox field, CD-36, CD-37 (CUS-02)
- [x] 03-11-PLAN.md — List and All customers by email (CUS-03)
- [x] 03-12-PLAN.md — Delete customer (CUS-05)
- [x] 03-13-PLAN.md — ToS link and ToS acceptance link, `customers.Link`, CD-38 (CUS-06)
- [x] 03-14-PLAN.md — `customers.Status.IsTerminal` (CUS-09)
- [x] 03-17-PLAN.md — List associated persons, CD-41 (APR-01)
- [x] 03-18-PLAN.md — Get associated person, scoped and by id (APR-03)
- [x] 03-19-PLAN.md — Partial update of associated persons, scoped and by id, CD-42 (APR-04)
- [x] 03-20-PLAN.md — Delete associated person, scoped and by id (APR-05)
- [x] 03-21-PLAN.md — Get KYC link (KYC-02)
- [x] 03-22-PLAN.md — List and All KYC links, cursor probe, CD-44 (KYC-03)
- [x] 03-26-PLAN.md — Individual params validation, sandbox create, CD-35 (CUS-01, part 2 of 2)

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 03-15-PLAN.md — Remaining individual payload fields and enums (CUS-10)
- [x] 03-16-PLAN.md — Create business customer with associated persons (CUS-11)
- [x] 03-23-PLAN.md — Customer hosted KYC link with endorsement, redirect_uri and dedicated (CUS-07)

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 03-24-PLAN.md — Partial customer update with `middle_name` null clear (CUS-04)
- [x] 03-25-PLAN.md — Remaining business payload fields and enums (CUS-12)

**Gap closure** *(after UAT)*
- [x] 03-27-PLAN.md — CUS-11 sandbox test reads the associated person through the typed `AssociatedPersons.Get` (G-03-24, factory job 052)

### Phase 4: Accounts
**Goal**: Developer can set up the accounts money moves through (external bank accounts, Bridge custodial wallets and virtual accounts) and fund wallets and virtual accounts in the sandbox.
**Depends on**: Phase 3
**Requirements**: FND-21, FND-22, FND-23, EXT-01, EXT-02, EXT-03, EXT-04, EXT-05, EXT-06, EXT-07, WAL-01, WAL-02, WAL-03, WAL-04, WAL-05, WAL-06, VAC-01, VAC-02, VAC-03, VAC-04, VAC-05, VAC-06, VAC-07, VAC-08, VAC-09
**Success Criteria** (what must be TRUE):
  1. Developer creates an external account of every account type in the current spec (`us`, `iban`, `swift`, `clabe`, `pix`, `gb`, `bre_b`, `co_bank_transfer`), with each type's required fields checked by `Validate()` before any network call. Developer gets it (with `active` and `deactivation_reason`), lists it per customer and across customers, updates, deletes, deactivates and reactivates it. The SDK never stores or prints a full account number.
  2. Developer requests an external account name check with `Verify`, which sends neither an idempotency key nor a body. A repeat while a check is running returns an error for which `IsConflict` is true.
  3. Developer creates a custodial wallet on a chain, reads its live balances as `Amount` (customer-scoped or by wallet id alone), lists wallets, reads total balances, and reads wallet history within a `starting_time`/`ending_time` window. In the sandbox, `SimulateDeposit` funds the wallet, and its godoc flags it as undocumented by Bridge. `sandboxtest.FundedWallet(t)` gives later sandbox tests a funded `base` wallet (D-12).
  4. Developer creates a virtual account and reads its deposit instructions, then gets, lists by status, partially updates, deactivates and reactivates it. Developer reads per-account history (filtered by `deposit_id`, `deposit_ids[]`, `tx_hash` or `event_type`) and every customer's history, where Bridge accepts at most one cursor or time filter: `Validate()` refuses more than one and `All` refuses the time filters. In the sandbox, `SimulateDeposit` posts a fiat deposit. Status and event types answer `IsKnown()`.
  5. Every endpoint passes its opt-in sandbox test with a customer from `sandboxtest.ApprovedCustomer(t)`, and every spec-versus-sandbox disagreement found (such as the `simulate_deposit` response shapes) is recorded in `docs/CONTRACT-DECISIONS.md`.
**Factory queue**: `{FND-21, FND-22} → EXT-01 → {EXT-02, EXT-03, EXT-04, EXT-05, EXT-06}`; `EXT-02 → EXT-07`; `{FND-22, FND-23} → WAL-01 → WAL-06 → {WAL-02, WAL-03, WAL-04, WAL-05}`; `{FND-21, FND-22, FND-23} → VAC-01 → {VAC-02, VAC-03, VAC-04, VAC-05, VAC-08, VAC-09}`; `{VAC-08, VAC-09} → VAC-06 → VAC-07`. The three services run in parallel. WAL-06 precedes the other wallet reads so they run on a funded wallet; VAC-09 owns `virtualaccounts.EventType`, so VAC-06 waits for it. Queue with `factory/bin/gsd backlog 4 --force --after EXT-01=FND-21,FND-22 --after EXT-02=EXT-01 --after EXT-03=EXT-01 --after EXT-04=EXT-01 --after EXT-05=EXT-01 --after EXT-06=EXT-01 --after EXT-07=EXT-02 --after WAL-01=FND-22,FND-23 --after WAL-06=WAL-01 --after WAL-02=WAL-06 --after WAL-03=WAL-06 --after WAL-04=WAL-06 --after WAL-05=WAL-06 --after VAC-01=FND-21,FND-22,FND-23 --after VAC-02=VAC-01 --after VAC-03=VAC-01 --after VAC-04=VAC-01 --after VAC-05=VAC-01 --after VAC-08=VAC-01 --after VAC-09=VAC-01 --after VAC-06=VAC-08,VAC-09 --after VAC-07=VAC-06` (`--force` because plan 04-01 ran through GSD first).
**Research**: Done (04-RESEARCH.md). Blinx captures settle the wallet history cursor (event id, combinable with the time window), the `simulate_deposit` shapes (CD-2, CD-3) and the cursor/time exclusion (all-customer virtual account history only); VAC-06's limit-1 sandbox page proves the per-account history cursor. `ApprovedCustomer` gains an address first (FND-21).
**Plans:** 28/28 plans complete in 7 waves (04-01 runs on main through GSD; 04-02..04-28 run as one factory job per requirement, and the EXT-01 job carries 04-05 and 04-06, the VAC-01 job carries 04-19 and 04-20). Only 04-01 has a SUMMARY.md: 04-02..04-28 were merged through factory jobs and no retroactive SUMMARYs were written, unlike Phases 1 to 3

Plans:
**Wave 1**
- [x] 04-01-PLAN.md — Register FND-21..FND-23, reword WAL-06, VAC-07 and VAC-09, Phase 4 roadmap queue and AGENTS.md names (`.planning/`, AGENTS.md; run before `/factory from-gsd 4`)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 04-02-PLAN.md — `sandboxtest.ApprovedCustomer` gains a residential address, CD-46 (FND-21)
- [x] 04-03-PLAN.md — Scrub keeps account enums and `_percent` keys; leak-scan name patterns and allowances (FND-22)
- [x] 04-04-PLAN.md — `ChainMonad`, `PaymentRailRTP`, `PaymentRailPrefunded`, `shared.Receipt` and `shared.DeveloperRejection`, CD-47 (FND-23)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 04-05-PLAN.md — `externalaccounts` package: sealed `CreateParams`, `us`/`iban`/`swift` create, `ExternalAccount`, redaction, CD-48 (EXT-01a)
- [x] 04-13-PLAN.md — `wallets` package: create on a chain, `Wallet` with balances, CD-56 (WAL-01)
- [x] 04-19-PLAN.md — `virtualaccounts` package: create, deposit instruction union with USD decoding, `FeeConfig`, redaction (VAC-01a)

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 04-06-PLAN.md — `clabe`, Pix key and BR code, `gb`, `bre_b` and `co_bank_transfer` create, sandbox per type, CD-49 (EXT-01b)
- [x] 04-14-PLAN.md — `Wallets.SimulateDeposit` and `sandboxtest.FundedWallet(t)`, CD-57 (WAL-06)
- [x] 04-20-PLAN.md — Deposit instruction variants decoded from fixtures, CD-61; sandbox virtual account helpers, USD create and replay, best-effort currencies, CD-62, CD-63 (VAC-01b)

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 04-07-PLAN.md — `ExternalAccounts.Get` with per-type detail structs, CD-50 (EXT-02)
- [x] 04-08-PLAN.md — External account lists and `All` iterators, CD-51 (EXT-03)
- [x] 04-09-PLAN.md — `ExternalAccounts.Update` partial params, CD-52 (EXT-04)
- [x] 04-10-PLAN.md — `ExternalAccounts.Delete`, CD-53 (EXT-05)
- [x] 04-11-PLAN.md — External account deactivate and reactivate, CD-54 (EXT-06)
- [x] 04-15-PLAN.md — `Wallets.Get` and `GetByID` (WAL-02)
- [x] 04-16-PLAN.md — Wallet lists and `All` iterators, CD-58 (WAL-03)
- [x] 04-17-PLAN.md — `Wallets.GetTotalBalances`, CD-59 (WAL-04)
- [x] 04-18-PLAN.md — Wallet history with the `starting_time`/`ending_time` window, CD-60 (WAL-05)
- [x] 04-21-PLAN.md — `VirtualAccounts.Get` (VAC-02)
- [x] 04-22-PLAN.md — Virtual account lists by status and `All` iterators, CD-64 (VAC-03)
- [x] 04-23-PLAN.md — `VirtualAccounts.Update` partial params, shared fee validator, CD-65 (VAC-04)
- [x] 04-24-PLAN.md — Virtual account deactivate and reactivate, CD-66 (VAC-05)
- [x] 04-25-PLAN.md — `VirtualAccounts.SimulateDeposit`, live refusal, settle poll helper, CD-67 (VAC-08)
- [x] 04-26-PLAN.md — `virtualaccounts.EventType` (13 values) and status `IsKnown` (VAC-09)

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 04-12-PLAN.md — `ExternalAccounts.Verify`, keyless and bodiless, `AccountVerification`, CD-55 (EXT-07)
- [x] 04-27-PLAN.md — Virtual account history with deposit, tx hash and event type filters, `Event`, CD-68 (VAC-06)

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 04-28-PLAN.md — All-customer virtual account history with `updated_*_ms` filters, A5 window probe, CD-69 (VAC-07)

**Cross-cutting constraints:** <!-- gsd:generated -->
- A blank or `/`-containing customer or virtual account id is refused with *shared.ValidationError and zero requests

### Phase 5: Money Movement
**Goal**: Developer can move money with Bridge from Go (create, preview, track, update, cancel and execute transfers, and run liquidation addresses, static memos and prefunded accounts), with each call proven against the sandbox.
**Depends on**: Phase 4
**Requirements**: TRF-01, TRF-02, TRF-03, TRF-04, TRF-05, TRF-06, TRF-07, TRF-08, TRF-09, TRF-10, LIQ-01, LIQ-02, LIQ-03, LIQ-04, LIQ-05, LIQ-06, LIQ-07, LIQ-08, LIQ-09, MEM-01, MEM-02, MEM-03, MEM-04, MEM-05, PFA-01, PFA-02, PFA-03
**Success Criteria** (what must be TRUE):
  1. In the sandbox, developer funds a wallet with a simulated deposit and creates a transfer from it with a required idempotency key. `DryRun`, called with a different key, returns `DryRunResult{State, Notes}` and never a `*Transfer`, and leaves the caller's params unchanged. Getting the transfer shows its state, `receipt` and `source_deposit_instructions`.
  2. Developer lists transfers globally and per customer by `tx_hash`, `state`, `template_id` and update time (`All` refuses to combine cursors with the time filters), updates an `awaiting_funds` transfer (Bridge's 201 is accepted), cancels one (an empty 200 body is tolerated), executes a pending trade and lists pending trades. `TransferState.IsTerminal()` follows Bridge's transfer-states docs (`error` is not terminal), and unknown states return `false` for both `IsTerminal()` and `IsKnown()`.
  3. Developer creates, gets, lists and partially updates liquidation addresses (SWIFT details and charge bearer can be reset with `null`), reads their deprecated balances, lists drains per address, across addresses and pending, executes a drain, and checks `DrainState.IsTerminal()` and `IsKnown()`. The drain and balance shapes come from sandbox captures, not the malformed spec schemas.
  4. Developer creates, gets, lists and partially updates static memos and reads per-memo and global memo history. Developer lists and gets prefunded accounts with `available_balance` as `Amount`, and reads funding history whose event type accepts values with spaces such as `refunded transfer`.
  5. Every endpoint passes its opt-in sandbox test, or the reason the sandbox cannot exercise it is recorded in `docs/CONTRACT-DECISIONS.md`, together with the terminal sets for transfer and drain states.
**Factory queue**: `TRF-01 → {TRF-02, TRF-03, TRF-04, TRF-05, TRF-06, TRF-07, TRF-08, TRF-09, TRF-10}`; `LIQ-01 → {LIQ-02, LIQ-03, LIQ-04, LIQ-05, LIQ-06}`; `LIQ-06 → {LIQ-07, LIQ-08, LIQ-09}` (drain type); `MEM-01 → {MEM-02, MEM-03, MEM-04, MEM-05}`; `PFA-01 → {PFA-02, PFA-03}` (the list yields the ids the other sandbox tests need). The four services run in parallel.
**Research**: Needed. Confirm the real list shapes for drains, prefunded account history and liquidation address balances; settle the transfer and drain terminal sets; note that a dry run after a real create with the same key is unprobed; check whether routes accept more than two decimals.
**Plans**: None. Built through the factory straight from the requirements, one job per requirement, with no GSD phase plans

### Phase 6: Webhook Management
**Goal**: Developer can register and operate webhook endpoints from Go and hand each endpoint's public key straight to the inbound verifier.
**Depends on**: Phase 1, Phase 2
**Requirements**: WHM-01, WHM-02, WHM-03, WHM-04, WHM-05, WHM-06, WHM-07
**Success Criteria** (what must be TRUE):
  1. Developer creates a webhook endpoint with an https URL, event epoch and event categories, and the returned `public_key` parses with `webhook.ParsePublicKey` into a working `Verifier`.
  2. Developer lists endpoints (there is no single-endpoint get, because Bridge has none), updates an endpoint's URL, status and event categories (an empty category list is sent as `[]`), and deletes it.
  3. Developer reads an endpoint's upcoming events and recent delivery logs, redelivers one event with `Send`, and iterates webhook events across endpoints by category in ascending `event_sequence` order.
  4. The sandbox probe of whether `POST /webhooks/{id}/send` accepts an idempotency key is recorded in `docs/CONTRACT-DECISIONS.md`, and the transport's rule for that route matches the outcome (a key stays required until the probe says otherwise). Every endpoint passes its opt-in sandbox test.
**Factory queue**: `WHM-01 → {WHM-02, WHM-03, WHM-04, WHM-05, WHM-06, WHM-07}`; `WHM-05 → {WHM-06, WHM-07}` (the event type, and the event id the `Send` probe redelivers).
**Research**: Needed. Probe the `/send` idempotency-key behaviour. Endpoints are created disabled and an account holds at most five, so sandbox tests must delete what they create.
**Plans**: None. Built through the factory straight from the requirements as jobs 107 to 113, with no GSD phase plans

### Phase 7: Release
**Goal**: The SDK ships as a locally tagged `v0.1.0` open-source release that a Go developer can install and learn from, that carries no leaked data, and that the Blinx port can adopt without SDK changes.
**Depends on**: Phase 5, Phase 6
**Requirements**: REL-01, REL-02, REL-03, REL-04, REL-05, REL-06, REL-07
**Success Criteria** (what must be TRUE):
  1. Every push and pull request runs CI on Go 1.26 and 1.27: build, vet, offline `go test -race`, golangci-lint, govulncheck and an example build.
  2. A new developer follows the README (installation, quickstart, idempotency and sandbox guidance), finds every endpoint in its coverage table with the SDK method and sandbox-verified status, and runs the example for any service against the sandbox with `.env.test`.
  3. Every exported identifier has godoc, and sandbox observations read "observed in sandbox on <date>", never as guarantees about live behaviour. `CHANGELOG.md` (Keep a Changelog), `CONTRIBUTING.md` (with the sandbox test bootstrap), `LICENSE` and the version constant used in the `User-Agent` are in the repo.
  4. Maintainer reads `docs/BLINX-PARITY.md` and finds each of the 41 Blinx facade methods (40 endpoints) mapped to its Go SDK method, with semantic differences noted.
  5. The allowlist-based leak scan runs in CI and finds no real customer data, keys or unredacted ids under `testdata/`. Only then is the annotated `v0.1.0` tag cut locally; pushing stays a human step.
**Factory queue**: `{REL-01, REL-02, REL-03, REL-04, REL-05} → REL-06 → REL-07` (tag last).
**Research**: Not needed. STACK.md specifies CI and tooling, and the sibling SDK's release process applies.
**Plans**: None. Built through the factory straight from the requirements as jobs 114 to 120, with no GSD phase plans. The annotated `v0.1.0` tag was cut by a human on 675c343 after the pre-tag checklist in the REL-07 spec

## Progress

**Execution Order:**
Phase 1 starts alone. Once FND-04 and FND-05 merge, Phase 2 runs alongside the rest of Phase 1. Once Phase 1 has merged, two lanes run in parallel: 3 → 4 → 5, and 6 (after 2). Phase 7 runs last.

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Foundations | 21/21 | Complete    | 2026-12-02 |
| 2. Inbound Webhooks | 9/9 | Complete    | 2026-12-04 |
| 3. Onboarding | 27/27 | Complete    | 2026-12-05 |
| 4. Accounts | 28/28 | Complete | 2026-12-06 |
| 5. Money Movement | 27/27 requirements | Complete | 2026-12-07 |
| 6. Webhook Management | 7/7 requirements | Complete | 2026-12-12 |
| 7. Release | 7/7 requirements | Complete | 2026-12-12 |
