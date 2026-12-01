# Phase 1: Foundations - Pattern Map

**Mapped:** 2026-12-01
**Files analyzed:** ~45 new files (greenfield repo)
**Analogs found:** 31 / 45 (all in sibling `/Users/massi/Projects/ambulando/yellowcard-sdk`, verified git-tracked with `git ls-files`)

Analog paths below are relative to `/Users/massi/Projects/ambulando/yellowcard-sdk/` (abbreviated `YC/`). The sibling module path is `github.com/ambulando/yellowcard-sdk`; replace it with `github.com/massigerardi/bridge-sdk` and every `yellowcard:` error prefix with `bridge:`.

**Rule for every port:** the sibling is the shape, not the contract. Each "DELTA" line below is a place where copying verbatim is a bug (RESEARCH Pitfall 2).

## File Classification

| New file (Bridge repo) | Job | Role | Data flow | Closest analog (YC/) | Match |
|---|---|---|---|---|---|
| `go.mod` | FND-01/05 | config | - | `go.mod` | exact (but see Pitfall 1) |
| `.golangci.yml` | FND-01 | config | - | none tracked; use STACK.md config | no analog |
| `.github/workflows/ci.yml` | FND-01 | config | - | none tracked | no analog |
| `CHANGELOG.md`, `doc.go` | FND-01 | docs | - | `CHANGELOG.md`, package comment in `yellowcard.go:1-22` | exact |
| `AGENTS.md` | FND-02 | docs | - | `AGENTS.md` | exact (template) |
| `internal/testkit/root.go` | FND-02 | test utility | file-I/O | `internal/testkit/root.go` | exact, copy verbatim |
| `imports_test.go` | FND-02 | test | transform | none (AGENTS.md rule only) | no analog |
| `spec/bridge-openapi.json`, `spec/README.md` | SPEC-01 | data/docs | - | none | no analog |
| `docs/SCHEMA-MAP.md` | SPEC-01 | docs (machine-parsed) | - | `docs/GAP-REPORT.md` (role only) | partial |
| `internal/schemamap/` | SPEC-01 | utility | transform (parse) | none | no analog |
| `docs/CONTRACT-DECISIONS.md` | SPEC-02 | docs | - | `docs/CONTRACT-DECISIONS.md` | exact (table format + rules header) |
| `internal/cmd/specdrift/` | SPEC-03 | CLI tool | batch/file-I/O | none | no analog |
| `shared/errors.go` | FND-04 | model + predicates | - | `shared/errors.go` | role-match, heavy deltas |
| `shared/recovery.go` | FND-04 | model | - | `shared/recovery.go` | exact (`UnreadableResponseError`) |
| `internal/transport/apierror.go` | FND-04 | decoder | transform | `internal/transport/apierror.go` | role-match, heavy deltas |
| `shared/amount.go` | FND-05 | value type | transform | `shared/amount.go` | role-match, encoding inverted |
| `shared/timestamp.go` | FND-05 | value type | transform | `shared/timestamp.go` | near-exact + MarshalJSON |
| `shared/{date,nullable,idempotency}.go` | FND-05 | value type | transform | none | no analog |
| `internal/request/request.go`, `query.go` | FND-07 | utility | transform | `internal/request/request.go`, `listquery.go` | exact / role-match |
| `shared/enums.go`, `shared/address.go` | FND-06 | model | - | `shared/enums.go`, `shared/details.go` | exact (style) |
| `internal/transport/client.go` | FND-03 | service (HTTP) | request-response | `internal/transport/client.go` | role-match, deltas |
| `internal/transport/redact.go` | FND-03/10 | formatter | - | `internal/transport/redact.go` | exact |
| `bridge.go`, `options.go`, `redact.go`, `version` const | FND-03 | root client | - | `yellowcard.go`, `options.go`, `redact.go` | role-match (drop base URL) |
| `internal/transport/{policy,send,verbs}.go` | FND-08/09 | middleware/choke point | request-response | `internal/transport/client.go:74-166` (`Do`, verbs) | partial (no policy table in sibling) |
| `internal/testkit/redact.go` | FND-10 | test utility | - | `internal/testkit/redact.go` | exact + more verbs |
| `internal/fakeserver/` | FND-11 | test server | request-response | `internal/fakeserver/fakeserver.go` | role-match, rules replaced |
| `internal/cmd/scrubfixtures/`, leak-scan test | FND-11 | CLI / test | batch | none | no analog |
| `testdata/errors/*.json`, `testdata/README.md` | FND-11 | fixtures | - | `testdata/spec/*` convention (AGENTS.md "Fake server and fixtures") | partial |
| `internal/dotenv/dotenv.go` | FND-12 | utility | file-I/O | `internal/dotenv/dotenv.go` | exact, rename prefix |
| `internal/sandboxtest/sandboxtest.go` | FND-12 | test utility | - | `internal/sandboxtest/sandboxtest.go` | role-match (env names, no base URL) |
| `.env.test.example` | FND-12 | config | - | `.env.test.example` | exact, rename vars |
| `shared/page.go`, `shared/cursor.go`, `internal/pagination/` | FND-13 | model / iterator | streaming (lazy) | none (sibling uses offset `startAt`) | no analog |
| 12 stub packages `<pkg>/<pkg>.go` | FND-14 | service | - | `referencedata/referencedata.go` | exact |
| `wiring_test.go` | FND-14 | test | - | `wiring_test.go` | exact |
| `do.go`, `client_do_test.go` | FND-15 | root API | request-response | `yellowcard.go:82-90`, `client_do_test.go` | role-match |
| `shared/raw.go` | FND-16 | model | - | none (sibling has no raw accessor) | no analog; use RESEARCH Pattern 1 |
| `exchangerates/{exchangerates,rate}.go` | FX-01 | service | request-response | `referencedata/rates.go` | exact role |
| `sandbox_gate_test.go` | FX-01 | sandbox test | request-response | `sandbox_gate_test.go` | exact |

