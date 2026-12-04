# Phase 3: Onboarding - Pattern Map

**Mapped:** 2026-12-04
**Files analyzed:** ~40 new/modified (3 service packages, sandboxtest helper, shared enum, request fix, scrub tool, root leak test, docs)
**Analogs found:** 14 / 15 file groups (the only gap is a cursor `All` in a service, which no package has yet)

All analog paths below are git-tracked (checked with `git ls-files`).

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `customers/customers.go` (Create/Get/Update/Delete, path consts) | service | request-response CRUD | `exchangerates/exchangerates.go` + stub `customers/customers.go` | exact (role), CRUD verbs new |
| `customers/list.go` (ListParams, List, All) | service | request-response + iterator | `exchangerates/exchangerates.go` (query) + `internal/pagination/pagination.go` `All`/`Fail` | partial (no service `All` yet) |
| `customers/links.go` (CreateTosLink, GetTosAcceptanceLink, GetKYCLink) | service | request-response | `exchangerates/exchangerates.go:51-66` | exact |
| `customers/simulate.go` (SimulateKYCApproval) | service | request-response (bodiless keyed POST) | `exchangerates` method shape + `transport.PostBodiless` (`internal/transport/verbs.go`) | role-match |
| `customers/customer.go`, `endorsement.go` | model | decode | `exchangerates.Rate` (`exchangerates/exchangerates.go:27-42`) | exact |
| `customers/status.go`, `kyclinks/status.go`, `shared/enums.go` (+`KYCStatus`) | model (open enum) | n/a | `shared/enums.go` `Endorsement` (lines ~106-146) | exact |
| `customers/params*.go`, `associatedpersons/params.go`, `kyclinks/params.go` | model (params + Validate) | transform | `exchangerates.Get` validation (`exchangerates.go:52-57`), `shared.CursorParams.Validate` (`shared/cursor.go`) | role-match |
| `customers/redact.go`, `associatedpersons/redact.go`, `kyclinks/redact.go` | utility (redaction) | n/a | `webhook/redact.go` (top-level) + `shared/address.go:42-56` (constant redaction) | exact |
| `associatedpersons/associatedpersons.go`, `person.go` | service + model | CRUD | `exchangerates/exchangerates.go` + stub `associatedpersons/associatedpersons.go` | exact |
| `kyclinks/kyclinks.go`, `link.go`, `list.go` | service + model | CRUD + iterator | same as customers | exact |
| `*/…_test.go` (fake-server route tests) | test | request-response | `exchangerates/exchangerates_test.go` | exact |
| `*/redact_test.go` | test | n/a | `webhook/redact_test.go`, `exchangerates_test.go:182-201` | exact |
| `*/sandbox_test.go` (`TestSandbox*`) | test (sandbox) | request-response | `sandbox_gate_test.go` | exact |
| `internal/sandboxtest/approved.go` (+ `approved_test.go`) | test helper | request-response, cached | `internal/sandboxtest/sandboxtest.go` | role-match |
| `internal/request/request.go` (R1: refuse `/` in segment) | utility | transform | itself, `PathSegment` lines 16-21 | exact (in-place edit) |
| `internal/cmd/scrubfixtures/scrub.go` (+keys, parent-aware `name`) | tool | transform | itself, `keptKeys` lines 14-23 | exact (in-place edit) |
| `fixtures_leak_test.go` (`leakAllowances`) | test config | n/a | itself, lines 16-25 | exact |
| `docs/CONTRACT-DECISIONS.md`, `docs/SCHEMA-MAP.md`, `CHANGELOG.md` | docs | append | existing rows (CD-31 last; CHANGELOG `### Added` lines end `(REQ-ID)`) | exact |
| `testdata/sandbox/{customers,associatedpersons,kyclinks}/*.json`, `testdata/README.md` | fixture | file-I/O | `testdata/sandbox/exchangerates/get_usd_mxn.json` via `go run ./internal/cmd/scrubfixtures` | exact |

## Pattern Assignments

### `customers/customers.go`, `associatedpersons/associatedpersons.go`, `kyclinks/kyclinks.go` (service, CRUD)

**Analog:** `exchangerates/exchangerates.go`

