---
status: partial
phase: 01-foundations
source: [factory jobs 001-020 (no SUMMARY.md: Phase 1 was built by the software factory), 01-VALIDATION.md, REQUIREMENTS.md]
started: 2026-12-02T13:42:24Z
updated: 2026-12-02T13:52:47.705Z
---

## Current Test

[testing complete]

## Tests

### 1. SPEC-01: Vendored spec pinned by SHA-256 and SCHEMA-MAP rows parse
expected: Vendored spec pinned by SHA-256 and SCHEMA-MAP rows parse (`go test ./internal/schemamap -run 'TestVendoredSpec|TestSchemaMap|TestParse'`)
result: pass
source: automated
coverage_id: SPEC-01

### 2. SPEC-02: CONTRACT-DECISIONS log seeded with every known spec-vs-sandbox disagreement
expected: CONTRACT-DECISIONS log seeded with every known spec-vs-sandbox disagreement (`grep loop over verify, simulate_deposit, payment_rails, simulate_kyc_approval, DELETE, event_type, drain, 201, 128`)
result: pass
source: automated
coverage_id: SPEC-02

### 3. SPEC-03: Spec drift tool tests pass offline
expected: Spec drift tool tests pass offline (`go test ./internal/cmd/specdrift`)
result: pass
source: automated
coverage_id: SPEC-03

### 4. FND-01: One runtime dependency, go 1.26 floor, vet/test on go1.26.11 and go1.27.4, lint config valid, CHANGELOG union merge
expected: One runtime dependency, go 1.26 floor, vet/test on go1.26.11 and go1.27.4, lint config valid, CHANGELOG union merge (`01-VALIDATION FND-01 row`)
result: pass
source: automated
coverage_id: FND-01

### 5. FND-02: AGENTS.md architecture rules present and import direction enforced
expected: AGENTS.md architecture rules present and import direction enforced (`go test . -run 'TestImportDirection|TestImportViolations'`)
result: pass
source: automated
coverage_id: FND-02

### 6. FND-03: Key/host guard, redirects refused, 10 MiB cap, no base-URL option
expected: Key/host guard, redirects refused, 10 MiB cap, no base-URL option (`go test -race . ./internal/transport -run 'TestNew|TestWithHTTPClient|TestSend_Headers|TestSend_Redirect|TestSend_ResponseCap|TestSend_TransportError|TestNoBaseURLOption'`)
result: pass
source: automated
coverage_id: FND-03

### 7. FND-04: APIError decoding, predicates, unreadable-response error
expected: APIError decoding, predicates, unreadable-response error (`go test ./shared ./internal/transport -run 'TestAPIError|TestNewAPIError|TestIs|TestRetryAfter|TestUnreadable'`)
result: pass
source: automated
coverage_id: FND-04

### 8. FND-05: Amount, Timestamp, Date, Nullable, IdempotencyKey value types
expected: Amount, Timestamp, Date, Nullable, IdempotencyKey value types (`go test ./shared -run 'TestAmount|TestTimestamp|TestDate|TestNullable|TestIdempotencyKey'`)
result: pass
source: automated
coverage_id: FND-05

### 9. FND-06: Open enums with IsKnown and redacted Address
expected: Open enums with IsKnown and redacted Address (`go test ./shared -run 'TestEnum|TestAddress'`)
result: pass
source: automated
coverage_id: FND-06

### 10. FND-07: Path segment validation/escaping and url.Values queries; no JoinPath
expected: Path segment validation/escaping and url.Values queries; no JoinPath (`go test ./internal/request ./internal/transport -run 'TestPathSegment|TestPath|TestSet|TestAddStrings|TestCheckPath' + JoinPath grep`)
result: pass
source: automated
coverage_id: FND-07

### 11. FND-08: Single transport, idempotency policy, keyless allowlist, bodiless POSTs, no retry
expected: Single transport, idempotency policy, keyless allowlist, bodiless POSTs, no retry (`go test -race ./internal/transport -run 'TestPolicy|TestSend_Idempotency|TestSend_NoRetry|TestSend_Bodiless|TestVerbs'`)
result: pass
source: automated
coverage_id: FND-08

### 12. FND-09: simulate_* refused on a live client for services and Client.Do, zero requests
expected: simulate_* refused on a live client for services and Client.Do, zero requests (`go test . ./internal/transport -run 'TestSimulate|TestDo_Simulate'`)
result: pass
source: automated
coverage_id: FND-09

### 13. FND-10: No secret in any verb, slog text/JSON, hex/decimal/base64 form, or wrapped *url.Error
expected: No secret in any verb, slog text/JSON, hex/decimal/base64 form, or wrapped *url.Error (`go test ./... -run 'Redact'`)
result: pass
source: automated
coverage_id: FND-10