## Pattern Assignments

### `go.mod` (FND-01, then FND-05)
**Analog:** `YC/go.mod`
```
module github.com/ambulando/yellowcard-sdk

go 1.26

require github.com/shopspring/decimal v1.6.0
```
- DELTA (Pitfall 1): FND-01 writes the `go 1.26` directive only. FND-05 adds the `require` and the two `go.sum` lines quoted in RESEARCH §Standard Stack. No `toolchain` line.

### `internal/testkit/root.go` (FND-02): copy verbatim
**Analog:** `YC/internal/testkit/root.go` lines 15-44 (`Root()` walks up to `go.mod`; `Path(t, elem...)`). Only change the package doc (lines 1-5) to list Bridge helpers.

### `AGENTS.md` (FND-02)
**Analog:** `YC/AGENTS.md`. Keep its section order: What this is (l.8), Setup (l.24), Validation commands (l.32), Architecture rules (l.54), Naming grammar (l.106), Code style (l.124), Testing rules (l.140), Fake server and fixtures (l.162), Definition of Done (l.194), Git rules (l.207).
- DELTA: sandbox commands use `BRIDGE_SANDBOX=1` / `BRIDGE_SANDBOX_WRITE=1`, `BRIDGE_API_KEY`.
- DELTA: remove "base URL" and "Sign the request" rules (YC l.76-87); add policy table / `Send` choke point, keyless allowlist, simulate refusal, `Content-Type` always.
- DELTA: AGENTS.md fixture rules must state the D-11 leak-scan rule and the D-09 scrub tool; drop "Signing vectors" (YC l.173) and "RefSign" (YC l.185).
- DELTA: route expectations declared per route, not a central table (RESEARCH Pattern 5).

### `docs/CONTRACT-DECISIONS.md` (SPEC-02)
**Analog:** `YC/docs/CONTRACT-DECISIONS.md` lines 1-7: a "Spec source" paragraph, a "Rules" paragraph (stable IDs, never renumbered; allowed Sandbox-verified values `no`, `n/a (offline behaviour)`, `yes (YYYY-MM-DD, <req>)`), then a table:
```
| ID | Topic | Sources | Chosen SDK behaviour | Sandbox-verified | Verified by |
```
Reuse sibling CD-7 (redirects refused, 3xx → APIError), CD-16 (StatusCode from HTTP only), CD-18 (10 MiB cap) wording as the template for the Bridge equivalents. Seed rows from RESEARCH §CONTRACT-DECISIONS seed list.