**Imports** (lines 5-13) — stdlib, blank line, internal only (services may import only `shared`, `internal/transport`, `internal/request`, `internal/pagination`, per `imports_test.go:68`):
```go
import (
	"context"
	"net/url"
	"strings"

	"github.com/massigerardi/bridge-sdk/internal/request"
	"github.com/massigerardi/bridge-sdk/internal/transport"
	"github.com/massigerardi/bridge-sdk/shared"
)
```

**Service + path const** (lines 15-25; the stubs already contain `Service`/`NewService` — keep them, add the const):
```go
const pathExchangeRates = "/exchange_rates"

// Service covers the Exchange Rates group of the Bridge API.
type Service struct{ client *transport.Client }
```

**Core method** (lines 51-66) — validate locally, build query/path, one verb, return pointer:
```go
func (s *Service) Get(ctx context.Context, from, to shared.Currency) (*Rate, error) {
	if strings.TrimSpace(string(from)) == "" {
		return nil, &shared.ValidationError{Field: "from", Message: "is required"}
	}
	...
	query := url.Values{}
	request.SetString(query, "from", string(from))
	var rate Rate
	if err := s.client.Get(ctx, pathExchangeRates, query, &rate); err != nil {
		return nil, err
	}
	return &rate, nil
}
```
Apply with paths from `request.PathSegment("customer_id", id)` + `request.Path(pathCustomers, segment)` (`internal/request/request.go:16-33`). Verb signatures (`internal/transport/verbs.go`): `Get(ctx, path, query, out)`, `Post(ctx, path, key, body, out)`, `PostBodiless(ctx, path, key, out)`, `Put(ctx, path, body, out)`, `Delete(ctx, path, out)`. Create: `if params == nil` → ValidationError, then `params.Validate()`, then `s.client.Post(ctx, pathCustomers, key, params.createBody(), &customer)` (RESEARCH Pattern 2). Update: `Put` with `params.updateBody()` (no `type`). Simulate: `PostBodiless` only — live refusal is in transport (CD-26), do not re-check.

### `customers/customer.go`, `endorsement.go`, `associatedpersons/person.go`, `kyclinks/link.go`, `customers/simulate.go` result (model)

**Analog:** `exchangerates/exchangerates.go:27-42`
```go
// Rate is ... RawJSON returns the exact response bytes, for fields the SDK
// does not model yet.
type Rate struct {
	shared.Raw
	// MidmarketRate is the market rate, without Bridge's fee.
	MidmarketRate shared.Amount `json:"midmarket_rate"`
	...
	UpdatedAt shared.Timestamp `json:"updated_at"`
}
```
Top-level types embed `shared.Raw` by value; nested types (`Endorsement`, `EndorsementRequirements`, `AssociatedPersonRef`) do not. Every field gets godoc (lint `godoclint require-doc`). Names fixed by `webhook/decode.go:32-33`: `customers.Customer`, `kyclinks.KYCLink`.

### `customers/status.go`, `kyclinks/status.go`, `shared/enums.go` + `KYCStatus` (open enum)

**Analog:** `shared/enums.go` `Endorsement` block
```go
// Endorsement is a customer endorsement, ... It is an open set: unknown values
// decode unchanged and are never normalized, and IsKnown reports whether the
// SDK names the value. Values come from the spec schema EndorsementType
// (docs/SCHEMA-MAP.md, shared types).
type Endorsement string

// Endorsements the SDK names.
const (
	// EndorsementBase is the base endorsement.
	EndorsementBase Endorsement = "base"
	...
)

// IsKnown reports whether e is one of the Endorsement constants.
func (e Endorsement) IsKnown() bool {
	switch e {
	case EndorsementBase, EndorsementCards, ...:
		return true
	default:
		return false
	}
}
```
`IsTerminal` uses the same switch shape with `default: return false` (exhaustive lint, Pitfall 11). Test analog: `shared/enums_test.go`.

### Params files (`customers/params*.go`, `associatedpersons/params.go`, `kyclinks/params.go`)

