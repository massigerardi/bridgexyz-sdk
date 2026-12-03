# Phase 2: Inbound Webhooks - Pattern Map

**Mapped:** 2026-12-03
**Files analyzed:** 20 (new and modified)
**Analogs found:** 15 / 20 (the crypto core, handler and webhooktest have no in-repo analog; use RESEARCH.md code examples)

All analog paths below are git-tracked (`git ls-files` checked).

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `webhook/doc.go` | package doc | n/a | `webhooks/webhooks.go` (lines 1-4) | exact (mirror cross-reference) |
| `webhook/key.go` (`ParsePublicKey`) | utility | transform | none (RESEARCH §Code Examples "ParsePublicKey") | none |
| `webhook/verifier.go` (Verifier, Option, WithTolerance, WithErrorHandler, sentinels, SignatureHeader, DefaultTolerance) | config / constructor | n/a | `options.go` + `bridge.go:66-90` (functional options), `shared/errors.go:14-25` (sentinel block) | role-match |
| `webhook/signature.go` (parseHeader, signedDigest, verifyDigest, Verify, window) | service | transform (pure verify) | none (RESEARCH §Patterns) | none |
| `webhook/event.go` (Event, Category + consts + IsKnown, Action, ConstructEvent) | model | transform (decode) | `shared/enums.go:1-56` (open-set enum), `shared/timestamp.go` (field type) | role-match |
| `webhook/redact.go` (Event String/GoString/Format/LogValue) | model (redaction) | n/a | `redact.go:1-28` + `shared/errors.go` `APIError.Format`/`GoString` | exact |
| `webhook/decode.go` (`DecodeObject[T]`) | utility | transform | `shared/raw.go` `AttachRawJSON` (call site pattern) | partial |
| `webhook/handler.go` | middleware (http.Handler) | request-response | none (RESEARCH §Pattern: Handler) | none |
| `webhook/export_test.go` | test seam | n/a | none (standard Go idiom; RESEARCH Pitfall 1) | none |
| `webhook/*_internal_test.go` (package webhook: golden digest, parseHeader table, window) | test | file-I/O | `fixtures_leak_test.go` (testkit.Path + table), `redact_test.go` | role-match |
| `webhook/*_test.go` (package webhook_test: openssl vector, rotation, handler, redaction, DecodeObject) | test | request-response | `redact_test.go:17-65` (leakingOutputs/TestRedact*) | role-match |
| `webhook/webhooktest/webhooktest.go` | test helper (non-test package) | n/a | `internal/testkit/root.go` (t.Helper/t.Fatal helper style) | partial |
| `webhook/webhooktest/webhooktest_test.go` | test | file-I/O | `fixtures_leak_test.go` (testkit.Path) | role-match |
| `testdata/webhook/golden.json` | fixture | n/a | `testdata/errors/*.json` (leak-scanned fixture) | partial |
| `testdata/webhook/test_key.pem`, `openssl_body.json`, `openssl_vector.json` | fixture | n/a | same | partial |
| `.gitattributes` (add `testdata/webhook/** -text`) | config | n/a | existing line `CHANGELOG.md merge=union` | exact |
| `CHANGELOG.md` (one `[Unreleased]` line per WHK-0n) | docs | n/a | `CHANGELOG.md:25` | exact |
| `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md` (D-04/D-11 rewording) | docs | n/a | RESEARCH §Requirement and Roadmap wording changes | exact text provided |
| `imports_test.go`, `fixtures_leak_test.go` | test (unchanged, must stay green) | n/a | n/a | n/a |

## Pattern Assignments

### `webhook/doc.go`

**Analog:** `webhooks/webhooks.go` lines 1-4
```go
// Package webhooks covers the Webhooks group of the Bridge API: webhook
// endpoint management. Inbound webhook verification lives in package webhook.
// Integrators reach it through bridge.Client.Webhooks.
package webhooks
```
Mirror it: the first sentence of `package webhook` must name package `webhooks` (endpoint management). Add the dedup-on-`event_id` / "payload is a hint" guidance and the category -> SDK type table (RESEARCH §Event categories; name package + spec component, Go type names are [ASSUMED] until Phases 3-6).