### `shared/errors.go` (FND-04)
**Analog:** `YC/shared/errors.go`

Predicate helpers to copy (lines 89-99), already on `errors.AsType`:
```go
func hasStatus(err error, statuses ...int) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && slices.Contains(statuses, apiErr.StatusCode)
}

func hasCode(err error, code string) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.Code == code
}
```
Predicate godoc style (lines 68-75): state status, overlap, and "check X first".

`ValidationError` (lines 38-48): copy as-is, prefix `bridge:`.

DELTAS:
- Fields per D-04: add `Location`, `Fields []string`, `FieldReasons map[string]string`, `RequestID`, `RetryAfter time.Duration`. No `Source`.
- `Error()` (YC line 34-36 includes `e.Message`): Bridge drops the message, adds request id and field names (D-06): `bridge: POST /transfers: HTTP 400 invalid_parameters (request req_abc) fields=amount,currency`.
- Add `GoString` and `LogValue` that omit `Message`, `FieldReasons`, `RawBody` (D-05). Sibling has neither.
- Predicates (D-07): `IsNotFound`, `IsUnauthorized`, `IsForbidden` (copy), `IsConflict`, `IsRateLimited` (429), `IsValidation`, `IsIdempotencyConflict` (422 + Code `Bad Idempotency Key`), `IsDeveloperLimitsExceeded` (403 + code, volume limit, check before `IsForbidden`), `IsServerError` (5xx). Drop `IsInvalidState`/`IsExpired`.
- Add sentinels (D-08): `ErrSandboxOnly`, `ErrIdempotencyKeyRequired`, `ErrIdempotencyKeyNotAllowed`, `ErrKeyHostMismatch`, `ErrAPIKeyRequired`, `ErrResponseTooLarge` (plus `ErrCursorStalled` for FND-13). No sibling analog; plain `errors.New("bridge: ...")`.

Test analog: `YC/shared/errors_test.go` lines 10-28 (`TestAPIError_Error` asserts contains / not-contains). DELTA: assert `Message` is **absent** (sibling asserts it present).

### `shared/recovery.go` (FND-04)
**Analog:** `YC/shared/recovery.go` lines 11-31: `UnreadableResponseError{StatusCode int; Err error}` with `Error()` and `Unwrap()` returning the wrapped error. Copy. Whether to port `ShouldLookUpBeforeResubmit` (lines 54-85) is out of FND-04 scope unless REQUIREMENTS lists it; do not add speculatively.

### `internal/transport/apierror.go` (FND-04)
**Analog:** `YC/internal/transport/apierror.go` (23 lines):
```go
func newAPIError(method, path string, status int, rawBody []byte) *shared.APIError {
	apiErr := &shared.APIError{StatusCode: status, RawBody: rawBody, Method: method, Path: path}
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		return apiErr
	}
	...
```
Keep: status from HTTP only; non-JSON body still yields `*APIError`.
DELTAS: signature takes `http.Header` (for `X-Request-Id`, `Retry-After`); envelope must accept the 9 shapes in RESEARCH Pattern 3 (`error` fallback for `Code`, `errors[0]`, top-level `location`/`name`, `source.key` as string or object via `json.RawMessage`); add `parseRetryAfter(value string, now time.Time)` using `http.ParseTime`. Keep under 300 lines; split envelope parsing helpers if needed.

### `shared/amount.go` (FND-05)
**Analog:** `YC/shared/amount.go`. Copy: type `Amount struct{ decimal.Decimal }`, `maxAmountExponent` guard (lines 11-14, 53-55), null → zero, error prefix style.
DELTAS (encoding is inverted):
```go
// YC lines 30-34: bare number, Normalize() drops scale. DO NOT COPY.
func (a Amount) MarshalJSON() ([]byte, error) {
	normalized := a.Normalize()
	places := max(0, -normalized.Exponent())
	return []byte(normalized.StringFixed(places)), nil
}
```
Bridge: **quoted string, no Normalize**, `StringFixed(max(0, -a.Exponent()))` so `"1.50"` round-trips. Decode: Bridge spec types amounts as strings; accepting a bare number too is harmless but record it. `""` stays a decode error (STACK Pattern 1). Never `omitzero`; optional is `*Amount` + `omitempty`. Tests compare with `.Equal()`.