**Validation analog:** `exchangerates.go:52-57` (`&shared.ValidationError{Field: ..., Message: "is required"}`) and `shared/cursor.go` `CursorParams.Validate`. Pointer-receiver `Validate` with `p == nil` check. Sealed interface + `createBody()` wrapper per RESEARCH Pattern 2 (verified). Never implement `MarshalJSON` on params. `shared.Date`/`Nullable`/`Timestamp` fields use `omitzero`; AP create flags plain `bool` without `omitempty`; update uses `*bool`.

### `customers/list.go`, `kyclinks/list.go` (service, iterator)

**Analog:** `internal/pagination/pagination.go:26-31,67` (`All[T](ctx, limit, fetch, idOf)`, `Fail[T](err)`), query builders `internal/request/query.go` (`SetString`, `SetBool`, `SetCursorParams`). No service implements `All` yet — use RESEARCH Pattern 3 verbatim. `ListParams` embeds `shared.CursorParams`; returns `*shared.Page[T]`. APR-01 list has no `All`.

### `*/redact.go` (redaction)

**Top-level analog:** `webhook/redact.go:1-45`
```go
func (e Event) String() string {
	return "webhook.Event{ID: " + e.ID +
		", Category: " + string(e.Category) + ... + "}"
}
func (e Event) GoString() string { return e.String() }
func (e Event) Format(state fmt.State, verb rune) {
	text := e.String()
	if verb == 'v' && state.Flag('#') {
		text = e.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		...
	)
}
```
Apply to `Customer`, `AssociatedPerson`, `KYCLink`, ToS/KYC `Link`, `SimulateKYCApprovalResult` (ids/statuses only; never URLs, names, emails).

**Constant-redaction analog:** `shared/address.go:42-56`
```go
// Format writes shared.Address{[REDACTED]} for every verb and flag.
func (a Address) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedAddress)
}
func (a Address) String() string { return redactedAddress }
func (a Address) LogValue() slog.Value { return slog.StringValue(redacted) }
```
Apply to all params types and nested PII types (`IdentifyingInformation`, `Document`, `LivenessSelfie`, `PlaceOfBirth`, `AssociatedPersonRef`, `BusinessAssociatedPerson`). Value receivers.

### Tests

**Fake-server route test analog:** `exchangerates/exchangerates_test.go`
- Package `<pkg>_test`, route consts (lines 21-26: `routeGet = "GET /exchange_rates"`, fixture paths `sandbox/<pkg>/<name>.json`, `spec/<pkg>/<name>.json`).
- `newService` helper (lines 28-38):
```go
server := fakeserver.New(t, map[string]fakeserver.Route{routeGet: route})
client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
if err != nil {
	t.Fatalf("transport.New: %v", err)
}
return exchangerates.NewService(client), server
```
- `assertOneRequest` (lines 60-78): checks `server.Recorded()` method/path/RawQuery and absence of `Idempotency-Key` on GET. For POSTs assert the key is present; for bodiless routes use `fakeserver.Route{ExpectEmptyBody: true}`.
- RawJSON == fixture bytes check (lines 93-99) via `testkit.Path(t, "testdata", fixture)`.
- Local refusal table test (lines 128-160): `map[string]struct{...}` iterated with `slices.Sorted(maps.Keys(cases))`, assert `errors.AsType[*shared.ValidationError]` and `Field`, and zero recorded requests.
- Unauthorized test (line 170).

**Redaction test analog:** `webhook/redact_test.go:13-79` (`leakingOutputs` helper with sentinels; value/pointer/zero map; nested struct excluding `slog-json`; exact `String()` and `LogValue()` key-order checks) plus `exchangerates_test.go:182-201` (`TestRedactRate_RawNeverPrints` via `shared.AttachRawJSON`).

**Sandbox test analog:** `sandbox_gate_test.go:13-39`
```go
func TestSandboxExchangeRatesGet(t *testing.T) {
	key := sandboxtest.APIKey(t)
	client, err := New(key, WithSandbox())
	...
	t.Log("sandbox: GET /exchange_rates usd/mxn returned 200")
}
```
In service packages build via `sandboxtest.Client(t)` + `customers.NewService(client)`; writes call `sandboxtest.RequireWrite(t)`, keys from `sandboxtest.IdempotencyKey(t)`, emails from `sandboxtest.UniqueEmail(t)`. Log only status codes and ids.