---

### `webhook/verifier.go` (config / constructor)

**Analog:** `options.go` lines 11-23 and `bridge.go` lines 66-74
```go
// config collects the settings the options apply.
type config struct {
	sandbox    bool
	httpClient *http.Client
}

// Option configures a Client built by New.
type Option func(*config)

// WithSandbox sends every request to the Bridge sandbox instead of the live API.
func WithSandbox() Option {
	return func(cfg *config) { cfg.sandbox = true }
}
```
```go
func New(apiKey string, opts ...Option) (*Client, error) {
	cfg := &config{httpClient: &http.Client{Timeout: defaultTimeout}}
	for _, opt := range opts {
		opt(cfg)
	}
	httpTransport, err := transport.New(apiKey, cfg.sandbox, cfg.httpClient)
	if err != nil {
		return nil, err
	}
```
Apply: `type Option func(*Verifier)` (or a private config), defaults set before the loop (`tolerance: DefaultTolerance`, `now: time.Now`), validation after the loop (`tolerance <= 0`, zero keys, nil key -> error, fail closed, D-06/D-08). Nil-argument errors read like `internal/transport/client.go:54`: `errors.New("bridge: HTTP client must not be nil")`.

**Sentinel block analog:** `shared/errors.go` lines 14-25
```go
// Sentinel errors for local refusals. Each is returned before any I/O and can
// be matched with errors.Is. No message echoes an API key or its prefix.
var (
	// ErrSandboxOnly is returned when a sandbox-only (simulate) endpoint is
	// called on a live client.
	ErrSandboxOnly = errors.New("bridge: sandbox-only endpoint refused on a live client")
	...
)
```
Apply to `ErrMalformedHeader`, `ErrStaleTimestamp`, `ErrBadSignature` (and optionally `ErrInvalidEvent`, Pitfall 6). Messages start `bridge: webhook ...` (NOT `bridge webhook:` as ARCHITECTURE.md drafted).

---

### `webhook/event.go` (model, decode)

**Enum analog:** `shared/enums.go` lines 1-56
```go
// Currency is a lowercase fiat or crypto currency code such as "usd". It is
// an open set: unknown values decode unchanged and are never normalized, and
// IsKnown reports whether the SDK names the value. Values come from the spec
// schemas ...
type Currency string

// Currency codes the SDK names.
const (
	// CurrencyBRL is the Brazilian real.
	CurrencyBRL Currency = "brl"
	...
)

// IsKnown reports whether c is one of the Currency constants. The match is
// exact, so "USD" is not known.
func (c Currency) IsKnown() bool {
	switch c {
	case CurrencyBRL, CurrencyCOP, ...:
		return true
	default:
		return false
	}
}
```
Apply to `type Category string` with the 13 `Category<Name>` constants from spec `WebhookEventCategory` (RESEARCH §Event categories), each with a one-line doc comment; godoc cites the spec schema name.

**Field type:** `shared.Timestamp` (`shared/timestamp.go` lines 11-18) for `CreatedAt`; its errors never echo input. `Object`/`ObjectChanges` are `json.RawMessage`. ConstructEvent: `Verify` first, then `json.Unmarshal`; on decode error return a generic error, never wrap `json.SyntaxError` text.

---

### `webhook/redact.go` (redaction)