### `shared/timestamp.go` (FND-05)
**Analog:** `YC/shared/timestamp.go` lines 15-71: `UnmarshalJSON` handling null, quoted RFC 3339 Nano, Unix ms number or numeric string; helpers `isUnixMillis`, `parseUnixMillis`. Copy decode path.
DELTA: sibling has **no** `MarshalJSON` (it relies on embedded `time.Time`). Add `MarshalJSON` emitting `t.UTC().Format(time.RFC3339Nano)` quoted; zero handling per CONTRACT-DECISIONS. Don't assert JSON error text in tests.

### `shared/{date,nullable,idempotency}.go` (FND-05): no analog
Use RESEARCH: `IdempotencyKey` named `string` with `Valid()` (non-blank after TrimSpace, no control chars), plus `Format(fmt.State, rune)` and `LogValue` printing `[REDACTED]` (RESEARCH Pattern 2). `Nullable[T]` and `Date` follow RESEARCH FND-05 notes.

### `internal/request/request.go` (FND-07)
**Analog:** `YC/internal/request/request.go` lines 14-23, copy:
```go
func PathSegment(field, value string) (string, error) {
	if value == "" || value == "." || value == ".." {
		return "", &shared.ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
	}
	return url.PathEscape(value), nil
}
```
`EnumViolations` (lines 25-39) only if a Phase 1 caller needs it (FX-01 `from`/`to` may). `query.go`: follow `YC/internal/request/listquery.go` lines 25-50 (`url.Values`, set only non-zero fields). DELTA: sibling `listquery.go` imports `transport` for `TimestampLayout`; Bridge ms query params use `strconv.FormatInt(t.UnixMilli(), 10)` and `request` must not import `transport` if that breaks import direction.

### `shared/enums.go`, `shared/address.go` (FND-06)
**Analog:** `YC/shared/enums.go` lines 3-41: open-set `type Status string`, godoc "It is an open set: unknown values decode unchanged and are never normalized. Values come from …", constants prefixed with type.
DELTA: add `IsKnown()` (switch over constants), which the sibling lacks. Seed list from RESEARCH Pattern 9. `Address` is PII: add redaction methods (FND-10). `YC/shared/details.go` is the struct-style analog for `Address`.

### `internal/transport/client.go` (FND-03)
**Analog:** `YC/internal/transport/client.go`

Copy (lines 30-56, 68-72): credentials behind a pointer, client copy, redirect refusal:
```go
type Client struct {
	credentials *credentials
	baseURL     string
	http        *http.Client
}
type credentials struct { apiKey string; secretKey string }

func New(apiKey, secretKey, baseURL string, sender *http.Client) *Client {
	httpCopy := *sender
	httpCopy.CheckRedirect = refuseRedirect
	...
}
func refuseRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
```
Copy body cap (lines 27-28, 135-146) `io.LimitReader(body, maxResponseBytes+1)` + length check, but return `shared.ErrResponseTooLarge` (wrapped) instead of `fmt.Errorf`. Copy `statusMayBeProcessed` (129-133) for `UnreadableResponseError`.
DELTAS:
- `New(apiKey string, sandbox bool, hc *http.Client) (*Client, error)`: **no baseURL parameter**; host chosen from the bool (`https://api.sandbox.bridge.xyz/v0` / `https://api.bridge.xyz/v0`). Guard: blank key → `ErrAPIKeyRequired`; `sandbox != strings.HasPrefix(key, "sk-test")` → `ErrKeyHostMismatch`.
- `credentials{apiKey string}` only; header `Api-Key`, no HMAC (`auth.go` has no Bridge counterpart).
- UA `bridge-sdk-go/<Version>` (sibling lines 20-25).
- `Content-Type: application/json` on **every** request (sibling sets it only for non-empty bodies, line 94-96).
- `*url.Error` from `hc.Do`: copy, strip query from `URL`, wrap (sibling wraps raw at line 104-106).

