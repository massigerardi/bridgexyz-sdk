# Phase 2: Inbound Webhooks - Research

**Researched:** 2026-12-03
**Domain:** Go stdlib RSA webhook verification, event envelope decoding, `http.Handler`, test-signing helpers
**Confidence:** HIGH (every load-bearing claim was probed locally on go1.27.3 and go1.26.11, against the real Blinx capture, openssl 3.6.4 and golangci-lint v2.15.0)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Golden fixture (WHK-02, WHK-07)
- **D-01:** The real Bridge delivery (`/Users/massi/Projects/blinx/service/test/fixtures/bridge/q01-webhook-golden.json`) is **not** committed. Its raw body holds Blinx sandbox identifiers (`event_developer_id`, `on_behalf_of` customer id, external account id, wallet addresses, IMAD/OMAD/trace numbers). The signature covers the exact bytes, so the body cannot be scrubbed. Commit only the **minimal proof** in `testdata/webhook/golden.json`: `t`, the inner digest `SHA256("<t>." + rawBody)` (hex or base64), the `v0` signature, and the endpoint's public PEM. Include a provenance note: captured in the Bridge sandbox on 2026-10-27, body withheld because it carries account identifiers. No body and no ids. No GitHub secret either: the full delivery is not stored anywhere in this repo or its CI. — **Reversibility:** one-way. Anything committed to the public repo can't be recalled, so the planner must check that no id from the body reaches the committed file (the leak scan in `fixtures_leak_test.go` must pass without an allowlist entry for it).
- **D-02:** The golden test proves that **Bridge signs `SHA256(inner)`** (the double hash): it verifies the committed `v0` against the PEM over `SHA256(innerDigest)` and shows that a single hash fails. To do that it calls an unexported digest-level verify step inside `package webhook` (internal test), so the public `Verify(header, body)` path and the golden test share the same RSA/digest code. The full `Verify(header, body)` path is proven end-to-end against real bytes by the **openssl vector** (D-03).
- **D-03:** The openssl vector is committed: a throwaway test key `testdata/webhook/test_key.pem` with a header comment saying it is a test key, a synthetic body, `t` and the openssl-produced header. Record the generating command (`printf '%s' "$t.$body" | openssl dgst -sha256 -binary | openssl dgst -sha256 -sign key.pem | base64`) next to it. PKCS#1 v1.5 signatures are deterministic, so `webhooktest` signing the same `t` and body with the same key must produce **byte-identical** output. That is what WHK-07's "reproduces the golden vector" means: we never had Bridge's private key.
- **D-04:** Requirement and roadmap wording must be updated to match D-01..D-03. WHK-02 and Phase 2 success criterion 1 ("accepts the captured real Bridge delivery in `testdata/webhook/golden.json`") become "verifies the committed real-Bridge signature over its committed digest, and accepts the openssl vector through `Verify`". Success criterion 5 / WHK-07 "reproduces the golden vector" becomes "reproduces the openssl vector byte for byte". Also drop the ROADMAP's "It must be scrubbed before commit" line about the golden body.
- **D-05:** Phase 2 needs **no** sandbox API key and no GitHub secret. Every test is offline and runs in plain `go test ./...`.

