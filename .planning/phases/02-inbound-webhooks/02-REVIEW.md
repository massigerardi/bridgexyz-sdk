---
phase: 02-inbound-webhooks
reviewed: 2026-12-04T08:40:45Z
depth: standard
files_reviewed: 34
files_reviewed_list:
  - .gitattributes
  - .gitignore
  - AGENTS.md
  - CHANGELOG.md
  - docs/CONTRACT-DECISIONS.md
  - testdata/README.md
  - testdata/webhook/golden.json
  - testdata/webhook/openssl_body.json
  - testdata/webhook/openssl_vector.json
  - testdata/webhook/test_key.pub.pem
  - webhook/category.go
  - webhook/decode_test.go
  - webhook/decode.go
  - webhook/doc.go
  - webhook/event_test.go
  - webhook/event.go
  - webhook/export_test.go
  - webhook/freshness_test.go
  - webhook/golden_internal_test.go
  - webhook/handler_errors_test.go
  - webhook/handler_test.go
  - webhook/handler.go
  - webhook/key_test.go
  - webhook/key.go
  - webhook/negative_test.go
  - webhook/redact_test.go
  - webhook/redact.go
  - webhook/rotation_test.go
  - webhook/signature_internal_test.go
  - webhook/signature.go
  - webhook/verifier.go
  - webhook/verify_test.go
  - webhook/webhooktest/webhooktest_test.go
  - webhook/webhooktest/webhooktest.go
findings:
  critical: 0
  warning: 3
  info: 4
  total: 7
  necessity: 0
status: issues_found
---

# Phase 2: Code Review Report

**Reviewed:** 2026-12-04T08:40:45Z
**Depth:** standard
**Files Reviewed:** 34
**Status:** issues_found

## Summary

I reviewed the inbound `webhook` package, `webhook/webhooktest`, the signed fixtures and the docs and config changes for Phase 2 at standard depth. The cryptography is correct. The double hash, PKCS#1 v1.5, strict base64, the first-`=` split, multiple `v0` values, the 16-signature cap and the inclusive freshness boundary all match Bridge's scheme and the project's stack rules. Verification runs on raw bytes before any decode. No error text, response body or fmt/slog output carries the body, the signature or `event_object`. `go vet` and `go test -count=1` pass for `./webhook/...` and the root package. golangci-lint is not installed locally, so I did not run it.

To confirm the findings I ran two short throwaway probe tests (`webhook/zz_probe_test.go`, deleted straight after; `git status` shows no source change). They showed:

- A verified delivery whose `event_created_at` or `event_sequence` differs slightly from the spec's shape is rejected as `ErrInvalidEvent`.
- `WithTolerance(math.MaxInt64)` accepts `t=1`.
- A nil `*Verifier` panics.
- A 512-bit RSA key gets through `ParsePublicKey` and `NewVerifier`.

The keyless-Verifier 401 (`ErrNoKeys`) is the intended UAT-17 ruling. It is not reported as a defect.

The necessity rubric was applied. No necessity findings: the guards that look defensive are on a trust boundary (header parsing, signature cap, body cap), and `eventStatus`'s `default` branch is required by Go's switch-return form.

## Warnings

### WR-01: A verified delivery is rejected for the shape of fields the SDK does not need, which makes Bridge retry it until it gives up

**File:** `webhook/event.go:83-90` (fields at `webhook/event.go:29`, `:37`, `:46`)
**Issue:** `ConstructEvent` decodes the whole envelope with a strict `json.Unmarshal` into `Event`. A type mismatch in any field fails the authenticated delivery with `ErrInvalidEvent`, and `Handler` answers 400. That includes fields routing does not depend on: `event_sequence` (`int64`), `event_created_at` (`shared.Timestamp`, RFC 3339 or integer ms only) and `event_object_status` (`string`). Bridge treats any non-2xx as a failure and retries. If its real envelope differs from the spec in one of these fields, every event of that kind is refused on every retry and is lost. The probe showed `ErrInvalidEvent` for:

- `"event_sequence":"42"`
- `"event_sequence":4.2e1`
- `"event_created_at":""`
- `"event_created_at":"2026-01-01T00:00:00"` (no zone)
- `"event_created_at":"2026-01-01 00:00:00"`

Two things make this worse:

- **No real envelope is tested.** No test decodes a real Bridge envelope. `golden.json` withholds the body and only proves `verifyDigest`. `openssl_body.json` is synthetic and written to the spec (`testdata/README.md:122`). The tolerant-decode rule in the stack research ("one bad field must not fail a whole list decode", CLAUDE.md "Stack Patterns by Variant") is therefore untested exactly where an outage costs the most.
- **The error handler gets no cause.** The decoder error is dropped for PII reasons, so the error handler sees only `ErrInvalidEvent`, and integrators cannot tell which field broke.

**Fix:** Make only `event_id` load-bearing. Decode the non-essential fields tolerantly, so a bad shape gives a zero value instead of failing the event. For example, decode them in a second pass with per-field `json.RawMessage`:

```go
type envelope struct {
	Event
	Sequence  json.RawMessage `json:"event_sequence"`
	CreatedAt json.RawMessage `json:"event_created_at"`
	ObjectStatus json.RawMessage `json:"event_object_status"`
}
// unmarshal into envelope (fails only on non-object / bad core fields),
// then best-effort json.Unmarshal each RawMessage into the Event field,
// ignoring its error.
```

Also add an `ErrInvalidEvent` cause that names the failing field (never its value), plus a scrubbed real Bridge envelope fixture (D-09) that goes through `ConstructEvent`. Alternatively, record a CD row stating that the strict decode is deliberate.

### WR-02: A nil `*Verifier` panics, although the API promises to fail closed with `ErrNoKeys`

**File:** `webhook/signature.go:36-38`, `webhook/handler.go:39-46`, `webhook/handler.go:69-71`
**Issue:** `NewVerifier` returns `nil` on every error path (`webhook/verifier.go:104`, `:107`, `:118`). Ignoring that error (`v, _ := webhook.NewVerifier(keys)` with an empty key list read from config) gives a nil `*Verifier`. In that case:

- `v.Verify` dereferences `v.keys`. The probe showed `runtime error: invalid memory address or nil pointer dereference`.
- `v.Handler(fn)` builds without complaint and then panics on the first request, inside `Verify` or, for non-POST, in `reject` at `v.errorHandler`.

`net/http` recovers the panic, logs a stack trace and drops the connection. So the 401 and `WithErrorHandler` reporting that plan 02-09 just added for a keyless Verifier are skipped in the most likely way a Verifier ends up keyless. The docs only cover the zero `Verifier{}`.
**Fix:** Treat a nil receiver like the zero Verifier:

```go
func (v *Verifier) Verify(header string, body []byte) error {
	if v == nil || len(v.keys) == 0 {
		return ErrNoKeys
	}
	...
}

func (v *Verifier) reject(w http.ResponseWriter, r *http.Request, code int, err error) {
	if v != nil && v.errorHandler != nil {
		v.errorHandler(r, err)
	}
	http.Error(w, http.StatusText(code), code)
}
```

Then add a "nil verifier" row to `handlerRejectCases` (401 and `ErrNoKeys`). Alternatively, make `Handler` panic at construction on a nil receiver, as it already does for a nil `fn`.

### WR-03: `WithTolerance` lets callers turn off the freshness check, which its godoc says is impossible