### `internal/transport/{policy,send,verbs}.go` (FND-08/09/15/16)
**Partial analog:** `YC/internal/transport/client.go` lines 76-127 (`Do`: marshal once, build, send once, read capped, ≥300 → APIError, unmarshal) and verbs lines 148-166 (`Get/Post/Put/Delete` one-liners).
DELTAS: `Send(ctx, Request{Method, Path, Query, Body, IdempotencyKey}, out)` with the 7-step policy order in RESEARCH §System Architecture Diagram; verbs `Get/Post/PostBodiless/PostKeyless/Put/Delete` (typed-nil trap → `PostBodiless` sends `http.NoBody`); keyless regex `^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$` matched on escaped path; simulate rule on unescaped lower-cased segments; after decode call `shared.AttachRawJSON(out, body)`. Put the `isReplayable` / no-retry note on `Send`.

### `internal/transport/redact.go`, root `redact.go` (FND-03/10)
**Analog:** `YC/internal/transport/redact.go` lines 5-17 and `YC/redact.go` lines 5-22:
```go
const redactedValue = "[REDACTED]"
func (c Client) String() string { return fmt.Sprintf("transport.Client{baseURL: %q, apiKey: %s, ...}", c.baseURL, redactedValue, ...) }
func (c Client) GoString() string { return c.String() }
```
Value receivers, safe on zero value. DELTA: print `sandbox: true/false` instead of `baseURL`; add `LogValue`. Root `Client.String` reads sandbox flag through `c.http` nil-safely as YC `redact.go:11-14` does.

### `internal/testkit/redact.go` (FND-10)
**Analog:** `YC/internal/testkit/redact.go` lines 15-29 (`RedactionOutputs` map of formatter name → output, slog text + JSON handlers).
DELTA (RESEARCH Pattern 2): add `%q`, `%x`, `%d`; leak check searches sentinel as text, lowercase hex, and space-separated decimal bytes. Sentinel constants: Bridge key-shaped, e.g. `sk-test-redact-SENTINEL`.

### Root `bridge.go`, `options.go` (FND-03, FND-14)
**Analog:** `YC/yellowcard.go` lines 43-80 and `YC/options.go` lines 10-47:
```go
type Client struct {
	http          *transport.Client
	ReferenceData *referencedata.Service
	...
}
func New(apiKey, secretKey string, opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, o := range opts { o(cfg) }
	...
	if cfg.httpClient == nil { return nil, errors.New("yellowcard: HTTP client must not be nil") }
	hc := transport.New(...)
	c := &Client{http: hc}
	c.ReferenceData = referencedata.NewService(hc)
	...
}
```
```go
const defaultTimeout = 30 * time.Second
type config struct { baseURL string; httpClient *http.Client }
type Option func(*config)
func WithHTTPClient(hc *http.Client) Option { return func(c *config) { c.httpClient = hc } }
```
DELTAS: **delete `WithBaseURL`, `validateBaseURL`, `isLoopbackHost`, `DefaultBaseURL`/`SandboxBaseURL` exports** (YC options.go 28-79). `config{sandbox bool; httpClient}`; `WithSandbox()` sets the bool. `New(apiKey string, opts...)` returns the transport guard errors. 12 service fields wired in FND-14. Package doc follows YC `yellowcard.go:1-22` (usage block + `new(false)` note).

### 12 stub service packages (FND-14)
**Analog:** `YC/referencedata/referencedata.go` (19 lines):
```go
// Package referencedata covers the Reference Data section of ... Integrators reach it through
// yellowcard.Client.ReferenceData.
package referencedata

import "github.com/ambulando/yellowcard-sdk/internal/transport"

type Service struct{ client *transport.Client }

func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
```
Copy shape exactly for `customers`, `associatedpersons`, `kyclinks`, `externalaccounts`, `wallets`, `virtualaccounts`, `transfers`, `liquidationaddresses`, `staticmemos`, `prefundedaccounts`, `exchangerates`, `webhooks` (names per ARCHITECTURE.md). The field name `client` matters: `wiring_test.go` reads it by reflection.

### `wiring_test.go` (FND-14)
**Analog:** `YC/wiring_test.go` lines 8-19 and 82-87:
```go
if unexportedField(client.Receives, "client").Pointer() != reflect.ValueOf(client.http).Pointer() {
	t.Error("Receives does not share the client's transport")
}
func unexportedField(service any, name string) reflect.Value {
	return reflect.ValueOf(service).Elem().FieldByName(name)
}
```
DELTA: make it table-driven over the 12 services (sibling repeats per service); `New` needs a valid `sk-test...` key + `WithSandbox()` because of the guard. Skip `checkPayoutCoreWiring` (Yellow Card only).

