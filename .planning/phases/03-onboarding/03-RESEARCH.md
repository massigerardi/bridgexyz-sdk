# Phase 3: Onboarding - Research

**Researched:** 2026-12-04
**Domain:** Go SDK resource services (customers, associated persons, KYC links) on the Phase 1 transport, plus the `sandboxtest.ApprovedCustomer` gate
**Confidence:** HIGH for in-repo patterns and spec shapes, MEDIUM for sandbox behaviour (Blinx captures cover about half the endpoints)

## Summary

Phase 3 is the first resource-service phase, and the foundation it needs is already in the repo. Every request goes through `transport.Client` verbs (`Get`, `Post`, `PostBodiless`, `Put`, `Delete`). Paths are built with `request.PathSegment` + `request.Path`. Cursor lists use `shared.CursorParams`, `request.SetCursorParams` and `pagination.All`/`Fail`. Responses embed `shared.Raw`. Tests use `internal/fakeserver` and `testkit.RedactionOutputs`, and sandbox tests use `internal/sandboxtest`. `exchangerates/` is the one finished service and the layout template. The simulate refusal on a live client already lives in the transport (CD-26), so `SimulateKYCApproval` is a single `PostBodiless` call.

The spec and the Blinx captures agree on most shapes. They disagree in seven places, and each needs a CD row:
1. `requirements.complete` holds objects, even in the spec's own business example.
2. Customers carry fields the spec omits: `type`, `persona_inquiry_type`, `tos_link`, `associated_persons`, and partial `physical_address`/`registered_address`.
3. `POST /customers/tos_links` returns a flat `{url}`, while the spec example wraps it in `{data:{url}}`.
4. The associated-person list carries `count` as well as `data`.
5. The associated person's `created_at` is an RFC 3339 string, not integer milliseconds.
6. `POST /kyc_links` returns 201 (the spec says 200) and adds `persona_inquiry_type`.
7. `simulate_kyc_approval` returns `kyc_status: "active"` (already CD-5).

The PUT question in D-04 is answered: Blinx's sandbox PUTs carried no `type` and got 200. The spec marks `type` optional on the update payloads, so there is no disagreement and the SDK should not send `type` on update.

Four findings change the plan beyond what CONTEXT records:
- **(a)** Both sandbox approvals in the evidence (`q08`, `p04`) are **business** customers. The `q08` customer was created through `POST /kyc_links`. Nothing shows simulate approving a bare **individual** created by `POST /customers`, so D-13's helper rests on an unverified step.
- **(b)** The scrub tool turns onboarding enum values into placeholders: endorsement `name` becomes `X5`, `tos_status` becomes `X8`, and the capability states become `X1`. Ported customer and KYC fixtures can't be asserted until the tool is extended. Residual R5 (personal names in `message`) is also due "before the first customer / KYC / associated-person capture is ported".
- **(c)** Residual R1 (refuse path segments whose unescaped text contains `/`) is due "before service methods accept untrusted ids (Phase 3)".
- **(d)** Blinx sends `has_accepted_terms_of_service: true` on customer create and update (ToS reliance). That field is not in the spec payloads, so the compatibility constraint requires it in the params.

Items (b) and (c) touch `internal/cmd/scrubfixtures`, `internal/request` and the root leak test. Those are outside a service job's allowed file set (AGENTS.md), so like D-10's `shared.KYCStatus` they need separately queued requirements ahead of the service jobs.

**Primary recommendation:** Queue three prerequisite requirements first: `shared.KYCStatus` (D-10), the R1 path-segment fix, and the scrub-tool + leak-allowlist update (R5). Then queue CUS-08, whose first sandbox run must confirm or refute the bare-individual approval. Build every service on the exact `exchangerates` pattern, with the sealed-interface wire-body technique verified below.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Params validation (`Validate()`) | SDK service package (`customers`, `associatedpersons`, `kyclinks`) | `shared` (`ValidationError`, `Date`) | Structural checks only (D-03), before any I/O |
| Path/query construction | `internal/request` | service package | `PathSegment`/`Path`/`Set*` are the only path/query builders (AGENTS.md) |
| Idempotency, simulate refusal, body rules | `internal/transport` (`checkPolicy`) | — | One choke point. Services never re-implement it (CD-26) |
| Wire encoding of the `type` discriminator | service package (unexported `createBody()`) | — | The SDK writes `type`, never the caller (D-01) |
| Response decoding + raw bytes | `internal/transport.Send` + `shared.Raw`/`Page[T]` | service response types | `Send` calls `AttachRawJSON`, and `Page` attaches per item |
| KYC/ToS business rules | Bridge API (4xx → `*shared.APIError`) | — | D-03: never encoded locally |
| PII redaction | each PII-bearing type (`Format`/`LogValue`) | `shared.Address` | AGENTS.md §Redaction, D-07 |
| Approved sandbox customer | `internal/sandboxtest` (raw transport) | Bridge sandbox | `sandboxtest` may not import services (import table) |
| Status semantics (`IsTerminal`) | `customers.Status`, `shared.KYCStatus` | `docs/CONTRACT-DECISIONS.md` | D-08/D-10 |

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Create and update params (CUS-01, CUS-04)
- **D-01:** Two param types and one method. `customers.CreateIndividualParams` and `customers.CreateBusinessParams` both satisfy a sealed `customers.CreateParams` interface (an unexported marker method), and `Create(ctx, params CreateParams, key)` takes either. The SDK writes `"type": "individual"` / `"business"` on the wire itself, so callers can't set a mismatching type. Each param type has its own `Validate()`. — **Reversibility:** costly — this is the public create surface every integrator calls; reshaping it touches every call site (breaking changes are allowed before v1).
- **D-02:** Full spec coverage. Params cover every property of `CreateIndividualCustomerPayload` and `CreateBusinessCustomerPayload` in `spec/bridge-openapi.json`, with their nested types (identifying information, documents, business `associated_persons`, transliterated fields, regulated activity, and so on). Nothing is deferred to `Client.Do`. The 300-line file limit means the params span several files (for example `params_individual.go`, `params_business.go`, `params_shared.go`). Splitting CUS-01 into more than one factory job is the planner's call.
- **D-03:** `Validate()` checks structure only: params are not nil; values are well formed (ISO 3166-1 alpha-3 country codes, valid `shared.Date`, documents carry their required parts); and fields the spec marks `required` inside nested objects are present (for example identifying information `type` and `issuing_country`). It never encodes Bridge's per-endorsement KYC rules. Bridge's 4xx (`*shared.APIError`) decides those.
- **D-04:** Update params mirror create. `UpdateIndividualParams` and `UpdateBusinessParams` sit behind a sealed `UpdateParams` interface. Same field coverage as create, and every field is optional (pointer or slice with `omitempty`), so unset fields are never sent. A field is `shared.Nullable[T]` (tag `omitzero`) only where the spec marks it nullable. Today that is only `middle_name` on individuals. The planner should check whether the PUT body must carry `type` (spec vs sandbox), and record a CD row if they disagree.

#### Customer response (CUS-02, and every method returning a Customer)
- **D-05:** Endorsements are a typed shell with raw leaves: `Endorsement{Name shared.Endorsement, Status EndorsementStatus, Requirements *EndorsementRequirements}` where `EndorsementRequirements{Complete, Pending, Issues []json.RawMessage; Missing json.RawMessage}`. In the sandbox, `requirements.complete` mixes strings and objects such as `{"associated_person": "...", "items": [...]}` (Blinx capture `p04-customer-after-approval.json`), while the spec says `string[]`. Record that drift as a new CD row. Decoding must never fail on leaf-shape drift.
- **D-06:** `Customer` decodes every spec field, the deprecated `requirements_due`, `capabilities` and `rejection_reasons` included (each with a `Deprecated:` godoc paragraph). It also decodes the sandbox-observed fields the spec omits: `type`, `persona_inquiry_type`, `tos_link`, `associated_persons` (`[{id, email}]`), `physical_address` and `registered_address`. Each gets a godoc line "observed in sandbox on <date>, not in the spec", and one CD row covers them all. `RawJSON()` covers anything else.
- **D-07:** Formatter redaction shows ids and statuses only. `Customer`, `AssociatedPerson` and `KYCLink` (and the ToS/KYC link results) implement value-receiver `Format` (or `String`/`GoString`) and `LogValue`, printing only fields such as ID, customer ID, type, status, KYC/ToS status, `has_accepted_terms_of_service`, and endorsement names with their statuses. Names, emails, phones, addresses, birth dates, identifying numbers and **link URLs** (the KYC and ToS URLs are bearer-like) never print. The same rule applies to every params type that carries PII: create and update params for customers and associated persons, and KYC link create params. Each gets a `TestRedact*` test through `testkit.RedactionOutputs` (AGENTS.md §Redaction). This follows the same approach as Phase 2 D-12 (`webhook.Event`). — **Reversibility:** one-way — a value printed into a downstream integrator's logs cannot be recalled; err on the side of printing less.