**File:** `webhook/verifier.go:65-75`, `webhook/verifier.go:117-119`
**Issue:** The godoc says a non-positive tolerance is refused "because the check cannot be disabled" (also `errBadTolerance`'s comment at `:43-45`). Only `<= 0` is refused, though. `WithTolerance(math.MaxInt64)`, or any multi-year duration, accepts every timestamp: the probe showed a delivery signed at `t=1` (1970) verifying. That removes the replay protection Bridge relies on (it re-stamps `t` on every retry, so a stale `t` is a replay). Integrators who fix clock skew by passing a big value such as `24*365*time.Hour` lose it without noticing.
**Fix:** Add an upper bound and refuse anything larger, with a sentinel or `errBadTolerance`:

```go
const maxTolerance = time.Hour // or 24*time.Hour; record the choice in a CD row

if verifier.tolerance <= 0 || verifier.tolerance > maxTolerance {
	return nil, errBadTolerance
}
```

Update the `WithTolerance` godoc and `TestNewVerifier_Tolerance` to cover the upper bound. If an unbounded window is intended, change the godoc so it no longer claims the check cannot be disabled.

## Info

### IN-01: Undersized RSA keys are accepted at construction and then fail every delivery as `ErrBadSignature`

**File:** `webhook/key.go:33-44`, `webhook/verifier.go:102-121`
**Issue:** The probe showed that a 512-bit SPKI key parses and `NewVerifier` accepts it. From Go 1.24, `rsa.VerifyPKCS1v15` refuses keys under 1024 bits, so every delivery then returns `ErrBadSignature` and gets a 401. The setup is wrong, but it shows up as a forged-signature problem at runtime, not as an error at `ParsePublicKey`/`NewVerifier`. It fails closed, and Bridge's keys are 2048-bit, so the impact is only on diagnosis.
**Fix:** In `ParsePublicKey` (and for keys passed straight to `NewVerifier`), reject `key.N.BitLen() < 2048`, or at least `< 1024`, with a fixed-text error such as `errWeakKey`.

### IN-02: The 405 error cannot be matched with `errors.Is`, and the godoc tells callers to match on its message prefix

**File:** `webhook/handler.go:16-17`, `webhook/verifier.go:81`
**Issue:** Every other outcome passed to `WithErrorHandler` is an exported sentinel or a typed error. The wrong-method case is the unexported `errMethodNotAllowed`, and the godoc describes it as "an error whose message starts with "bridge: webhook"". Every SDK error starts with that prefix, so the prefix does not identify the case. Callers have to look at `r.Method`, or compare strings.
**Fix:** Export it (`ErrMethodNotAllowed`) and list it in the `WithErrorHandler` godoc, or say in the godoc to check `r.Method`.

### IN-03: `DecodeObject[*T]` silently leaves out `RawJSON`

**File:** `webhook/decode.go:50-65`
**Issue:** When `T` is a pointer type such as `*transfers.Transfer`, `json.Unmarshal` fills `value`, but `shared.AttachRawJSON(&value, ...)` gets a `**Transfer`. That type has no `setRawJSON` method, so `AttachRawJSON` returns false and `value.RawJSON()` is nil, with no error. Decoding into a pointer is a common Go habit. The godoc's "When T embeds shared.Raw" technically excludes `*T`, but nothing warns the caller.
**Fix:** Fall back to the value itself when it is a non-nil pointer:

```go
if !shared.AttachRawJSON(&value, e.Object) {
	shared.AttachRawJSON(any(value), e.Object)
}
```

Alternatively, add a line to the godoc saying `T` must be a non-pointer type for `RawJSON` to be attached.

### IN-04: `Handler` panics on a request with a nil `Body`

**File:** `webhook/handler.go:49`
**Issue:** `http.MaxBytesReader(w, r.Body, MaxBodyBytes)` wraps `r.Body` without a nil check. A real `net/http` server always sets a non-nil body, but integrators' handler tests often build requests with `http.NewRequest(http.MethodPost, "/", nil)` and call `ServeHTTP` directly. That leaves `Body == nil`, and the read panics with a nil-interface call, not a 401 or 400. (`httptest.NewRequest` and `webhooktest.NewRequest` are not affected.)
**Fix:** Before wrapping, set `if r.Body == nil { r.Body = http.NoBody }`. An empty body then falls through to the normal 401 for a missing or bad header.

---

_Reviewed: 2026-12-04T08:40:45Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