### `do.go`, `client_do_test.go` (FND-15)
**Analog:** `YC/yellowcard.go` lines 82-90 (`Do` delegates to transport, godoc lists rules: path must start with `/`, escaped segments, never retries).
DELTA: signature open (RESEARCH Open Question 1: `Do(ctx, method, path, body, idempotencyKey, out)` vs `Do(ctx, RawRequest, out)`); must go through `transport.Send` so every policy applies, and run `checkPath` on the caller's path. Test analog `YC/client_do_test.go`.

### `exchangerates/{exchangerates,rate}.go` (FX-01)
**Analog:** `YC/referencedata/rates.go` lines 10-57:
```go
const pathRates = "/business/rates"

type Rate struct {
	Buy       shared.Amount    `json:"buy"`
	...
	UpdatedAt shared.Timestamp `json:"updatedAt"`
}
func (p RateListParams) values() url.Values { ... set only non-empty ... }
func (s *Service) ListRates(ctx context.Context, params RateListParams) ([]Rate, error) {
	path := pathRates
	if query := params.values().Encode(); query != "" { path += "?" + query }
	...
	if err := s.client.Get(ctx, path, &resp); err != nil { return nil, err }
```
DELTAS: path `/exchange_rates`; query passed as `url.Values` to `Send` (not string-appended); `Rate` embeds `shared.Raw` (D-01) and has `MidmarketRate`, `BuyRate`, `SellRate shared.Amount`, `UpdatedAt shared.Timestamp` (snake_case tags, RFC 3339 string); return `*Rate`; validate `from`/`to` → `*ValidationError` before network.

### `sandbox_gate_test.go` (FX-01)
**Analog:** `YC/sandbox_gate_test.go` lines 13-38: `sandboxtest.Credentials(t)` then `New(..., WithSandbox())`, table of subtests, `t.Context()`.
DELTA: one credential (`sandboxtest.APIKey(t)`), call `client.ExchangeRates.Get(t.Context(), usd, mxn)` and assert positive `Amount`s and non-zero `UpdatedAt` (no exact values).

### `internal/dotenv/dotenv.go` (FND-12): copy verbatim
**Analog:** `YC/internal/dotenv/dotenv.go` (50 lines): env wins (`os.LookupEnv`), split at first `=` via `strings.Cut`, errors name path and line number never text. Only change prefix `yellowcard: dotenv:` → `bridge: dotenv:`. Port `dotenv_test.go` too.

### `internal/sandboxtest/sandboxtest.go` (FND-12)
**Analog:** `YC/internal/sandboxtest/sandboxtest.go` lines 28-75:
```go
if os.Getenv("YC_SANDBOX") != "1" { t.Skip("sandbox test: set YC_SANDBOX=1 ...") }
if err := dotenv.Load(EnvTestPath(t)); err != nil && !errors.Is(err, fs.ErrNotExist) { t.Fatalf(...) }
...
func RequireWrite(t *testing.T) { if os.Getenv("YC_SANDBOX_WRITE") != "1" { t.Skip(...) } }
func UniqueSequenceID(t *testing.T) string { return "sdk-test-" + rand.Text() }
```
DELTAS: `BRIDGE_SANDBOX`, `BRIDGE_SANDBOX_WRITE`, `BRIDGE_API_KEY`; single key; **no `baseURL` const**: `Client(t)` calls `transport.New(key, true, &http.Client{Timeout: 30*time.Second})` and fails on guard error; `UniqueSequenceID` → `IdempotencyKey(t)` returning `shared.IdempotencyKey("sdk-test-" + rand.Text())`; add the email helper from FND-12. `.env.test.example`: copy `YC/.env.test.example` header comments, rename vars.