#### Status enums (CUS-08, CUS-09, KYC-*)
- **D-08:** `IsTerminal()` means the onboarding outcome is reached, so stop polling. `customers.Status` (spec `CustomerStatus`) is terminal for `active`, `rejected` and `offboarded`. `shared.KYCStatus` (spec `KycStatus`) is terminal for `approved`, `rejected` and `offboarded`. `paused` and `deposits_restricted` are not terminal, because Bridge can lift them. Godoc says terminal does not mean permanent (an active customer can later be paused). A new CD row records this and the `active`↔`approved` split, and CUS-09's wording ("`approved`, `rejected`, `offboarded`" for both) is amended to match.
- **D-09:** There are separate types for the two enums: `customers.Status` and `shared.KYCStatus`. `SimulateKYCApprovalResult.KYCStatus` is a `shared.KYCStatus`, even though the sandbox returns `"active"` there (CD-5). `"active"` decodes without error (open enum), but `IsKnown()` is false for it. Godoc and an amended CD-5 note say so.
- **D-10:** `shared.KYCStatus` (constants, `IsKnown`, `IsTerminal`) lands in a **new, separately queued requirement** (the `shared` rule in AGENTS.md), because `customers` (simulate result) and `kyclinks` (`kyc_status`) both need it and services can't import each other. Add it to REQUIREMENTS.md and ROADMAP.md Phase 3 before `/factory from-gsd 3`, and queue it **before CUS-08**, because CUS-08's result type uses it. `ToSStatus` is used only by `kyclinks` (customers carry a boolean), so it stays in `kyclinks`. — **Reversibility:** reversible.
- **D-11:** Every other onboarding enum gets typed constants and `IsKnown()` only, with no `IsTerminal()`: endorsement status (`incomplete`/`approved`/`revoked`), `kyclinks` ToS status, capability state, and KYC link and customer type.

#### Sandbox approved customer (CUS-08)
- **D-12:** `sandboxtest.ApprovedCustomer(t) string` returns a customer ID. It is built on raw transport calls (`sandboxtest` may not import `customers`). It creates **one customer per test binary**, cached with `sync.Once`, and later callers in the same package run reuse it. If the first attempt fails, every caller fails with that error. A test that changes customer state (update, delete) creates its own customer and never uses the cached one.
- **D-13:** The cached customer is a minimal individual: `{type: "individual", first_name, last_name, email: UniqueEmail(t), endorsements: ["base"]}`. The helper then calls `POST /customers/{id}/simulate_kyc_approval`, then `GET /customers/{id}`, and checks that the status is `active` (fails the test otherwise). It calls `RequireWrite(t)` itself, so it skips without `BRIDGE_SANDBOX_WRITE=1`. No ToS step: Blinx's sandbox run on 2026-10-27 (`q13-customer-before.json`, then `q08-simulate-kyc-approval.json`, then `q08-customer-after.json`) approved a `not_started` customer with `has_accepted_terms_of_service: false`, and every endorsement went to `approved`. Whether later phases (transfers, external accounts) need ToS acceptance is **unverified**. If one does, it is that phase's finding.
- **D-14:** No cleanup. The cached customer is left in the sandbox. It is identifiable by its `sdk-test-` email, later phases attach resources to it, and a TestMain hook in every package isn't worth it.
- **D-15:** Associated-person sandbox tests (APR-*) create their own business customer in test code (raw transport, or `customers.Create`, since `_test.go` files are exempt from the import rules), approving it with simulate if Bridge requires that. Nothing extra goes into `sandboxtest`.

#### Carried forward (already decided upstream, do not re-open)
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

