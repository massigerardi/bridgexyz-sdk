---
phase: "02"
slug: "inbound-webhooks"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-04"
---

# Phase 02 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register authored at plan time (9 PLAN `<threat_model>` blocks, 32 threats plus the shared supply-chain entry T-02-SC). Phase 2 was built by the software factory (jobs 021-027) plus gap-closure plan 02-09. Audited against `main` at `b45a02c` (ASVS L1, block_on: high). Grep-depth evidence, confirmed by `go test -race -count=1 ./webhook/...`, `TestFixtureLeakScan`, `TestImportDirection` and `go mod tidy -diff`, all green.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Internet → `Verifier.Handler` / `Verify` | Any client can POST; method, size, header and body are untrusted until the signature verifies | Signature header, raw body (customer PII once verified) |
| Integrator config → `ParsePublicKey` / `NewVerifier` | Key text from env vars or the webhooks service; tolerance options | Public keys (may be malformed or the wrong type) |
| Verified body → `Event` / `DecodeObject[T]` | Signed by Bridge but carries PII in `event_object`; may be stale | Customer PII |
| `Event` and errors → integrator logs and error hook | Events and errors get printed, logged and tracked | Must never carry body, object or signature bytes |
| Private capture → committed fixtures | Real sandbox delivery must not cross into the public repo | Digest, header and public key only |
| `webhooktest` → integrators' test code | Exported helper must not become a production shortcut | Throwaway in-process keys |
| Planning text → factory jobs | Requirement wording becomes autonomous job instructions | Instructions about what may be committed |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-02-01 | Spoofing | `(*Verifier).Verify` | high | mitigate | RSA PKCS#1 v1.5 over the double hash; NewVerifier refuses empty/nil keys (verifier.go:103-107); zero Verifier returns ErrNoKeys first (signature.go:37-38) | closed |
| T-02-02 | Tampering | `Verify` body handling | high | mitigate | Digest over exact raw bytes and `t` text; nothing decoded before verification (TestOpenSSLVector, negative vectors) | closed |
| T-02-03 | Spoofing | `ParsePublicKey` key-type confusion | medium | mitigate | PKIX result must be `*rsa.PublicKey` (key.go:34), PKCS#1 fallback (key.go:40); EC/private PEMs rejected (TestParsePublicKey) | closed |
| T-02-04 | Denial of service | `parseHeader` with many `v0` values | medium | mitigate | `maxSignatures = 16` cap → ErrMalformedHeader (signature.go:16,90) | closed |
| T-02-05 | Information disclosure | Key and header errors | low | mitigate | Fixed sentinel strings; no `%w` or `err.Error()` anywhere in non-test webhook code | closed |
| T-02-06 | Tampering | Fixture bytes under CRLF conversion | low | mitigate | `.gitattributes`: `testdata/webhook/** -text` | closed |
| T-02-07 | Spoofing | Committed throwaway private key reused elsewhere | low | accept | Superseded by a stronger control: the private test key is never committed (UAT test 16, overrides D-03); only `test_key.pub.pem` is tracked | closed |
| T-02-08 | Information disclosure | WHK-02, ROADMAP criterion 1, Research line | medium | mitigate | Reworded to "body withheld, D-01"; negative grep for "captured delivery body" commit instructions finds nothing in ROADMAP/REQUIREMENTS | closed |
| T-02-09 | Information disclosure | `testdata/webhook/golden.json` | high | mitigate | Digest-only fixture (D-01), `DisallowUnknownFields` schema (golden_internal_test.go:46), `leakAllowances` empty (fixtures_leak_test.go:25), TestFixtureLeakScan green | closed |
| T-02-10 | Spoofing | Double-hash construction | high | mitigate | TestGolden verifies only over SHA256(inner); TestVerify_Negative rejects single hash | closed |
| T-02-11 | Tampering | Timestamp unit and body re-encoding | medium | mitigate | Seconds-`t` and re-serialized-body vectors rejected (negative_test.go) | closed |
| T-02-12 | Spoofing | Window check with a far-future `t` | high | mitigate | `at.Before(now-tol) \|\| at.After(now+tol)` (signature.go:46); MaxInt64 row in freshness tests | closed |
| T-02-13 | Tampering | `WithTolerance(<=0)` disabling replay protection | high | mitigate | NewVerifier rejects non-positive tolerance (verifier.go:117, errBadTolerance) | closed |
| T-02-14 | Spoofing | Replay inside the window | medium | transfer | Package doc tells integrators to deduplicate on the event id (doc.go:18); window bounds the replay period | closed |
| T-02-15 | Information disclosure | Event printing and logging | high | mitigate | Value-receiver String/GoString/Format/LogValue (redact.go:11-37); TestRedactEvent | closed |
| T-02-16 | Information disclosure | ConstructEvent decode errors | medium | mitigate | JSON error dropped, returns ErrInvalidEvent (event.go ConstructEvent) | closed |
| T-02-17 | Tampering | Decoding an unverified envelope | high | mitigate | ConstructEvent returns Verify's error before `json.Unmarshal` | closed |
| T-02-18 | Denial of service | Unknown category or type dropping events | low | mitigate | Open `Category` with `IsKnown()` (category.go:41); unknown row in TestConstructEvent | closed |
| T-02-19 | Spoofing | Test keys trusted in production | low | mitigate | `webhooktest` generates keys in-process with `rsa.GenerateKey` (webhooktest.go:39); no PEM constant ships | closed |
| T-02-20 | Spoofing | Signer/verifier symmetry trap | medium | mitigate | webhooktest Signature checked against the OpenSSL-produced vector (webhooktest_test.go) | closed |
| T-02-21 | Information disclosure | DecodeObject errors | low | mitigate | Error names only `%T`, never wraps the JSON error (decode.go:62) | closed |
| T-02-22 | Tampering | Acting on a stale object snapshot | low | transfer | Godoc: the object is a hint, re-read through the API (decode.go:20, doc.go:18) | closed |
| T-02-23 | Denial of service | Request body reading | high | mitigate | `http.MaxBytesReader` at `MaxBodyBytes = 1 << 20` before verification → 413 (handler.go:14,49) | closed |
| T-02-24 | Information disclosure | Response bodies and error-hook errors | medium | mitigate | Body is `http.StatusText(code)` only (handler.go:73); hook gets sentinels, checked with `testkit.ContainsSecret` (handler_errors_test.go:75) | closed |
| T-02-25 | Spoofing | Callback reached by an unverified delivery | high | mitigate | ConstructEvent runs before `fn`; every error path returns first (handler.go:54-58). "Keyless answers 500" wording superseded by T-02-28 | closed |
| T-02-26 | Tampering | Non-POST methods reaching verification | low | mitigate | 405 with `Allow: POST` before reading the body (handler.go:44-47) | closed |
| T-02-27 | Repudiation | Silent rejections | low | mitigate | `WithErrorHandler` called on every non-200 outcome via `reject` (handler.go:69-73) | closed |
| T-02-28 | Spoofing | Keyless (zero) Verifier serving deliveries | high | mitigate | ErrNoKeys → 401 (handler.go:90); TestHandler "zero verifier" row expects 401 (handler_test.go:118) | closed |
| T-02-29 | Repudiation | Misconfiguration indistinguishable from forgery | medium | mitigate | ErrNoKeys exported (verifier.go:36); error-handler test asserts `errors.Is(err, webhook.ErrNoKeys)` (handler_errors_test.go:57) | closed |
| T-02-30 | Elevation of privilege | 401 arm widened to unknown errors | medium | mitigate | Only an explicit ErrNoKeys case added; `default` stays 500 (handler.go:94-95) | closed |
| T-02-31 | Information disclosure | ErrNoKeys text in hook and response | low | mitigate | Fixed message; body is StatusText(401); ContainsSecret checks run on the zero-verifier row | closed |
| T-02-32 | Denial of service | Bridge redelivery on 401 vs 500 in a keyless window | low | accept | See Accepted Risks Log | closed |
| T-02-SC | Tampering | npm/pip/cargo installs | high | accept | No package-manager installs; stdlib only, `go mod tidy -diff` clean | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-02-01 | T-02-07 | Plan accepted committing a throwaway private key (D-03). Moot in practice: UAT test 16 ruled the key is never committed, so only the public half is tracked | massi (UAT test 16) | 2026-12-03 |
| AR-02-02 | T-02-32 | A zero-value Verifier (a coding error, since NewVerifier refuses empty keys) answers 401. Bridge is documented to redeliver on any non-2xx (ARCHITECTURE.md:380), not sandbox-verified | massi (UAT test 17 ruling) | 2026-12-03 |
| AR-02-03 | T-02-SC | No new dependencies in Phase 2; `go.mod` and `go.sum` unchanged | plan-time disposition | 2026-12-04 |

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-04 | 33 | 33 | 0 | /gsd-secure-phase (orchestrator, L1 grep-depth; auditor skipped per short-circuit rule) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-04