**Analog 1:** `redact.go` lines 11-28 (value receivers)
```go
// String returns bridge.Client{sandbox: <bool>, apiKey: [REDACTED]}. It never
// prints the API key and is safe on a zero Client.
func (c Client) String() string {
	return "bridge.Client{sandbox: " + strconv.FormatBool(c.http.Sandbox()) + ", apiKey: " + redacted + "}"
}

// GoString returns the same text as String, so %#v never prints the API key.
func (c Client) GoString() string {
	return c.String()
}

// LogValue returns a slog group with the sandbox flag and a redacted API key.
func (c Client) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("sandbox", c.http.Sandbox()),
		slog.String("api_key", redacted),
	)
}
```
**Analog 2 (Format):** `shared/errors.go` `APIError.Format` (file lines ~100-108)
```go
// Format writes GoString for %#v and Error for every other verb and flag, so
// no verb can print Message, FieldReasons or RawBody.
func (e APIError) Format(state fmt.State, verb rune) {
	text := e.Error()
	if verb == 'v' && state.Flag('#') {
		text = e.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}
```
Apply to `Event` (value receivers, so `Event`, `*Event` and a containing struct are all covered): show only ID, Category, Type, ObjectID, ObjectStatus. No restricted `MarshalJSON` (RESEARCH: Event is wire-encodable); godoc warns `json.Marshal` includes `Object`.

---

### `webhook/decode.go` (`DecodeObject[T]`)

**Analog:** `shared/raw.go` `AttachRawJSON`
```go
// AttachRawJSON stores a copy of data on target when target is a pointer to a
// type that embeds Raw, and reports whether it did. ...
func AttachRawJSON(target any, data []byte) bool {
	setter, ok := target.(rawSetter)
	if ok {
		setter.setRawJSON(data)
	}
	return ok
}
```
Apply: `var value T; if e == nil || len(e.Object)==0 || string(e.Object)=="null" -> error; json.Unmarshal(e.Object, &value) (generic error on failure); shared.AttachRawJSON(&value, e.Object); return value`. Ignore the bool return (non-Raw T is valid).

---

### `webhook/key.go`, `webhook/signature.go`, `webhook/handler.go`, `webhook/webhooktest/webhooktest.go`

No in-repo analog (first crypto / first `http.Handler` / first exported test helper). Use RESEARCH.md verbatim sketches:
- `ParsePublicKey`: RESEARCH §Code Examples "ParsePublicKey" (errors never echo the PEM).
- `signedDigest` / `verifyDigest`: RESEARCH §Pattern "digest-level verify" (shared by golden test and `Verify`, D-02).
- Window: `at.Before(now.Add(-tol)) || at.After(now.Add(tol))` — never `abs(now.Sub(at))` (overflow).
- Header parse: `strings.Cut` first `=`, skip parts without `=`, ignore unknown names, `t` digits only via `strconv.ParseInt`, `base64.StdEncoding.Strict()`, undecodable `v0` = non-verifying.
- Handler: RESEARCH §Pattern: Handler; `errors.AsType[*http.MaxBytesError]`; `reject` helper writes `http.StatusText(code)` only and calls the optional error handler.
- webhooktest: RESEARCH §Code Examples "webhooktest" (`sync.OnceValues`, `httptest.NewRequestWithContext(t.Context(), ...)` for `noctx`, panic message `bridge: webhooktest: ...`).

**Helper style analog for webhooktest:** `internal/testkit/root.go` lines 34-43
```go
// Path joins elem onto the module root and fails the test when the root
// cannot be found.
func Path(t testing.TB, elem ...string) string {
	t.Helper()
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(append([]string{root}, elem...)...)
}
```
Note webhooktest is non-test code: it must NOT import `internal/testkit` (imports_test.go allows only `webhook`, `shared`).

---

### Tests (`webhook/*_test.go`, `webhook/webhooktest/*_test.go`)

**Redaction test analog:** `redact_test.go` lines 17-58
```go
// leakingOutputs returns, in sorted order, the RedactionOutputs keys of value
// whose output contains any of secrets.
func leakingOutputs(value any, secrets ...string) []string {
	outputs := testkit.RedactionOutputs(value)
	var leaking []string
	for _, key := range slices.Sorted(maps.Keys(outputs)) {
		if slices.ContainsFunc(secrets, func(secret string) bool { return testkit.ContainsSecret(outputs[key], secret) }) {
			leaking = append(leaking, key)
		}
	}
	return leaking
}
...
	values := map[string]any{
		"value":   *client,
		"pointer": client,
		"nested":  struct{ C *Client }{C: client},
		"zero":    Client{},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], redactAPIKey); len(leaking) > 0 {
			t.Errorf("%s leaks the API key under %v", name, leaking)
		}
	}
```
Copy `leakingOutputs` into `webhook_test` (it is unexported per package). `TestRedactEvent` uses a sentinel string inside `Object` and `ObjectChanges`.

