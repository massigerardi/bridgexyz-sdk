# Phase 3: Onboarding - Context

**Gathered:** 2026-12-04
**Status:** Ready for planning

<domain>
## Phase Boundary

The `customers`, `associatedpersons` and `kyclinks` services (CUS-01..09, APR-01..05, KYC-01..03): create, get, list, iterate, update and delete individual and business customers; ToS links and the ToS acceptance link; the per-customer hosted KYC link; associated persons through both the customer-scoped and the top-level routes; KYC links; the sandbox-only `SimulateKYCApproval`; status enums with `IsKnown()`/`IsTerminal()`; and the `sandboxtest.ApprovedCustomer(t)` helper that the sandbox tests of Phases 3 to 5 build on.

Out of this phase: any new endpoint, external accounts, wallets, and anything else in later phases.

</domain>

<decisions>
## Implementation Decisions

### Create and update params (CUS-01, CUS-04)
- **D-01:** Two param types and one method. `customers.CreateIndividualParams` and `customers.CreateBusinessParams` both satisfy a sealed `customers.CreateParams` interface (an unexported marker method), and `Create(ctx, params CreateParams, key)` takes either. The SDK writes `"type": "individual"` / `"business"` on the wire itself, so callers can't set a mismatching type. Each param type has its own `Validate()`. — **Reversibility:** costly — this is the public create surface every integrator calls; reshaping it touches every call site (breaking changes are allowed before v1).
- **D-02:** Full spec coverage. Params cover every property of `CreateIndividualCustomerPayload` and `CreateBusinessCustomerPayload` in `spec/bridge-openapi.json`, with their nested types (identifying information, documents, business `associated_persons`, transliterated fields, regulated activity, and so on). Nothing is deferred to `Client.Do`. The 300-line file limit means the params span several files (for example `params_individual.go`, `params_business.go`, `params_shared.go`). Splitting CUS-01 into more than one factory job is the planner's call.
- **D-03:** `Validate()` checks structure only: params are not nil; values are well formed (ISO 3166-1 alpha-3 country codes, valid `shared.Date`, documents carry their required parts); and fields the spec marks `required` inside nested objects are present (for example identifying information `type` and `issuing_country`). It never encodes Bridge's per-endorsement KYC rules. Bridge's 4xx (`*shared.APIError`) decides those.
- **D-04:** Update params mirror create. `UpdateIndividualParams` and `UpdateBusinessParams` sit behind a sealed `UpdateParams` interface. Same field coverage as create, and every field is optional (pointer or slice with `omitempty`), so unset fields are never sent. A field is `shared.Nullable[T]` (tag `omitzero`) only where the spec marks it nullable. Today that is only `middle_name` on individuals. The planner should check whether the PUT body must carry `type` (spec vs sandbox), and record a CD row if they disagree.

### Customer response (CUS-02, and every method returning a Customer)
- **D-05:** Endorsements are a typed shell with raw leaves: `Endorsement{Name shared.Endorsement, Status EndorsementStatus, Requirements *EndorsementRequirements}` where `EndorsementRequirements{Complete, Pending, Issues []json.RawMessage; Missing json.RawMessage}`. In the sandbox, `requirements.complete` mixes strings and objects such as `{"associated_person": "...", "items": [...]}` (Blinx capture `p04-customer-after-approval.json`), while the spec says `string[]`. Record that drift as a new CD row. Decoding must never fail on leaf-shape drift.
- **D-06:** `Customer` decodes every spec field, the deprecated `requirements_due`, `capabilities` and `rejection_reasons` included (each with a `Deprecated:` godoc paragraph). It also decodes the sandbox-observed fields the spec omits: `type`, `persona_inquiry_type`, `tos_link`, `associated_persons` (`[{id, email}]`), `physical_address` and `registered_address`. Each gets a godoc line "observed in sandbox on <date>, not in the spec", and one CD row covers them all. `RawJSON()` covers anything else.
- **D-07:** Formatter redaction shows ids and statuses only. `Customer`, `AssociatedPerson` and `KYCLink` (and the ToS/KYC link results) implement value-receiver `Format` (or `String`/`GoString`) and `LogValue`, printing only fields such as ID, customer ID, type, status, KYC/ToS status, `has_accepted_terms_of_service`, and endorsement names with their statuses. Names, emails, phones, addresses, birth dates, identifying numbers and **link URLs** (the KYC and ToS URLs are bearer-like) never print. The same rule applies to every params type that carries PII: create and update params for customers and associated persons, and KYC link create params. Each gets a `TestRedact*` test through `testkit.RedactionOutputs` (AGENTS.md §Redaction). This follows the same approach as Phase 2 D-12 (`webhook.Event`). — **Reversibility:** one-way — a value printed into a downstream integrator's logs cannot be recalled; err on the side of printing less.