#### Verifier construction and clock (WHK-01, WHK-03)
- **D-06:** Keys go in parsed: `webhook.ParsePublicKey(pem string) (*rsa.PublicKey, error)` (SPKI, PKCS#1 fallback, literal-`\n` unescaping), then `webhook.NewVerifier(keys []*rsa.PublicKey, opts ...Option) (*Verifier, error)`. There is no PEM-string convenience constructor. Zero keys or a nil key gives an error (fail closed).
- **D-07:** No exported clock option. The `now func() time.Time` field stays unexported; package-internal tests set it and/or use `testing/synctest` (`synctest.Wait` only, never 1.27-only `synctest.Sleep`). This meets WHK-03's "injectable clock" and success criterion 2. Integrators sign test deliveries at `time.Now()` with `webhooktest`.
- **D-08:** `WithTolerance(d)` with `d <= 0` makes `NewVerifier` return an error. The freshness check can't be switched off. Default `DefaultTolerance = 10 * time.Minute`, applied in both directions (past and future `t`).

#### Handler rejection and observability (WHK-06)
- **D-09:** Status codes stay as WHK-06 states them: 401 for a missing, malformed or bad signature, 400 for stale `t`. The rest as ARCHITECTURE.md Pattern 6: 405 non-POST, 413 over 1 MiB (`http.MaxBytesReader`), 400 for an unparseable verified envelope, 500 when the callback errors, 200 otherwise. STACK.md's "400 on bad signature" note is superseded.
- **D-10:** Add an optional Verifier option `WithErrorHandler(func(r *http.Request, err error))`. The Handler calls it on every non-200 outcome with the sentinel or wrapped error (`ErrMalformedHeader`, `ErrStaleTimestamp`, `ErrBadSignature`, a size error, a decode error, or the callback's error). The default is silent. The error must never contain body bytes, `event_object` content or the signature value. Response bodies are generic status text only, never `err.Error()`.

#### Event shape and callback (WHK-04, WHK-05, WHK-06)
- **D-11:** Use `*Event` everywhere: `ConstructEvent(header string, body []byte) (*Event, error)`, `Handler(fn func(context.Context, *Event) error) http.Handler`, `DecodeObject[T any](e *Event) (T, error)`. WHK-06's `func(ctx, Event) error` text gets reworded to `*Event`.
- **D-12:** Field names are short Go names with the `event_` prefix dropped; json tags keep the wire names: `APIVersion`, `ID`, `DeveloperID`, `Sequence`, `Category`, `Type`, `ObjectID`, `ObjectStatus`, `Object`, `ObjectChanges`, `CreatedAt` (`shared.Timestamp`). `Object` and `ObjectChanges` are `json.RawMessage` and are never printed: `Event` implements `String`/`GoString`/`Format`/`LogValue` showing only id, category, type and object id/status (ARCHITECTURE.md Pattern 7).
- **D-13:** `type Category string` with exported constants for the categories Bridge documents (derive the list from the vendored spec and Bridge's webhook docs, e.g. `customer`, `kyc_link`, `transfer`, `virtual_account.activity`, `liquidation_address.drain`, `static_memo.activity`, …). It is an open set: unknown categories decode without error and are never rejected.
- **D-14:** `func (e *Event) Action() string` returns `Type` with the `<Category>.` prefix stripped (e.g. `virtual_account.activity.created` → `created`, `transfer.updated.status_transitioned` → `updated.status_transitioned`). If the prefix does not match, it returns `Type` unchanged. `Type` stays the raw field. No closed enum (CD-7).

#### Carried forward (already decided upstream, do not re-open)
- Header parsing: `strings.Cut` on the first `=`, several `v0` values allowed, `t` all digits (ms), `base64.StdEncoding.Strict()`. RSA PKCS#1 v1.5 over `SHA256(SHA256("<t>." + raw))`. Any key × any `v0` passing means accept.
- Sentinels `ErrMalformedHeader`, `ErrStaleTimestamp`, `ErrBadSignature`; `SignatureHeader = "X-Webhook-Signature"`.
- Verify raw bytes before any JSON decode. The handler never deduplicates. Godoc tells integrators to dedup on `event_id` and treat the payload as a hint (re-read the object through the API).
- `DecodeObject[T]` instead of typed accessors. `webhook` imports only `shared`, `webhooktest` only `webhook` + `shared` (already enforced in `imports_test.go`). Godoc maps each category to the SDK type named in `docs/SCHEMA-MAP.md` (types land in Phases 3–6; REL-04 confirms).
- `webhooktest`: `GenerateKey(t testing.TB) (*rsa.PrivateKey, string)` (2048-bit, cached per process), `Signature(key, at time.Time, body) string`, `NewRequest(t, key, body) *http.Request` (ARCHITECTURE.md Pattern 6).
- No 1.27-only APIs (`httptest.NewTestServer`, `synctest.Sleep`, stdlib `uuid`). Don't assert on JSON error strings.

### Claude's Discretion
- Digest encoding in `golden.json` (hex vs base64) and its exact JSON field names.
- Whether `WithErrorHandler` lives on the Verifier (as an `Option`) or as a Handler-only option, as long as the public name and semantics match D-10.
- Exact category constant names and list (D-13), as long as each is backed by the spec or Bridge docs.
- Whether the Handler's 1 MiB limit is exposed as a constant (no option was requested).

### Deferred Ideas (OUT OF SCOPE)
- Capturing a fresh, synthetic real-Bridge delivery (throwaway sandbox endpoint, public receiver) so a full-body golden could be committed. That needs Phase 6's webhook endpoint management and a tunnel. Not planned; consider it only if the digest-level proof turns out to be insufficient.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| WHK-01 | `ParsePublicKey` (SPKI, PKCS#1 fallback, literal-`\n`) and a multi-key `Verifier` | §Code Examples "ParsePublicKey"; probes: SPKI parses with `x509.ParsePKIXPublicKey`, an `RSA PUBLIC KEY` block fails PKIX and parses with `x509.ParsePKCS1PublicKey`, `pem.Decode` returns nil on the literal-`\n` form and a block after unescaping |
| WHK-02 | `Verify` parses the header and checks the double hash; golden plus openssl vectors; four negative vectors | §Golden fixture extraction, §openssl vector, §Pitfalls 1–5. The probe on the real capture showed the double hash verifies, while a single hash, a seconds `t` and a re-serialized body all fail |
| WHK-03 | Tolerance window, injectable clock | §Pattern "freshness window" (overflow-safe comparison), `export_test.go` clock seam, synctest probe on go1.26.11 |
| WHK-04 | `ConstructEvent` → `*Event`, raw and stripped type, open set | §Event categories (13 from the spec, cross-checked against the docs), CD-7, `event_object_status: null` in the spec example |
| WHK-05 | `DecodeObject[T]`, category → type godoc, imports only `shared` | §Category → SDK type map. `shared.AttachRawJSON` must be called after the decode |
| WHK-06 | `Handler` with status mapping and `WithErrorHandler` | §Handler pattern (order of checks, `MaxBytesReader` + `errors.AsType[*http.MaxBytesError]`, 405 + `Allow`) |
| WHK-07 | `webhooktest` signer that reproduces the openssl vector | Probe: a Go `rsa.SignPKCS1v15` signature over the double hash is byte-identical to openssl's for the same key, `t` and body. `noctx` requires `httptest.NewRequestWithContext` |
</phase_requirements>

## Project Constraints (from CLAUDE.md / AGENTS.md)

- Go `go 1.26` floor; CI runs on 1.26.x and 1.27.x. No 1.27-only symbols. `go vet` (stdversion) catches them, and so does the `GOTOOLCHAIN=go1.26.11` row. [VERIFIED: .claude/CLAUDE.md §Go-version table]
- No new runtime dependency (stdlib plus `shopspring/decimal` only). This phase adds **none**.
- Files under 300 lines; one function does one thing; no commented-out code; errors handled explicitly; godoc on every exported identifier (`godoclint require-doc`).
- **Error messages start with `bridge:`** and never echo request or response bodies. [VERIFIED: AGENTS.md:200-201, quoted: "Error messages start with `bridge:` and never echo API keys, request or response bodies, Bridge's error messages or URLs with a query."] **ARCHITECTURE.md Pattern 6 drafts the sentinels as `"bridge webhook: ..."`, which breaks this rule.** Use `"bridge: webhook ..."` instead.
- Enum grammar: "Enum constants are prefixed with their type and use Go initialisms (`CurrencyUSD`, `PaymentRailACHPush`). Every enum type has `IsKnown()`." and "Go initialisms: `ID`, `URL`, `API`, `KYC`." [VERIFIED: AGENTS.md:184-186]. So `Category` needs `IsKnown()`, and constants are `Category<Name>`.
- Redaction: "Every such type gets a `TestRedact*` test that runs `testkit.RedactionOutputs` on its value, its pointer and a containing struct". A PII type "implements `MarshalJSON` only when it is never wire-encoded". [VERIFIED: AGENTS.md Redaction section]
- Tests: never assert JSON error text; resolve `testdata/` with `testkit.Path(t, ...)`; offline by default.
- Import layout: `"webhook": allowOnly("shared")`, `"webhook/webhooktest": allowOnly("webhook", "shared")`. Only non-test files are checked. [VERIFIED: imports_test.go:48-52, 69-70]
- `webhook` package doc must cross-reference `webhooks` in its first sentence (`webhooks/webhooks.go` already says "Inbound webhook verification lives in package webhook.").
- Git: never add `Co-Authored-By`/AI trailers; never push unasked.
- Each requirement adds one `CHANGELOG.md` `[Unreleased]` line ending `(WHK-0n)` (existing convention, e.g. "...(FND-13)."). `CHANGELOG.md merge=union` is set in `.gitattributes`.

## Summary

The crypto is already settled, and this session confirmed it again on the real capture. The scheme is RSA PKCS#1 v1.5 over `SHA256(SHA256("<t>." + raw))` with a 2048-bit, e=65537 SPKI key and a single 344-character `v0`. The double hash verifies. A single hash, a seconds-based `t` and a re-serialized body all fail. The planning risk sits elsewhere, in five places:

1. **What `golden.json` can contain** without tripping the leak scan.
2. **A test-package import cycle.** `webhooktest` imports `webhook`, so internal `package webhook` tests cannot import `webhooktest`.
3. **An overflow bug.** A naive `abs(now.Sub(t))` lets a far-future `t` pass as fresh.
4. **Two lint rules on `webhooktest`.** It is non-test code, so `noctx` forbids `httptest.NewRequest` and `godoclint` applies.
5. **Fixture bytes must stay byte-exact.** CRLF conversion or a stripped trailing newline breaks the openssl vector.

The minimal golden proof was built and scanned. It holds `t` as a JSON number, the hex and base64 inner digests, `v0`, the full header string and the SPKI PEM. It produced **zero** findings against the six leak patterns, and none of the body's string values (length 8 or more) appear in it. The only trap: if `t` is written as a quoted JSON string, the "digit string" pattern `"[0-9]{6,17}"` fires. Store `t` as a number, or only inside the header string. A committed PKCS#8 test private key, the public PEMs and a base64 signature also produce zero findings, so **no allowlist entry is needed** for `testdata/webhook/`.

The spec's `WebhookEventCategory` enum has 13 values, which match the docs' "Bridge now supports" list. The docs spell one as `external_acccount`, but the docs' own payload examples and the spec use `external_account`. Every documented `event_type` carries the `<category>.` prefix, and so does the real golden delivery. This confirms CD-7.

**Primary recommendation:** Build `webhook` as six or seven small files around one unexported `verifyDigest(keys, inner [32]byte, signatures [][]byte) bool`. Use a strict window comparison (`at.Before(now.Add(-tol)) || at.After(now.Add(tol))`). Add an `export_test.go` clock seam so external tests (which can import `webhooktest`) can fix the clock. Commit fixtures as described in §Golden fixture extraction, plus a `.gitattributes` line `testdata/webhook/** -text`.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Header parse, freshness, RSA verify | SDK `webhook` (pure library, no I/O) | — | Must run with no API key and no network; reused by any router through `Verify` |
| Envelope decode (`ConstructEvent`, `DecodeObject[T]`) | SDK `webhook` | `shared` (`Timestamp`, `AttachRawJSON`) | Only `shared` may be imported, so resource types come in through the generic parameter |
| HTTP transport concerns (method, body cap, status codes) | SDK `webhook.Handler` (an `http.Handler`) | Integrator's HTTP server | Integrators on other routers call `Verify`/`ConstructEvent` directly |
| Dedup on `event_id`, re-reading the object | Integrator application | — | The handler never dedups (locked); godoc tells integrators |
| Key retrieval (endpoint `public_key`) | Integrator config / Phase 6 `webhooks` service | `webhook.ParsePublicKey` | No network in `webhook` |
| Test signing | `webhook/webhooktest` | — | Non-test package imported by integrators' tests |

## Standard Stack

### Core (all stdlib, nothing enters `go.mod`)
| Library | Since | Purpose | Notes |
|---------|-------|---------|-------|
| `crypto/rsa` `VerifyPKCS1v15`, `SignPKCS1v15`, `GenerateKey` | old; reader ignored since 1.26 | Verify / sign | `VerifyPKCS1v15` "does not hash" its input: pass `outer := sha256.Sum256(inner[:])` with `crypto.SHA256`. `SignPKCS1v15`: "The random parameter is legacy and ignored, and it can be nil. This function is deterministic." `GenerateKey`: "Since Go 1.26 ... the Reader is ignored". Keys under 1024 bits make every Sign/Verify return an error. [VERIFIED: `go doc crypto/rsa` on go1.27.3] |
| `crypto/x509` `ParsePKIXPublicKey`, `ParsePKCS1PublicKey`, `ParsePKCS8PrivateKey`, `MarshalPKIXPublicKey` | old | Key parsing | Probed: SPKI → PKIX ok, PKCS#1 fails on SPKI bytes; `RSA PUBLIC KEY` block → PKIX fails, PKCS#1 ok. OpenSSL 3 `genrsa` writes PKCS#8 (`BEGIN PRIVATE KEY`). LibreSSL 3.3.6 (`/usr/bin/openssl`) writes PKCS#1 (`BEGIN RSA PRIVATE KEY`). [VERIFIED: local probe] |
| `encoding/pem` | old | PEM framing | `pem.Decode` skips a text preamble (the test-key header comment works). It returns nil for a PEM with literal `\n` escapes. [VERIFIED: local probe] |
| `encoding/base64` `StdEncoding.Strict()` | old | `v0` decoding | The real `v0` decodes strictly to 256 bytes. [VERIFIED: local probe] |
| `net/http` `MaxBytesReader`, `MaxBytesError` | 1.19 (`MaxBytesError`) | 413 | `errors.AsType[*http.MaxBytesError](err)` returns ok with `Limit == 1<<20`. [VERIFIED: api/go1.19.txt, probe] |
| `errors.AsType` | 1.26 | Typed matching | [VERIFIED: api/go1.26.txt `pkg errors, func AsType[$0 error](error) ($0, bool)`] |
| `net/http/httptest.NewRequestWithContext` | 1.23 | `webhooktest.NewRequest` | [VERIFIED: api/go1.23.txt]. `testing.TB.Context()` is 1.24 [VERIFIED: api/go1.24.txt] |
| `testing/synctest` `Test`, `Wait` | 1.25 | Clock tests in external tests | `Sleep` is 1.27 [VERIFIED: api/go1.27.txt]. Probe on go1.26.11: the bubble starts at `2000-01-01T00:00:00Z` and `time.Sleep(11*time.Minute)` advances the bubble clock instantly. |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `export_test.go` clock seam | `synctest` only | synctest alone works for external tests. The seam is simpler for table tests (fixed `t` from a fixture) and keeps `now` unexported (D-07 satisfied: `export_test.go` is not public API) |
| Separate raw body file for the openssl vector | Body as a JSON string field in the vector JSON | A raw file is what openssl signs directly. The string-field form avoids CRLF/newline issues but makes the recorded command need `jq -j` |

**Installation:** none.

## Package Legitimacy Audit

Not applicable: this phase installs no external packages (stdlib only; `go.mod` keeps only `github.com/shopspring/decimal v1.6.0` [VERIFIED: go.mod]).

**Packages removed due to [SLOP] verdict:** none
**Packages flagged as suspicious [SUS]:** none

## Architecture Patterns

### System Architecture Diagram

```
Bridge POST ──► integrator mux ──► Verifier.Handler
                                     │ 1 method != POST ───────────────► 405 (+ Allow: POST)
                                     │ 2 io.ReadAll(MaxBytesReader 1 MiB) ─ *MaxBytesError ─► 413
                                     │ 3 Verify(header, raw)
                                     │     parseHeader ── no t / bad t / no v0 ─► ErrMalformedHeader ─► 401
                                     │     window(now, t, tol) ── outside ──────► ErrStaleTimestamp  ─► 400
                                     │     inner = SHA256("<t>." + raw)
                                     │     verifyDigest(keys × v0s, SHA256(inner)) ─ none ─► ErrBadSignature ─► 401
                                     │ 4 decode envelope → *Event ── invalid ─► 400
                                     │ 5 fn(r.Context(), ev) ── error ─► 500
                                     └ 6 ─► 200
          every non-200 ──► errorHandler(r, err) (optional, default silent); body = http.StatusText(code)

Integrator code ──► webhook.DecodeObject[transfers.Transfer](ev) ─► json.Unmarshal(ev.Object) + shared.AttachRawJSON
golden test (internal) ─► verifyDigest(PEM key, committedInner, [v0])   (D-02)
openssl vector test    ─► Verify(header, bodyFile) with clock fixed at t (D-03)
webhooktest.Signature(testKey, UnixMilli(t), body) == committed header byte-for-byte (WHK-07)
```

### Recommended Project Structure
```
webhook/
├── doc.go            # package doc: first sentence cross-references package webhooks; dedup + "payload is a hint" guidance
├── key.go            # ParsePublicKey
├── verifier.go       # Verifier, NewVerifier, Option, WithTolerance, WithErrorHandler, DefaultTolerance, sentinels, SignatureHeader
├── signature.go      # parseHeader, signedDigest, verifyDigest, (*Verifier).Verify, window check
├── event.go          # Event, Category + constants + IsKnown, Action, ConstructEvent
├── redact.go         # Event String/GoString/Format/LogValue
├── decode.go         # DecodeObject[T] + category→type godoc table
├── handler.go        # (*Verifier).Handler, MaxBodyBytes const (discretion)
├── export_test.go    # package webhook: SetClock(v, now) for external tests
├── *_internal_test.go (package webhook)  # golden digest test, parseHeader table, window edge cases
└── *_test.go (package webhook_test)       # openssl vector, rotation, handler, redaction, DecodeObject; may import webhooktest
webhook/webhooktest/
└── webhooktest.go    # GenerateKey (sync.OnceValues), Signature, NewRequest
testdata/webhook/
├── golden.json           # minimal proof, no body (D-01)
├── test_key.pem          # throwaway PKCS#8 key with a preamble comment (D-03)
├── openssl_body.json     # synthetic envelope, exact bytes
└── openssl_vector.json   # {"t": <number>, "header": "t=...,v0=...", "command": "..."}
```

### Pattern: digest-level verify shared by golden and `Verify` (D-02)
```go
// signedDigest is the inner digest Bridge signs over: SHA256("<t>." + body).
func signedDigest(timestamp string, body []byte) [sha256.Size]byte {
	hash := sha256.New()
	hash.Write([]byte(timestamp + "."))
	hash.Write(body)
	return [sha256.Size]byte(hash.Sum(nil))
}

// verifyDigest reports whether any signature verifies under any key over
// SHA256(inner). rsa.VerifyPKCS1v15 does not hash its input, so the second
// hash is applied here (Bridge's documented Go trap).
func verifyDigest(keys []*rsa.PublicKey, inner [sha256.Size]byte, signatures [][]byte) bool {
	outer := sha256.Sum256(inner[:])
	for _, key := range keys {
		for _, signature := range signatures {
			if rsa.VerifyPKCS1v15(key, crypto.SHA256, outer[:], signature) == nil {
				return true
			}
		}
	}
	return false
}
```
The golden test (package `webhook`) loads `golden.json`, calls `ParsePublicKey(pem)`, takes `v0` from `parseHeader(header)`, decodes the committed inner digest, and asserts `verifyDigest(...) == true`. It then asserts `rsa.VerifyPKCS1v15(key, crypto.SHA256, inner[:], sig) != nil` (single hash fails).

### Pattern: freshness window (overflow-safe, both directions)
```go
at := time.UnixMilli(milliseconds) // milliseconds from strconv.ParseInt(t, 10, 64); overflow → ErrMalformedHeader
now := v.now()
if at.Before(now.Add(-v.tolerance)) || at.After(now.Add(v.tolerance)) {
	return ErrStaleTimestamp
}
```
Equality at exactly `±tolerance` is accepted. Test `tol` (accepted) and `tol + 1ms` (rejected) in both directions.

### Pattern: header parsing (Blinx parity, strict base64)
Blinx `parseBridgeSignatureHeader` [VERIFIED: read signature.ts this session]:
- Splits on `,`, then on the first `=`.
- Trims name and value.
- **Skips** parts without `=` and empty `v0` values.
- Ignores unknown names (forward compatible, e.g. a future `v1`).
- Requires `t` to match `^\d+$` and at least one `v0`.
- Lets the last `t` win.
- A `v0` that fails to decode never verifies. It is not "malformed".

Blinx's verify order is no-keys → malformed → stale → bad-signature. Recommended for the SDK:
- Same order (the stale check before RSA avoids RSA work on stale requests).
- Decode each `v0` with `base64.StdEncoding.Strict()`. Treat one that fails to decode as non-verifying (skip it).
- Return `ErrMalformedHeader` only for: an empty header, no `t`, a non-digit or overflowing `t`, or zero non-empty `v0`.
- **Duplicate `t` → `ErrMalformedHeader`** (deviation from Blinx's last-wins, to avoid ambiguity; planner's call, [ASSUMED] harmless since Bridge sends one `t`).

### Pattern: Handler
```go
func (v *Verifier) Handler(fn func(context.Context, *Event) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			v.reject(w, r, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge { v.reject(w, r, 413, err); return }
		if err != nil { v.reject(w, r, http.StatusBadRequest, err); return }
		event, err := v.ConstructEvent(r.Header.Get(SignatureHeader), body)
		switch {
		case errors.Is(err, ErrStaleTimestamp): v.reject(w, r, 400, err)
		case errors.Is(err, ErrMalformedHeader), errors.Is(err, ErrBadSignature): v.reject(w, r, 401, err)
		case err != nil: v.reject(w, r, 400, err) // verified but undecodable envelope
		default: if err := fn(r.Context(), event); err != nil { v.reject(w, r, 500, err); return }; w.WriteHeader(http.StatusOK)
		}
	})
}
// reject calls the optional error handler, then http.Error(w, http.StatusText(code), code).
```
(Sketch: the real file uses named constants, and `reject` keeps each branch to one line.) `WithErrorHandler` is best as a Verifier `Option`, because the `Handler(fn)` signature is locked.

### Anti-Patterns to Avoid
- **`d := now.Sub(at); if d < 0 { d = -d }; d > tol`.** For `t = math.MaxInt64` ms, `Sub` saturates to `minDuration`, `-minDuration` overflows back to negative, and the far-future `t` counts as **fresh**. [VERIFIED: probe printed `naive-abs stale=false  window stale=true`]
- **Round-trip-only tests** (webhooktest signs, Verify checks). If both share a wrong construction, the tests still pass (the ARCHITECTURE symmetry trap). The openssl vector and the golden digest are the independent oracles.
- **Decoding before verifying.** Verify the raw bytes first. Never re-marshal.
- **Printing `err.Error()` in the response**, or wrapping `json.SyntaxError` text into errors passed to the error handler (it quotes a body byte). Use a generic decode error.
- **`omitzero`/closed enums for `Type`/`Category`.** Both are open strings (CD-7).

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| RSA PKCS#1 v1.5 verify/sign | DigestInfo padding code | `rsa.VerifyPKCS1v15` / `SignPKCS1v15` with `crypto.SHA256` | The stdlib checks key size and is constant-structure |
| Body size limit | Counting reader | `http.MaxBytesReader` + `errors.AsType[*http.MaxBytesError]` | It also signals the server to close the connection |
| Fake clock in external tests | A sleep-based test | `export_test.go` seam or `synctest.Test` + `time.Sleep` in the bubble | Deterministic and instant |
| Raw bytes on decoded resources | Custom field copy | `shared.AttachRawJSON(&value, e.Object)` | The same contract as the transport (FND-16) |
| Timestamp decode | Custom parser | `shared.Timestamp` | Accepts RFC 3339 and ms. Its errors never echo the input |
| Redaction assertions | Ad-hoc `Sprintf` checks | `testkit.RedactionOutputs` + `testkit.ContainsSecret` | 9 outputs, including hex, decimal and base64 forms |

## Golden fixture extraction (D-01/D-02)

**Source shape (keys only)** of `/Users/massi/Projects/blinx/service/test/fixtures/bridge/q01-webhook-golden.json` [VERIFIED: read this session; values never printed]:
- Metadata keys: `probe`, `step`, `capturedAt`, `source`, `confirmed`, `note`.
- `request.{method, path, headers.{content-type, x-webhook-signature}, body{...}}` holds the parsed body. **Never use it**: it is a re-serialization.
- `response.{status, droppedHeaderNames, body}`.
- `webhook.rawBodyBase64` holds the **exact signed bytes**. It is identical to `webhook.rawBodyUtf8` encoded as UTF-8.
- `webhook.signatureHeader` is 363 chars, identical to the request header. It has the shape `t=<13 digits>,v0=<344-char base64>`, with one `v0`.
- `webhook.publicKeyPem` is **SPKI** (`-----BEGIN PUBLIC KEY-----`) with real newlines and no literal `\n`. It is RSA 2048-bit, e=65537.
- `webhook.receivedAt`.
- The raw body includes `event_object_changes`. `event_type` has the `<event_category>.` prefix.

**Derivation** (a throwaway Go program in the scratchpad, never committed, that writes `golden.json` directly so no value passes through a terminal or transcript):
1. `raw := base64.StdEncoding.Strict().DecodeString(webhook.rawBodyBase64)`. Do **not** use `rawBodyUtf8` through a JSON round trip, nor `request.body`.
2. `header := webhook.signatureHeader`. `t` = the value after `t=`. `v0` = the value after `v0=` (`strings.Cut` on the first `=`).
3. `inner := sha256.Sum256([]byte(t + "." + string(raw)))`. Write it as lowercase hex (64 chars).
4. `pem := webhook.publicKeyPem`, verbatim.
5. Self-check before writing: double-hash verify == true, single-hash verify == false. Both passed in this session's probe.

**Recommended `golden.json` fields** (discretion):
```json
{
  "provenance": "Real Bridge sandbox delivery captured 2026-10-27. Body withheld because it carries account identifiers; only the signed inner digest is kept.",
  "header": "t=<ms>,v0=<base64>",
  "inner_digest_sha256_hex": "<64 hex chars>",
  "public_key_pem": "-----BEGIN PUBLIC KEY-----\n...\n-----END PUBLIC KEY-----\n"
}
```
`header` carries `t` and `v0` (D-01's four items) and exercises the real `parseHeader`. If a separate `t` field is wanted, write it as a **JSON number**.

**Leak-scan result** [VERIFIED: probe running the six exact regexes from fixtures_leak_test.go:38-45 over a candidate with `t` as a number, hex and base64 digests, `v0`, the full header and the PEM]:
- Zero findings.
- Zero body string values (length 8 or more) present.
- `{"t":"<13 digits>"}` (quoted) **is flagged** as "digit string".

The patterns, verbatim from fixtures_leak_test.go:39-44:
```
{name: "email", pattern: regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)},
{name: "api key", pattern: regexp.MustCompile(`\bsk[-_]`)},
{name: "uuid", pattern: regexp.MustCompile(`[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}`)},
{name: "wallet address", pattern: regexp.MustCompile(`0x[0-9A-Fa-f]{40}`)},
{name: "digit string", pattern: regexp.MustCompile(`"[0-9]{6,17}"`)},
{name: "bridge id", pattern: regexp.MustCompile(`\b[a-z]{2,10}_[0-9a-f]{8,}\b`), folders: []string{"sandbox", "errors"}},
```
"bridge id" does not apply under `webhook/`. No pattern targets `PRIVATE KEY`, so `test_key.pem` passes with **no allowlist entry**. It was probed together with both public PEM forms and a signature: zero findings. `leakAllowances` stays `[]leakAllowance{}`.

## openssl vector (D-03)

Probed with OpenSSL 3.6.4:
```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out testdata/webhook/test_key.pem   # PKCS#8
# then prepend a comment line (pem.Decode skips the preamble), e.g.
#   "Throwaway TEST key for webhook signature tests only. Never use it for anything else."
t=1767225600000
{ printf '%s.' "$t"; cat testdata/webhook/openssl_body.json; } \
  | openssl dgst -sha256 -binary | openssl dgst -sha256 -sign testdata/webhook/test_key.pem | openssl base64 -A
```
- **Record the `{ printf; cat; }` form.** D-03's `printf '%s' "$t.$body"` with `body=$(cat file)` strips trailing newlines, and GNU `base64` wraps at 76 columns. The probe showed identical signature bytes. Only `base64` added a trailing newline (345 vs 344 bytes).
- The probe showed a Go `rsa.SignPKCS1v15(nil, key, crypto.SHA256, sha256(sha256("<t>."+body)))` signature **byte-identical** to openssl's. So `webhooktest.Signature(key, time.UnixMilli(t), body) == "t=<t>,v0=<openssl b64>"` is the WHK-07 assertion.
- Tests parse the key with `x509.ParsePKCS8PrivateKey`. A LibreSSL-generated key would need `ParsePKCS1PrivateKey`, so generate with OpenSSL 3 (`/opt/homebrew/bin/openssl`). `/usr/bin/openssl` is LibreSSL.
- **Synthetic body rules** (it also feeds ConstructEvent/DecodeObject tests):
  - No UUID-shaped ids. Use e.g. `"wh_test_event_0001"` and `"transfer_test_0001"`.
  - No `0x`+40 hex. No quoted 6–17 digit strings (e.g. `trace_number`). No real emails.
  - Use `event_created_at` in RFC 3339 and a numeric `event_sequence`.
  - Use a category-prefixed `event_type`.
  - Use **non-sorted keys or insignificant whitespace**, so that `json.Marshal(json.Unmarshal(body))` differs and the re-serialized negative vector is not vacuous. The test asserts the bytes differ before asserting rejection.
- Add `testdata/webhook/** -text` to `.gitattributes`. Under `core.autocrlf` CRLF conversion would change the signed bytes.

## Event categories (D-13) and Category → SDK type map (WHK-05)

The spec's `components.schemas.WebhookEventCategory` [VERIFIED: spec/bridge-openapi.json:21780-21797] enum, verbatim: `"customer", "kyc_link", "liquidation_address.drain", "static_memo.activity", "transfer", "virtual_account.activity", "bridge_wallet.activity", "card_account", "card_transaction", "card_withdrawal", "posted_card_account_transaction", "external_account", "rfi"`.

Docs cross-check [CITED: apidocs.bridge.xyz/platform/additional-information/webhooks/structure]: the same 13. The category list spells `external_acccount` (typo), while its payload examples use `external_account.created/updated/deleted`. `rfi` is marked beta. Documented `event_type`s are all prefixed, e.g.:
- `transfer.created`, `transfer.updated.status_transitioned`
- `liquidation_address.drain.created`, `liquidation_address.drain.updated.status_transitioned`
- `virtual_account.activity.created`, `static_memo.activity.created`
- `customer.updated.status_transitioned`, `customer.deleted`
- `kyc_link.updated.status_transitioned`
- `card_account.updated`, `card_withdrawal.created`

The spec's `/webhooks/{webhookID}/events` example has `"event_type": "transfer.deleted"` and `"event_object_status": null` [VERIFIED: spec read via JSON path this session]. This confirms CD-7: "`event_type` is an open string exposed raw, plus a helper that strips the `event_category` + `.` prefix" [VERIFIED: docs/CONTRACT-DECISIONS.md:17].

Not delivery categories: the `GET /webhook_events` **filter** enum adds `liquidation_address`, `virtual_account`, `shift4_base_deposit`, `indexed_deposit` and drops `rfi`. Do not make constants for these. The open set covers them.

| Constant (proposed) | Wire value | Spec component of the object (SCHEMA-MAP row) | Package (phase) | Go type for godoc |
|---|---|---|---|---|
| `CategoryCustomer` | `customer` | `Customer` (CU-3) | customers (3) | `customers.Customer` [ASSUMED name] |
| `CategoryKYCLink` | `kyc_link` | `IndividualKycLinkResponse` (KL-3) | kyclinks (3) | `kyclinks.KYCLink` [ASSUMED name] |
| `CategoryExternalAccount` | `external_account` | `ExternalAccountResponse` (EA-4) | externalaccounts (4) | `externalaccounts.ExternalAccount` [ASSUMED name] |
| `CategoryBridgeWalletActivity` | `bridge_wallet.activity` | `BridgeWalletEventResponse` (WA-7) | wallets (4) | `wallets.HistoryEvent` [ASSUMED name, from ARCHITECTURE.md:150] |
| `CategoryVirtualAccountActivity` | `virtual_account.activity` | `VirtualAccountEvent` (VA-8) | virtualaccounts (4) | `virtualaccounts.HistoryEvent` [ASSUMED] |
| `CategoryTransfer` | `transfer` | `TransferResponse` (TR-3) | transfers (5) | `transfers.Transfer` [ASSUMED, ARCHITECTURE.md:377 example] |
| `CategoryLiquidationAddressDrain` | `liquidation_address.drain` | `Drain` (LA-10) | liquidationaddresses (5) | `liquidationaddresses.Drain` [ASSUMED, ARCHITECTURE.md:150] |
| `CategoryStaticMemoActivity` | `static_memo.activity` | `StaticMemoEvent` (SM-6) | staticmemos (5) | `staticmemos.HistoryEvent` [ASSUMED] |
| `CategoryCardAccount`, `CategoryCardTransaction`, `CategoryCardWithdrawal`, `CategoryPostedCardAccountTransaction`, `CategoryRFI` | as named | out of scope | — | none; decode into the caller's own struct or `map[string]any` |

Finding: **`docs/SCHEMA-MAP.md` names spec components, not Go resource types.** Its only Go type columns are in the shared-types table, and there the only resource-package type is `transfers.TransferState`. So the godoc should name **package + spec component** (verifiable now) plus the expected Go type, and REL-04 confirms the names. The category → object mapping comes from FEATURES.md §1.13 "Typed `event_object` by category" [CITED: .planning/research/FEATURES.md §1.13]. `IsKnown()` returns true for the 13 values.

## Reusable code (exact symbols)

- `type Timestamp struct{ time.Time }`: "decodes an RFC 3339 string with or without fractional seconds, Unix milliseconds as a JSON integer or numeric string (in UTC), or null (zero)". Use it for `Event.CreatedAt`. [VERIFIED: shared/timestamp.go:11-18]
- `func AttachRawJSON(target any, data []byte) bool`: "stores a copy of data on target when target is a pointer to a type that embeds Raw". `DecodeObject[T]` calls `shared.AttachRawJSON(&value, e.Object)` after `json.Unmarshal`, so Phase 3–5 types that embed `shared.Raw` get `RawJSON()`. [VERIFIED: shared/raw.go:45-55]
- `func RedactionOutputs(value any) map[string]string` with verbs `[]string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"}` plus `"slog-text"`, `"slog-json"`, and `func ContainsSecret(output, secret string) bool`. [VERIFIED: internal/testkit/redact.go:12-35]
- `func Path(t testing.TB, elem ...string) string`. Use it to load `testdata/webhook/*`. [VERIFIED: internal/testkit/root.go:34-36]
- Redaction style: value-receiver `String`/`GoString`/`LogValue` as in root `redact.go`, and `Format` writing `GoString` for `%#v` and `String` for every other verb as `shared.APIError.Format` does (shared/errors.go:100-108).
- The `shared/redact_test.go` helper `leakingOutputs(value any, secrets ...string) []string` is a pattern to copy (it is unexported in `shared_test`).
- `Event` should **not** get a restricted `MarshalJSON`. AGENTS.md reserves that for types "never wire-encoded", and integrators may re-enqueue events. Godoc warns that `json.Marshal(ev)` includes `Object`. [ASSUMED design call; planner may decide otherwise]

## Common Pitfalls

### Pitfall 1: Test import cycle
**What goes wrong:** `package webhook` test files that import `webhook/webhooktest` fail with "import cycle not allowed in test". [VERIFIED: probe]
**How to avoid:**
- Golden digest test and parser/window unit tests go in `package webhook`. They use a local signer (`rsa.SignPKCS1v15`) where needed.
- Handler, rotation, openssl-vector-through-`Verify` and `webhooktest`-based tests go in `package webhook_test`.
- Add `export_test.go` (`package webhook`) with `func SetClock(v *Verifier, now func() time.Time) { v.now = now }`. External tests then fix the clock. Probe: this pattern compiles and passes.

### Pitfall 2: Duration overflow in the freshness check
See the Anti-Patterns entry. Add a test with `t=9223372036854775807` and a valid signature (sign it in the internal test). It must give `ErrStaleTimestamp`. A 20-digit `t` must give `ErrMalformedHeader` (`strconv.ParseInt` errors; probed).

### Pitfall 3: Seconds-timestamp vector is a staleness rejection
A header with `t` in seconds and a fixed clock near the vector's ms `t` gives `ErrStaleTimestamp` (1970-era instant). To also prove the signature binds the ms string, set the clock to `time.UnixMilli(seconds)` so the window passes. It must then give `ErrBadSignature`. The probe on the real capture: seconds-`t` verify is false.

### Pitfall 4: `noctx` and `godoclint` apply to `webhooktest`
`webhooktest.go` is not a `_test.go` file. golangci-lint v2.15.0 with the repo's `.golangci.yml` reported: `net/http/httptest.NewRequest must not be called. use net/http/httptest.NewRequestWithContext (noctx)` [VERIFIED: probe]. Use `httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body))`. golangci-lint is at `~/go/bin/golangci-lint` (not on PATH in this shell).

### Pitfall 5: Fixture bytes drift
CRLF conversion, editor newline changes or `$(cat)` newline stripping break the openssl vector. Fix: `.gitattributes` `-text`, the `{ printf; cat; }` command, and comparing raw `os.ReadFile` bytes.

### Pitfall 6: Error text leaks body bytes
`json.SyntaxError` text quotes a character from the input. ConstructEvent should return a generic decode error, e.g. an exported `ErrInvalidEvent` or an unexported error with no wrapped JSON text. Do not assert JSON error text in tests. Sentinels start with `bridge:`.

### Pitfall 7: Rotation test needs two distinct keys
`webhooktest.GenerateKey` caches **one** key per process (locked). The rotation test pairs the committed `test_key.pem` key with the `GenerateKey` key. Present the second key as PKCS#1 PEM (`x509.MarshalPKCS1PublicKey`, type `RSA PUBLIC KEY`) with newlines turned into literal `\n`, so one test covers "SPKI or PKCS#1, literal `\n`". The probe: 2048-bit `GenerateKey` took about 33 ms. Use `sync.OnceValues`, and call `t.Fatal` on error.

### Pitfall 8: `null` and absent envelope fields
The spec example has `event_object_status: null`, and `event_sequence` is not in the spec's `required` list. Plain `string`/`int64` fields decode `null` to zero without error. `json.RawMessage` keeps the literal `null`. `DecodeObject` should return an error when `len(e.Object) == 0` or it is `null`, and also on a nil `e`.

### Pitfall 9: `webhooktest.Signature` error path
Its locked signature returns only `string`. `SignPKCS1v15` errors only for invalid or small keys. Panic with a clear `bridge: webhooktest:` message (explicit, test-only), and document it in the godoc.

## Code Examples

### ParsePublicKey
```go
// Source: probes this session (pem/x509 behaviour), Blinx signature.ts loadOne (as-delivered, then unescaped).
func ParsePublicKey(pemText string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		block, _ = pem.Decode([]byte(strings.ReplaceAll(pemText, `\n`, "\n")))
	}
	if block == nil {
		return nil, errNoPEMBlock // "bridge: webhook public key is not PEM"
	}
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		key, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errNotRSA
		}
		return key, nil
	}
	key, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, errUnparseableKey // never echo the PEM
	}
	return key, nil
}
```
Tests:
- SPKI.
- PKCS#1 (`RSA PUBLIC KEY`).
- The literal-`\n` form of each.
- An ECDSA SPKI (`ecdsa.GenerateKey` + `MarshalPKIXPublicKey`), which is rejected as not RSA.
- A `PRIVATE KEY` PEM and garbage, both rejected. The error text must not contain the input.

### webhooktest
```go
var cachedKey = sync.OnceValues(func() (*rsa.PrivateKey, error) { return rsa.GenerateKey(rand.Reader, 2048) })

func GenerateKey(t testing.TB) (*rsa.PrivateKey, string) {
	t.Helper()
	key, err := cachedKey()
	if err != nil { t.Fatalf("bridge: webhooktest: generate key: %v", err) }
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil { t.Fatalf("bridge: webhooktest: marshal public key: %v", err) }
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func Signature(key *rsa.PrivateKey, at time.Time, body []byte) string {
	timestamp := strconv.FormatInt(at.UnixMilli(), 10)
	inner := sha256.Sum256(append([]byte(timestamp+"."), body...))
	outer := sha256.Sum256(inner[:])
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, outer[:])
	if err != nil { panic("bridge: webhooktest: sign: " + err.Error()) }
	return "t=" + timestamp + ",v0=" + base64.StdEncoding.EncodeToString(signature)
}

func NewRequest(t testing.TB, key *rsa.PrivateKey, body []byte) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", bytes.NewReader(body))
	request.Header.Set(webhook.SignatureHeader, Signature(key, time.Now(), body))
	request.Header.Set("Content-Type", "application/json")
	return request
}
```
Note: `append([]byte(timestamp+"."), body...)` is safe because the slice is freshly allocated. Inside a `synctest` bubble `time.Now()` is the bubble clock, so an external staleness test can do: `NewRequest` → `time.Sleep(11*time.Minute)` → serve → 400.

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `rsa.GenerateKey(reader, bits)` honours the reader | Reader ignored | Go 1.26 | Seeded keys are not reproducible; commit a test key |
| `httptest.NewRequest` | `httptest.NewRequestWithContext` | Go 1.23; `noctx` enforces it | Required in `webhooktest` |
| `errors.As(err, &target)` | `errors.AsType[*T](err)` | Go 1.26 | Use it for `*http.MaxBytesError` |
| ROADMAP "commit the scrubbed golden delivery" | Digest-only golden plus openssl vector | D-01 (2026-12-03) | ARCHITECTURE.md:140 and :391 still describe golden.json as holding the raw body. They are stale research text; optionally annotate them |

## Requirement and Roadmap wording changes (D-04, D-11)

**REQUIREMENTS.md WHK-02** (line 53), current text:
> It passes a captured real Bridge delivery (`testdata/webhook/golden.json`) and an openssl-generated vector, and it rejects negative vectors: a single hash, a seconds timestamp, a re-serialized body, a wrong key.

Proposed:
> It verifies the committed real-Bridge signature in `testdata/webhook/golden.json` over its committed digest (body withheld, D-01), accepts an openssl-generated vector through `Verify`, and rejects negative vectors: a single hash, a seconds timestamp, a re-serialized body, a wrong key.

**WHK-06** (line 57), current: "Developer can mount `Verifier.Handler(func(ctx, Event) error)` as an `http.Handler`."
Proposed: "Developer can mount `Verifier.Handler(func(context.Context, *webhook.Event) error)` as an `http.Handler`." The rest is unchanged. Optionally append "(405 for a non-POST, 400 for an undecodable verified envelope; `WithErrorHandler` reports every non-200)".

**WHK-04** (line 55), optional consistency edit: "decode a verified delivery into `webhook.Event`" → "into `*webhook.Event`".

**WHK-07** (line 58), current:
> Developer can sign test deliveries with `webhook/webhooktest` (a throwaway RSA key, a `Sign(body, t)` header, a matching public PEM). Its signer is checked against the golden vector, not only against the SDK's own verifier.

Proposed (it also fixes the stale `Sign(body, t)` name against the locked API):
> Developer can sign test deliveries with `webhook/webhooktest` (`GenerateKey` for a cached throwaway 2048-bit key and its public PEM, `Signature(key, at, body)` for the header, `NewRequest` for a signed request). Its signer reproduces the committed openssl vector byte for byte, so it is not checked only against the SDK's own verifier.

**ROADMAP.md Phase 2 success criterion 1** (line 115), replace its first sentence's front half:
> `Verifier.Verify` accepts the captured real Bridge delivery in `testdata/webhook/golden.json` and an openssl-generated vector, and rejects …

with
> The committed real-Bridge signature in `testdata/webhook/golden.json` verifies over its committed digest (and fails as a single hash), `Verifier.Verify` accepts the openssl vector, and it rejects …

**Criterion 5** (line 119): "The `webhooktest` signer reproduces the golden vector" → "The `webhooktest` signer reproduces the openssl vector byte for byte".

**Criterion 4** (line 118), optional: "...200 otherwise" → "(405 non-POST, 400 undecodable envelope) and 200 otherwise".

**Research line** (line 121), current:
> Not needed. The signature scheme is verified three ways and Blinx's golden delivery is available. It must be scrubbed before commit, and REL-07's leak scan checks it. The category-to-type godoc names types that land in Phases 3 to 6; REL-04's godoc pass confirms them.

Proposed:
> Done (02-RESEARCH.md). Only a minimal proof of the golden delivery is committed (header, inner digest, public PEM; body withheld, D-01), and `TestFixtureLeakScan` passes on `testdata/webhook/` with no allowlist entry. The category-to-type godoc names types that land in Phases 3 to 6; REL-04's godoc pass confirms them.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Go type names `customers.Customer`, `kyclinks.KYCLink`, `externalaccounts.ExternalAccount`, `wallets/virtualaccounts/staticmemos.HistoryEvent`, `transfers.Transfer`, `liquidationaddresses.Drain` | Category map | Godoc names a type that later phases call something else; REL-04 fixes it |
| A2 | Duplicate `t` → `ErrMalformedHeader` (Blinx uses last-wins) | Header parsing | Only matters if Bridge ever sends two `t`s, which it does not today |
| A3 | Undecodable `v0` is skipped, not malformed | Header parsing | Both answer 401; only the reported sentinel differs |
| A4 | No restricted `MarshalJSON` on `Event` | Reusable code | If a reviewer reads Pattern 7 as covering `json.Marshal`, it needs adding |
| A5 | A new exported `ErrInvalidEvent` (or an unexported equivalent) for envelope decode failures | Pitfall 6 | A public API name not in the locked list; the planner may keep it unexported |
| A6 | `Event`'s `ID` must be non-empty for ConstructEvent to succeed | Open Questions | Rejects a malformed but signed envelope with 400 |

## Open Questions (RESOLVED)

1. **Should ConstructEvent require `event_id`/`event_type`?** The spec lists both as required, and dedup needs `event_id`. Recommendation: reject an envelope that is not a JSON object or has an empty `event_id` (400). Accept any `event_type` or category, including empty or unknown (open set).
   **RESOLVED (plan 02-05):** recommendation adopted. ConstructEvent returns `ErrInvalidEvent` for a verified body that is not a JSON object, is `null` or `{}`, or has an empty `event_id`; any `event_type` or category, including empty or unknown, is accepted. The Handler maps it to 400 (plan 02-08).
2. **Cap the number of `v0` values?** With headers up to 1 MB, a fresh `t` and thousands of 256-byte `v0`s, a request costs roughly one RSA verify per `v0` per key. Recommendation: none for now (verify cost is in microseconds; a fresh `t` and the 1 MiB body cap already bound it). Optionally cap at, say, 16 and treat more as malformed. Planner's call. [ASSUMED risk level]
   **RESOLVED (plan 02-01), departing from the recommendation above:** `parseHeader` caps the header at 16 non-empty `v0` values (`maxSignatures = 16`); more is `ErrMalformedHeader`. Reason: the sender chooses `t`, so a fresh `t` does not bound the RSA work a long header costs. Bridge sends one `v0` (two during rotation). Pinned by the 16-accepted and 17-malformed rows of TestParseHeader (plan 02-03).
3. **Expose `MaxBodyBytes`?** Discretion. Recommendation: an exported `const MaxBodyBytes = 1 << 20` with godoc, so integrators on other routers can apply the same cap. No option.
   **RESOLVED (plan 02-08):** recommendation adopted. `const MaxBodyBytes = 1 << 20` is exported with godoc, with no option to change it.
4. **Export `ErrInvalidEvent`?** (Pitfall 6, Assumption A5.) An envelope decode failure needs an error that never wraps `json.SyntaxError` text; it could be exported or unexported.
   **RESOLVED (plan 02-05):** exported sentinel `ErrInvalidEvent` ("bridge: webhook event envelope is invalid"), returned without wrapping the JSON error, so the Handler (plan 02-08) and integrators on other routers can map an undecodable verified envelope to 400 with `errors.Is`.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | everything | ✓ | go1.27.3 (+ go1.26.11 toolchain cached; `GOTOOLCHAIN=go1.26.11` works) | — |
| OpenSSL 3 | generating the openssl vector once | ✓ | 3.6.4 at `/opt/homebrew/bin/openssl` (`/usr/bin/openssl` is LibreSSL 3.3.6 → PKCS#1 keys) | LibreSSL works if tests use `ParsePKCS1PrivateKey` |
| golangci-lint | lint gate | ✓ (not on PATH) | v2.15.0 at `~/go/bin/golangci-lint` | — |
| Blinx golden capture | one-time extraction of golden.json | ✓ | local file, 8322 bytes | none (D-01: not stored elsewhere) |
| jq | optional | ✓ | `/usr/bin/jq` | Go scratch program |

**Missing dependencies with no fallback:** none. Sandbox key: not needed (D-05).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | stdlib `testing` (+ `testing/synctest`, `net/http/httptest`), no third-party |
| Config file | none |
| Quick run command | `go test -count=1 ./webhook/...` |
| Full suite command | `go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./... && ~/go/bin/golangci-lint run ./... && go mod tidy -diff` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| WHK-01 | SPKI, PKCS#1, literal `\n`, EC rejected, private PEM rejected, garbage rejected; `NewVerifier` nil/zero keys error; `WithTolerance(<=0)` error | unit | `go test -count=1 -run 'TestParsePublicKey\|TestNewVerifier' -v ./webhook` | ❌ Wave 0 |
| WHK-01 | Rotation: two keys (SPKI + PKCS#1 literal-`\n`), delivery signed by either accepted | unit (external) | `go test -count=1 -run TestVerify_Rotation -v ./webhook` | ❌ |
| WHK-02 | Golden: committed `v0` verifies over SHA256(committed inner); single hash fails | unit (internal) | `go test -count=1 -run TestGolden -v ./webhook` | ❌ (needs `testdata/webhook/golden.json`) |
| WHK-02 | openssl vector accepted via `Verify`; negatives: single hash, seconds `t` (stale and bad-signature variants), re-serialized body (bytes asserted different), wrong key | unit | `go test -count=1 -run 'TestOpenSSLVector\|TestVerify_Negative' -v ./webhook` | ❌ |
| WHK-02 | Header grammar table: first-`=` split, several `v0`, empty/missing `t`, non-digit `t`, 20-digit `t`, empty `v0`, non-strict base64, unknown names ignored | unit (internal) | `go test -count=1 -run TestParseHeader -v ./webhook` | ❌ |
| WHK-03 | ±tolerance accepted, ±(tol+1ms) rejected, custom tolerance, `MaxInt64` `t` stale; synctest default-clock test | unit | `go test -count=1 -run 'TestVerify_Freshness\|TestVerify_DefaultClock' -v ./webhook` | ❌ |
| WHK-04 | ConstructEvent fields, `Action()` stripping (incl. mismatch → unchanged), unknown category/type OK, `IsKnown`, `null` status; signature checked before decode | unit | `go test -count=1 -run 'TestConstructEvent\|TestAction\|TestCategory' -v ./webhook` | ❌ |
| WHK-04 | `Event` redaction: value, pointer, containing struct × 9 outputs never contain the `Object`/`ObjectChanges` sentinels | unit | `go test -count=1 -run TestRedactEvent -v ./webhook` | ❌ |
| WHK-05 | `DecodeObject[T]` into a local struct; `AttachRawJSON` applied for a `shared.Raw`-embedding type; nil event / empty / `null` object error | unit | `go test -count=1 -run TestDecodeObject -v ./webhook` | ❌ |
| WHK-05 | `webhook` imports only `shared` | existing | `go test -count=1 -run TestImportDirection .` | ✅ |
| WHK-06 | 405 (+`Allow`), 413 (1 MiB + 1; exactly 1 MiB padded JSON → 200), 401 missing/bad, 400 stale (synctest or `SetClock`), 400 undecodable envelope, 500 callback error, 200; error handler sees each sentinel; response body is status text only and never contains the body or the signature | unit (external) | `go test -count=1 -run TestHandler -v ./webhook` | ❌ |
| WHK-07 | `Signature(testKey, UnixMilli(t), body)` == committed openssl header; `NewRequest` accepted by `Handler`; `GenerateKey` cached (same pointer twice), returns SPKI PEM that `ParsePublicKey` accepts | unit | `go test -count=1 -v ./webhook/webhooktest` | ❌ |
| all | Leak scan passes on `testdata/webhook/` with `leakAllowances` still empty | existing | `go test -count=1 -run TestFixtureLeakScan . && grep -q 'leakAllowances = \[\]leakAllowance{}' fixtures_leak_test.go` | ✅ |
| all | Concurrent `Verify` / `Handler` on one Verifier | unit | `go test -race -count=1 -run TestVerify_Concurrent ./webhook` | ❌ |

Verify-command style matching Phase 1 plans (`set -o pipefail; go vet <pkg> && go test -count=1 -run '<filter>' -v <pkg> 2>&1 | tee /dev/stderr | grep -c -- '--- PASS: <Name>' >/dev/null && echo <TAG>_OK`), e.g.:
`set -o pipefail; go vet ./webhook/... && go test -count=1 -run 'TestGolden|TestOpenSSLVector|TestVerify_Negative' -v ./webhook 2>&1 | tee /dev/stderr | grep -c -- '--- PASS: TestGolden' >/dev/null && go test -count=1 -run TestFixtureLeakScan . && echo WHK02_OK`

### Sampling Rate
- **Per task commit:** `go vet ./webhook/... && go test -count=1 ./webhook/... && go test -count=1 -run 'TestFixtureLeakScan|TestImportDirection' .`
- **Per wave merge:** `go test -race -count=1 ./... && ~/go/bin/golangci-lint run ./...`
- **Phase gate:** the full suite command above, green on both toolchains, before `/gsd-verify-work`.

### Wave 0 Gaps
- [ ] `testdata/webhook/golden.json`: extracted by a scratch program (not committed), covering WHK-02
- [ ] `testdata/webhook/test_key.pem`, `openssl_body.json`, `openssl_vector.json` (command recorded), covering WHK-02 and WHK-07
- [ ] `.gitattributes`: `testdata/webhook/** -text`
- [ ] `webhook/export_test.go`: the `SetClock` seam
- [ ] `testdata/README.md`: a `webhook/` folder entry and provenance rows (golden = `sandbox`, digest only; openssl body = `schema-derived`; test key = generated, noted as a throwaway). No test enforces this table, so it is a docs task.
- Framework install: none.

## Security Domain

### Applicable ASVS Categories (L1)

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes (message authentication) | RSA PKCS#1 v1.5 signature over the double hash; per-endpoint public keys; fail closed on zero keys |
| V3 Session Management | no | — |
| V4 Access Control | no | — |
| V5 Input Validation | yes | Strict header grammar, all-digit `t` with overflow check, strict base64, 1 MiB `MaxBytesReader`, verify before decode, open-set enums |
| V6 Cryptography | yes | stdlib `crypto/rsa`, `crypto/sha256`, `crypto/x509`; RSA keys only (EC rejected); the stdlib refuses keys under 1024 bits |
| V7 Error Handling and Logging | yes | Generic response bodies; errors never carry body bytes, `event_object` or the signature; `Event` redaction; `bridge:` prefix |
| V13 API | yes | 405 + `Allow`, documented status mapping |

### Known Threat Patterns

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Forged delivery | Spoofing | RSA verify against configured keys; reject when none verifies |
| Replay of a captured delivery | Spoofing/Tampering | ±10 min window (Bridge re-stamps `t` on retry); integrator dedups on `event_id` (godoc) |
| Far-future `t` bypassing freshness | Tampering | Overflow-safe window comparison (Pitfall 2) |
| Body re-serialization or alteration | Tampering | Verify the exact raw bytes; never decode first |
| Oversize body / many `v0`s | DoS | 1 MiB cap → 413; stale check before RSA; optional `v0` cap (Open Q2) |
| Key-type confusion (EC/other key) | Spoofing | `ParsePublicKey` requires `*rsa.PublicKey` |
| PII leakage via logs/errors | Information disclosure | `Event` Format/LogValue redaction tests; generic responses; no JSON error text wrapped |
| Committed fixture leaks ids | Information disclosure | Digest-only golden (D-01), leak scan with no allowlist; the digest is one-way over a body containing random UUIDs |

## Sources

### Primary (HIGH confidence)
- Local probes (go1.27.3, go1.26.11; scratchpad only):
  - Double hash on the real capture: true. Single hash, seconds `t` and re-serialized body: false.
  - Candidate golden leak scan: 0 hits; quoted `t` is flagged.
  - Go signature byte-identical to OpenSSL 3.6.4's.
  - PKIX/PKCS#1/PKCS#8 parse matrix. `pem.Decode` preamble and literal-`\n` behaviour.
  - `errors.AsType[*http.MaxBytesError]`.
  - synctest bubble clock on 1.26.11.
  - Import cycle and the `export_test.go` workaround.
  - Duration-overflow bug.
  - `noctx` on `httptest.NewRequest` (golangci-lint v2.15.0 with the repo config).
- `$GOROOT/api/go1.19/1.23/1.24/1.25/1.26/1.27.txt`: symbol versions.
- `go doc crypto/rsa`: `SignPKCS1v15`, `VerifyPKCS1v15`, `GenerateKey`, minimum key size.
- Repo files read this session: `fixtures_leak_test.go`, `imports_test.go`, `shared/{timestamp,raw,errors,recovery}.go`, `internal/testkit/{redact,root}.go`, `redact.go`, `AGENTS.md`, `.golangci.yml`, `go.mod`, `.gitattributes`, `testdata/README.md`, `docs/SCHEMA-MAP.md`, `docs/CONTRACT-DECISIONS.md` (CD-7), `spec/bridge-openapi.json` (`WebhookEventCategory`, `WebhookEvent`, `Webhook`, `/webhook_events` filter, the `/webhooks/{id}/events` example), `.planning/research/{ARCHITECTURE,FEATURES}.md`.
- Blinx `signature.ts` and `middlewares/verifyBridgeSignature.ts` (parsing edge cases, 401/400/503 mapping, empty body → 401).

### Secondary (MEDIUM)
- Bridge docs: webhook structure page (13 categories, the `external_acccount` typo, prefixed `event_type` examples). Seam tier LOW (webfetch); matches the vendored spec exactly, so it is treated as corroborated.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH. Stdlib only; every symbol's version checked in the api files and probed on 1.26.11.
- Architecture: HIGH. It follows locked decisions. The import-cycle and lint constraints were probed.
- Fixture/leak plan: HIGH. Probed on the real capture and the exact regexes.
- Category → Go type names: MEDIUM/ASSUMED. The types do not exist yet.

**Research date:** 2026-12-03
**Valid until:** 2027-01-02 (stable stdlib; recheck the category enum if `specdrift` reports `WebhookEventCategory` changes)
