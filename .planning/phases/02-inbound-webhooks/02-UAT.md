---
status: complete
phase: 02-inbound-webhooks
source: [factory jobs 021-027 (no SUMMARY.md except 02-02: Phase 2 was built by the software factory), 02-02-SUMMARY.md, 02-VALIDATION.md, REQUIREMENTS.md]
started: 2026-12-03T16:47:39Z
updated: 2026-12-04T11:14:30.778Z
---

## Current Test

[testing complete]

## Tests

### 1. WHK-01: ParsePublicKey (SPKI, PKCS#1, literal \n, rejects EC/private/garbage); NewVerifier nil/zero keys and WithTolerance(<=0) error
expected: ParsePublicKey and NewVerifier behave as specified (`go test -count=1 -run 'TestParsePublicKey|TestNewVerifier' ./webhook`)
result: pass
source: automated
coverage_id: WHK-01

### 2. WHK-01: Rotation: a delivery signed by either of two keys is accepted
expected: Rotation accepted (`go test -count=1 -run TestVerify_Rotation ./webhook`)
result: pass
source: automated
coverage_id: WHK-01

### 3. WHK-02: Golden real-Bridge signature verifies over SHA256(committed inner digest); single hash fails
expected: Golden check passes (`go test -count=1 -run TestGolden ./webhook`)
result: pass
source: automated
coverage_id: WHK-02

### 4. WHK-02: openssl vector accepted via Verify; single hash, seconds t, re-serialized body, wrong key rejected
expected: Positive and negative vectors behave (`go test -count=1 -run 'TestOpenSSLVector|TestVerify_Negative|TestVerify_SignatureOrder' ./webhook`)
result: pass
source: automated
coverage_id: WHK-02

### 5. WHK-02: Header grammar (first-= split, several v0, bad t, strict base64)
expected: Header grammar table passes (`go test -count=1 -run TestParseHeader ./webhook`)
result: pass
source: automated
coverage_id: WHK-02

### 6. WHK-03: ±tolerance boundaries, custom tolerance, far-future t overflow-safe, synctest default clock
expected: Freshness tests pass (`go test -count=1 -run 'TestVerify_Freshness|TestVerify_DefaultClock|TestNewVerifier_Tolerance' ./webhook`)
result: pass
source: automated
coverage_id: WHK-03

### 7. WHK-04: ConstructEvent fields, Action() stripping, unknown category/type OK, Category.IsKnown
expected: Event decoding tests pass (`go test -count=1 -run 'TestConstructEvent|TestAction|TestCategory' ./webhook`)
result: pass
source: automated
coverage_id: WHK-04

### 8. WHK-04: Event redaction never prints Object/ObjectChanges
expected: Redaction test passes (`go test -count=1 -run TestRedactEvent ./webhook`)
result: pass
source: automated
coverage_id: WHK-04

### 9. WHK-05: DecodeObject[T] decode + AttachRawJSON; nil/empty/null object errors
expected: DecodeObject tests pass (`go test -count=1 -run TestDecodeObject ./webhook`)
result: pass
source: automated
coverage_id: WHK-05

### 10. WHK-05: webhook imports only shared
expected: Import direction enforced (`go test -count=1 -run TestImportDirection .`)
result: pass
source: automated
coverage_id: WHK-05

### 11. WHK-06: Handler 405/413/401/400/500/200, error handler sees sentinels, response body is status text only
expected: Handler tests pass (`go test -count=1 -run TestHandler ./webhook`)
result: pass
source: automated
coverage_id: WHK-06

### 12. WHK-07: webhooktest GenerateKey cached, Signature matches the openssl-signed block, NewRequest accepted by Handler
expected: webhooktest tests pass (`go test -count=1 -v ./webhook/webhooktest`; TestSignatureOpenSSLBytes skips without the uncommitted private key)
result: pass
source: automated
coverage_id: WHK-07

### 13. ALL: Fixture leak scan passes on testdata/webhook/ with no allowlist entry
expected: Leak scan passes (`go test -count=1 -run TestFixtureLeakScan .`)
result: pass
source: automated
coverage_id: ALL-LEAK

### 14. ALL: Concurrent Verify/Handler on one Verifier under -race
expected: Race-clean (`go test -race -count=1 -run 'TestVerify_Concurrent|TestHandler_Concurrent' ./webhook`)
result: pass
source: automated
coverage_id: ALL-CONC