### Status enums (CUS-08, CUS-09, KYC-*)
- **D-08:** `IsTerminal()` means the onboarding outcome is reached, so stop polling. `customers.Status` (spec `CustomerStatus`) is terminal for `active`, `rejected` and `offboarded`. `shared.KYCStatus` (spec `KycStatus`) is terminal for `approved`, `rejected` and `offboarded`. `paused` and `deposits_restricted` are not terminal, because Bridge can lift them. Godoc says terminal does not mean permanent (an active customer can later be paused). A new CD row records this and the `active`↔`approved` split, and CUS-09's wording ("`approved`, `rejected`, `offboarded`" for both) is amended to match.
- **D-09:** There are separate types for the two enums: `customers.Status` and `shared.KYCStatus`. `SimulateKYCApprovalResult.KYCStatus` is a `shared.KYCStatus`, even though the sandbox returns `"active"` there (CD-5). `"active"` decodes without error (open enum), but `IsKnown()` is false for it. Godoc and an amended CD-5 note say so.
- **D-10:** `shared.KYCStatus` (constants, `IsKnown`, `IsTerminal`) lands in a **new, separately queued requirement** (the `shared` rule in AGENTS.md), because `customers` (simulate result) and `kyclinks` (`kyc_status`) both need it and services can't import each other. Add it to REQUIREMENTS.md and ROADMAP.md Phase 3 before `/factory from-gsd 3`, and queue it **before CUS-08**, because CUS-08's result type uses it. `ToSStatus` is used only by `kyclinks` (customers carry a boolean), so it stays in `kyclinks`. — **Reversibility:** reversible.
- **D-11:** Every other onboarding enum gets typed constants and `IsKnown()` only, with no `IsTerminal()`: endorsement status (`incomplete`/`approved`/`revoked`), `kyclinks` ToS status, capability state, and KYC link and customer type.

### Sandbox approved customer (CUS-08)
- **D-12:** `sandboxtest.ApprovedCustomer(t) string` returns a customer ID. It is built on raw transport calls (`sandboxtest` may not import `customers`). It creates **one customer per test binary**, cached with `sync.Once`, and later callers in the same package run reuse it. If the first attempt fails, every caller fails with that error. A test that changes customer state (update, delete) creates its own customer and never uses the cached one.
- **D-13:** The cached customer is a minimal individual: `{type: "individual", first_name, last_name, email: UniqueEmail(t), endorsements: ["base"]}`. The helper then calls `POST /customers/{id}/simulate_kyc_approval`, then `GET /customers/{id}`, and checks that the status is `active` (fails the test otherwise). It calls `RequireWrite(t)` itself, so it skips without `BRIDGE_SANDBOX_WRITE=1`. No ToS step: Blinx's sandbox run on 2026-10-27 (`q13-customer-before.json`, then `q08-simulate-kyc-approval.json`, then `q08-customer-after.json`) approved a `not_started` customer with `has_accepted_terms_of_service: false`, and every endorsement went to `approved`. Whether later phases (transfers, external accounts) need ToS acceptance is **unverified**. If one does, it is that phase's finding.
- **D-14:** No cleanup. The cached customer is left in the sandbox. It is identifiable by its `sdk-test-` email, later phases attach resources to it, and a TestMain hook in every package isn't worth it.
- **D-15:** Associated-person sandbox tests (APR-*) create their own business customer in test code (raw transport, or `customers.Create`, since `_test.go` files are exempt from the import rules), approving it with simulate if Bridge requires that. Nothing extra goes into `sandboxtest`.