### Deferred Ideas (OUT OF SCOPE)
- `BRIDGE_SANDBOX_CUSTOMER_ID` env override, so read-only tests can reuse a long-lived approved customer without the write gate. Considered and not chosen for now.
- `IsTerminal()` on endorsement status. Considered, left out (D-11).
- A `sandboxtest.ApprovedBusinessCustomer(t)` helper. Not needed in v0.x (D-15).
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| CUS-01 | Create individual/business customer, keyed, typed params, `Validate()` first | §Wire-body pattern (verified), §Create payload field inventory, Pitfalls 1, 2, 5, 6, 8; sandbox fixture `p01-create-customer.json` (business) |
| CUS-02 | Get customer with status, endorsements, requirements | §Customer response shape, Pitfall 7 (`missing` → `null` bytes); fixtures `q08-customer-after.json`, `p04-customer-after-approval.json` |
| CUS-03 | List with `email` + cursor, `All` | `GET /customers` params verified; `pagination.All` usage; fixture `p01-customer-list.json` |
| CUS-04 | PUT any subset; `middle_name` clear with `null` | `Nullable` + `omitzero` verified; PUT without `type` accepted (s04, p03); fixtures `s04-customer-address.json`, `p03-update-business.json` |
| CUS-05 | Delete customer | Spec only (200 `Customer`); no sandbox capture: the sandbox test decides |
| CUS-06 | `POST /customers/tos_links` (bodiless, keyed), `GET .../tos_acceptance_link` | Fixtures `p01-tos-link-create.json`, `p05-tos-acceptance-link.json`; spec-example drift `{data:{url}}` |
| CUS-07 | `GET .../kyc_link?endorsement&redirect_uri&dedicated` | Spec params verified; Pitfall 9 (redirect_uri double encoding); `dedicated` may return `url: ""` |
| CUS-08 | `SimulateKYCApproval` + `sandboxtest.ApprovedCustomer` | Fixture `q08-simulate-kyc-approval.json`; §ApprovedCustomer pattern; Open Question 1 (individual unverified) |
| CUS-09 | `IsKnown`/`IsTerminal` on customer and KYC status | Verbatim enums below; `exhaustive` lint needs a `default` branch |
| APR-01 | List associated persons (`{data}`, no cursor) | Sandbox also sends `count`; `Page[T]` decodes `{data}` alone (verified) |
| APR-02 | Create associated person, `false` flags always sent | Plain `bool` without `omitempty` encodes `false` (verified); p03 shows omitted flags stored as `null` |
| APR-03 | Get scoped + `GetByID` | Spec only, no capture |
| APR-04 | Partial update scoped + `UpdateByID` | `*bool` + `omitempty`; Blinx partial PUT accepted (FEATURES AP-4) |
| APR-05 | Delete scoped + `DeleteByID` | Spec only (200 `AssociatedPersonResponse`) |
| KYC-01 | Create KYC link | Fixture `q13-kyc-link-create.json` (201, extra `persona_inquiry_type`) |
| KYC-02 | Get KYC link | Fixture `q13-kyc-link-get.json` |
| KYC-03 | List by `customer_id`/`email` + cursor, `All` | Spec params verified; no capture; Pitfall 10 and assumption A3 (cursor semantics, settled by 03-22's sandbox paging and CD-44) |
</phase_requirements>

## Project Constraints (from CLAUDE.md)

- Go `go 1.26` floor, CI on 1.26 and 1.27. Use no 1.27-only API (`uuid`, `httptest.NewTestServer`, `synctest.Sleep`, `encoding/json/v2`).
- Stdlib plus `shopspring/decimal` only. Add no new runtime or test dependency (no testify or go-cmp).
- Every in-scope endpoint gets an opt-in sandbox test gated by env vars (never build tags). `go test ./...` stays offline. `.env.test` is never committed.
- Services mirror Bridge's doc groups. Every Blinx facade endpoint and behaviour must be covered (compatibility).
- Secrets and PII never print through `%v`/slog. Path segments are validated and escaped. Simulate endpoints are refused on a live client.
- Never push, and never add `Co-Authored-By` or AI trailers. Factory jobs never edit `.planning/`.
- From the user's global CLAUDE.md: files under 300 lines, one-purpose functions, no abbreviations, no commented-out code, explicit error handling, surgical changes, imports grouped stdlib, external, internal.
- AGENTS.md is binding: naming grammar, testing rules 1–6, redaction rules, fixture rules, Definition of Done, and one CHANGELOG line per requirement ending `(REQ-ID)`.

## Standard Stack

### Core (all already in the repo; nothing new is installed)
| Library / symbol | Version | Purpose | Why standard |
|---------|---------|---------|--------------|
| Go stdlib `encoding/json` (v1 API) | go1.26.11 / go1.27.4 | Wire encoding | Project stack. Verified identical behaviour for the patterns below on both toolchains |
| `github.com/shopspring/decimal` | v1.6.0 | Only via `shared.Amount` (unused in this phase) | Only runtime dependency |
| `internal/transport` verbs | in-repo | All HTTP | AGENTS.md: one choke point |
| `internal/request` | in-repo | Paths and queries | AGENTS.md |
| `internal/pagination` | in-repo | `All` iterators | AGENTS.md |
| `shared.Nullable`, `Date`, `Timestamp`, `Address`, `Endorsement`, `Page`, `CursorParams`, `Raw`, `ValidationError` | in-repo | Value types | AGENTS.md |

### Supporting (tests)
| Symbol | Purpose | When to use |
|---------|---------|-------------|
| `internal/fakeserver` (`New`, `Route`, `Recorded`, `APIKey`) | Offline route tests | Every offline endpoint test |
| `internal/testkit` (`RedactionOutputs`, `ContainsSecret`, `Path`) | Redaction tests, fixture paths | Every PII type |
| `internal/sandboxtest` (`Client`, `APIKey`, `RequireWrite`, `IdempotencyKey`, `UniqueEmail`, new `ApprovedCustomer`) | Sandbox tests | Every `TestSandbox*` |
| `go run ./internal/cmd/scrubfixtures -in <capture> -out <file>` | Port Blinx captures | Every sandbox fixture |

**Installation:** none. `go mod tidy -diff` must stay clean.

## Package Legitimacy Audit

This phase installs no external packages. `go.mod` keeps `github.com/shopspring/decimal v1.6.0` as its only requirement (FND-01).

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| (none) | — | — | — | — | — | — |

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Existing Foundation: exact symbols to reuse

Every quote below was read this session.

**Transport verbs** [VERIFIED: internal/transport/verbs.go:14-54]:
```go
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error
func (c *Client) Post(ctx context.Context, path string, key shared.IdempotencyKey, body, out any) error
func (c *Client) PostBodiless(ctx context.Context, path string, key shared.IdempotencyKey, out any) error
func (c *Client) Put(ctx context.Context, path string, body, out any) error
func (c *Client) Delete(ctx context.Context, path string, out any) error
```
`Post` refuses a nil body: `"is required; use PostBodiless for bodiless routes"` (verbs.go:24-26). `Send` decodes only a non-empty 2xx body and then calls `shared.AttachRawJSON(out, body)` (send.go:98-104). A live client's `simulate_` refusal returns `shared.ErrSandboxOnly` from `checkPolicy` (policy.go:41-43).

**Paths and queries** [VERIFIED: internal/request/request.go:16-33, query.go:11-51]: `PathSegment(field, value string) (string, error)` refuses blank, `.` and `..` with `"must be a non-empty ID other than . or .."`. `Path(base string, escapedSegments ...string) string`. `SetString` (empty adds nothing), `SetBool(query, key, value *bool)` ("A nil value adds nothing, so an explicit false is still sent"), `SetInt`, `SetCursorParams(query url.Values, cursor shared.CursorParams)`.

**Pagination** [VERIFIED: internal/pagination/pagination.go:26-31, 67]:
```go
func All[T any](ctx context.Context, limit int,
	fetch func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[T], error),
	idOf func(T) string) iter.Seq2[T, error]
func Fail[T any](err error) iter.Seq2[T, error]
```
`All` sends `shared.MaxPageLimit` (100) when limit is 0 (pagination.go:76-81).

**Cursor/Page** [VERIFIED: shared/cursor.go:13-35, shared/page.go:19-25]: `CursorParams{Limit int; StartingAfter string; EndingBefore string}` with `Validate()`. `Page[T]{Count int \`json:"count"\`; Data []T \`json:"data"\`}`.

**Nullable** [VERIFIED: shared/nullable.go:21-34]: `Nullable[T]`, `Null[T]()`, `Some(value)`. The godoc names "a customer's middle_name" as a use and says "tag them omitzero".

**Date** [VERIFIED: shared/date.go:18-24]: "MarshalJSON encodes the zero value as null". So a `shared.Date` field needs `omitzero`, never `omitempty`.

**Endorsement constants** [VERIFIED: shared/enums.go:111-134]: `EndorsementBase "base"`, `EndorsementCards "cards"`, `EndorsementCOP "cop"`, `EndorsementFasterPayments "faster_payments"`, `EndorsementPix "pix"`, `EndorsementPixOnramp "pix_onramp"`, `EndorsementPixOfframp "pix_offramp"`, `EndorsementSEPA "sepa"`, `EndorsementSPEI "spei"`.

**Address** [VERIFIED: shared/address.go:23-55]: fields `StreetLine1 street_line_1`, `StreetLine2 street_line_2,omitempty`, `City city`, `State state,omitempty`, `Subdivision subdivision,omitempty`, `PostalCode postal_code,omitempty`, `Country country`. `Format`, `String` and `LogValue` redact it.

**Sandbox helpers** [VERIFIED: internal/sandboxtest/sandboxtest.go:46-96]: `APIKey(t) string`, `Client(t) *transport.Client`, `RequireWrite(t)`, `IdempotencyKey(t) shared.IdempotencyKey` (`"sdk-test-" + rand.Text()`), `UniqueEmail(t) string` (`"sdk-test-" + lower(rand.Text()) + "@example.com"`).

**sandboxtest import limit** [VERIFIED: imports_test.go:67]: `"internal/sandboxtest": allowOnly("shared", "internal/transport", "internal/dotenv", "internal/testkit")`. **`internal/request` is NOT allowed**, so `ApprovedCustomer` escapes the id with `url.PathEscape` itself. The transport's `checkPath` still validates it.

**Fake server** [VERIFIED: internal/fakeserver/fakeserver.go:32, 48-53, 79]: `const APIKey = "sk-test-fake"`; `Route{Status int; Fixture string; Header http.Header; ExpectEmptyBody bool}`; `New(t testing.TB, routes map[string]Route) *Server`. Route keys are `"METHOD /escaped/path"` without `/v0` and without the query.

**Redaction harness** [VERIFIED: internal/testkit/redact.go:13, 18, 34]: verbs `"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"` plus `slog-text` and `slog-json`.

**Response type names already promised** [VERIFIED: webhook/decode.go:32-33]: `customer ... customers.Customer` and `kyc_link ... kyclinks.KYCLink`. Use exactly these names.

**Lint** [VERIFIED: .golangci.yml]: `exhaustive` with `default-signifies-exhaustive: true`, so `IsTerminal` switches keep a `default:` branch. `godoclint require-doc` puts godoc on every exported identifier, constants included. `modernize` has `disable: [omitzero]`.

**Contract log** [VERIFIED: docs/CONTRACT-DECISIONS.md:5, 41]: the last row is CD-31, so **new rows start at CD-32**. Rules: "This file is append-only. IDs are stable".

## Spec shapes (verbatim, from `spec/bridge-openapi.json`)

All of the following were extracted this session with a script over `components.schemas` / `components.parameters` / `paths`.

**Status enums** [VERIFIED: spec components.schemas]:
- `CustomerStatus`: `"active", "awaiting_questionnaire", "awaiting_ubo", "deposits_restricted", "incomplete", "not_started", "offboarded", "paused", "rejected", "under_review"`
- `KycStatus`: `"not_started", "incomplete", "awaiting_questionnaire", "awaiting_ubo", "under_review", "approved", "rejected", "paused", "offboarded", "deposits_restricted"`
- `TosStatus`: `"pending", "approved"`
- `Endorsement.status`: `"incomplete", "approved", "revoked"`
- `CustomerCapabilityState`: `"pending", "active", "inactive", "rejected"`
- `CreateKycLinks.type` / `IndividualKycLinkResponse.type`: `"individual", "business"`

**Query params** [VERIFIED: spec components.parameters]:
- `GET /customers`: `starting_after`, `ending_before`, `limit` (1–100, default 10), `email`.
- `GET /kyc_links`: `customer_id`, `email`, and the **same** `CustomerStartingAfterParameter`/`CustomerEndingBeforeParameter` (described as "This is a customer id"), plus `limit`.
- `GET /customers/{customerID}/kyc_link`: `endorsement` (enum `"sepa", "spei", "cards"`), `redirect_uri` (example `"http%3A%2F%2Fexample.com%2Fredirect"`), `dedicated` (boolean: "If nothing is left to collect, `url` is an empty string.").

**Create = Update + required type** [VERIFIED: spec]: `CreateIndividualCustomerPayload` is `allOf[UpdateIndividualCustomerPayload, {title}, {required:["type"]}]`, and `CreateBusinessCustomerPayload` is `allOf[UpdateBusinessCustomerPayload, {title}]`. So create and update share one field set. `type` is an optional property on both update payloads. This supports a shared unexported field struct (see Pattern 2).

**Individual fields** (`UpdateIndividualCustomerPayload`): `type, first_name, middle_name (nullable), last_name, transliterated_first_name, transliterated_middle_name, transliterated_last_name, email, phone, residential_address (Address2025WinterRefresh), transliterated_residential_address, birth_date (yyyy-mm-dd), signed_agreement_id, endorsements ([]EndorsementType), account_purpose (enum), account_purpose_other, employment_status (enum), expected_monthly_payments_usd (STRING enum "0_4999","5000_9999","10000_49999","50000_plus"), acting_as_intermediary (bool), most_recent_occupation, source_of_funds (enum), nationality (legacy), nationalities ([]alpha-3), place_of_birth (PlaceOfBirthInput{country, city}), verified_database_at / verified_govid_at / verified_selfie_at (date-time), liveness_check_selfies ([]{image required}), identifying_information (IdentifyingInformation), documents (IndividualDocuments), client_reference_id (1–256)`. The `transliterated_middle_name` description says "Cannot be sent when `middle_name` is `null`."

**Business fields** (`UpdateBusinessCustomerPayload`): `type, business_legal_name, transliterated_business_legal_name, business_trade_name, transliterated_business_trade_name, business_description, has_foreign_tax_registration (bool), email, phone, business_type (enum cooperative, corporation, llc, other, partnership, sole_prop, trust), primary_website, other_websites ([]string), registered_address, transliterated_registered_address, physical_address, transliterated_physical_address, signed_agreement_id, is_dao (bool), compliance_screening_explanation, associated_persons ([]AssociatedPerson), endorsements, business_industry ([]string), publicly_traded_listings ([]{market_identifier_code, stock_number, ticker} all required), ownership_threshold (int 5–25), has_material_intermediary_ownership (bool), estimated_annual_revenue_usd (string enum), expected_monthly_payments_usd (INTEGER), expected_monthly_swift_transaction_volume (int, deprecated), operates_in_prohibited_countries (bool), account_purpose (business enum), account_purpose_other, high_risk_activities_explanation, high_risk_activities ([]enum, long list), source_of_funds (business enum), source_of_funds_description, conducts_money_services (bool), conducts_money_services_using_bridge (bool), conducts_money_services_description, identifying_information, documents (BusinessDocuments), incorporation_date (date), verified_business_formation_at / verified_business_registry_at / verified_evidence_of_good_standing_at / verified_ownership_at (date-time), regulated_activity ({regulated_activities_description, primary_regulatory_authority_country, primary_regulatory_authority_name, license_number} all required), acting_as_intermediary (bool), client_reference_id`.

**Nested required fields that `Validate()` must check (D-03)** [VERIFIED: spec]:
- `IdentifyingInformation[]`: `required: ["issuing_country", "type"]`. Optional fields are `number, description, expiration, image_front, image_back`. `type` is an enum of about 150 values (`drivers_license`, `passport`, `ssn`, `ein`, `other`, …).
- `IndividualDocuments[]` / `BusinessDocuments[]`: `required: ["purposes", "file"]`, plus `description`.
- `Address2025WinterRefresh`: `required: ["street_line_1", "country", "city"]`; `street_line_1` minLength 4, `country` alpha-3, `subdivision` 1–3 chars.
- `publicly_traded_listings[]` and `regulated_activity`: every property required.
- `liveness_check_selfies[]`: `image` required.

**AssociatedPerson (create/update request)** `required: ["first_name","last_name","email","residential_address","identifying_information","birth_date","has_ownership","has_control","is_signer"]`. Optional fields are `middle_name, transliterated_*, phone, transliterated_residential_address, nationality, nationalities, place_of_birth, verified_database_at, is_director, title, ownership_percentage (int), attested_ownership_structure_at, verified_account_authorization_at, relationship_established_at, verified_govid_at, verified_selfie_at, documents (IndividualDocuments)`.

**AssociatedPersonResponse**: `required: ["id","created_at","updated_at"]`; `id, email, first_name, last_name, has_ownership, has_control, is_signer, title, attested_ownership_structure_at, relationship_established_at, created_at (integer ms), updated_at (integer ms)`.

**Customer (response)**: `id, first_name, middle_name (nullable), last_name, email, status, capabilities (deprecated {payin_crypto, payout_crypto, payin_fiat, payout_fiat}), future_requirements_due (deprecated), requirements_due (deprecated), created_at, updated_at, rejection_reasons (deprecated []{developer_reason, reason, created_at}), has_accepted_terms_of_service, client_reference_id, endorsements`. Note that **`future_requirements_due` is also deprecated and in the spec**. D-06 lists three deprecated fields, but its "every spec field" rule covers this one too.

**Endorsement (response)**: `name, status, additional_requirements (deprecated []EndorsementRequirementEnum), requirements {complete, pending, missing (object), issues (string|object)}, future_requirements ([]{effective_date, verification_stage, pending, missing (nullable), issues})`. D-05 types only `name/status/requirements`. See Open Question 4.

**CreateKycLinks**: `required: ["email","type"]`; `full_name, email, type, endorsements, redirect_uri, transliterated_first_name, transliterated_middle_name, transliterated_last_name, transliterated_business_legal_name`.

**IndividualKycLinkResponse**: `id, type, customer_id, full_name, email, kyc_link, kyc_status, rejection_reasons (deprecated), tos_link, tos_status, created_at`.

**SimulateKycApprovalResponse**: `required: ["success","customer_id","kyc_status","message"]`, with `kyc_status: $ref KycStatus`.

**Status codes in the spec**: `POST /customers` 201; `POST /customers/tos_links` 201; `POST /customers/{id}/associated_persons` 201; `POST /kyc_links` **200**; everything else 200.

## Sandbox evidence (Blinx captures, read this session)

| Capture | Date | Shows |
|---|---|---|
| `p01-create-customer.json` | 2026-10-30 | Body `{"type":"business","client_reference_id":...,"endorsements":["base","sepa"]}` → **201**, `status: "not_started"`, `has_accepted_terms_of_service: true` at creation, `physical_address: {"subdivision": null, "country": null}`, `associated_persons: []`, endorsements with `additional_requirements` and `missing: {"all_of": [..., {"any_of": [...]}]}` |
| `p01-customer-list.json` | 2026-10-30 | `GET /customers?limit=100` → `{count: 6, data: [...]}`; `requirements.complete` contains `{"associated_person": "...", "items": [...]}` objects; `associated_persons: [{id, email}]` |
| `s04-customer-address.json`, `p03-update-business.json` | 2026-10-27 / 10-30 | `PUT /customers/{id}` **with no `type` in the body** → 200 |
| `q13-kyc-link-create.json` | 2026-10-27 | `POST /kyc_links` `{type: "business", full_name, email, endorsements: [6]}` → **201** with `customer_id`, `persona_inquiry_type`, `rejection_reasons`, `created_at`, `tos_status: "pending"` |
| `q13-customer-before.json` → `q08-simulate-kyc-approval.json` → `q08-customer-after.json` | 2026-10-27 | **That customer is `type: "business"` and was created by the KYC link above.** Simulate → `{"success": true, "customer_id": ..., "kyc_status": "active", "message": "Simulated KYC approval processed. Customer endorsements will be evaluated."}`; GET about 0.4 s later shows `status: "active"` and all 8 endorsements `approved`, with `has_accepted_terms_of_service: false` |
| `p04-simulate-approval.json` + `p04-customer-after-approval.json` | 2026-10-30 | Business customer (after KYB data and persons) → simulate → `kyc_status: "active"`; GET 0.5 s later shows `active` |
| `p01-tos-link-create.json` | 2026-10-30 | Bodiless keyed POST → 201 `{"url": ...}` (flat; the spec example says `{"data": {"url": ...}}`) |
| `p05-tos-acceptance-link.json` | 2026-10-30 | 200 `{"url": ...}` |
| `p03-person-create.json` | 2026-10-30 | 201; `created_at` is an RFC 3339 **string**; `relationship_established_at: null` |
| `p03-person-create-no-attestations.json` | 2026-10-30 | Omitted `has_control`/`is_signer`/`title` → 201 with those fields **`null`** (why APR-02 must send `false`) |
| `p03-person-list.json` | 2026-10-30 | `{"count": 2, "data": [...]}`, while the spec says `{data}` only |

**No capture exists for:** an individual customer, DELETE customer, `GET /customers/{id}/kyc_link`, `GET /kyc_links` list, any associated-person GET/PUT/DELETE (scoped or top-level), or a `middle_name: null` clear. Each of these relies on its sandbox test (DoD 3) and the spec.

**Blinx compatibility items** [VERIFIED: Blinx `remote-client/types.ts`, `provisioning/model.ts:153-186`, `provisioning/service.ts:735-739`]:
- Business create sends `signed_agreement_id` and, under ToS reliance, `has_accepted_terms_of_service: true`. Update sends `{signed_agreement_id, has_accepted_terms_of_service: true}`. **`has_accepted_terms_of_service` is in no spec request schema** (only in `Customer`), so the params need `HasAcceptedTermsOfService *bool` on create and update (business at least), plus a CD row. A `*bool` lets an explicit value be sent while an unset field is omitted.
- Blinx types the simulate result as a Customer. The SDK returns its own type (CD-5), as recorded.
- Customer list query: `starting_after, ending_before, limit, email`. The facade's `associatedPersons.list` returns `BridgeList<T>` with an optional `count`.

## Architecture Patterns

### System Architecture Diagram

```
caller ──► customers.Service.Create(ctx, params CreateParams, key)
              │ params == nil / params.Validate()  ──fail──► *shared.ValidationError (no I/O)
              │ body := params.createBody()  (adds "type")
              ▼
           transport.Client.Post(path, key, body, &Customer)
              │ checkPolicy: path → method → body → simulate_(live? ErrSandboxOnly) → idempotency
              ▼
           HTTPS api[.sandbox].bridge.xyz/v0  ──► Bridge
              │ status ≥300 ──► *shared.APIError
              │ 2xx body ──json.Unmarshal──► Customer ──AttachRawJSON──► RawJSON()
              ▼
           *Customer (Format/LogValue print ids+statuses only)

List/All:  ListParams.Validate ─► request.SetCursorParams + SetString(email) ─► Get ─► *Page[Customer]
           All: pagination.All(ctx, limit, fetch(copy params, overwrite CursorParams), idOf=Customer.ID)

Sandbox:   TestSandboxX ─► sandboxtest.ApprovedCustomer(t)
              ├─ APIKey gate / RequireWrite (per caller, before the cache)
              └─ sync.OnceValues: POST /customers ─► POST .../simulate_kyc_approval ─► GET /customers/{id} (status == active?)
```

### Recommended file layout (each file under 300 lines)
```
customers/
├── customers.go            # Service, NewService, path consts, Create/Get/Update/Delete
├── list.go                 # ListParams, List, All
├── links.go                # Link type, CreateTosLink, GetTosAcceptanceLink, KYCLinkGetParams, GetKYCLink
├── simulate.go             # SimulateKYCApprovalResult, SimulateKYCApproval
├── customer.go             # Customer response type
├── endorsement.go          # Endorsement, EndorsementRequirements, EndorsementStatus
├── status.go               # Status (+IsKnown, IsTerminal), Type, CapabilityState
├── params.go               # CreateParams/UpdateParams interfaces, wire bodies
├── params_individual.go    # individual field struct + Create/UpdateIndividualParams + Validate
├── params_business.go      # business field struct + Create/UpdateBusinessParams + Validate
├── params_shared.go        # IdentifyingInformation, Document, PlaceOfBirth, LivenessSelfie, BusinessAssociatedPerson...
├── params_enums*.go        # open enums with constants (D-11), split as needed
├── redact.go               # Format/String/GoString/LogValue for every PII type
└── *_test.go               # fake-server tests, redaction tests, sandbox_test.go (TestSandbox*)
associatedpersons/  associatedpersons.go, person.go, params.go, redact.go, tests
kyclinks/           kyclinks.go, link.go, list.go, params.go, status.go (TosStatus, Type), redact.go, tests
internal/sandboxtest/approved.go (+ approved_test.go offline via fakeserver)
shared/enums.go (+KYCStatus, separate requirement)
```

### Pattern 1: Service method (template from `exchangerates`)
```go
// Source: exchangerates/exchangerates.go:51-66 pattern, transport verbs.go:14-54
const pathCustomers = "/customers"

func (s *Service) Get(ctx context.Context, customerID string) (*Customer, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var customer Customer
	if err := s.client.Get(ctx, request.Path(pathCustomers, segment), nil, &customer); err != nil {
		return nil, err
	}
	return &customer, nil
}
```

### Pattern 2: Sealed params with an SDK-written `type` (D-01). VERIFIED on go1.26.11 and go1.27.4
```go
// CreateParams is satisfied only by *CreateIndividualParams and *CreateBusinessParams.
type CreateParams interface {
	Validate() error
	createBody() any // unexported: seals the interface and returns the wire body
}

func (p *CreateIndividualParams) createBody() any {
	return struct {
		Type string `json:"type"`
		*CreateIndividualParams
	}{Type: "individual", CreateIndividualParams: p}
}
```
Probe output on both toolchains: `{"type":"individual","first_name":"SECRET","middle_name":null,"acting_as_intermediary":false}`. An empty params value gives `{"type":"individual"}`, and a zero `shared.Date` tagged `omitzero` was left out. **Rules:** params types must **not** implement `MarshalJSON`. An embedded `MarshalJSON` would be promoted onto the wrapper and drop `"type"`. Implement `Validate` on the **pointer** receiver with a `p == nil` check: a typed-nil `*CreateIndividualParams` makes `params == nil` false (verified), and the check returns a `*shared.ValidationError`. `Format`/`LogValue` on the **value** receiver still apply to the pointer (verified: `%v`, `%+v`, `%#v` and slog JSON of the pointer all printed the redacted text). Create and update can share one unexported field struct per customer type, because the spec's create is literally update plus `type`. For update, `updateBody()` returns the bare field struct with **no `type`**, which matches the s04/p03 sandbox PUTs.

### Pattern 3: Cursor list + `All` (AGENTS.md §Architecture rules)
```go
type ListParams struct {
	shared.CursorParams
	Email string
}

func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[Customer, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Customer](err)
	}
	if params.StartingAfter != "" || params.EndingBefore != "" {
		return pagination.Fail[Customer](&shared.ValidationError{Field: "starting_after", Message: "is set by All; use List to page manually"})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Customer], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.List(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(c Customer) string { return c.ID })
}
```
The exact refusal wording is [ASSUMED], since no service has implemented `All` yet. Copy the error style from `shared.CursorParams.Validate`.

### Pattern 4: Redaction (precedents `webhook/redact.go`, `shared/address.go`)
- Top-level types (`Customer`, `associatedpersons.AssociatedPerson`, `kyclinks.KYCLink`, `customers.Link`, `SimulateKYCApprovalResult`) follow the `webhook.Event` pattern. `String()` lists ids and statuses only, `GoString()` returns `String()`, `Format()` writes one of them, and `LogValue()` is a `slog.GroupValue` of the same keys.
- Nested PII-only types follow the `shared.Address` pattern: a constant `pkg.Type{[REDACTED]}` from `Format`/`String`, and `slog.StringValue("[REDACTED]")`. These are `IdentifyingInformation`, `Document`, `LivenessSelfie`, `PlaceOfBirth`, customers-local `AssociatedPersonRef{ID, Email}` (the response `associated_persons` items) and `BusinessAssociatedPerson`. AGENTS.md requires this for **every** PII-bearing type, because a caller can print `customer.AssociatedPersons[0]` directly.
- Params types (`Create*Params`, `Update*Params`, `associatedpersons.CreateParams/UpdateParams`, `kyclinks.CreateParams`) use the constant-redaction pattern. They carry no ids worth printing.
- Tests: copy `TestRedactEvent`. Check value, pointer and zero value against all 9 outputs. The nested-container case excludes `slog-json`, an accepted residual risk with precedent in `shared/redact_test.go` and `webhook/redact_test.go`.

### Pattern 5: `sandboxtest.ApprovedCustomer` (D-12/D-13)
```go
var approvedCustomer struct {
	once func() (string, error)
	mu   sync.Mutex
}

func ApprovedCustomer(t *testing.T) string {
	t.Helper()
	client := Client(t)   // gate: skips without BRIDGE_SANDBOX=1
	RequireWrite(t)       // gate before the cache, so a skipped caller never consumes it
	id, err := approvedOnce(client, UniqueEmail(t), IdempotencyKey(t), IdempotencyKey(t))
	if err != nil {
		t.Fatalf("sandbox test: approved customer: %v", err) // every caller fails with the cached error (D-12)
	}
	return id
}
```
Build `approvedOnce` on `sync.OnceValues` (Go 1.21). Run the work under `context.WithTimeout(context.Background(), …)`, never the first caller's `t.Context()`. **Never call `t.Fatal` inside the once function**: `t.Fatal` exits the goroutine, `sync.Once` then counts as done, and later callers get zero values. Put the logic in an unexported `approve(ctx, client, email, keys...) (string, error)` and test it offline in `internal/sandboxtest` with `fakeserver` routes `POST /customers`, `POST /customers/bridge_id_X1/simulate_kyc_approval` (`ExpectEmptyBody: true`) and `GET /customers/bridge_id_X1`. Fake-server use is allowed in `_test.go` files. Decode into a local `struct{ ID string; Status string }`. Escape the id with `url.PathEscape`. The exact struct shape is [ASSUMED] (design choice).

### Anti-Patterns to Avoid
- **`MarshalJSON` on a params type**: it hijacks the `createBody` wrapper and drops `type`.
- **`omitempty` on `shared.Date`/`shared.Timestamp`/`shared.Nullable` fields**: it does nothing on structs, so the field encodes `null`. Use `omitzero` (Date verified).
- **`bool` + `omitempty` on associated-person create flags**: `false` is never sent, and Bridge then stores `null` (p03-no-attestations).
- **Reusing create params for update**: it overwrites stored KYB data (PITFALLS: "Reusing the create struct ... overwrites stored KYB data").
- **Importing `internal/request` or `customers` from `internal/sandboxtest`**: `TestImportDirection` fails.
- **`t.Fatal` inside `sync.Once`**: see Pattern 5.
- **Checking `Requirements.Missing == nil`**: it holds the bytes `null` (Pitfall 7).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Path building | `fmt.Sprintf("/customers/%s", id)`, `url.JoinPath` | `request.PathSegment` + `request.Path` | Blank and dot ids, escaping; `forbidigo` bans `JoinPath` |
| Query building | string concatenation | `request.SetString/SetBool/SetCursorParams` | Unset filters are omitted; `SetBool(nil)` omits, `&false` sends |
| Pagination | manual loops | `pagination.All` / `Fail` | Stall detection, short-page stop, limit 100 |
| Simulate live guard | a check in the service | transport `checkPolicy` (CD-26) | Already fail-closed |
| Clearable field | custom tri-state | `shared.Nullable[T]` + `omitzero` | Existing, documented for `middle_name` |
| Raw bytes | storing body | embed `shared.Raw` (by value) | Transport and Page attach it |
| Unique test values | `uuid`, timestamps | `sandboxtest.IdempotencyKey`/`UniqueEmail` | 1.26 floor; leak-scan-safe `example.com` |
| Fixture scrubbing | hand-editing | `go run ./internal/cmd/scrubfixtures` | AGENTS.md: "never edited by hand" |

**Key insight:** the transport, request and pagination layers already enforce every cross-cutting rule. A service method validates params, builds a path and calls one verb. Anything more is a smell.

## Common Pitfalls

### Pitfall 1: The simulate evidence is for business customers, not individuals
**What goes wrong:** D-13's helper creates a bare individual. Both sandbox approvals in the evidence (`q08` via a KYC-link-created business, `p04` via a POST-created business after KYB) are businesses.
**How to avoid:** CUS-08's first sandbox run is the test. If simulate does not take a bare individual to `active`, fall back to the evidenced shape `{type: "business", client_reference_id, endorsements: ["base"]}`, which `p01` showed `POST /customers` accepts. Record the outcome in the new CD row.
**Warning signs:** simulate returns 4xx, or GET status stays `not_started`/`incomplete`.

### Pitfall 2: Later-phase blockers on a minimal customer
PITFALLS Pitfall 27 (sandbox-verified): "A customer without a full address fails every external-account create with `400 missing_address_data`", and after simulate a customer "still fails every transfer with `400 has_not_accepted_tos`". The same pitfall notes that `has_accepted_terms_of_service` "is `true` at creation for API-created business customers". D-13 leaves this to Phases 4 and 5, but the planner should know the minimal individual will likely hit both errors. See Open Question 2.

### Pitfall 3: The scrub tool erases onboarding enum values
[VERIFIED: internal/cmd/scrubfixtures/scrub.go:15-24, trial run this session] `keptKeys` is `"amount", "available_balance", "balance", "currency", "payment_rail", "payment_rails", "chain", "state", "status", "type", "code", "error", "location", "event_type", "event_category", "kyc_status", "success", "count", "last_4", "endorsement", "endorsements"`. A trial scrub (scratchpad only, nothing committed) of `q13-customer-before.json` turned endorsement `name` into `"X5"`, capability states into `"X1"`, `persona_inquiry_type` into `"X52"` and every requirement string into `X<n>`. `q13-kyc-link-create.json` got `tos_status: "X8"`. `status`, `type`, `kyc_status` and `message` survived. Ids become `bridge_id_X<n>` / `bridge_customer_id_X<n>`.
**How to avoid:** a prerequisite requirement extends the tool's rules. Add keys such as `tos_status`, `persona_inquiry_type`, `payin_crypto`/`payout_crypto`/`payin_fiat`/`payout_fiat`, `requirements_due`, `future_requirements_due`, `additional_requirements`, `complete`, `pending`, `issues`, `all_of`, `any_of`, `items`, `verification_stage`, and endorsement `name` (context-sensitive: the walker only knows the key, so `name` needs a parent-aware rule). It also closes R5 (names in `message`).

### Pitfall 4: Verbatim spec examples fail `TestFixtureLeakScan`
[VERIFIED: fixtures_leak_test.go:36-45] The patterns catch emails outside `"example.invalid", "example.com"` and UUIDs. The spec customer examples use id `"00000000-0000-0000-0000-000000000000"` (uuid pattern). The KYC link examples use `johndoe@johndoe.com`/`janedoe@janedoe.com`, and the associated-person example uses `associated_person@business.co`. `leakAllowances` (fixtures_leak_test.go:25) is empty and lives in the **root** package, outside a service job's file set.
**How to avoid:** prefer scrubbed sandbox captures (DoD allows either). Where only a spec example exists (individual create, delete customer, kyc_link, KYC link list, associated-person get/update/delete), add reasoned allowlist entries in the prerequisite requirement.

### Pitfall 5: Business and individual `expected_monthly_payments_usd` differ in type
Individual: string enum (`"0_4999"`…). Business: `integer` [VERIFIED: spec]. Use two different Go types and never share them.

### Pitfall 6: `transliterated_middle_name` with a `null` middle name
The spec says it "Cannot be sent when `middle_name` is `null`." This is a cheap structural check in `UpdateIndividualParams.Validate()`, which D-03 allows.

### Pitfall 7: `json.RawMessage` receives the literal `null`
[VERIFIED: probe on both toolchains] `"missing": null` decodes to `RawMessage("null")`, not `nil`. Godoc and tests must say "null bytes" and never `== nil`.

### Pitfall 8: Response nulls where Go has plain types
Sandbox customers carry `first_name/last_name/email/middle_name: null` and `client_reference_id: null`. Associated persons carry `has_control/is_signer/title: null`. `null` into `string`/`bool` decodes without error (verified for `bool`). Use `*bool` for response `HasControl`/`IsSigner`/`HasOwnership` so "not set" differs from `false`, since APR-02 exists because that difference matters (verified: `null` → `nil`).

### Pitfall 9: `redirect_uri` double encoding
The spec's parameter example is already percent-encoded (`"http%3A%2F%2Fexample.com%2Fredirect"`). `url.Values.Encode` encodes once more. Godoc: pass the plain URL, and the SDK encodes it.

### Pitfall 10: The KYC link list cursor
`GET /kyc_links` reuses the customer cursor params (described as "a customer id"). Whether `starting_after` takes the KYC link `id` or the `customer_id` is **unverified**. The KYC-03 sandbox test must page with `Limit: 1` and check that the second page differs. If the cursor turns out to be the customer id, `idOf` returns `CustomerID` (one-line change) and a CD row records it.

### Pitfall 11: `IsTerminal` and the `exhaustive` linter
A `switch` without `default` fails lint for open enums. `default: return false`, never `default: true` (PITFALLS line 173).

### Pitfall 12: The CD log is append-only, but D-09 says "amend CD-5"
Add a correcting row (precedent: STATE "CD-21 provenance needs a correcting row"). Don't edit CD-5's cells. Two parallel jobs appending rows can collide on IDs; the rules say the later job renumbers only its own rows.

### Pitfall 13: Same-package parallel jobs
CUS-01, CUS-08 and CUS-09 all write into `customers/`. `Customer.Status` needs the `Status` type before CUS-09. Recommendation: CUS-01 declares `Status` with constants and `IsKnown`, and CUS-09 adds `IsTerminal`, the CD row and the REQUIREMENTS wording. CUS-08 creates only `simulate.go` and the sandboxtest helper, so it doesn't conflict.

## Code Examples

### Associated-person flags (APR-02 / APR-04). VERIFIED by probe
```go
type CreateParams struct {
	// ... spec-required strings, *shared.Address, shared.Date (omitzero) ...
	HasOwnership bool `json:"has_ownership"` // no omitempty: false is always sent
	HasControl   bool `json:"has_control"`
	IsSigner     bool `json:"is_signer"`
}
type UpdateParams struct {
	HasOwnership *bool `json:"has_ownership,omitempty"` // nil omitted, &false sent
	HasControl   *bool `json:"has_control,omitempty"`
	IsSigner     *bool `json:"is_signer,omitempty"`
}
```
Probe: `{"has_ownership":false,"has_control":false}` for the zero create struct. A `*bool` set to `&false` encoded `"acting_as_intermediary":false`.

### `middle_name` clear (CUS-04). VERIFIED by probe
```go
MiddleName shared.Nullable[string] `json:"middle_name,omitzero"`
// shared.Null[string]() → "middle_name":null ; zero value → omitted ; shared.Some("Ann") → "Ann"
```

### GET kyc_link query (CUS-07)
```go
type KYCLinkGetParams struct {
	Endorsement shared.Endorsement // "sepa", "spei", "cards" per spec
	RedirectURI string             // plain URL; encoded once by url.Values
	Dedicated   *bool
}
query := url.Values{}
request.SetString(query, "endorsement", string(params.Endorsement))
request.SetString(query, "redirect_uri", params.RedirectURI)
request.SetBool(query, "dedicated", params.Dedicated)
```

### Offline test skeleton (copy from exchangerates_test.go:30-38)
```go
server := fakeserver.New(t, map[string]fakeserver.Route{
	"POST /customers/bridge_id_X1/simulate_kyc_approval": {Status: 200, Fixture: "sandbox/customers/simulate_kyc_approval.json", ExpectEmptyBody: true},
})
client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
```
Live refusal test: `transport.New("sk-live-x", false, &http.Client{Transport: failingRoundTripper})` and then `errors.Is(err, shared.ErrSandboxOnly)` with zero calls. This is the pattern of `internal/transport/simulate_test.go:28-38`.

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `Endorsement.additional_requirements` | `requirements {complete, pending, missing, issues}` | spec marks it deprecated | Decode both (sandbox still sends `additional_requirements` on incomplete endorsements) |
| `Customer.requirements_due`, `future_requirements_due`, `capabilities`, `rejection_reasons` | `endorsements[].requirements` | deprecated in spec | Keep with a `Deprecated:` godoc (D-06) |
| `nationality` (single) | `nationalities []` | spec: "Legacy single nationality" | Model both, write-only |
| `expected_monthly_swift_transaction_volume` | — | deprecated in spec | Model with `Deprecated:` |

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Simulate approves a bare individual created by `POST /customers` | Pitfall 1, Pattern 5 | CUS-08 helper fails; every Phase 3–5 sandbox test is blocked until the fallback is used |
| A2 | `DELETE /customers/{id}` works in the sandbox and returns a Customer | CUS-05 | Sandbox test needs a CD row "cannot exercise" |
| A3 | KYC link list cursor is the KYC link id | Pitfall 10 | `All` stalls or skips; change `idOf` |
| A4 | Top-level `/associated_persons/{id}` routes behave like the scoped ones | APR-03..05 | Separate CD rows |
| A5 | `email` filter may be combined with a cursor on `GET /customers` and `GET /kyc_links` | Pattern 3 | `All` must refuse the combination with `Fail` (CD-25 pattern) |
| A6 | The `musttag` linter accepts the anonymous wrapper struct with an untagged embedded field | Pattern 2 | Switch to a named unexported wire type |
| A7 | `All`'s cursor-refusal wording | Pattern 3 | Cosmetic |
| A8 | Sandbox accepts `has_accepted_terms_of_service` on an individual create/update | Blinx compat | Business-only field |

## Open Questions (RESOLVED)

Each question below is resolved by the plan that adopts its recommendation, or by a recorded deferral. Resolutions were recorded during planning on 2026-12-04.

1. **Does simulate approve a bare individual?** (A1)
   - What we know: two business approvals, both `active` within about 0.5 s, with no ToS needed.
   - Recommendation: keep D-13. The CUS-08 job runs the sandbox test first and switches to a bare business create if the individual fails, recording a CD row either way.
   - RESOLVED: adopted by 03-06 (CUS-08). Its Objective carries the contingency, Task 3's sandbox run is the check, and CD-34 records which customer shape reached `active`. If neither shape does, 03-06 stops BLOCKED.
2. **Should the cached customer carry a residential address and ToS?**
   - What we know: Pitfall 27 says external accounts need a full address and transfers need ToS.
   - Recommendation: no change in Phase 3 (D-13). Flag it for the Phase 4 research.
   - RESOLVED (deferred to Phase 4): D-13 keeps the minimal customer with no ToS step and says a later phase that needs ToS or an address owns that finding. No Phase 3 plan adds either. Phase 4's research starts from PITFALLS Pitfall 27 and this entry.
3. **`HasAcceptedTermsOfService` in create/update params** (Blinx compatibility, not in the spec request schemas).
   - Recommendation: add `*bool` to the business create and update params (and the individual ones if the sandbox accepts it), plus a CD row. Without it the Go port needs `Client.Do`, which breaks the compatibility constraint.
   - RESOLVED: adopted. 03-07 puts `HasAcceptedTermsOfService *bool` on `CreateIndividualParams`. 03-26 Task 2's sandbox run decides whether an individual keeps it and writes CD-35. 03-16 (CUS-11) puts it on `CreateBusinessParams`. 03-24 (CUS-04) inherits it through the update params' defined types.
4. **`Endorsement.AdditionalRequirements` and `FutureRequirements`** are not in D-05's shell.
   - Recommendation: add `AdditionalRequirements []string` (Deprecated) and `FutureRequirements []json.RawMessage`, which matches D-06's "every spec field" without new typing risk.
   - RESOLVED: adopted by 03-10 (CUS-02). Both fields are in its must_haves truths and its acceptance criteria, and `TestGetEndorsementLegacyAndFutureRequirements` decodes them.
5. **Fixtures with no sandbox capture.**
   - Recommendation: use spec examples with leak-scan allowlist entries added by the prerequisite requirement (Pitfall 4), and record `spec` provenance.
   - RESOLVED: adopted. 03-04 (FND-19) adds the 11 reasoned `leakAllowances`. Plans 03-07, 03-10, 03-12, 03-18, 03-19, 03-20, 03-22 and 03-23 write those spec fixtures with `spec` provenance rows.
6. **Method and type names (discretion).**
   - Recommendation: keep SCHEMA-MAP's `CreateTosLink`, `GetTosAcceptanceLink`, `GetKYCLink` (no SCHEMA-MAP edit; `Tos` matches the spec's `TosStatus`; `ToS` is not in AGENTS.md's initialism list). Use one `customers.Link{URL string}` for all three `{url}` responses, redacting the URL. Use `kyclinks.TosStatus`, `kyclinks.Type`, `customers.Type`, `customers.CapabilityState`, `customers.EndorsementStatus`, `customers.KYCLinkGetParams`.
   - RESOLVED: adopted as recommended. 03-13 (`CreateTosLink`, `GetTosAcceptanceLink`, `customers.Link`; SCHEMA-MAP unchanged), 03-23 (`GetKYCLink`, `KYCLinkGetParams`), 03-09 (`kyclinks.TosStatus`, `kyclinks.Type`), 03-07 (`customers.Type`, `customers.EndorsementStatus`), 03-10 (`customers.CapabilityState`).
7. **Document and selfie typing (discretion).**
   - Recommendation: plain `string` fields (`File`, `Image`, `ImageFront`, `ImageBack`) inside types that redact as a whole. A wrapper adds API surface without safety, since the containing type already redacts.
   - RESOLVED: adopted. 03-05 (FND-20) types `shared.Document.File` and the identifying-information images as plain strings inside types that redact as a whole. 03-15 (CUS-10) does the same for `LivenessSelfie.Image`.
8. **Volume of D-11 enums** (identifying-information `type` about 150 values, `high_risk_activities` a long list, several purpose enums).
   - Recommendation: open string types. Full constant lists for the short enums. For identification type and high-risk activities, constants for the full spec list in dedicated files under 300 lines each. This is mechanical but large, which is a reason to split CUS-01.
   - RESOLVED: adopted. 03-01 splits CUS-01 into CUS-01, CUS-10, CUS-11 and CUS-12. 03-05 holds the identification types in `shared/identification_type.go` and `shared/identification_type_more.go`. 03-15, 03-16 and 03-25 hold the individual and business enums in their own files, each under 300 lines.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | build/test | ✓ | go1.27.4 | — |
| Go 1.26 floor toolchain | `GOTOOLCHAIN=go1.26.11` row | ✓ | go1.26.11 | — |
| golangci-lint | lint | ✓ (not on PATH) | v2.15.0 at `$(go env GOPATH)/bin/golangci-lint` | Call it by full path |
| `.env.test` with a sandbox key | sandbox tests (DoD 3) | ✓ file present (contents not read) | — | — |
| Bridge sandbox reachability | sandbox tests | not probed this session | — | — |
| Blinx captures | fixture porting | ✓ `/Users/massi/Projects/blinx/service/test/fixtures/bridge/` | — | Spec examples |

Offline baseline: `go test ./...` passed on go1.27.4 this session. `customers`, `associatedpersons` and `kyclinks` have no test files yet.

**Missing dependencies with no fallback:** none.

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | go test (stdlib `testing`, `net/http/httptest` via `internal/fakeserver`; no assertion libraries) |
| Config file | none |
| Quick run command | `go vet ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/... && go test -count=1 ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/...` |
| Full suite command | `go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && $(go env GOPATH)/bin/golangci-lint run ./... && go mod tidy -diff` |
| Sandbox command | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -p 1 -run Sandbox ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/...` |
| Guards | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection\|TestWiring' . && go test -count=1 ./internal/schemamap` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| (pre) KYCStatus | constants, `IsKnown`, `IsTerminal` (approved/rejected/offboarded; `active` unknown) | unit | `go test -count=1 -run 'TestKYCStatus' ./shared` | ❌ W0 |
| (pre) R1 | `PathSegment` refuses a value whose text contains `/` | unit | `go test -count=1 -run TestPathSegment ./internal/request` | ✅ file, ❌ case |
| (pre) scrub | onboarding keys kept, names in `message` scrubbed | unit | `go test -count=1 ./internal/cmd/scrubfixtures` | ✅ file, ❌ cases |
| CUS-01 | create individual/business: body bytes exact incl. `type`, key present, `Validate` refusals with 0 requests | unit | `go test -count=1 -run 'TestCreate\|TestValidate' ./customers` | ❌ W0 |
| CUS-01 | sandbox create | sandbox | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxCreate ./customers` | ❌ W0 |
| CUS-02 | get decodes status, endorsements (object leaves), deprecated + observed fields, RawJSON | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./customers` | ❌ W0 |
| CUS-03 | list query exact (`email`, cursor), `All` paging, stall, `Fail` on invalid | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./customers` | ❌ W0 |
| CUS-04 | PUT body only set fields, no `type`, `middle_name: null` | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./customers` | ❌ W0 |
| CUS-05 | DELETE no key, no body | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./customers` | ❌ W0 |
| CUS-06 | tos_links bodiless + keyed (`ExpectEmptyBody`), acceptance link GET | unit + sandbox | `go test -count=1 -run 'TestCreateTosLink\|TestGetTosAcceptanceLink\|TestSandboxTos' ./customers` | ❌ W0 |
| CUS-07 | kyc_link query (`endorsement`, `redirect_uri` encoded once, `dedicated=false` sent) | unit + sandbox | `go test -count=1 -run 'TestGetKYCLink\|TestSandboxGetKYCLink' ./customers` | ❌ W0 |
| CUS-08 | simulate result type; live client `ErrSandboxOnly` with 0 calls; `approve` offline; `ApprovedCustomer` sandbox | unit + sandbox | `go test -count=1 -run 'TestSimulate' ./customers && go test -count=1 -run 'TestApprove' ./internal/sandboxtest && BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxApprovedCustomer ./internal/sandboxtest` | ❌ W0 |
| CUS-09 | `Status.IsKnown/IsTerminal` table incl. unknown | unit | `go test -count=1 -run 'TestStatus' ./customers` | ❌ W0 |
| APR-01 | list `{count,data}` and `{data}` only; no `All` | unit + sandbox | `go test -count=1 -run 'TestList\|TestSandboxList' ./associatedpersons` | ❌ W0 |
| APR-02 | create body has `false` flags; Validate required fields | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./associatedpersons` | ❌ W0 |
| APR-03 | Get + GetByID paths | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./associatedpersons` | ❌ W0 |
| APR-04 | Update + UpdateByID partial bodies | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./associatedpersons` | ❌ W0 |
| APR-05 | Delete + DeleteByID | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./associatedpersons` | ❌ W0 |
| KYC-01 | create body exact, key present, 201 decode | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./kyclinks` | ❌ W0 |
| KYC-02 | get by id | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./kyclinks` | ❌ W0 |
| KYC-03 | list query (`customer_id`, `email`, cursor), `All` | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./kyclinks` | ❌ W0 |
| all | redaction of every PII type (9 outputs, value/pointer/zero, nested minus slog-json) | unit | `go test -count=1 -run TestRedact ./customers ./associatedpersons ./kyclinks` | ❌ W0 |
| all | fixture leak scan, import direction, schema map | existing | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection' . && go test -count=1 ./internal/schemamap` | ✅ |
| all | CHANGELOG line per requirement | grep | `grep -c '(CUS-0[1-9])\|(APR-0[1-5])\|(KYC-0[1-3])' CHANGELOG.md` | ✅ file |

### Sampling Rate
- **Per task commit:** the quick command, plus `go test -count=1 -run 'TestFixtureLeakScan|TestImportDirection' .`
- **Per wave merge:** `go test -race -count=1 ./... && $(go env GOPATH)/bin/golangci-lint run ./...`
- **Phase gate:** full suite green on both toolchains, plus the sandbox command run locally with `.env.test` (DoD 3), before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `shared` `KYCStatus` requirement (D-10), queued before CUS-08
- [ ] `internal/request.PathSegment` refuses `/` in the value (R1), queued before any service job
- [ ] `internal/cmd/scrubfixtures` onboarding keys + names-in-`message` (R5), plus `leakAllowances` entries for the spec fixtures used, queued before any fixture port
- [ ] `testdata/sandbox/{customers,associatedpersons,kyclinks}/` and `testdata/spec/...` fixtures with provenance rows (per job)
- [ ] Test files: `customers/*_test.go`, `associatedpersons/*_test.go`, `kyclinks/*_test.go`, `internal/sandboxtest/approved_test.go`

## Security Domain

### Applicable ASVS Categories (Level 1)

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (inherited) | `Api-Key` only via transport; key/host guard (FND-03) |
| V3 Session Management | no | — |
| V4 Access Control | yes | Simulate refused on live client (CD-26); `RequireWrite` gate on state-changing sandbox tests |
| V5 Input Validation | yes | `Validate()` structural (D-03), `request.PathSegment` (+R1), `url.Values` queries |
| V6 Cryptography | no | — |
| V7/V8 Logging & Data Protection | yes | `Format`/`String`/`GoString`/`LogValue` redaction on every PII type (D-07); `RawJSON()` godoc warns callers not to log it (U3); leak-scanned scrubbed fixtures |

### Known Threat Patterns

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| PII (names, emails, DOB, tax ids, document images, link URLs) in integrator logs | Information disclosure | Redacting formatters + `TestRedact*` with sentinels |
| Path traversal via a crafted id (`..%2F`) | Tampering | `PathSegment` + transport `checkPath` + R1 fix |
| KYC/ToS URLs treated as bearer tokens leaking | Information disclosure | Never printed (D-07) |
| Sandbox approval call against live | Elevation of privilege | Transport `ErrSandboxOnly` before I/O |
| Real customer data in committed fixtures | Information disclosure | Scrub tool (+R5), fail-closed leak scan |
| Unset update fields wiping stored KYB data | Tampering (integrity) | Separate all-optional update params; no GET-modify-PUT examples |

## Sources

### Primary (HIGH confidence)
- In-repo code read this session: `internal/transport/{verbs,send,policy,client}.go`, `internal/request/{request,query}.go`, `internal/pagination/pagination.go`, `internal/sandboxtest/sandboxtest.go`, `internal/fakeserver/{fakeserver,rules}.go`, `internal/testkit/redact.go`, `shared/{nullable,enums,raw,address,date,cursor,page}.go`, `exchangerates/*`, `webhook/{redact,decode}.go`, `fixtures_leak_test.go`, `imports_test.go`, `internal/cmd/scrubfixtures/scrub.go`, `internal/schemamap/schemamap_test.go`, `.golangci.yml`, `AGENTS.md`, `docs/SCHEMA-MAP.md`, `docs/CONTRACT-DECISIONS.md`, `testdata/README.md`
- `spec/bridge-openapi.json` (SHA-256 `a5a7e14b…`): schemas, parameters, paths and examples, extracted by script
- Local probes on go1.26.11 and go1.27.4 (scratchpad, not committed): wire-body wrapper, typed-nil validate, pointer formatting, slog JSON, `omitzero`/`Nullable`/`*bool`, `Page` with `{data}` only, `Timestamp` string/ms, `RawMessage` null
- Scrub-tool trial run on 8 Blinx captures (scratchpad output only)

### Secondary (MEDIUM confidence)
- Blinx sandbox captures in `/Users/massi/Projects/blinx/service/test/fixtures/bridge/` (sandbox-observed 2026-10-27/30, already redacted by Blinx)
- Blinx `remote-client/{index,types}.ts`, `provisioning/{model,service}.ts` (facade compatibility)
- `.planning/research/{FEATURES,PITFALLS}.md`, `01-SECURITY.md` residuals R1/R5

### Tertiary (LOW confidence)
- None used. No web sources were needed; the spec is vendored.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. Everything is in-repo and read this session.
- Architecture: HIGH. Patterns copied from `exchangerates`/`webhook` and probed on both toolchains.
- Spec shapes: HIGH. Extracted verbatim from the vendored spec.
- Sandbox behaviour: MEDIUM. About half the endpoints have captures; individual approval, delete and the KYC link list are unverified.
- Pitfalls: HIGH for the scrub, leak and encoding items (executed), MEDIUM for sandbox-side items.

**Research date:** 2026-12-04
**Valid until:** 2027-01-03 (spec drifts almost daily; rerun `go run ./internal/cmd/specdrift` before planning if it is older)