**Fixture loading:** `testkit.Path(t, "testdata", "webhook", "golden.json")` + `os.ReadFile` (raw bytes, no normalization), as in `fixtures_leak_test.go` (`scanLeaks(testkit.Path(t, "testdata"), ...)`).

**Package split (Pitfall 1):** `package webhook` tests may not import `webhooktest` (cycle). Golden digest, parseHeader table, window overflow tests go internal; handler/rotation/openssl/webhooktest tests go `package webhook_test` using `export_test.go`'s `SetClock`.

**Clock in tests:** `testing/synctest.Test` + `synctest.Wait` only (no `synctest.Sleep`).

---

### Fixtures `testdata/webhook/*`

Must pass `fixtures_leak_test.go` lines 38-45 with no allowlist entry:
```go
{name: "uuid", ...}, {name: "wallet address", pattern: `0x[0-9A-Fa-f]{40}`},
{name: "digit string", pattern: regexp.MustCompile(`"[0-9]{6,17}"`)},
```
- `t` only as a JSON number or inside the header string (a quoted `"<13 digits>"` trips "digit string").
- Synthetic body: non-UUID ids like `wh_test_event_0001`, no `0x`+40 hex, no quoted 6-17 digit strings, non-canonical key order/whitespace.
- golden.json: derived by a scratchpad program, never commit any value from the Blinx body (D-01).

### `.gitattributes`

Existing pattern:
```
# Every job appends one [Unreleased] line to CHANGELOG.md; union merge keeps both sides when jobs merge in parallel.
CHANGELOG.md merge=union
```
Add a commented line: `testdata/webhook/** -text` (signed bytes must not be CRLF-converted).

### `CHANGELOG.md`

Pattern (line 25): `- \`shared.Page[T]\`, ... with Bridge's stop rules (FND-13).` One line per WHK-0n under `[Unreleased]`.

## Shared Patterns

### Error messages
**Source:** `shared/errors.go` lines 14-25, `shared/amount.go:49-58`
**Apply to:** all `webhook` and `webhooktest` errors. Prefix `bridge:` (`bridge: webhook ...`, `bridge: webhooktest: ...`); never echo body, PEM, signature or JSON error text.

### Open-set enums
**Source:** `shared/enums.go` lines 1-56. **Apply to:** `Category`. `Type` stays a plain string; `Action()` strips `<Category>.`.

### Redaction
**Source:** `redact.go`, `shared/errors.go` Format/GoString, `internal/testkit/redact.go` (`RedactionOutputs`, `ContainsSecret`). **Apply to:** `Event`.

### Import layout
**Source:** `imports_test.go` lines 69-70: `"webhook": allowOnly("shared")`, `"webhook/webhooktest": allowOnly("webhook", "shared")`. Non-test files only.

### Go-version floor
No `synctest.Sleep`, `httptest.NewTestServer`, stdlib `uuid`. Use `errors.AsType`, `t.Context()`, `httptest.NewRequestWithContext`.

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `webhook/key.go` | utility | transform | first PEM/x509 code in repo |
| `webhook/signature.go` | service | transform | first RSA verification |
| `webhook/handler.go` | middleware | request-response | SDK has no server-side handler yet |
| `webhook/webhooktest/webhooktest.go` | exported test helper | n/a | first exported test-support package |
| `webhook/export_test.go` | test seam | n/a | no existing export_test.go |

Planner: use RESEARCH.md §Patterns and §Code Examples for these.

## Metadata

**Analog search scope:** repo root `*.go`, `shared/`, `internal/{testkit,transport}`, `webhooks/`, `testdata/`, `.gitattributes`, `CHANGELOG.md`
**Files scanned:** ~15
**Pattern extraction date:** 2026-12-03