### 14. FND-11: Fake server, scrub tool, fixture leak scan, error fixtures
expected: Fake server, scrub tool, fixture leak scan, error fixtures (`go test ./internal/fakeserver ./internal/cmd/scrubfixtures; TestFixtureLeakScan|TestLeakScanDetects; TestErrorFixtures`)
result: pass
source: automated
coverage_id: FND-11

### 15. FND-12: dotenv loader, sandbox gating helpers, .env.test.example tracked, .env.test ignored
expected: dotenv loader, sandbox gating helpers, .env.test.example tracked, .env.test ignored (`go test ./internal/dotenv ./internal/sandboxtest + git ls-files/check-ignore`)
result: pass
source: automated
coverage_id: FND-12

### 16. FND-13: Page[T], cursor params, All iterator always terminates
expected: Page[T], cursor params, All iterator always terminates (`go test -race ./shared ./internal/pagination -run 'TestPage|TestCursorParams|TestAll|TestFail|TestLimit'`)
result: pass
source: automated
coverage_id: FND-13

### 17. FND-14: Client pre-wired with 12 services sharing the guarded transport
expected: Client pre-wired with 12 services sharing the guarded transport (`go test . -run TestWiring`)
result: pass
source: automated
coverage_id: FND-14

### 18. FND-15: Client.Do applies every transport guard
expected: Client.Do applies every transport guard (`go test . -run TestDo`)
result: pass
source: automated
coverage_id: FND-15

### 19. FND-16: Raw JSON attached after decode and never printed
expected: Raw JSON attached after decode and never printed (`go test ./shared ./internal/transport -run 'TestRaw|TestSend_AttachesRaw'`)
result: pass
source: automated
coverage_id: FND-16

### 20. FX-01: ExchangeRates.Get offline contract (query, no Idempotency-Key, lossless decimals, RawJSON, validation, 401)
expected: ExchangeRates.Get offline contract (query, no Idempotency-Key, lossless decimals, RawJSON, validation, 401) (`go test ./exchangerates`)
result: pass
source: automated
coverage_id: FX-01

### 21. FULL: Full suite: vet, race+shuffle tests, golangci-lint v2.15.0, go mod tidy -diff
expected: Full suite: vet, race+shuffle tests, golangci-lint v2.15.0, go mod tidy -diff (`01-VALIDATION full suite command`)
result: pass
source: automated
coverage_id: FULL

### 22. NO-NET: Offline proof: suite passes with proxy pointed at a dead port and sandbox tests skip with 'set BRIDGE_SANDBOX=1'
expected: Offline proof: suite passes with proxy pointed at a dead port and sandbox tests skip with 'set BRIDGE_SANDBOX=1' (`01-VALIDATION no-network proof`)
result: pass
source: automated
coverage_id: NO-NET

### 23. Sandbox gate: exchange rates end to end
expected: With `.env.test` holding an `sk-test` key in the repo root, `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` runs (not skips) TestSandboxExchangeRatesGet and TestSandboxUnauthorized, and both PASS. Get(usd, mxn) returns non-zero midmarket/buy/sell rates and an updated_at; a bad key yields *APIError with IsUnauthorized true.
result: pass

### 24. CI green on the Go 1.26 and 1.27 matrix
expected: After pushing a branch, the GitHub Actions `ci.yml` run is green on both the 1.26.x and 1.27.x rows (vet, race tests, lint, govulncheck, tidy check).
result: blocked
blocked_by: other
reason: "there is not a remote origin for repo"

### 25. Decision: IdempotencyKey refuses JSON encoding
expected: You accept that `json.Marshal` of a `shared.IdempotencyKey` (or a struct holding one) returns an error rather than writing `"[REDACTED]"`, so keys can never leak through slog JSON or be silently replaced by a constant.
result: pass

### 26. Decision: caller structs holding an Address
expected: You accept that a struct YOU define that embeds a `shared.Address` and has no `LogValue` method still prints the address under slog's JSON handler (its JSON form is Bridge's request body); every SDK type holding an Address will implement LogValue, as AGENTS.md now requires.
result: pass

### 27. Decision: resource ids stay in error text
expected: You accept that SDK error messages include the escaped request path (e.g. `/customers/cus_123`) because resource ids are not treated as PII, while query strings and Bridge's message/body never appear.
result: pass

## Summary

total: 27
passed: 26
issues: 0
pending: 0
skipped: 0
blocked: 1

## Gaps

[none yet]