### `internal/sandboxtest/approved.go` (test helper, cached)

**Analog:** `internal/sandboxtest/sandboxtest.go` — imports (lines 10-24, only `shared`, `internal/transport`, `internal/dotenv`, `internal/testkit` allowed — `imports_test.go:66`), `t.Helper()` first line, `t.Fatalf("sandbox test: %v", err)` error style (line 67), gate funcs `Client(t)` (64-71) and `RequireWrite(t)` (76-81). Escape the id with `url.PathEscape` (not `internal/request`). Use `sync.OnceValues`, `context.WithTimeout(context.Background(), timeout)` reusing the `timeout` const (line 38); no `t.Fatal` inside the once function (RESEARCH Pattern 5). Offline test: `internal/sandboxtest/sandboxtest_test.go` style + `fakeserver` routes.

### `internal/request/request.go` (R1 fix)

Edit `PathSegment` (lines 16-21) in place, keeping the "error never contains value" rule:
```go
if strings.TrimSpace(value) == "" || value == "." || value == ".." {
	return "", &shared.ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
}
```
Add a `strings.Contains(value, "/")` refusal; extend `internal/request/request_test.go`.

### `internal/cmd/scrubfixtures/scrub.go` (scrub rules)

Extend `keptKeys` (lines 14-20) / `keptSuffixes` (line 23); a parent-aware rule is needed for endorsement `name`. Message scrubbing regexes at lines 25-33 (extend for R5 names). Tests: `scrub_test.go` `TestScrubKeepsAllowlistAndReplacesPII` (line 25), `TestScrubMessage` (line 70).

### `fixtures_leak_test.go`

`leakAllowances` (line 25) is `[]leakAllowance{}`; entries are `{file, pattern, reason}` with `file` relative to `testdata/` (struct lines 16-22). Safe email domains `example.invalid`, `example.com` (line 36).

### Docs

- `docs/CONTRACT-DECISIONS.md`: append-only, next id **CD-32**; columns as in existing rows (`| CD-n | topic | spec says | sandbox shows | SDK behaviour |`). Amend CD-5 by a new correcting row, never editing it.
- `docs/SCHEMA-MAP.md` rows CU-1..9, AP-1..8, KL-1..3: update method names when chosen.
- `CHANGELOG.md` `## [Unreleased]` → `### Added`: one sentence per requirement ending `(REQ-ID).`

## Shared Patterns

### Errors
**Source:** `exchangerates/exchangerates.go:52-57`, `internal/request/request.go:18`
Local failures are `*shared.ValidationError{Field, Message}` before any I/O; message never contains the value. Transport errors are returned unwrapped (`return nil, err`).

### Paths and queries
**Source:** `internal/request/request.go`, `internal/request/query.go`
Every id goes through `request.PathSegment(field, id)`; no `fmt.Sprintf`/`url.JoinPath`.

### Redaction
**Source:** `webhook/redact.go`, `shared/address.go`; tests `webhook/redact_test.go`, `internal/testkit/redact.go`
Every PII-bearing type, params included.

### Raw bytes
**Source:** `exchangerates.Rate` embeds `shared.Raw`; transport attaches automatically (`internal/transport/send.go` ~98-104).

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `customers/list.go` `All`, `kyclinks/list.go` `All` | service | iterator | No service uses `pagination.All` yet; use RESEARCH Pattern 3 and `internal/pagination/pagination_test.go` for test style |
| Sealed `CreateParams`/`UpdateParams` + `createBody()` | model | transform | New technique; RESEARCH Pattern 2 (verified on 1.26/1.27) |
| `sync.OnceValues` cache in sandboxtest | test helper | cached | No cached helper exists; RESEARCH Pattern 5 |

## Metadata

**Analog search scope:** `exchangerates/`, `webhook/`, `shared/`, `internal/{request,pagination,sandboxtest,transport,cmd/scrubfixtures}/`, root tests, `docs/`, `CHANGELOG.md`
**Files scanned:** ~25
**Pattern extraction date:** 2026-12-04
