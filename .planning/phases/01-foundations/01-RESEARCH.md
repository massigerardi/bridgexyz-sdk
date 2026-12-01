# Phase 1: Foundations - Research

**Researched:** 2026-12-01
**Domain:** Go 1.26 REST client SDK foundations: transport choke point, shared value types, typed errors, redaction, test harnesses, spec contract tooling
**Confidence:** HIGH. The project research (STACK, ARCHITECTURE, PITFALLS) already settles the ecosystem, and is not re-researched here. This file reconciles it with CONTEXT.md and REQUIREMENTS.md, resolves the open points specific to Phase 1, and defines the validation architecture. The new findings below were checked by running code on go1.26.11.

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Raw JSON access (FND-16)
- **D-01:** Response types embed `shared.Raw`, which promotes `RawJSON() []byte`. The bytes live in an unexported field, and `shared.Raw` has its own `String`/`GoString`/`Format`/`LogValue`, so they never print. Caller usage: `t.RawJSON()`. — **Reversibility:** costly — every response type in phases 3–6 embeds it; changing the mechanism touches all of them.
- **D-02:** Only top-level response types carry raw JSON: the resource a method returns, and each item in `Page[T].Data`. Nested structs (`Address`, a transfer's `source`, …) do not, because the parent's bytes already contain them.
- **D-03:** `Page[T]` does not keep envelope bytes. Items only.
- **Implementation trap for the planner:** if `shared.Raw` has an `UnmarshalJSON` method, embedding promotes it and hijacks decoding of the whole parent struct, so no fields get decoded. Raw bytes must be attached another way, for example by the transport after `json.Unmarshal` through an internal setter interface, with page items decoded from per-item `json.RawMessage`. The mechanism is the planner's choice, but it must keep `RawJSON()` as the public surface and must be tested on a type with fields.

#### APIError shape (FND-04)
- **D-04:** `*shared.APIError` fields: `StatusCode`, `Code`, `Message`, `Location` (`source.location`), `Fields []string` (sorted field names from `source.key`, whether it arrives as a comma-separated string or as an object), `FieldReasons map[string]string` (filled only from the object form `{"<field>":"<reason>"}`), `RequestID` (`x-request-id`), `RetryAfter time.Duration`, `Method`, `Path`, `RawBody []byte`. This **replaces** the single `Source` field named in FND-04's text. — **Reversibility:** costly — public error type that callers will match on, though breaking changes are allowed before v1.
- **D-05:** `Message`, `FieldReasons` and `RawBody` never appear in `Error()` or any formatter output, because Bridge can echo submitted data in them. `APIError` must also not leak them through `%#v`, so it implements `GoString`.
- **D-06:** `Error()` format, sibling style without the message: `bridge: POST /transfers: HTTP 400 invalid_parameters (request req_abc)`. When `Fields` is non-empty, append ` fields=amount,currency` (names only, never values or reasons).
- **D-07:** Predicates: FND-04's list (`IsNotFound`, `IsUnauthorized`, `IsConflict`, `IsRateLimited`, `IsValidation`, `IsIdempotencyConflict`) **plus** `IsForbidden`, `IsDeveloperLimitsExceeded` (403 + code `developer_limits_exceeded`; godoc says to check it before `IsForbidden`) and `IsServerError` (any 5xx). All of them work on wrapped errors via `errors.AsType`.
- **D-08:** Exported sentinel errors usable with `errors.Is` for local refusals: at least `ErrSandboxOnly`, `ErrIdempotencyKeyRequired`, `ErrIdempotencyKeyNotAllowed`, `ErrKeyHostMismatch`, `ErrAPIKeyRequired`, `ErrResponseTooLarge`. They coexist with `*ValidationError`, which carries a field. No sentinel message echoes the key or its prefix.

#### Fixture seeding (FND-11, Definition of Done item 2)
- **D-09:** `testdata/sandbox/` is seeded by porting Blinx's sandbox captures (`/Users/massi/Projects/blinx/service/test/fixtures/bridge/`), **only the ones each requirement needs**, copied in that requirement's own job. Every ported fixture is re-scrubbed by an allowlist redaction tool committed in this repo, so the scrub can be reproduced: ids become placeholders like `bridge_cus_X1`, and names, emails, addresses, account and routing numbers, wallet addresses, request ids and keys are replaced. — **Reversibility:** one-way — once committed to a public repo, a leaked value cannot be recalled; the scrub must be right before the first push.
- **D-10:** Phase 1 ships only: `testdata/errors/*`, covering 400 `invalid_parameters` with `source.key` as a string and as an object, 401, 403 `developer_limits_exceeded`, 404, 409, 422 `Bad Idempotency Key`, 429 with `Retry-After`, and a 5xx; plus one exchange-rate capture for FX-01. Service fixtures arrive with their service jobs.
- **D-11:** An offline Go test (runs in `go test ./...`) walks `testdata/` and fails on leak patterns: emails, unscrubbed Bridge-shaped ids, long digit runs that look like account numbers, `sk-` keys, and so on. Fixtures that legitimately need an exception are allowlisted explicitly. The rule is documented in `AGENTS.md` fixture rules.

#### Spec drift tooling (SPEC-03)
- **D-12:** A Go command at `go run ./internal/cmd/specdrift`, stdlib only, with offline tests that compare two fixture specs. No shell script.
- **D-13:** Manual only. Maintainers run it, for example before a release. No scheduled or PR CI job, so the Phase 7 CI work should not add one.
- **D-14:** It exits 1 only when paths or schemas in scope change. A SHA-256 change with no in-scope diff prints a notice and exits 0.
- **D-15:** Scope comes from parsing the operations table in `docs/SCHEMA-MAP.md` (one source of truth). Schemas are followed transitively through `$ref` from those operations. So SPEC-01's table format must be machine-parseable and stable, and should be documented in the file's header.

#### Carried forward (already decided upstream, do not re-open)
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

### Deferred Ideas (OUT OF SCOPE)
None. The discussion stayed within phase scope. (A scheduled drift-check CI job was considered and explicitly declined, D-13.)
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description (short) | Research Support |
|----|---------------------|------------------|
| SPEC-01 | Vendored spec at `spec/bridge-openapi.json` pinned by date+SHA in `spec/README.md`; `docs/SCHEMA-MAP.md` maps every in-scope op | §SCHEMA-MAP format (machine-parseable, D-15); spec SHA verified; `internal/schemamap` parser shared with SPEC-03 |
| SPEC-02 | `docs/CONTRACT-DECISIONS.md` seeded with the 10 known disagreements + "sandbox-verified" column | §CONTRACT-DECISIONS seed list (10 required + 6 found in this research) |
| SPEC-03 | Drift tool compares current `latest.json` with vendored copy, reports in-scope path/schema diffs, non-zero on drift | §Spec drift tool design; exit codes per D-14; offline fixture-spec tests |
| FND-01 | Module `github.com/massigerardi/bridge-sdk`, `go 1.26`, decimal v1.6.0 only dep; 1.26+1.27 green; `.golangci.yml` bans | Stack (condensed); **tidy trap** (Pitfall 1); local toolchains go1.26.11 + go1.27.4 cached |
| FND-02 | Tracked `AGENTS.md`: layout, naming grammar, import direction, fixture and sandbox rules | Sibling AGENTS.md as template; import-direction test (§Validation) |
| FND-03 | `bridge.New`, `WithSandbox`, `WithHTTPClient` (copied), guard, default timeout, `Api-Key`+UA, no redirects, 10 MiB cap | Blinx guard verified verbatim; redirect + cap patterns from sibling; `Version` placement |
| FND-04 | `*shared.APIError` (D-04 shape), envelope decoding, `Error()` format, `ValidationError`, `UnreadableResponseError`, predicates | §Error envelope shapes (9 shapes, with provenance); `Code` fallback to `error`; Retry-After parsing |
| FND-05 | `Amount` (string, keeps scale, global-immune), `Timestamp` (RFC 3339 + ms), `Date`, `Nullable[T]`, `*Amount` optionals | Amount and Nullable designs re-verified on go1.26.11 |
| FND-06 | Cross-service open enums + `Address` pre-seeded in `shared`; `IsKnown()` | §Enum seed list computed from the vendored spec |
| FND-07 | One path validator (blank/`.`/`..` refused, rest escaped), no `url.JoinPath`, `url.Values` queries | `request.PathSegment`; `checkPath` for `Do` checks unescaped dot-segments |
| FND-08 | One transport function; POST key required; anchored keyless allowlist; bodiless keyed POSTs; no key on GET/PUT/DELETE; no retry | §Policy check order; `PostBodiless` verb; typed-nil body trap |
| FND-09 | `simulate_*` refused on live before network, via services and `Do` | Segment-prefix rule on unescaped, lower-cased segments |
| FND-10 | No secret in `%v`/`%+v`/`%#v`/slog/`*url.Error` | **New: bad-verb leak** (`%s`/`%q` print a pointee); secrets need their own pointer; `RedactionOutputs` must cover more verbs and byte encodings |
| FND-11 | `internal/fakeserver`: literal fixtures, host-asserting RoundTripper, independent header-rule table | Per-route expectations instead of a growing table (keeps service jobs out of shared files) |
| FND-12 | `internal/dotenv`, env gating, key and email helpers, `.env.test.example` | Port the sibling with Bridge env names; `.env.test` already gitignored |
| FND-13 | `Page[T]`, cursor params, `pagination.All` | `Page[T].UnmarshalJSON` per-item raw (verified); stop rules; stalled cursor |
| FND-14 | Root `Client` pre-wired with 12 stub services | Sibling `wiring_test.go` pattern |
| FND-15 | `Client.Do(ctx, method, path, body, idempotencyKey, out)` through the same transport | **Signature conflict with ARCHITECTURE Pattern 8** (Open Question 1) |
| FND-16 | Raw JSON accessor, never printed | **D-01 refined:** no formatter methods on `shared.Raw`; double indirection (verified) |
| FX-01 | `GET /exchange_rates?from=&to=` with `Amount`/`Timestamp`; sandbox gate | Spec op and Blinx sandbox capture verified; root-package sandbox gate test |
</phase_requirements>

## Project Constraints (from CLAUDE.md)

From `./.claude/CLAUDE.md` (project) and `~/.claude/CLAUDE.md` (user). Treat these like locked decisions.

- **Go 1.26 floor.** `go 1.26` in `go.mod`, no `toolchain` line, CI on 1.26.x and 1.27.x. Never use 1.27-only symbols: stdlib `uuid`, `httptest.NewTestServer`, `synctest.Sleep`, `encoding/json/v2`. Only `go vet` catches them on a 1.27 toolchain.
- **One runtime dependency:** `github.com/shopspring/decimal` v1.6.0. No testify, go-cmp, godotenv or gomock. Install tools as binaries, never as `go.mod` tool deps.
- **Sandbox tests:** gated by environment variables, never by build tags: `BRIDGE_SANDBOX=1` for reads, plus `BRIDGE_SANDBOX_WRITE=1` for writes. `go test ./...` stays offline. Sandbox runs use `-count=1`. `.env.test` is never committed.
- **Security:** secrets are never logged or echoed. Credential- and PII-bearing types don't leak through `%v`. Path segments are validated and escaped. Response bodies are size-limited. Simulate endpoints refuse a live client. No public base-URL option. No `http.DefaultClient`.
- **Git:** never push unless asked, and never add `Co-Authored-By` or AI-attribution trailers. Factory jobs branch from `main`. Planning stays in `.planning/` on `main`.
- **Code style (user):** minimum code, no speculative abstractions, surgical edits. One thing per function. Descriptive names with no abbreviations. No commented-out code. Handle every error explicitly. Files under 300 lines. Imports grouped as stdlib / external / internal.
- **Workflow:** file edits go through a GSD command (`/gsd-execute-phase` for this phase).
- **Money:** `shared.Amount` only. Never set `decimal.MarshalJSONWithoutQuotes` or any other decimal global. Never use `float64` for money.

## Summary

Phase 1 is fully specified by the project research, CONTEXT.md and the sibling `yellowcard-sdk`. That sibling already ships working `internal/{dotenv,fakeserver,sandboxtest,testkit,transport,request}`, `shared/{errors,recovery,amount,timestamp}` and a root `wiring_test.go`. They can be ported with the Bridge deltas listed here: string-encoded `Amount`, RFC 3339 `Timestamp`, `Api-Key` header instead of HMAC signing, no base URL at all, a policy table in `Send`, and `Content-Type` on every request. [VERIFIED: read of sibling files listed under Sources]

This research turned up five things the earlier docs did not cover. They change how the code is built.

1. **D-01 as worded would hijack printing.** It says `shared.Raw` has its own `String`/`GoString`/`Format`/`LogValue`. Those methods would be **promoted** to every parent that embeds `Raw`. A plain `fmt.Printf("%v", rate)` would then print only Raw's redaction text. This is the same trap class as the `UnmarshalJSON` one that CONTEXT names. Verified: a parent embedding a type with `String()` printed `[raw redacted]` instead of its own fields.
2. **One unexported pointer is not enough for redaction.** fmt's bad-verb path (`%s`, `%q` on a struct) prints a pointer's *pointee*. Raw bytes behind one pointer therefore leak as decimal byte values, and a key stored directly in `transport.Client` leaks through `%s` on any service struct. Two levels of indirection print only addresses. The sibling's `credentials *credentials` layout is safe. Verified on go1.26.11.
3. **FND-01 sequencing trap.** `go mod tidy -diff` fails while `go.mod` requires decimal and no package imports it yet. The first importer is FND-05. Verified.
4. **There are more error shapes than three.** The spec's own examples use top-level `location`/`name` and an `errors[]` array. The sandbox uses `{error,message}` with no `code`. D-10's "400 with `source.key` as a string" and "403 `developer_limits_exceeded`" have **no** sandbox capture and **no** spec example, so their fixtures must be labelled schema- or docs-derived.
5. **The `Client.Do` signature conflicts.** FND-15 specifies `Do(ctx, method, path, body, idempotencyKey, out)`, which has no query parameter. ARCHITECTURE specifies `Do(ctx, RawRequest, out)`. This needs a decision (Open Question 1).

**Primary recommendation:** Port the sibling packages, applying the Bridge deltas and the five corrections above. Build each requirement's tests from literal JSON. Prove the phase with `go test ./...` on both cached toolchains plus one `BRIDGE_SANDBOX=1` run of the root-package `ExchangeRates.Get` gate. That run needs a human to create `.env.test`, which does not exist in this repo yet.

## Architectural Responsibility Map

An SDK has no browser or server tiers. The tiers below are this library's layers (ARCHITECTURE.md import direction `root → services → internal → shared`).

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Host selection, key/host guard | `internal/transport` (`New(apiKey, sandbox bool, hc)`) | root `bridge.New` (maps options only) | The guard must also cover `sandboxtest` and `Do`. A bool, never a URL |
| Idempotency, keyless, simulate and path policy | `internal/transport.Send` (choke point) | verb signatures (type-level) | `Client.Do` must inherit every rule |
| Path segment validation and escaping | `internal/request.PathSegment` | `transport.checkPath` (re-check for `Do`) | Services escape. The transport never re-escapes but always re-checks |
| Error decoding (`APIError`) | `internal/transport/apierror.go` | `shared/errors.go` (type and predicates) | Status comes from HTTP, never the body. `shared` stays a leaf |
| Value types, enums, `Page[T]`, `Raw` | `shared` | — | Leaf package that every package imports |
| Pagination | `internal/pagination.All` | service `All…` wrappers | Generic. Never sees paths |
| Redaction | Each type's own `String`/`GoString`/`Format`/`LogValue` | `internal/testkit.RedactionOutputs` (test) | Value receivers, tested per formatter |
| Exchange-rate endpoint | `exchangerates` service package | root wiring | The only real service in Phase 1 |
| Offline HTTP | `internal/fakeserver` | `internal/testkit` | Independent of SDK rules and types |
| Sandbox gating | `internal/sandboxtest` + `internal/dotenv` | root `sandbox_gate_test.go` | Env gate. Never a build tag |
| Spec contract | `spec/`, `docs/`, `internal/schemamap`, `internal/cmd/specdrift` | — | SCHEMA-MAP is the one source of scope |
| Fixture hygiene | `internal/cmd/scrubfixtures` + leak-scan test | `AGENTS.md` fixture rules | Allowlist redaction, fail-closed scan |

## Standard Stack

Already settled by STACK.md. Condensed here and not re-researched.

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go toolchain | `go 1.26` directive. Local: go1.27.3 (system), go1.26.11 and go1.27.4 cached as toolchains | Language floor | Project decision. `iter`, `errors.AsType`, `new(expr)`, `T.Context()`, `crypto/rand.Text` are all ≤1.26 [VERIFIED: `go version`, module cache listing] |
| `github.com/shopspring/decimal` | v1.6.0 (tag 2026-10-18, origin `github.com/shopspring/decimal@447b833d`) | Backing for `shared.Amount` | Only runtime dep [VERIFIED: `~/go/pkg/mod/cache/download/github.com/shopspring/decimal/@v/v1.6.0.info`] |
| `encoding/json` (v1 API) | stdlib | Wire codec | Ignores unknown fields. Never `DisallowUnknownFields` in library code |
| `net/http`, `net/url`, `regexp`, `iter`, `log/slog`, `crypto/rand` | stdlib | Transport, paths, policy regex, iterators, redaction, test keys | — |

### Development tools
| Tool | Version | Purpose | Status |
|------|---------|---------|--------|
| golangci-lint | v2.15.x | Lint and format (`.golangci.yml` in STACK.md) | **Not installed locally** (see Environment) |
| GitHub Actions | checkout v7, setup-go v7, golangci-lint-action v9 | CI matrix 1.26.x / 1.27.x | Created in Phase 1 (FND-01). Phase 7 extends it |
| govulncheck | `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0` | CVE scan | Phase 7 (optional in FND-01 CI) |

**`go.sum` lines** (copy verbatim, identical in the sibling) [VERIFIED: `/Users/massi/Projects/ambulando/yellowcard-sdk/go.sum`]:
```
github.com/shopspring/decimal v1.6.0 h1:DcTwjCj4tJPLuGZYsR9W0hyX9pQwMIkdo26Ig1T9xX4=
github.com/shopspring/decimal v1.6.0/go.mod h1:gawqmDU56v4yIKSwfBSFip1HdCCXN8/+DMd9qYNcwME=
```

**Installation** (done by the FND-05 job, the first one whose code imports decimal; see Pitfall 1):
```bash
go mod init github.com/massigerardi/bridge-sdk && go mod edit -go=1.26
go get github.com/shopspring/decimal@v1.6.0 && go mod tidy
```

## Package Legitimacy Audit

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| github.com/shopspring/decimal v1.6.0 | Go module proxy | ~10 yrs (v1.6.0 tagged 2026-10-18) | n/a (Go ecosystem) | github.com/shopspring/decimal | OK (manual) | Approved. Already a locked project decision, and the same `go.sum` hash is in the sibling |

The `package-legitimacy` seam supports only `npm|pypi|crates`. It returned `Usage: ... --ecosystem <npm|pypi|crates>` for `go`, so it could not be run. Verification came from the local module cache `.info` (VCS origin and tag hash) and the sibling's `go.sum` checksum. The Go checksum database verifies the module again on `go get`.
**Packages removed due to [SLOP]:** none. **Packages flagged [SUS]:** none. No other packages enter `go.mod`.

## Architecture Patterns

### System Architecture Diagram

```
caller code
  │  bridge.New(key, WithSandbox(), WithHTTPClient(hc))
  │      └─► transport.New(key, sandbox=true, copy(hc){CheckRedirect=refuse})
  │            ├─ blank key ───────────────────────────► ErrAPIKeyRequired
  │            └─ sandbox != HasPrefix(key,"sk-test") ─► ErrKeyHostMismatch
  │
  ├─ c.ExchangeRates.Get(ctx, "usd", "mxn")        c.Do(ctx, method, path, body, key, out)
  │     validate from/to ─► *ValidationError             split path?query, checkPath
  │     url.Values{from,to}                               │
  │            └──────────────┬───────────────────────────┘
  ▼                           ▼
transport.Send(ctx, Request{Method, Path(escaped), Query, Body, IdempotencyKey}, out)
  1 checkPath  ── "", "//", "?", "#", "\", unescaped "."/".." ─► *ValidationError
  2 method allowlist GET/POST/PUT/DELETE; body only on POST/PUT
  3 live && any segment "simulate_*" ───────────────────────► ErrSandboxOnly
  4 POST: keyless regex? key→ErrIdempotencyKeyNotAllowed, body→refuse
          else !key.Valid() ─────────────────────────────────► ErrIdempotencyKeyRequired
    GET/PUT/DELETE with key ─────────────────────────────────► ErrIdempotencyKeyNotAllowed
  5 marshal body once (nil → http.NoBody)
  6 headers: Api-Key, Accept, Content-Type: application/json (always), User-Agent,
             Idempotency-Key (POST only, non-keyless)
  7 hc.Do ── transport error ─► wrap; *url.Error.URL stripped of query
  ▼
LimitReader(10 MiB + 1) ── >10 MiB ─► ErrResponseTooLarge
  ├─ 2xx: json.Unmarshal(out) ─fail─► *UnreadableResponseError (may have landed)
  │        shared.AttachRawJSON(out, body)   (no-op unless out embeds shared.Raw)
  └─ ≥300: newAPIError(method, path, status, header, body) ─► *shared.APIError
           (2xx/5xx with unreadable body ─► *UnreadableResponseError)

Tests: fakeserver.HTTPClient(t, routes) ─► RoundTripper asserts host api.sandbox.bridge.xyz
       + /v0/ prefix ─► clone, rewrite to httptest server ─► independent rule check ─► fixture bytes
```

### Package layout and job ownership (Phase 1)

Each factory job should touch only its own files. This table is the file-ownership map. It prevents merge conflicts on the sequential spine.

| Job | Creates / owns |
|-----|----------------|
| FND-01 | `go.mod` (go directive only, see Pitfall 1), `.golangci.yml`, `.github/workflows/ci.yml`, `CHANGELOG.md`, `doc.go` (root package comment), `.env.test.example` (optional here, else FND-12) |
| FND-02 | `AGENTS.md`, `internal/testkit/root.go` (module-root `Path`), `imports_test.go` (import-direction test, see Validation) |
| SPEC-01 | `spec/bridge-openapi.json` (copied byte-identical), `spec/README.md`, `docs/SCHEMA-MAP.md`, `internal/schemamap/` (parser and tests) |
| SPEC-02 | `docs/CONTRACT-DECISIONS.md` |
| SPEC-03 | `internal/cmd/specdrift/` (+ package-local `testdata/` mini specs) |
| FND-04 | `shared/errors.go`, `shared/recovery.go`, `internal/transport/apierror.go` (pure decoder) and tests on inline literal JSON |
| FND-05 | `shared/{amount,timestamp,date,nullable,idempotency}.go`, the decimal `require` + `go.sum` |
| FND-07 | `internal/request/{request,query}.go` |
| FND-06 | `shared/{enums,address}.go` |
| FND-03 | `internal/transport/{client,redact}.go` (New, guard, headers, cap, redirects), root `bridge.go` (New only), `options.go`, `redact.go`, `version` const |
| FND-08 | `internal/transport/{policy,send,verbs}.go` |
| FND-09 | simulate rule in `internal/transport/policy.go` + tests |
| FND-10 | redaction methods + `internal/testkit/redact.go` + per-type formatter tests |
| FND-11 | `internal/fakeserver/`, `internal/cmd/scrubfixtures/`, leak-scan test, `testdata/errors/*.json`, `testdata/README.md` (provenance) |
| FND-12 | `internal/dotenv/`, `internal/sandboxtest/`, `.env.test.example` |
| FND-13 | `shared/page.go`, `shared/cursor.go` (cursor params), `internal/pagination/` |
| FND-14 | 12 stub packages (`<pkg>/<pkg>.go`: package doc, `Service`, `NewService`), `Client` fields, `wiring_test.go` |
| FND-15 | `Client.Do` in root (`do.go`), `client_do_test.go` |
| FND-16 | `shared/raw.go`, `AttachRawJSON` call in `Send`, tests |
| FX-01 | `exchangerates/{exchangerates,rate}.go` (filling the FND-14 stub), `testdata/sandbox/exchangerates/*.json`, `testdata/spec/exchangerates/*.json`, `sandbox_gate_test.go` |

Note: FND-03 and FND-08 come **before** FND-11, so their tests can't use `fakeserver`. Give them a small in-file `roundTripFunc` test double (the stdlib pattern), as the sibling's transport tests do.

### Pattern 1: Raw JSON (FND-16): D-01 refined so nothing is promoted

**What:** `shared.Raw` has **no** `String`, `GoString`, `Format`, `LogValue`, `UnmarshalJSON` or `MarshalJSON`. Any of them would be promoted onto every parent. It keeps the bytes behind **two** pointers, so no fmt verb can reach them. Attachment goes through an unexported setter, reached by an exported helper in `shared`.

D-01's *intent* ("so they never print", "keep `RawJSON()` as the public surface") is met in full. Its literal wording ("`shared.Raw` has its own `String`/`GoString`/`Format`/`LogValue`") is not, because those methods would break printing of every response type. **Record this refinement in the FND-16 job spec.**

```go
// shared/raw.go. Verified on go1.26.11 (scratch probe, see Sources)
type rawHolder struct{ data *[]byte } // second pointer: bad verbs print an address

// Raw is embedded in top-level response types. It carries the response bytes
// for fields the SDK does not model. It defines no formatting or JSON methods,
// because embedding would promote them onto the parent type.
type Raw struct{ raw *rawHolder }

// RawJSON returns a copy of the JSON bytes this value was decoded from, or nil.
func (r Raw) RawJSON() []byte {
	if r.raw == nil || r.raw.data == nil {
		return nil
	}
	return bytes.Clone(*r.raw.data)
}

func (r *Raw) setRawJSON(data []byte) { cloned := bytes.Clone(data); r.raw = &rawHolder{data: &cloned} }

type rawSetter interface{ setRawJSON([]byte) }

// AttachRawJSON stores data on target when target embeds Raw. It reports whether it did.
func AttachRawJSON(target any, data []byte) bool {
	setter, ok := target.(rawSetter)
	if ok {
		setter.setRawJSON(data)
	}
	return ok
}
```
`Page[T].UnmarshalJSON` (FND-13) decodes `data` as `[]json.RawMessage`, unmarshals each item into `T` and calls `AttachRawJSON(&item, itemBytes)` (D-02/D-03). `Send` calls `AttachRawJSON(out, body)` after a successful decode. For `*Page[T]` that is a no-op.

Probe output (go1.26.11), with `Rate{shared.Raw; Midmarket}` decoded from a body containing `"secret":"SENTINEL"`:
- Fields still decode (`midmarket="20.00025"`), so there is no hijack. A type with `UnmarshalJSON`, embedded the same way, left `Midmarket=""`.
- One pointer: `%s` printed `{{%!s(*shared.rawBytes=&{[123 34 109 ...]})} ...}`, which leaks the bytes as decimals. Two pointers: `{{%!s(*shared.rawHolder=&{0x2a626b56a0f0})} }`, with no leak in `%v %+v %#v %s %q %x %d`, slog text or slog JSON.
- Promotion: a parent embedding a type with `String()` printed `[raw redacted]` and lost its own fields.

### Pattern 2: Redaction (FND-10): every secret behind its own pointer

**Rule (verified):** A secret string or byte slice must never be a direct field of a struct that is reachable through a pointer field of a printable struct. fmt's bad-verb path prints the pointee at depth 0. Concretely:
- `transport.Client{credentials *credentials; sandbox bool; http *http.Client}`, with `credentials{apiKey string}`. That is the sibling layout. Verified safe: a `ServiceGood{client *TransportGood}` printed only addresses under every verb. `ServiceBad`, whose transport held `apiKey string` directly, printed `{%!s(*shared.TransportBad=&{sk-test-SENTINEL false})}` under `%s` and `%q`, **even though the transport had a redacting `String()`**.
- `bridge.Client` and `transport.Client` implement `String`/`GoString` (and `LogValue`) on value receivers.
- `shared.IdempotencyKey` is a named `string`. Give it `Format(fmt.State, rune)` (which covers every verb) and `LogValue`, both printing `[REDACTED]`. It is used as an exported field (`Do`'s request), so fmt *can* call its methods. Callers who need the value use `string(key)`.
- `APIError` implements `GoString` and `LogValue`. Neither includes `Message`, `FieldReasons` or `RawBody` (D-05).
- `*url.Error` from `hc.Do` includes the full URL, query included (for example `?email=`). Copy it, set `URL` to base+path without the query, and wrap the copy. That keeps `errors.Is(err, context.DeadlineExceeded)` working.

`internal/testkit.RedactionOutputs` must cover `%v %+v %#v %s %q %x %d`, slog text and slog JSON. The leak check must search the sentinel as text, **as lowercase hex** and **as space-separated decimal bytes**. The sibling's version checks text only and has no `%q %x %d`.

### Pattern 3: Error envelope decoding (FND-04)

These shapes have been observed. The decoder must accept all of them, and fall back to empty fields on non-JSON.

| # | Body shape | Example | Provenance |
|---|-----------|---------|------------|
| 1 | `{code,message,source{location,key:{field:reason}}}` | 400 `invalid_parameters`, key `{"destination.amount":"is only allowed 2 digits max of precision"}` | Sandbox capture `q06-mxn-100-505.json` [VERIFIED] |
| 2 | `{code,message,source{location,key:"a,b"}}` | none observed | Spec `components.schemas.Error.source.key: {"type":"string","description":"Comma separated names of the properties or parameters causing the error"}` [VERIFIED: spec read]. **Schema-derived only** |
| 3 | `{code,message}` | 404 `not_found` "External account not found with id bridge_ea_X7"; 401 `not_allowed`; 400 `invalid_parameters` (cursor mix); 422 `unprocessable_entity` | Sandbox captures `q10-dry-run-invalid-account.json`, `s00-unauthorized.json`, `p59-transfers-list-page-2.json`, `p60-va-simulate-eur.json` [VERIFIED] |
| 4 | `{error,message}` (no `code`) | 422 `"error": "Bad Idempotency Key"`; 422 `"error": "Missing Idempotency Key"` | Sandbox `q05-c-changed-body.json`, `q10-dry-run-no-key.json` [VERIFIED] |
| 5 | `{message}` only | 422 "Cannot set Idempotency-Key on this request, either because the POST method does not support it ..." (`/verify`) | Blinx UAT, not a capture (PROBES.md:20) [CITED] |
| 6 | `{code,location,name,message}` (top-level) | `{"code":"invalid","location":"header","name":"Api-Key","message":"Invalid Api-Key header"}` | Spec `components.responses.AuthenticationError` example [VERIFIED: spec read] |
| 7 | `{code,message,name}` | `{"code":"bad_customer_request","message":"fields missing from customer body.","name":"first_name,ssn"}` | Spec `BadRequestError` example [VERIFIED] |
| 8 | `{errors:[{code,message}]}` | `{"errors":[{"code":"unexpected","message":"An expected error occurred, you may try again later"}]}` | Spec `UnexpectedError` example [VERIFIED] |
| 9 | `{}` or non-JSON (HTML 502) | 500 `{}` | Blinx doc-derived seed `seed-500-server-error.json` [VERIFIED file; source "docs"] |

**Decoding rules (recommended):**
- `Code` = `code`, else `error`, else `errors[0].code`.
- `Message` = `message`, else `errors[0].message`.
- `Location` = `source.location`, else top-level `location`.
- `Fields` = sorted names from `source.key` (string: split on `,` and trim; object: keys), else from top-level `name` (comma-split).
- `FieldReasons` comes only from the object form.
- `RequestID` = header `X-Request-Id`. It is on every sandbox capture.
- `RetryAfter` = delta-seconds or HTTP-date (`http.ParseTime`), with negatives clamped to 0. Use an unexported `parseRetryAfter(value string, now time.Time)` so it can be tested.
- `StatusCode` comes only from the HTTP response (sibling CD-16).

The `Code` fallback to `error` keeps D-04's field set unchanged, and gives `Error()` = `bridge: POST /transfers: HTTP 422 Bad Idempotency Key (request <id>)`. `IsIdempotencyConflict` is `StatusCode == 422 && Code == "Bad Idempotency Key"`. Record both choices in CONTRACT-DECISIONS.

**403 `developer_limits_exceeded` meaning:** Blinx's later vendor-answer review (B5, 2026-11-26) quotes Bridge's docs: "Developer-level transaction limits have been exceeded". That is a **transaction-volume limit, not throttling**. An earlier Blinx note had tied it to a "10 calls per second" rate limit. Godoc for `IsDeveloperLimitsExceeded` should say volume limit, not retryable, and checked before `IsForbidden`. `IsRateLimited` stays on 429. [CITED: `blinx/service/.planning/workstreams/bridge/BRIDGE-VENDOR-ANSWERS.md` B5]

### Pattern 4: Policy order in `Send` (FND-07/08/09/15)

Use the order in the diagram. Specifics:
- **Keyless regex**, ported verbatim from Blinx [VERIFIED: `blinx/.../remote-client/client.ts:59-61`]: `/^\/customers\/[A-Za-z0-9_-]+\/external_accounts\/[A-Za-z0-9_-]+\/verify$/`. Go: `regexp.MustCompile(`^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$`)`. Match it against the **escaped** path, so `a%2Fb` can never qualify.
- **Guard**, ported verbatim [VERIFIED: `client.ts:35-38, 97-102`]: `BRIDGE_SANDBOX_BASE_URL = 'https://api.sandbox.bridge.xyz/v0'`, `BRIDGE_LIVE_BASE_URL = 'https://api.bridge.xyz/v0'`, `BRIDGE_SANDBOX_KEY_PREFIX = 'sk-test'`. Blank means `apiKey.trim() === ''`. Mismatch means `options.sandbox !== apiKey.startsWith('sk-test')`.
- **Bodiless keyed POSTs:** add a verb `PostBodiless(ctx, path, key, out)` with no body parameter. It sends `http.NoBody`, which gives `Content-Length: 0`. This avoids the **typed-nil trap**: a `(*Params)(nil)` passed as `any` is `!= nil` and marshals to `null`.
- **Simulate rule:** unescape each segment, lower-case it, then check `strings.HasPrefix(segment, "simulate_")`. This fails closed.
- **`checkPath`** (for `Do` paths): must start with `/`; no empty segment; no `?`, `#`, `\`, whitespace or control characters; every segment must pass `url.PathUnescape`, and the unescaped value must not be `.` or `..` (this blocks `%2e%2e`).
- **`IdempotencyKey.Valid()`:** non-blank after `TrimSpace`, and no control characters (header injection). Don't enforce a length; Bridge documents none [ASSUMED].
- **No retry:** `Send` calls `hc.Do` exactly once. Put the `isReplayable` note (Go re-sends a POST carrying `Idempotency-Key` on a dead keep-alive connection) on `transport.Send` and the root package doc (FND-08).
- **3xx:** with redirects refused, a 3xx response becomes an `APIError` (sibling behaviour). FND-04 says "HTTP ≥ 400", so record "≥ 300" in CONTRACT-DECISIONS.

### Pattern 5: Fake server (FND-11): fixed rules plus per-route expectations

The fake server's **independent** rules, which it does not import from `transport`:
- the host is `api.sandbox.bridge.xyz`, the scheme is https, and the path starts with `/v0/`;
- `Api-Key` equals `fakeserver.APIKey` (`"sk-test-fake"`);
- `User-Agent` has the prefix `bridge-sdk-go/`;
- `Content-Type: application/json` and `Accept: application/json` are on **every** request. This is the opposite of the sibling, which flags Content-Type on an empty body. Don't copy that check;
- `Idempotency-Key` is present and non-blank on every POST, except the keyless verify pattern (its own copy of the regex), and absent on GET, PUT and DELETE;
- a keyless POST has an empty body.

**Bodiless expectations are declared per route** (`Route{Status, Fixture, Header http.Header, ExpectEmptyBody bool}`), not in a central table. A central table would make every later service job edit `internal/fakeserver`, which breaks ROADMAP's "a service job touches only `<service>/` ..." rule.

The RoundTripper clones the request (the RoundTripper contract forbids mutating it) and rewrites scheme and host to an `httptest.NewServer` URL. A wrong host calls `report` and returns an error with no network. Offer `fakeserver.NewHandler(report, routes)` so the fake server's own tests can assert that violations are reported (sibling pattern). Fixtures are body-only files under the module-root `testdata/`, served byte for byte. Status and headers (`X-Request-Id`, `Retry-After`) live on the `Route`.

### Pattern 6: SCHEMA-MAP format (SPEC-01, D-15) and the drift tool (SPEC-03)

`docs/SCHEMA-MAP.md` header documents the grammar. The operations table sits between fixed markers, so the parser never guesses:
```markdown
<!-- schemamap:operations:begin -->
| Row | Method | Path | Spec component | Go package | Go method | Blinx | Spec status |
|---|---|---|---|---|---|---|---|
| FX-1 | GET | `/exchange_rates` | inline (`from`,`to` enum) | `exchangerates` | `Get` | `exchangeRates.get` | documented |
| WA-8 | POST | `/customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit` | — | `wallets` | `SimulateDeposit` | `wallets.simulateDeposit` | undocumented |
<!-- schemamap:operations:end -->
```
- `Path` uses the spec's exact template text in backticks, so that `paths[<Path>][lower(Method)]` resolves.
- Allowed `Spec status` values: `documented`, `undocumented` (skipped by drift: absent from the spec by design), `pseudo` (dry run shares `POST /transfers`).
- `internal/schemamap.Parse(io.Reader) ([]Operation, error)` is shared by SPEC-01's tests and SPEC-03's tool. That keeps D-15's single source of truth.
- Rows: FEATURES.md §1 lists 81 P rows plus 6 GAP rows. Map exactly the operations named in v1 REQUIREMENTS.md.

**specdrift** (stdlib only):
- `run(args []string, stdout, stderr io.Writer, fetch func(ctx) ([]byte, error)) int`, so tests inject the "current" spec. Flags: `-vendored spec/bridge-openapi.json`, `-schema-map docs/SCHEMA-MAP.md`, `-current <file>` (offline), and by default a fetch of `https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json` [CITED: FEATURES.md §0] with `&http.Client{Timeout: 30 * time.Second}` (forbidigo bans `DefaultClient`).
- In-scope set: each SCHEMA-MAP operation object, plus the transitive `$ref` closure through `#/components/{schemas,parameters,responses}`.
- Compare decoded `any` values with `reflect.DeepEqual`, keyed by op or schema name. Report added, removed and changed.
- Exit codes: 0 = identical, or only out-of-scope / hash-only changes (print a notice with both SHA-256s); 1 = in-scope drift (D-14); 2 = an operational error (fetch failed, unparseable file, a SCHEMA-MAP row missing from the vendored spec). D-14 fixes only the meaning of 1; 2 is a recommendation.

### Pattern 7: Fixtures, scrub tool and leak scan (D-09/D-10/D-11)

- **Blinx capture format** [VERIFIED: `s00-exchange-rates.json`]: `{probe, step, capturedAt, source, confirmed, note, request{method,path,headers,body}, response{status, headers{content-type,date,x-request-id}, droppedHeaderNames, body}}`. Blinx has already replaced ids with tokens (`bridge_ea_X7`). Request ids are real UUIDs.
- **`internal/cmd/scrubfixtures`** (recommended location) reads a capture and writes **only `response.body`**, re-encoded with `json.MarshalIndent` and ending with a newline. Ids, emails, names, addresses, account/routing numbers, wallet addresses, `x-request-id` and keys become SDK placeholders. Keys not on the verbatim allowlist (amounts, rates, currencies, rails, states, codes, `source`, timestamps, `last_4`) are replaced. It must be deterministic (same input, same output) so a reviewer can re-run it. Status and headers move to the test's `Route`. The scrubbed `x-request-id` becomes a placeholder such as `req_X1`.
- **Leak scan** (FND-11 job, `go test ./...`): walk `testdata/`. Fail on emails, `sk-` / `sk_` tokens, UUIDs and `[a-z]{2,4}_[0-9a-f]{8,}`-style Bridge ids in `testdata/{sandbox,errors}` (but **not** in `testdata/spec`, whose ids are Bridge's published examples), `0x[0-9a-fA-F]{40}` addresses, and JSON *string* values of 6–17 digits (account and routing numbers; numeric ms timestamps are JSON numbers, so they don't trip it). Keep the allowlist in Go as file-plus-pattern pairs, each with a reason.
- **Provenance** in `testdata/README.md`, as a table of fixture, source (`sandbox` / `spec` / `docs-derived` / `schema-derived`), origin file and capture date.

**D-10 fixture sources:**

| Fixture | Best available source |
|---------|-----------------------|
| `errors/400_invalid_parameters_key_object.json` | sandbox `q06-mxn-100-505.json` |
| `errors/400_invalid_parameters_key_string.json` | **schema-derived** (shape 2). No capture or example exists |
| `errors/401_not_allowed.json` | sandbox `s00-unauthorized.json` |
| `errors/403_developer_limits_exceeded.json` | **docs-derived**: `{"code":"developer_limits_exceeded","message":"Developer-level transaction limits have been exceeded"}` |
| `errors/404_not_found.json` | sandbox `q10-dry-run-invalid-account.json` (message holds placeholder id `bridge_ea_X7`) |
| `errors/409_resource_state_conflict.json` | spec `ResourceStateConflictError` example (verbatim) |
| `errors/422_bad_idempotency_key.json` | sandbox `q05-c-changed-body.json` |
| `errors/429_rate_limited.json` + route `Retry-After: 2` | Blinx doc-derived seed `seed-429-rate-limited.json` |
| `errors/500_unexpected.json` | spec `UnexpectedError` example (verbatim, shape 8). Optionally also `500_empty.json` `{}` |
| `sandbox/exchangerates/get_usd_mxn.json` | sandbox `s00-exchange-rates.json` body: `{"midmarket_rate":"20.00025","buy_rate":"20.100251","sell_rate":"19.900249","updated_at":"2026-10-27T05:41:54.805Z"}` |
| `spec/exchangerates/get.json` | assembled from the spec's per-property examples only: `0.93425`, `0.9389`, `0.9296`, `2026-01-15T12:00:00.000Z` |

### Pattern 8: Pagination (FND-13)

- `shared.Page[T]{Count int; Data []T}`, where `Count` is the **page size** [CITED: ARCHITECTURE Pattern 5, sandbox p59 captures], with the per-item raw `UnmarshalJSON` from Pattern 1.
- `shared.CursorParams{Limit int; StartingAfter, EndingBefore string}` with `Validate()`: `Limit` 0 (unset) or 1–100 [VERIFIED spec `LimitParameter`: `"minimum": 1, "maximum": 100, "default": 10`], and both cursors set → `*ValidationError`.
- `pagination.All[T](ctx, limit int, fetch func(ctx, startingAfter string) (*shared.Page[T], error), idOf func(T) string) iter.Seq2[T, error]` (ARCHITECTURE Pattern 5 code, as is). It stops when `len(Data) < limit` (which covers empty pages) and errors when the cursor stalls (`next == ""` or `next == cursor`). Expose it as an exported sentinel, for example `shared.ErrCursorStalled`.
- Refusing forbidden filter combinations: a service validates its params **before** calling `All`. When validation fails, it returns `pagination.Fail[T](err)`, a one-item iterator yielding `(zero, err)`. `All` itself stays filter-agnostic. FND-13's test proves it with a test-local params type (for example `UpdatedAfterMs` plus `StartingAfter`), because no real list exists in Phase 1.

### Pattern 9: Enum seed list (FND-06)

Computed from the vendored spec. These are enum schemas referenced, through the `$ref` closure, by operations in ≥2 in-scope tags [VERIFIED: python walk over `bridge-openapi.json`]:

| Spec schema | Values | Tags |
|-------------|--------|------|
| `CryptoCurrency` | `usdb, usdc, usdt, usdl_linea, pyusd, eurc` | Customers, LA, Static Memos, Transfers, VA |
| `Currency` | `ousd, path_usd, usdb, usdc, usdt, usdl_linea, usd, pyusd` | Wallets, LA, SM, VA |
| `OfframpChain` | `arbitrum, avalanche_c_chain, base, celo, ethereum, linea, optimism, polygon, solana, stellar, tempo, tron, xdc` | Customers, SM, Transfers, VA |
| `PaymentRail` (+ `SepaSwiftInclusivePaymentRail` 25, `TransferSourcePaymentRail` 26, `OnrampSourceDepositPaymentRail` 10, `SepaSwiftInclusiveOfframpPaymentRail` 24) | e.g. `ach, wire, ach_push, ach_same_day, arbitrum, ..., spei, stellar, tempo` | LA, SM, Customers, Transfers |
| `EndorsementType` | `base, cards, cop, faster_payments, pix, pix_onramp, pix_offramp, sepa, spei` | Customers, KYC Links |
| `EuroInclusiveCurrency` (14), `EuroInclusiveFiatCurrency` (6), `FiatCurrency` (`usd`) | — | Customers, LA, Transfers, VA, PA, SM |
| `TransferState` (11) | — | Customers (CU-10 transfers list), Transfers |
| `ChargeBearer` (3), `TravelRuleWalletType` (3), `PaymentScheme` (2), `TransferRailReferenceType` (4), `CoBankTransferDocumentType` (11), `VirtualAccountActivationStatus` (2) | — | ≥2 groups each |

**Recommendation:** use one open Go type per concept, with constants for the **union** of every variant. `shared.Currency` covers `Currency`, `CryptoCurrency`, `FiatCurrency`, both `EuroInclusive*` and the exchange-rate inline enum `brl, cop, eur, gbp, mxn, ngn, usd, usdt`. Then `shared.PaymentRail` (all rail variants), `shared.Chain` (`OfframpChain`), `shared.Endorsement`, `shared.TransferState`, and the smaller ones. Record the spec-schema → Go-type mapping in SCHEMA-MAP. Constants are prefixed with the type (`CurrencyUSD`, `PaymentRailACHPush`), use Go initialisms, and `IsKnown()` is a `switch` over the constants. `Address` comes from the spec address schema(s) used by customers, associated persons and external accounts. It is PII, so it gets redaction (FND-10).

### Anti-Patterns to Avoid
- **Formatter or JSON methods on an embedded type** (`shared.Raw`, and any future embedded helper): they get promoted and hijack the parent.
- **A secret directly inside a struct reached by pointer**: it leaks through `%s` and `%q`. Give it its own pointer.
- **A central fake-server rule table that services extend**: it creates a hotspot. Declare expectations per route.
- **`json.Marshal(<sdk type>)` in any test handler or fixture generator**: that is the yellowcard bug class (PITFALLS P1).
- **`go mod tidy` in FND-01 with a decimal require and no importer**: tidy strips the require (Pitfall 1).
- **Asserting JSON error *text*** in tests: it differs between the 1.26 and 1.27 engines (STACK).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Decimal money | parsing or rounding | `shopspring/decimal` inside `shared.Amount` | Lossless, scale-preserving `StringFixed(max(0,-exp))` (verified) |
| `.env` parsing beyond KEY=VALUE | godotenv | sibling's 50-line `internal/dotenv` | No dependency, and environment variables win |
| Query encoding | string concatenation | `url.Values.Encode()` (sorted keys, so `from=usd&to=mxn`) | Injection-safe, deterministic |
| Path escaping | `fmt.Sprintf`, `url.JoinPath` | `request.PathSegment` (`url.PathEscape` after refusals) | `JoinPath` cleans `..`. `PathEscape("..") == ".."` |
| HTTP date parsing for Retry-After | custom parser | `http.ParseTime` | All three RFC forms |
| Unique test keys | uuid libraries | `crypto/rand.Text()` (1.24) | Stdlib `uuid` is 1.27-only |
| Redirect refusal | a custom transport | `CheckRedirect: func(...) error { return http.ErrUseLastResponse }` on a **copy** of the caller's client | Never mutate the caller's client |
| Body cap | `io.ReadAll` | `io.ReadAll(io.LimitReader(body, max+1))` plus a length check | Typed `ErrResponseTooLarge` instead of a JSON syntax error |
| Iterators | channels or goroutines | `iter.Seq2` closure | `break` stops fetching, and no goroutine leaks |

**Key insight:** nearly every component exists in the sibling SDK and was shipped and reviewed there. Most of the work is a *port with deltas*, and the deltas are where bugs come from: string `Amount`, `Content-Type` always, no base URL, policy table, error shapes and raw JSON.

## Common Pitfalls

### Pitfall 1: FND-01 cannot keep `go mod tidy -diff` green with an unused decimal require
**What goes wrong:** FND-01's text says the module "depends on shopspring/decimal v1.6.0", but no package imports it until FND-05. `go mod tidy -diff` then exits 1 and wants to remove the require and both `go.sum` lines. `go build` still passes. [VERIFIED: scratch module on go1.26.11, `tidy-diff exit=1`]
**How to avoid:** Choose one. (a) **Recommended:** FND-01 writes `go.mod` with the go directive only, and its CI omits the tidy check *or* runs it while it is trivially clean. FND-05 runs `go get decimal@v1.6.0` and adds the `go.sum` lines. FND-01's "only runtime dependency" clause is then proven at phase end by `go list -m all`. (b) FND-01 adds the require and leaves `go mod tidy -diff` out of CI until FND-05 adds it. Write the choice into the FND-01 job spec so the reviewer doesn't flag it.
**Warning signs:** CI red on the first job. A reviewer asking "where is decimal?"

### Pitfall 2: Copying the sibling verbatim reintroduces Yellowcard behaviour
**What goes wrong:** Six sibling behaviours conflict with Bridge decisions. Its fake server flags `Content-Type` on empty bodies. Its `Amount` encodes a bare **number** with normalized scale. Its `Timestamp` has no `MarshalJSON` to RFC 3339 Nano. `transport.New` takes `baseURL`, and `WithBaseURL` exists. `APIError.Error()` includes the message. Predicates use `hasStatus` but there is no `IsConflict`, `IsRateLimited` or `IsIdempotencyConflict`.
**How to avoid:** Each port job lists its deltas in the job spec. The reviewer checks them against CONTEXT.md and this file.

### Pitfall 3: Literal D-01 wording breaks printing (see Pattern 1)
**How to avoid:** Keep formatter and JSON methods off `shared.Raw`. Test `fmt.Sprintf("%+v", rate)` and check that it contains the decoded field values, not only that it leaks nothing.

### Pitfall 4: `%s` and `%q` leak pointees (see Pattern 2)
**How to avoid:** Use the two-pointer layout for secrets and raw bytes. `RedactionOutputs` covers `%s %q %x %d` and detects hex and decimal-byte encodings. Every service struct (`Service{client *transport.Client}`) gets a formatter test, which FND-14's stubs make possible in Phase 1.

### Pitfall 5: Success criterion 2's "through a service method" cannot use real services in Phase 1
**What goes wrong:** The only Phase 1 service is `ExchangeRates.Get`, a GET with no path ids. No Phase 1 service has a POST, a path id or a simulate path.
**How to avoid:** Prove the service leg at the layer services are built from. Use `request.PathSegment` table tests, then transport-verb tests (`Post` with a blank key, `PostKeyless` with a body, `Get` on a `simulate_` path on live). In a white-box test, use a test-local "probe service" that builds paths exactly as a service would. Prove the `Do` leg separately. Each Phase 3+ service adds its own generated id-refusal table (ROADMAP rule). State this in the plan's verification so the verifier doesn't mark criterion 2 as partially unmet.

### Pitfall 6: The exchange-rate sandbox gate asserting too much
**What goes wrong:** The sandbox rate's `updated_at` was about 6 minutes old in the Blinx capture (captured 05:47:26Z, `updated_at` 05:41:54Z). A freshness assertion would flake.
**How to avoid:** Assert no error, all three rates > 0 (`Amount.Decimal.IsPositive()`), `UpdatedAt` non-zero and not more than 1 h in the future, and `RawJSON()` containing `"midmarket_rate"`. Log nothing but the statuses.

### Pitfall 7: Offline tests that touch the network by accident
**How to avoid:** Every offline test injects a fake `*http.Client`. In addition, run the suite with an unreachable proxy (`HTTPS_PROXY=http://127.0.0.1:9`). Go's `DefaultTransport` honours it and never proxies loopback, so any real outbound call fails fast while `httptest` servers still work. That gives a mechanical "no network" check for success criterion 1. [ASSUMED: standard `httpproxy` behaviour, not run in this session]

### Pitfall 8: Error predicates that overlap
`IsValidation` (400/422) is also true for a 422 `Bad Idempotency Key`, and `IsForbidden` is also true for `developer_limits_exceeded`. The godoc on each must name the check to make first (D-07). The tests must pin the overlap, so a later "fix" can't silently change it.

## Code Examples

### Root sandbox gate (FX-01, success criterion 1)
```go
// sandbox_gate_test.go (package bridge). Mirrors the sibling's sandbox_gate_test.go
func TestSandboxExchangeRatesGet(t *testing.T) {
	apiKey := sandboxtest.APIKey(t) // skips unless BRIDGE_SANDBOX=1; loads .env.test; env wins
	client, err := New(apiKey, WithSandbox())
	if err != nil {
		t.Fatalf("sandbox test: %v", err)
	}
	rate, err := client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		t.Fatalf("GET /exchange_rates: %s", sandboxtest.ErrorSummary(err))
	}
	if !rate.MidmarketRate.IsPositive() || !rate.BuyRate.IsPositive() || !rate.SellRate.IsPositive() {
		t.Error("rates must be positive")
	}
	if rate.UpdatedAt.IsZero() {
		t.Error("updated_at is zero")
	}
	if !bytes.Contains(rate.RawJSON(), []byte(`"midmarket_rate"`)) {
		t.Error("RawJSON lacks midmarket_rate")
	}
}
```
A second read-only sandbox test that is worth adding: `New("sk-test-invalid-sdk", WithSandbox())` followed by `Get` should give `IsUnauthorized(err)`, `Code == "not_allowed"` and a non-empty `RequestID`. That matches the Blinx `s00-unauthorized.json` sandbox behaviour, and it proves FND-04 against the real Bridge envelope.

### Amount and Nullable (re-verified on go1.26.11 with `decimal.MarshalJSONWithoutQuotes = true`)
```go
func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Decimal.StringFixed(max(0, -a.Decimal.Exponent())))
}
// observed: "1.50"→"1.50", "-0.10"→"-0.10", "1e3"→"1000", "0"→"0", "20.100251"→"20.100251"

type Nullable[T any] struct{ value T; state uint8 } // 0 unset, 1 null, 2 value
func (n Nullable[T]) IsZero() bool { return n.state == 0 } // used by `json:",omitzero"`
// observed: unset → {} ; Null → {"k":null} ; Value("") → {"k":""} ; Value("abc") → {"k":"abc"}
```
Embedding `decimal.Decimal` (as the sibling does) promotes `IsZero()`. That is why `omitzero` must never go on `Amount` (STACK). Choose embedding or a private field once. If `Amount` embeds `decimal.Decimal`, callers can use `IsPositive()` and `Equal()` directly.

### ExchangeRates.Get (discretion resolved)
```go
// exchangerates/exchangerates.go
const pathExchangeRates = "/exchange_rates"

// Get returns Bridge's indicative rate from one currency to another (USD <> X pairs only).
// The rate refreshes about every 30 s and is not a quote.
func (s *Service) Get(ctx context.Context, from, to shared.Currency) (*Rate, error) {
	if strings.TrimSpace(string(from)) == "" {
		return nil, &shared.ValidationError{Field: "from", Message: "is required"}
	}
	if strings.TrimSpace(string(to)) == "" {
		return nil, &shared.ValidationError{Field: "to", Message: "is required"}
	}
	query := url.Values{"from": {string(from)}, "to": {string(to)}}
	var rate Rate
	if err := s.client.Get(ctx, pathExchangeRates, query, &rate); err != nil {
		return nil, err
	}
	return &rate, nil
}

// Rate is an indicative exchange rate.
type Rate struct {
	shared.Raw
	MidmarketRate shared.Amount    `json:"midmarket_rate"`
	BuyRate       shared.Amount    `json:"buy_rate"`
	SellRate      shared.Amount    `json:"sell_rate"`
	UpdatedAt     shared.Timestamp `json:"updated_at"`
}
```
Use typed `shared.Currency` positional parameters: Blinx calls `exchangeRates.get(from, to)`, and the type is open. Pairs are not validated locally, because Bridge adds pairs (`ngn` is new).

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Sibling `APIError.Error()` with message | Message excluded, request id included | Bridge D-06 | Logs cannot leak echoed PII |
| Sibling `WithBaseURL` + internal baseURL | `sandbox bool` only | Bridge ARCHITECTURE | The guard cannot be bypassed |
| `errors.As(err, &target)` | `errors.AsType[*APIError](err)` | Go 1.26 | Shorter predicates |
| `bridge.String("x")` pointer helpers | `new("x")`, `new(false)` | Go 1.26 | No helper functions to export |
| Stdlib `uuid` for test keys | `crypto/rand.Text()` | 1.24 (uuid is 1.27) | Keeps the 1.26 CI row green |

**Deprecated/outdated:** sibling research's flat package layout (reversed in the shipped code). Blinx's `seg()` building the exchange-rates *query* (use `url.Values`).

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Bridge accepts any idempotency-key length (no length validation in `Valid()`) | Pattern 4 | A long key gets a Bridge 4xx instead of a local refusal. Low |
| A2 | `HTTPS_PROXY=http://127.0.0.1:9` makes accidental real calls fail while `httptest` loopback still works | Pitfall 7 | The "no network" check gives false confidence. Verify once when the FND-12 job runs |
| A3 | `example.com` emails from `sandboxtest.UniqueEmail` are accepted by Bridge's sandbox | FND-12 helper | Phase 3 customer creates fail. Not exercised in Phase 1 |
| A4 | Shape 2 (`source.key` as a string) still occurs in practice. Only the spec schema says so | Pattern 3 | Harmless: the decoder handles it anyway |
| A5 | `403 developer_limits_exceeded` body text is "Developer-level transaction limits have been exceeded" (docs quote via Blinx) | Pattern 7 table | Fixture text differs from production. Tests assert `Code`, not the message |
| A6 | 3xx responses (redirects refused) surface as `*APIError` | Pattern 4 | Behaviour choice. Record it in CONTRACT-DECISIONS |
| A7 | Live key prefix unknown, so the guard stays asymmetric | FND-03 | Already a project decision (STATE.md blocker) |
| A8 | Lower-casing segments for the `simulate_` rule never blocks a legitimate live path | Pattern 4 | Fails closed. Bridge ids never start with `simulate_` |

## Open Questions (RESOLVED)

All five questions were resolved during planning by adopting the recommendation below each one. The plan and contract-decision ids that record each answer are listed with it.

1. **`Client.Do` signature: FND-15 positional form or ARCHITECTURE's `RawRequest` struct?**
   - What we know: FND-15 says `Do(ctx, method, path, body, idempotencyKey, out)`. ARCHITECTURE Pattern 8 says `Do(ctx, RawRequest{Method, Path, Query, Body, IdempotencyKey}, out)`. The positional form has no query, and `GET /exchange_rates` needs one.
   - Recommendation: **keep FND-15's signature** (it is the reviewed requirement). Allow `path` to carry `?query`: `Do` splits at the first `?`, parses with `url.ParseQuery` (refusing on error), refuses `#`, and passes `url.Values` to `Send`, so the transport still owns every path check. This matches the sibling's `Do`. If the user prefers `RawRequest`, change FND-15's text before the job runs.
   - **RESOLVED:** FND-15's positional signature is kept; the query travels in `path` after the first `?`, `#` and malformed queries are refused, and every check stays in `Send`. Recorded as CD-24 (plan 01-09) and implemented in plan 01-16.
2. **Drift: do description-only changes count as "schema changed"?**
   - What we know: Bridge republishes almost daily with wording changes (FEATURES §0 diff). D-14 says exit 1 only on in-scope path or schema change.
   - Recommendation: compare twice. A structural diff (with `description`, `summary` and `example(s)` keys stripped) exits 1. A diff only in those keys prints a notice and exits 0. Confirm when the SPEC-03 job is specced.
   - **RESOLVED:** specdrift compares with `description`, `summary`, `example` and `examples` stripped; a structural in-scope change exits 1, a description-only or out-of-scope change prints a notice with both SHA-256 values and exits 0, and an operational error exits 2. Recorded as CD-27 and implemented in plan 01-09.
3. **`IsIdempotencyConflict` and the doc-listed 400 codes.** Bridge's docs (quoted in Blinx B9) list `400 duplicate_record` / `not_truly_idempotent` for a changed body. The sandbox returns 422 `Bad Idempotency Key`. Recommendation: match the sandbox shape only, record the doc variant in CONTRACT-DECISIONS, and revisit when one is observed.
   - **RESOLVED:** `IsIdempotencyConflict` matches only 422 `Bad Idempotency Key`; the documented 400 codes are recorded in CD-14 (plan 01-09) and named in the predicate's godoc (plan 01-05).
4. **Where does `scrubfixtures` live, and which job builds it?** Recommendation (discretion): FND-11 builds `internal/cmd/scrubfixtures` plus the leak scan, and ports `testdata/errors/*` with it. FND-04's own unit tests use inline literal JSON strings copied from the captures. FX-01 ports the exchange-rate capture with the tool. This satisfies D-09 ("every ported fixture is re-scrubbed by the tool").
   - **RESOLVED:** FND-11 builds `internal/cmd/scrubfixtures` and the leak scan `TestFixtureLeakScan` in plan 01-13 and ports the ten `testdata/errors/*` fixtures with the tool in plan 01-14; FND-04's tests (plan 01-05) use inline literals; FX-01 ports the exchange-rate capture with the tool in plan 01-20. Fixture provenance is recorded per row in `testdata/README.md`, with CD-21 for the schema- and docs-derived fixtures.
5. **CONTRACT-DECISIONS as a hotspot.** DoD item 4 has every job append rows, while the ROADMAP rule says a service job touches only `<service>/`, `testdata/...` and `CHANGELOG.md`. Recommendation: make the file append-only with stable IDs (`CD-n`, never renumbered), as the sibling does. Conflicts are then trivial row appends. Note this in AGENTS.md.
   - **RESOLVED:** `docs/CONTRACT-DECISIONS.md` is append-only with stable `CD-n` ids that are never renumbered, and a job that collides renumbers only its own new rows. The rule is in the file's Rules paragraph (plan 01-09) and in AGENTS.md "Contract decisions and changelog" (plan 01-03). CHANGELOG.md gets the same one-line-per-job treatment plus `merge=union` (plan 01-02).

### CONTRACT-DECISIONS seed list (SPEC-02)
Required by SPEC-02: keyless `verify`; undocumented `simulate_deposit` (×2); `payment_rails` as an array; the simulate KYC approval response shape; the empty DELETE transfer body; the `event_type` prefix form; the malformed drain, balance and prefunded-history list schemas; 200 vs 201 success codes; the idempotency key retention window (24 h documented, ≥128 h observed).
Found in this research (recommended additions): the error envelope shapes 1–9 and the `Code` fallback; the `developer_limits_exceeded` meaning; `Content-Type` on every request; 3xx → `APIError`; the doc 400 idempotency codes vs sandbox 422; exchange rates are USD<>X only and `ngn` is new; schema- and docs-derived error fixtures.
Suggested columns: `ID | Topic | Spec / docs say | Sandbox shows | SDK behaviour | Sandbox-verified (yes/no/date) | Evidence`.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain (system) | everything | ✓ | go1.27.3 darwin/arm64 | — |
| Go 1.26 toolchain | FND-01 floor check | ✓ (cached) | go1.26.11 via `GOTOOLCHAIN=go1.26.11`, offline | — |
| Go 1.27 latest | FND-01 matrix | ✓ (cached) | go1.27.4 via `GOTOOLCHAIN=go1.27.4` | system go1.27.3 |
| shopspring/decimal | FND-05 | ✓ (module cache) | v1.6.0 | — |
| golangci-lint v2.15 | DoD item 5, FND-01 config | ✗ | — | `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` (binary into `~/go/bin`, needs network) or `brew install golangci-lint`. Until then, CI is the lint gate |
| gh CLI | CI inspection (optional) | ✓ | 2.97.0 | — |
| `.env.test` with an `sk-test` key | FX-01 sandbox gate | ✗ (absent in this repo) | — | **None: human action.** Copy `.env.test.example`, add `BRIDGE_API_KEY=sk-test-…` |
| Blinx captures | D-09/D-10 porting | ✓ | 160 files at `/Users/massi/Projects/blinx/service/test/fixtures/bridge/` | — |
| Network to `api.sandbox.bridge.xyz` | FX-01 gate | not probed (forbidden this session) | — | — |

**Missing dependencies with no fallback:** `.env.test` with a sandbox key. The plan needs a `checkpoint:human-action` before the FX-01 sandbox verification.
**Missing dependencies with fallback:** golangci-lint. Install it in Wave 0, or rely on CI.

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` (no assertion libraries), `net/http/httptest`, `testing/synctest` not needed in Phase 1 |
| Config file | none. `.golangci.yml` for lint (FND-01) |
| Quick run command | `go test ./...` (offline, < 30 s) |
| Full suite command | `go vet ./... && go test -race -shuffle=on -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && golangci-lint run` |
| Sandbox gate | `BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox -v ./...` (needs `.env.test`) |
| No-network proof | `HTTPS_PROXY=http://127.0.0.1:9 HTTP_PROXY=http://127.0.0.1:9 go test -count=1 -v ./... 2>&1 \| grep -c 'set BRIDGE_SANDBOX=1'` (sandbox tests skip with the message; anything real fails) |

### Phase Requirements → Test Map
Test names are recommendations. Keep them stable so the `-run` filters work.

| Req | Behavior | Type | Automated Command | File Exists? |
|-----|----------|------|-------------------|-------------|
| SPEC-01 | SHA-256 of `spec/bridge-openapi.json` equals the value in `spec/README.md` (`a5a7e14bc2d1d79e8bca1690b6254059c8d660d7c71d6c8c9cbaed3aa4eb6b50`); every `documented` SCHEMA-MAP row resolves in the spec; the table parses | unit | `go test ./internal/schemamap -run 'TestVendoredSpec\|TestSchemaMap' -count=1` | ❌ Wave 0 (job-created) |
| SPEC-02 | 10 seeded topics present; IDs unique and ascending | static | `for t in verify simulate_deposit payment_rails simulate_kyc_approval DELETE event_type drain 201 128; do grep -qi "$t" docs/CONTRACT-DECISIONS.md \|\| echo MISSING $t; done` | ❌ |
| SPEC-03 | identical → 0; hash-only or out-of-scope → 0 with notice; in-scope path add/remove/change → 1; `$ref`'d schema change → 1; bad input → 2 | unit | `go test ./internal/cmd/specdrift -count=1` | ❌ |
| FND-01 | module path and `go 1.26`; only decimal; builds/vets/tests on 1.26.11 and 1.27.4; lint bans fire | build + static | `test "$(go list -m all \| wc -l)" -eq 2 && grep -qx 'go 1.26' go.mod && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./... && GOTOOLCHAIN=go1.27.4 go test ./... && golangci-lint config verify` | ❌ |
| FND-02 | AGENTS.md sections; import direction holds (`shared` imports no module pkg; `internal/transport` → `shared` only; services import no service; `webhook` → `shared`) | static + unit | `grep -qE '^## (Architecture rules\|Naming grammar\|Testing rules)' AGENTS.md && go test . -run TestImportDirection -count=1` | ❌ |
| FND-03 | blank key / `sk-test` on live / non-test on sandbox refused, error text without key; `WithHTTPClient` copies (caller's `CheckRedirect` untouched), nil refused; default timeout 30 s; `Api-Key` + `User-Agent: bridge-sdk-go/<v>` sent; 307 to another host → 1 request, `APIError` 307; 10 MiB OK, 10 MiB+1 → `ErrResponseTooLarge`; no base-URL symbol | unit | `go test . ./internal/transport -run 'TestNew\|TestWithHTTPClient\|TestSend_Headers\|TestSend_Redirect\|TestSend_ResponseCap' -count=1 && ! grep -rniE 'BaseURL\s*(string\|option)\|WithBaseURL' --include='*.go' .` | ❌ |
| FND-04 | each `testdata/errors` fixture decodes to the expected fields; exact `Error()` strings; `Error()`/`%#v`/slog never contain message, reasons or body; every predicate true on `fmt.Errorf("x: %w", err)`; overlaps pinned; Retry-After delta and HTTP-date; body `status` key cannot change `StatusCode`; non-JSON body; `UnreadableResponseError` on bad 2xx and unreadable 5xx | unit | `go test ./shared ./internal/transport -run 'TestAPIError\|TestNewAPIError\|TestIs\|TestRetryAfter\|TestUnreadable' -count=1` | ❌ |
| FND-05 | `Amount` string-encoded and scale-kept with `MarshalJSONWithoutQuotes=true`; decodes string, number, null; `""` errors; `*Amount` omitempty omits nil and sends `"0"`; `Timestamp` RFC 3339/Nano/ms number/ms string/null, encodes RFC 3339 Nano UTC; `Date` `yyyy-mm-dd` round trip; `Nullable` unset/null/value forms | unit | `go test ./shared -run 'TestAmount\|TestTimestamp\|TestDate\|TestNullable' -count=1` | ❌ |
| FND-06 | unknown value decodes; `IsKnown()` false; every constant `IsKnown()`; constants type-prefixed (go/parser over `shared/enums.go`); `Address` redacted | unit | `go test ./shared -run 'TestEnum\|TestAddress' -count=1` | ❌ |
| FND-07 | `PathSegment` table: `""`, `" "`, `.`, `..` refused (`*ValidationError` with field, no echo); `a/b`→`a%2Fb`; `%2e%2e`→`%252e%252e`; `checkPath` refuses `%2e%2e`, `//`, `?`, `#`, `\`; queries via `url.Values` incl. `deposit_ids[]`; no `url.JoinPath` | unit + static | `go test ./internal/request ./internal/transport -run 'TestPathSegment\|TestQuery\|TestCheckPath' -count=1 && ! grep -rn 'url.JoinPath' --include='*.go' .` | ❌ |
| FND-08 | policy table (method × path × key × body); verify sends no key; key on verify refused; bodiless keyed POST sends key + empty body; GET/PUT/DELETE never send key; blank or whitespace key refused with 0 requests; exactly one attempt on transport error | unit | `go test ./internal/transport -run 'TestPolicy\|TestSend_Idempotency\|TestSend_NoRetry' -count=1` | ❌ |
| FND-09 | live + `simulate_*` (incl. escaped and upper-case variants) → `ErrSandboxOnly`, 0 requests, via `Send` and `Do`; sandbox allowed | unit | `go test . ./internal/transport -run 'TestSimulate\|TestDo_Simulate' -count=1` | ❌ |
| FND-10 | `RedactionOutputs` (all 7 verbs + 2 slog handlers, text/hex/decimal detection) for `Client`, `transport.Client`, every stub `Service`, `IdempotencyKey`, `APIError`, `Address`, a type embedding `shared.Raw`; transport error with `?email=` query → no email, no key in `err.Error()`, `errors.Is(err, context.DeadlineExceeded)` still true | unit | `go test ./... -run 'Redact' -count=1` | ❌ |
| FND-11 | fake server reports each rule break (missing `Api-Key`, key on GET, no key on POST, key on verify, body on `ExpectEmptyBody` route, wrong host, unknown route); fixtures byte-exact; leak scan passes on `testdata/` and fails on a planted email, `sk-test-…`, UUID, `0x…40` and digit-string value | unit | `go test ./internal/fakeserver ./internal/cmd/scrubfixtures -count=1 && go test . -run TestFixtureLeakScan -count=1` | ❌ |
| FND-12 | dotenv: env wins, first duplicate wins, error has path and line but not text; sandboxtest skips with clear message when flags unset (subtest `t.Skipped()`); `IdempotencyKey(t)` unique and `Valid()`; `.env.test.example` tracked; `.env.test` ignored | unit + static | `go test ./internal/dotenv ./internal/sandboxtest -count=1 && git ls-files --error-unmatch .env.test.example && git check-ignore -q .env.test` | ❌ |
| FND-13 | `Page[T]` decodes `{count,data}` and each item gets `RawJSON`; `CursorParams.Validate` (both cursors, limit 0/1/100/101); `All`: 2 full pages + short page, empty page, stalled cursor error, `break` stops fetching (fetch count), first error yielded once, `limit` passed explicitly; `Fail[T]` refusal | unit | `go test ./shared ./internal/pagination -run 'TestPage\|TestCursorParams\|TestAll\|TestFail' -count=1` | ❌ |
| FND-14 | 12 fields non-nil and share one `*transport.Client` (reflect, sibling pattern); each stub package has `Service` and `NewService` | unit | `go test . -run TestWiring -count=1` | ❌ |
| FND-15 | `Do` applies every guard (blank POST key, key on GET, verify keyless, simulate on live, dot paths), sends a query, decodes into `*json.RawMessage`, returns `APIError` | unit | `go test . -run TestDo -count=1` | ❌ |
| FND-16 | `RawJSON()` after `Send` equals the body bytes; parent fields still decoded (D-01 trap); `Page` items carry raw, `Page` does not; `%+v` shows fields, no raw bytes in any verb | unit | `go test ./shared ./internal/transport -run 'TestRaw\|TestSend_AttachesRaw' -count=1` | ❌ |
| FX-01 | offline: request is exactly `GET /v0/exchange_rates?from=usd&to=mxn`, no `Idempotency-Key`, sandbox fixture decodes with `Amount.Equal`; spec fixture decodes; blank `from`/`to` → `*ValidationError`, 0 requests. Sandbox: gate test passes | unit + sandbox | `go test ./exchangerates -count=1` ; `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` | ❌ |

### Success Criteria → Checks
| SC | Proven by |
|----|-----------|
| 1 Sandbox gate; offline suite makes no calls, sandbox tests skip with clear message | FX-01 sandbox command (human-provided `.env.test`); no-network proof command; FND-12 skip tests |
| 2 Pre-network refusals via service and `Do`; key presence rules | FND-03, FND-07, FND-08, FND-09, FND-15 rows (service leg at verb/`PathSegment` level, see Pitfall 5) |
| 3 `APIError` format and predicates; raw JSON never printed; redaction | FND-04, FND-10, FND-16 rows |
| 4 `Amount`, `Timestamp`, enums, pagination | FND-05, FND-06, FND-13 rows |
| 5 Spec, SCHEMA-MAP, CONTRACT-DECISIONS, drift, AGENTS.md, 12-field client, fake server, 1.26/1.27, single dependency | SPEC-01..03, FND-01, FND-02, FND-11, FND-14 rows; CI workflow green on both rows |

### Sampling Rate
- **Per task commit:** `go test ./<touched packages> -count=1 && go vet ./...`
- **Per job merge (factory approve):** the full suite command above, plus `golangci-lint run` (CI if not installed locally)
- **Phase gate:** the full suite on both cached toolchains, the no-network proof, then the sandbox gate (`BRIDGE_SANDBOX=1 ... -run TestSandbox`) run by a human with `.env.test`, before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] Install golangci-lint v2.15 locally (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`), or accept CI as the only lint gate
- [ ] Human creates `.env.test` with `BRIDGE_API_KEY=sk-test-…` before FX-01 verification (checkpoint:human-action)
- [ ] No test files exist yet. Each requirement job creates its own tests (greenfield). Harness order is fixed by the queue: in-file `roundTripFunc` doubles for FND-03/FND-08 tests, then `internal/fakeserver` (FND-11), then `internal/sandboxtest` (FND-12)
- [ ] `internal/testkit` (`Root`, `Path`, `RedactionOutputs` with the extended verbs) is needed by FND-02 onward. Create `root.go` in FND-02 and `redact.go` in FND-10

## Security Domain

`security_enforcement: true`, ASVS level 1. This is a client library: no server-side auth or sessions, and no crypto in Phase 1. Webhook RSA verification is Phase 2.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | partly (credential handling) | API key only in the `Api-Key` header; key/host guard; never in errors or logs |
| V3 Session Management | no | — |
| V4 Access Control | no (enforced by Bridge) | — |
| V5 Validation, Sanitization | yes | `request.PathSegment`, `checkPath`, `url.Values`, `IdempotencyKey.Valid()` (no CR/LF), method allowlist, `ValidationError` before I/O |
| V6 Cryptography | no (Phase 2) | — |
| V7 Error Handling & Logging | yes | `Error()` without provider text; redacted `GoString`/`LogValue`; `*url.Error` query stripped; SDK never logs |
| V8 Data Protection | yes | PII and credential redaction (two-pointer layout); fixture allowlist scrub and leak scan; `.env*` gitignored |
| V9 Communication | yes | HTTPS-only fixed hosts; redirects refused (no `Api-Key` forwarding); timeout default |
| V10 Malicious Code / Dependencies | yes | one dependency pinned with `go.sum`; govulncheck (CI); no tool deps in `go.mod` |
| V14 Configuration | yes | sandbox secrets only via env or `.env.test`; sandbox CI never on `pull_request(_target)` (Phase 7) |

### Known Threat Patterns for a Go REST SDK

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Base-URL override sends live key to attacker host | Info disclosure | No base-URL option anywhere; `sandbox bool` |
| Redirect forwards `Api-Key` | Info disclosure | `CheckRedirect` → `ErrUseLastResponse` on a copied client |
| Path traversal via ids (`..`, `%2e%2e`, blank) | Tampering | `PathSegment` + `checkPath` on unescaped segments |
| Keyless route spoofed by crafted id | Tampering | Anchored regex over the escaped path, `[A-Za-z0-9_-]+` segments |
| Simulate (fake money / KYC) on live | Tampering | `ErrSandboxOnly` in `Send` |
| Header injection via idempotency key | Tampering | `Valid()` refuses control characters |
| Memory exhaustion from a hostile body | DoS | 10 MiB `LimitReader` cap, `ErrResponseTooLarge` |
| Secret or PII in logs (`%v`, `%s`, `%q`, slog, `*url.Error`) | Info disclosure | Two-pointer layout, value-receiver formatters, per-verb tests |
| PII committed in public fixtures | Info disclosure | Allowlist scrub tool, fail-closed leak-scan test |
| Replay creates duplicates | Repudiation / Tampering | Required caller-owned keys; no SDK retry |

## Sources

### Primary (HIGH confidence)
- **Local execution on go1.26.11** (scratch modules under the session scratchpad):
  - `shared.Raw` embedding: no field hijack; bad-verb pointee leak with one pointer and none with two; promoted `String()` hijacks parent printing; per-item raw in `Page[T]`.
  - Credential layout under `%s`/`%q`.
  - `Nullable[T]` + `omitzero` wire forms.
  - `Amount` `StringFixed` scale with the global flag set.
  - `go mod tidy -diff` stripping an unused require.
- `.planning/research/bridge-openapi.json` (SHA-256 `a5a7e14bc2d1d79e8bca1690b6254059c8d660d7c71d6c8c9cbaed3aa4eb6b50`, recomputed this session):
  - `/exchange_rates` op;
  - `components.schemas.Error`;
  - `components.responses.{BadRequestError, NotFoundError, AuthenticationError, ResourceStateConflictError, UnexpectedError}` examples;
  - `IdempotencyKeyParameter`, `LimitParameter`;
  - security scheme `Api-Key`;
  - enum schemas and tag closure.
- Blinx `remote-client/client.ts:30-165`: hosts, `sk-test`, keyless regex, header set, POST rule.
- Blinx `remote-client/errors.ts`: envelope parsing, Retry-After, `developer_limits_exceeded`.
- Blinx captures: `s00-exchange-rates.json`, `s00-unauthorized.json`, `q05-c-changed-body.json`, `q10-dry-run-no-key.json`, `q10-dry-run-invalid-account.json`, `q06-mxn-100-505.json`, `p59-transfers-list-page-2.json`, `p60-va-simulate-eur.json`, `seed-{409,429,500,200}-*.json`.
- Sibling `yellowcard-sdk`: `AGENTS.md`, `go.mod`, `go.sum`, `yellowcard.go`, `options.go`, `redact.go`, `sandbox_gate_test.go`, `wiring_test.go`, `internal/{transport/{client,apierror,redact},dotenv,fakeserver/{fakeserver,capture},sandboxtest/{sandboxtest,logging},testkit/{root,redact,validation,walk},request/request}.go`, `shared/{errors,recovery,amount,timestamp,enums}.go`, `docs/{CONTRACT-DECISIONS,GAP-REPORT}.md` headers. The sibling has **no** `.golangci.yml` or `.github/` CI, so FND-01 creates both from STACK.md.
- Project research: `.planning/research/{STACK,ARCHITECTURE,PITFALLS,FEATURES,SUMMARY}.md`; `.planning/{PROJECT,REQUIREMENTS,ROADMAP,STATE}.md`; `01-CONTEXT.md`.

### Secondary (MEDIUM confidence)
- Blinx `.planning/workstreams/bridge/BRIDGE-VENDOR-ANSWERS.md` B5 and B9 (Bridge docs quotes on `developer_limits_exceeded` and idempotency codes); `PROBES.md:20` (verify 422 body).
- `https://apidocs.bridge.xyz/llms.txt`, `.../api-reference/introduction/introduction.md`: no rate-limit or error-code reference page exists; 401 for bad keys; `Content-Type: application/json` in the example request.

### Tertiary (LOW confidence)
- Web search for Bridge rate limits returned only unrelated providers ([bridgeapi.io rate limits](https://docs.bridgeapi.io/v2019.2.18/docs/rate-limits), [bridge-website-v2.pages.dev](https://bridge-website-v2.pages.dev/build/api-reference/overview)). Not used for any claim.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. Locked upstream; toolchains and module cache verified locally.
- Architecture: HIGH. Sibling-proven. The D-01 and redaction refinements were executed on go1.26.11.
- Pitfalls: HIGH for the verified ones (tidy, bad-verb leak, promotion). MEDIUM for error-shape coverage, because shapes 2, 5 and 6–8 have never been seen from the sandbox.
- Validation: HIGH. Every command is offline except the human-gated sandbox gate.

**Research date:** 2026-12-01
**Valid until:** 2026-12-31 (stable stack). Re-check the spec SHA when SPEC-01 runs, since Bridge republishes daily.