### 15. FULL: Full suite: vet, race tests, vet+tests on go1.26.11, golangci-lint (0 issues), go mod tidy -diff; offline with proxy pointed at a dead port
expected: Full suite green on both toolchains and offline
result: pass
source: automated
coverage_id: FULL

### 16. Decision: the private test key is never committed (overrides D-03)
expected: Only `test_key.pub.pem` is committed; WHK-07's byte-for-byte check runs only where the uncommitted key exists, and the always-running encoded-message comparison stands in for it in CI. Accepted as meeting WHK-07.
result: pass

### 17. Decision: Handler edge-case status choices
expected: A Verifier with no usable keys answers 500 (so Bridge retries once keys are fixed), a delivery that is both stale and badly signed answers 400 (freshness is checked before RSA, as Bridge documents), `Handler(nil)` panics at setup like net/http, and `WithErrorHandler` is a Verifier option. Accepted.
result: issue
reported: "A Verifier with no usable keys answers 401, not 500"
severity: major

### 18. Decision: documentation follow-ups left open
expected: Non-blocking review notes stay open as follow-ups, not Phase 2 gaps: DecodeObject godoc should say T must be a value type (a pointer T leaves RawJSON nil; an interface T prints `<nil>` in the error); Handler docs should say to log the error not the request headers and that rate limiting is the integrator's job; WithTolerance has no upper cap; rename test var `handlerCallbackErr` to drop its nolint. Accepted as deferred.
result: pass

### 19. CI green on the Go 1.26 and 1.27 matrix
expected: After main is pushed, the GitHub Actions CI run for the Phase 2 commits is green on both matrix rows.
result: pass

### 20. Real Bridge delivery decodes through ConstructEvent
expected: With the withheld real Bridge sandbox delivery (the Blinx capture behind testdata/webhook/golden.json), the endpoint public key from golden.json and the clock fixed at its t, Verifier.ConstructEvent returns a non-nil *webhook.Event with ID, Category, Type and CreatedAt filled (not ErrInvalidEvent), Action() strips the category prefix, and DecodeObject into map[string]any succeeds.
result: pass

### 21. Real delivery identifiers never reached the repo
expected: Grepping git history (git log --all --format=%B), the phase SUMMARYs and testdata/ for the real delivery body's account, customer, transfer and event ids finds no match.
result: pass

## Summary

total: 21
passed: 20
issues: 1
pending: 0
skipped: 0
blocked: 0

## Gaps

- gap_id: G-02-17
  truth: "A Verifier with no usable keys makes Handler answer 401 (not 500)"
  status: resolved
  resolved_by: 02-09-PLAN.md
  resolved_at: 2026-12-04
  reason: "User reported: A Verifier with no usable keys answers 401, not 500"
  severity: major
  test: 17
  root_cause: "No deliberate mapping exists: Verify returns the unexported errNoKeys (webhook/signature.go:37-38) for a zero-value Verifier, ConstructEvent passes it through, and eventStatus (webhook/handler.go:88-96) has no case for it, so it falls into the default 500 arm. Only a zero-value Verifier reaches this (NewVerifier refuses empty/nil keys; unusable-but-present keys already give 401 ErrBadSignature)."
  artifacts:
    - path: "webhook/handler.go"
      issue: "eventStatus default arm returns 500 for errNoKeys; godoc at :27 and :85-87 states 500 for a keyless Verifier"
    - path: "webhook/verifier.go"
      issue: "errNoKeys is unexported, so an error handler cannot tell misconfiguration from forgery once the status is 401; WithErrorHandler godoc :82-83 lists it under 500"
    - path: "webhook/handler_test.go"
      issue: "row 'zero verifier' at :114 expects 500"
    - path: "webhook/handler_errors_test.go"
      issue: "comments at :44 and :88 skip the zero Verifier on the false premise it cannot hold an error handler"
  missing:
    - "Export the sentinel ErrNoKeys (returned by NewVerifier and Verify) and map errors.Is(err, ErrNoKeys) to 401 in eventStatus; keep default at 500"
    - "Update the three godoc statements and the handler_test row to 401"
    - "Apply WithErrorHandler to the zero Verifier in the error-handler tests and assert errors.Is(err, webhook.ErrNoKeys); drop the skip comments"
  debug_session: .planning/debug/verifier-no-keys-status.md