### Carried forward (already decided upstream, do not re-open)
- Top-level response types embed `shared.Raw`; nested ones don't (Phase 1 D-01/D-02). `Page[T]{Count, Data}` with no `HasMore`.
- Method signatures are `(ctx, path IDs…, params, key)`. The naming grammar is in AGENTS.md: `Get`/`GetByID`/`UpdateByID`/`DeleteByID` for the top-level associated-person routes, `<Action>Params` for the main resource, and `All` only on cursor lists (APR-01's `{data}` list has no cursor, so it has no `All`).
- Simulate refusal on a live client lives in the transport (CD-26). The simulate response is its own type (CD-5). `tos_links` and `simulate_kyc_approval` are bodiless keyed POSTs (`PostBodiless`).
- Any 2xx is success (CD-9). Open string enums. `shared.Address` carries its own `LogValue`, and types containing it implement theirs. `shared.Endorsement` already exists in `shared/enums.go`.
- Fixtures: port only the Blinx captures each job needs, re-scrubbed with `internal/cmd/scrubfixtures`, with provenance rows in `testdata/README.md`, and passing `TestFixtureLeakScan`.

### Claude's Discretion
- Exact names of the ToS/KYC-link methods and result types. SCHEMA-MAP currently says `CreateTosLink`, `GetTosAcceptanceLink`, `GetKYCLink`. Choose between `Tos` and `ToS` and keep SCHEMA-MAP in sync.
- The file split for the large params types, and whether business `associated_persons` inside create params reuses the `associatedpersons` create type (it can't be imported, so it is likely a customers-local type).
- How documents and selfies (base64 data URIs in the spec) are typed: string vs a small wrapper.
- Associated-person create vs update types: create sends `has_ownership`, `has_control` and `is_signer` as plain `bool` without `omitempty` (APR-02, so `false` is always sent); update uses `*bool` (APR-04 partial).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Requirements and scope
- `.planning/REQUIREMENTS.md` §Customers, §Associated Persons, §KYC Links — CUS-01..09, APR-01..05, KYC-01..03 (amend CUS-09 per D-08; add the `shared.KYCStatus` requirement per D-10); Definition of Done.
- `.planning/ROADMAP.md` §Phase 3 — success criteria, CUS-08 gate, factory queue (insert the new shared requirement before CUS-08).
- `.planning/PROJECT.md` — Key Decisions table (redaction, ids in error text).

### Contract and conventions
- `AGENTS.md` — naming grammar, redaction rules, fake server and fixtures, sandbox tests, `shared` rule for service jobs.
- `spec/bridge-openapi.json` — `CreateIndividualCustomerPayload`, `CreateBusinessCustomerPayload`, `Update*CustomerPayload`, `Customer`, `CustomerStatus`, `KycStatus`, `TosStatus`, `Endorsement`, `AssociatedPerson`, `AssociatedPersonResponse`, `CreateKycLinks`, `IndividualKycLinkResponse`, `SimulateKycApprovalResponse`.
- `docs/SCHEMA-MAP.md` rows CU-1..CU-9, AP-1..AP-8, KL-1..KL-3 — Go package and method per operation; update a row when a name changes.
- `docs/CONTRACT-DECISIONS.md` — CD-5 (simulate response shape; amend per D-09), CD-9 (2xx), CD-26 (simulate refusal). New rows: endorsement requirement drift (D-05), sandbox-only customer fields (D-06), terminal-set semantics (D-08).

### Evidence (outside this repo, read only, scrub before porting)
- `/Users/massi/Projects/blinx/service/test/fixtures/bridge/p01-create-customer.json`, `p01-customer-list.json`, `p01-tos-link-create.json`, `p03-customer-after-kyb.json`, `p04-customer-after-approval.json`, `p05-customer-after-tos.json`, `p05-tos-acceptance-link.json`, `q08-simulate-kyc-approval.json`, `q08-customer-after.json`, `q13-customer-before.json`, `q13-kyc-link-create.json`, `q13-kyc-link-get.json`, `s04-customer-address.json` — sandbox captures for customer, ToS, KYC link and simulate shapes.
- `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/remote-client/index.ts` — the endpoint facade the port must be able to replace (compatibility constraint).

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `customers/`, `associatedpersons/`, `kyclinks/` stubs: `Service` + `NewService(*transport.Client)`, already wired into `bridge.Client` (FND-14), so jobs never touch `bridge.go`.
- `shared.Nullable[T]` / `Null[T]()` / `Some(v)` (`shared/nullable.go`): `middle_name` clearing (D-04).
- `shared.Address` (`shared/address.go`, with its own redacting `Format`/`LogValue`), `shared.Date`, `shared.Timestamp`, `shared.Endorsement` (`shared/enums.go`), `shared.Page[T]`, `shared.CursorParams`.
- `internal/pagination.All` / `Fail`: `All` for customers (CUS-03) and KYC links (KYC-03).
- `internal/request.PathSegment` / `Path` / `SetCursorParams`: every path and query.
- `internal/sandboxtest`: `APIKey`, `Client`, `RequireWrite`, `IdempotencyKey`, `UniqueEmail`. `ApprovedCustomer` is added here (D-12).
- `internal/fakeserver`, `internal/testkit.RedactionOutputs` / `ContainsSecret` / `Path`, `internal/cmd/scrubfixtures`.

### Established Patterns
- `exchangerates/` is the only finished service. It is the template for file layout, fake-server tests and sandbox tests.
- `imports_test.go` layout table: `internal/sandboxtest` may import only `shared`, `internal/transport`, `internal/dotenv` and `internal/testkit`, so `ApprovedCustomer` must use raw `transport` calls and decode into a local minimal struct.
- `fixtures_leak_test.go`: customer fixtures carry emails, names and addresses. Scrub them, never allowlist them.

### Integration Points
- New `docs/CONTRACT-DECISIONS.md` rows (append-only, next free CD ids).
- `CHANGELOG.md` `[Unreleased]` line per requirement.
- `shared/` gains `KYCStatus` through its own requirement (D-10).
- Phases 4 and 5 sandbox tests call `sandboxtest.ApprovedCustomer(t)`.

</code_context>

<specifics>
## Specific Ideas

- Sandbox approval needs no ToS and no KYC data: a bare individual, then simulate, gives `active` with every endorsement approved (Blinx, 2026-10-27).
- A bare business create `{type, client_reference_id, endorsements}` was accepted by the sandbox (`p01-create-customer.json`, 2026-10-30).

</specifics>

<deferred>
## Deferred Ideas

- `BRIDGE_SANDBOX_CUSTOMER_ID` env override, so read-only tests can reuse a long-lived approved customer without the write gate. Considered and not chosen for now.
- `IsTerminal()` on endorsement status. Considered, left out (D-11).
- A `sandboxtest.ApprovedBusinessCustomer(t)` helper. Not needed in v0.x (D-15).

</deferred>

---

*Phase: 03-onboarding*
*Context gathered: 2026-12-04*
