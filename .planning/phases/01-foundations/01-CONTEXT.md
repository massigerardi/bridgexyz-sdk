# Phase 1: Foundations - Context

**Gathered:** 2026-12-01
**Status:** Ready for planning

<domain>
## Phase Boundary

The shared base every service phase builds on: module and lint setup, `AGENTS.md`, the root `Client` (`New`, options, key/host guard, 12 pre-wired service fields), the single transport choke point (idempotency policy, keyless allowlist, simulate refusal, path validation, no redirects, 10 MiB body cap), shared value types (`Amount`, `Timestamp`, `Date`, `Nullable[T]`, enums, `Address`, `Page[T]`, raw JSON), typed errors, redaction, `pagination.All`, `Client.Do`, the offline and sandbox test harnesses, the vendored spec with `SCHEMA-MAP.md` / `CONTRACT-DECISIONS.md` / drift tool, and the gate: `ExchangeRates.Get` proven against the real sandbox.

Requirements: SPEC-01..03, FND-01..16, FX-01 (see `.planning/REQUIREMENTS.md`). Scope is fixed by ROADMAP.md. This file only records HOW decisions not already pinned by REQUIREMENTS.md and the research docs.

</domain>

<decisions>
## Implementation Decisions

### Raw JSON access (FND-16)
- **D-01:** Response types embed `shared.Raw`, which promotes `RawJSON() []byte`. The bytes live in an unexported field, and `shared.Raw` has its own `String`/`GoString`/`Format`/`LogValue`, so they never print. Caller usage: `t.RawJSON()`. — **Reversibility:** costly — every response type in phases 3–6 embeds it; changing the mechanism touches all of them.
- **D-02:** Only top-level response types carry raw JSON: the resource a method returns, and each item in `Page[T].Data`. Nested structs (`Address`, a transfer's `source`, …) do not, because the parent's bytes already contain them.
- **D-03:** `Page[T]` does not keep envelope bytes. Items only.
- **Implementation trap for the planner:** if `shared.Raw` has an `UnmarshalJSON` method, embedding promotes it and hijacks decoding of the whole parent struct, so no fields get decoded. Raw bytes must be attached another way, for example by the transport after `json.Unmarshal` through an internal setter interface, with page items decoded from per-item `json.RawMessage`. The mechanism is the planner's choice, but it must keep `RawJSON()` as the public surface and must be tested on a type with fields.

### APIError shape (FND-04)
- **D-04:** `*shared.APIError` fields: `StatusCode`, `Code`, `Message`, `Location` (`source.location`), `Fields []string` (sorted field names from `source.key`, whether it arrives as a comma-separated string or as an object), `FieldReasons map[string]string` (filled only from the object form `{"<field>":"<reason>"}`), `RequestID` (`x-request-id`), `RetryAfter time.Duration`, `Method`, `Path`, `RawBody []byte`. This **replaces** the single `Source` field named in FND-04's text. — **Reversibility:** costly — public error type that callers will match on, though breaking changes are allowed before v1.
- **D-05:** `Message`, `FieldReasons` and `RawBody` never appear in `Error()` or any formatter output, because Bridge can echo submitted data in them. `APIError` must also not leak them through `%#v`, so it implements `GoString`.
- **D-06:** `Error()` format, sibling style without the message: `bridge: POST /transfers: HTTP 400 invalid_parameters (request req_abc)`. When `Fields` is non-empty, append ` fields=amount,currency` (names only, never values or reasons).
- **D-07:** Predicates: FND-04's list (`IsNotFound`, `IsUnauthorized`, `IsConflict`, `IsRateLimited`, `IsValidation`, `IsIdempotencyConflict`) **plus** `IsForbidden`, `IsDeveloperLimitsExceeded` (403 + code `developer_limits_exceeded`; godoc says to check it before `IsForbidden`) and `IsServerError` (any 5xx). All of them work on wrapped errors via `errors.AsType`.
- **D-08:** Exported sentinel errors usable with `errors.Is` for local refusals: at least `ErrSandboxOnly`, `ErrIdempotencyKeyRequired`, `ErrIdempotencyKeyNotAllowed`, `ErrKeyHostMismatch`, `ErrAPIKeyRequired`, `ErrResponseTooLarge`. They coexist with `*ValidationError`, which carries a field. No sentinel message echoes the key or its prefix.

### Fixture seeding (FND-11, Definition of Done item 2)
- **D-09:** `testdata/sandbox/` is seeded by porting Blinx's sandbox captures (`/Users/massi/Projects/blinx/service/test/fixtures/bridge/`), **only the ones each requirement needs**, copied in that requirement's own job. Every ported fixture is re-scrubbed by an allowlist redaction tool committed in this repo, so the scrub can be reproduced: ids become placeholders like `bridge_cus_X1`, and names, emails, addresses, account and routing numbers, wallet addresses, request ids and keys are replaced. — **Reversibility:** one-way — once committed to a public repo, a leaked value cannot be recalled; the scrub must be right before the first push.
- **D-10:** Phase 1 ships only: `testdata/errors/*`, covering 400 `invalid_parameters` with `source.key` as a string and as an object, 401, 403 `developer_limits_exceeded`, 404, 409, 422 `Bad Idempotency Key`, 429 with `Retry-After`, and a 5xx; plus one exchange-rate capture for FX-01. Service fixtures arrive with their service jobs.
- **D-11:** An offline Go test (runs in `go test ./...`) walks `testdata/` and fails on leak patterns: emails, unscrubbed Bridge-shaped ids, long digit runs that look like account numbers, `sk-` keys, and so on. Fixtures that legitimately need an exception are allowlisted explicitly. The rule is documented in `AGENTS.md` fixture rules.

### Spec drift tooling (SPEC-03)
- **D-12:** A Go command at `go run ./internal/cmd/specdrift`, stdlib only, with offline tests that compare two fixture specs. No shell script.
- **D-13:** Manual only. Maintainers run it, for example before a release. No scheduled or PR CI job, so the Phase 7 CI work should not add one.
- **D-14:** It exits 1 only when paths or schemas in scope change. A SHA-256 change with no in-scope diff prints a notice and exits 0.
- **D-15:** Scope comes from parsing the operations table in `docs/SCHEMA-MAP.md` (one source of truth). Schemas are followed transitively through `$ref` from those operations. So SPEC-01's table format must be machine-parseable and stable, and should be documented in the file's header.

### Carried forward (already decided upstream, do not re-open)
- Sub-package layout per docs group; `shared`, `internal/{transport,request,pagination,fakeserver,sandboxtest,testkit,dotenv}`; `webhook` vs `webhooks` (ARCHITECTURE.md).
- One `Send` choke point plus a route-policy table; verbs `Get/Post/PostKeyless/Put/Delete`; no base URL anywhere, so tests inject `*http.Client` through a host-asserting rewriting RoundTripper.
- Service method signatures `(ctx, path IDs…, params, key)`, in Blinx order.
- `Amount` as a JSON string that keeps scale; `Timestamp` accepts RFC 3339 and ms; no `omitzero` on `Amount`; `Page[T]{Count, Data}` with no `HasMore`.
- Asymmetric key guard (`sk-test` only). No retries. No redirects. `Content-Type: application/json` on every request, bodiless POSTs included (Blinx sandbox-proven).
- The FND-01 job creates `CHANGELOG.md` with an `[Unreleased]` section.

### Claude's Discretion
- `IdempotencyKey` API surface (plain string type with `Valid()`, as in ARCHITECTURE.md, unless planning finds a reason otherwise).
- `ExchangeRates.Get` signature (typed `shared.Currency` vs strings).
- User-Agent version source (a `const Version` in the root package, bumped at release, is the obvious default).
- `Nullable[T]` encoding details, the exact redaction-tool location (for example `internal/cmd/scrubfixtures`) and which requirement job hosts the CI leak scan (FND-11 is the natural home).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` §Phase 1 — goal, success criteria, factory queue order and roadmap-added waits (FND-04 → FND-03, FX-01 waits on FND-06/FND-16)
- `.planning/REQUIREMENTS.md` — SPEC-01..03, FND-01..16, FX-01 and the Definition of Done (FND-04's `Source` field is superseded by D-04)
- `.planning/PROJECT.md` — constraints, Blinx sandbox-verified behaviours, Key Decisions

### Design research
- `.planning/research/ARCHITECTURE.md` — project structure, Patterns 1–8 (policy table, guard, error/transport, services, pagination, redaction, `Do`), anti-patterns, build order
- `.planning/research/STACK.md` — Go 1.26 floor, version-gated stdlib features, `.golangci.yml`, `Amount`/`Timestamp` patterns
- `.planning/research/PITFALLS.md` — spec-vs-sandbox disagreements (seed list for CONTRACT-DECISIONS.md), timestamp/date formats, 2-decimal limit, error `source.key` forms
- `.planning/research/FEATURES.md` — endpoint inventory feeding SCHEMA-MAP.md
- `.planning/research/SUMMARY.md` — consolidated conflicts and gaps
- `.planning/research/bridge-openapi.json` — vendored spec (SHA-256 `a5a7e14b...6b50`, fetched 2026-12-01). SPEC-01 moves or copies it to `spec/bridge-openapi.json`

### Reference implementations (outside this repo)
- `/Users/massi/Projects/ambulando/yellowcard-sdk/` — sibling SDK: `shared/{errors,amount,timestamp,recovery}.go`, `internal/{transport,request,fakeserver,sandboxtest,testkit,dotenv}`, `redact.go`, `AGENTS.md`, `docs/CONTRACT-DECISIONS.md`
- `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/remote-client/client.ts` — transport, host/key guard, keyless POST allowlist
- `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/remote-client/index.ts` — endpoint facade (Blinx column of SCHEMA-MAP.md)
- `/Users/massi/Projects/blinx/service/test/fixtures/bridge/` — about 260 sandbox captures. Port only what each job needs, and only re-scrubbed (D-09)

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- The repository is greenfield (only `.planning/`, `.claude/`, `.gitignore`). Nothing to reuse in-repo.
- Sibling `yellowcard-sdk` ships working versions of `internal/dotenv`, `internal/fakeserver`, `internal/sandboxtest`, `internal/testkit`, `shared/errors.go` and `redact.go`. Port and adapt them rather than designing from scratch. It has **no** raw-JSON accessor, so D-01 is new design.

### Established Patterns
- Sibling `APIError.Error()` format `yellowcard: METHOD PATH: HTTP n CODE: message`. Bridge drops the message and adds the request id (D-06).
- Sibling predicates use a `hasStatus` helper over `errors.As`. Bridge uses `errors.AsType` (Go 1.26).

### Integration Points
- `bridge.go` root `Client` with 12 service fields is the only shared hotspot. FND-14 pre-wires it so later jobs never touch it.

</code_context>

<specifics>
## Specific Ideas

- Field-level validation feedback (`FieldReasons`) should let a caller show "amount: is only allowed 2 digits max of precision" without parsing `RawBody`, while keeping that text out of logs by default.

</specifics>

<deferred>
## Deferred Ideas

None. The discussion stayed within phase scope. (A scheduled drift-check CI job was considered and explicitly declined, D-13.)

</deferred>

---

*Phase: 01-foundations*
*Context gathered: 2026-12-01*