### `internal/fakeserver/` (FND-11)
**Analog:** `YC/internal/fakeserver/fakeserver.go`. Copy structure: `Route`, `Request` record (lines 39-45), `Server` with mutex-guarded `requests` (51-57), `NewHandler(report, routes)` (61-63), route key `METHOD /escaped/path` (115), `readFixture` from module-root `testdata/` via `testkit.Root()` (138-144), `Recorded()` (147-151).
DELTAS:
- No `RefSign` / HMAC (lines 92-107, 153-167). Independent checks instead: `Api-Key == "sk-test-fake"`, UA prefix `bridge-sdk-go/`, `Content-Type` and `Accept` `application/json` on **every** request (inverts YC lines 111-113), `Idempotency-Key` rules with its own keyless regex copy, keyless POST empty body.
- `Route{Status, Fixture, Header http.Header, ExpectEmptyBody bool}` (per-route expectations).
- `New` returns an `*http.Client` whose RoundTripper asserts host `api.sandbox.bridge.xyz` + `/v0/`, clones the request, rewrites scheme/host to the `httptest.NewServer` URL; no base URL handed to `transport.New`. Strip `/v0` consistently when keying routes (decide and document).
Test analog: `YC/internal/fakeserver/fakeserver_test.go` (NewHandler with capturing `report`).

### Pre-FND-11 transport tests (FND-03/08)
Sibling `YC/internal/transport/client_test.go` lines 17-40 uses `httptest.NewServer` + base URL; not usable (no base URL here). Use an in-file `roundTripFunc` double per RESEARCH note.

## Shared Patterns

### Error prefix and wrapping
**Source:** every YC file (`fmt.Errorf("yellowcard: marshal request: %w", err)`, `client.go:85`). Apply `bridge: <context>: %w` everywhere; never echo keys, bodies or URLs with query.

### Credentials behind a pointer + value-receiver redaction
**Source:** `YC/internal/transport/client.go:30-44`, `YC/internal/transport/redact.go`. Apply to `transport.Client`, root `Client`, `Address`, `APIError`, `IdempotencyKey`. Add `LogValue` (sibling lacks it). Raw bytes use the double-pointer `rawHolder` (RESEARCH Pattern 1), with **no** formatter or JSON methods on embedded `shared.Raw`.

### Open-set enums
**Source:** `YC/shared/enums.go:3-41`. Named string type, type-prefixed constants, godoc citing spec schema; Bridge adds `IsKnown()`.

### Service shape
**Source:** `YC/referencedata/referencedata.go`. `type Service struct{ client *transport.Client }` + `NewService`. Methods take `ctx` first.

### Fixtures from module root
**Source:** `YC/internal/testkit/root.go` + `YC/internal/fakeserver/fakeserver.go:138-144`. Fixtures are body-only bytes, served verbatim; never `json.Marshal(<sdk type>)` in a handler.

### Sandbox gating
**Source:** `YC/internal/sandboxtest/sandboxtest.go:37-68`. Env gate, `t.Skip`, `.env.test` optional, `-count=1`.

## No Analog Found

| File | Role | Data flow | Use instead |
|---|---|---|---|
| `shared/raw.go` | model | - | RESEARCH Pattern 1 (verified code) |
| `shared/page.go`, `shared/cursor.go`, `internal/pagination/` | model / iterator | lazy streaming | RESEARCH Pattern 8; STACK Pattern 5 |
| `shared/{date,nullable,idempotency}.go` | value types | transform | RESEARCH FND-05 / Pattern 2 |
| `internal/transport/policy.go` | middleware | request-response | RESEARCH Pattern 4 + diagram |
| `internal/schemamap/`, `docs/SCHEMA-MAP.md` | parser / docs | transform | RESEARCH Pattern 6 |
| `internal/cmd/specdrift/` | CLI | batch | RESEARCH Pattern 6 (`run(args, stdout, stderr, fetch) int`) |
| `internal/cmd/scrubfixtures/`, leak-scan test | CLI / test | batch | RESEARCH Pattern 7 |
| `.golangci.yml`, `.github/workflows/ci.yml` | config | - | STACK.md (sibling has none tracked) |
| `imports_test.go` | test | - | AGENTS.md import-direction rule; `go list -deps` or `go/parser` walk |
| `spec/*` | data | - | copy `.planning/research/bridge-openapi.json` byte-identical |

## Metadata
**Analog search scope:** `/Users/massi/Projects/ambulando/yellowcard-sdk/` (root, `shared/`, `internal/*`, `referencedata/`, `docs/`, `AGENTS.md`). Bridge repo has no Go code.
**Files scanned:** ~30
**Pattern extraction date:** 2026-12-01
