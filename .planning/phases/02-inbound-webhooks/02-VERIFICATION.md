---
phase: 02-inbound-webhooks
verified: 2026-12-04T09:05:00Z
status: human_needed
score: 17/17 must-haves verified
covered_files: [".gitattributes", ".gitignore", ".planning/phases/02-inbound-webhooks/02-01-PLAN.md", ".planning/phases/02-inbound-webhooks/02-02-PLAN.md", ".planning/phases/02-inbound-webhooks/02-02-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-03-PLAN.md", ".planning/phases/02-inbound-webhooks/02-04-PLAN.md", ".planning/phases/02-inbound-webhooks/02-05-PLAN.md", ".planning/phases/02-inbound-webhooks/02-06-PLAN.md", ".planning/phases/02-inbound-webhooks/02-07-PLAN.md", ".planning/phases/02-inbound-webhooks/02-08-PLAN.md", ".planning/phases/02-inbound-webhooks/02-09-PLAN.md", ".planning/phases/02-inbound-webhooks/02-09-SUMMARY.md", "CHANGELOG.md", "docs/CONTRACT-DECISIONS.md", "fixtures_leak_test.go", "imports_test.go", "testdata/README.md", "testdata/webhook/golden.json", "testdata/webhook/openssl_body.json", "testdata/webhook/openssl_vector.json", "testdata/webhook/test_key.pub.pem", "webhook/category.go", "webhook/decode.go", "webhook/decode_test.go", "webhook/doc.go", "webhook/event.go", "webhook/event_test.go", "webhook/export_test.go", "webhook/freshness_test.go", "webhook/golden_internal_test.go", "webhook/handler.go", "webhook/handler_errors_test.go", "webhook/handler_test.go", "webhook/key.go", "webhook/key_test.go", "webhook/negative_test.go", "webhook/redact.go", "webhook/redact_test.go", "webhook/rotation_test.go", "webhook/signature.go", "webhook/signature_internal_test.go", "webhook/verifier.go", "webhook/verify_test.go", "webhook/webhooktest/webhooktest.go", "webhook/webhooktest/webhooktest_test.go"]
covered_digest: "v4:sha256:d47b810f53aa1ccfbea7e9c173bbcdb1443e7c053bf8786c75cec7236c96c111"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "The committed throwaway private test key testdata/webhook/test_key.pem signs the openssl vector, and webhooktest.Signature with the committed test key returns the committed openssl header byte for byte (02-01 truth 1, 02-06 truth 1 and artifact TestSignature)"
    reason: "UAT test 16 decision: the private test key is never committed (overrides D-03). Only test_key.pub.pem is committed. The byte-for-byte check (TestSignatureOpenSSLBytes) runs only where the gitignored private key exists; the always-running TestSignatureEncodedMessage proves webhooktest's PKCS#1 v1.5 encoded message equals the one inside the openssl signature, which with deterministic PKCS#1 v1.5 signing fixes the output bytes for the same key. Accepted as meeting WHK-07."
    accepted_by: "developer (02-UAT.md test 16)"
    accepted_at: "2026-12-03T17:00:55Z"
human_verification:
  - test: "Run the withheld real Bridge sandbox delivery (the Blinx capture behind testdata/webhook/golden.json, kept outside the repo) through Verifier.ConstructEvent locally, with the endpoint public key from golden.json and the clock fixed at its t, then DecodeObject it into a map[string]any"
    expected: "ConstructEvent returns a non-nil *webhook.Event with ID, Category, Type and CreatedAt filled, not ErrInvalidEvent; Action() strips the category prefix"
    why_human: "Every ConstructEvent and Handler test decodes the synthetic, spec-shaped openssl_body.json. No test decodes a real Bridge envelope, and the decode is strict (review WR-01: a string event_sequence or a zone-less event_created_at gives ErrInvalidEvent and a 400 that Bridge retries until it gives up). Only the developer holds the real body (D-01 withholds it from the repo)"
  - test: "With the real Blinx delivery body at hand, grep the git history (git log --all --format=%B), the phase SUMMARYs and testdata/ for its identifiers (account, customer, transfer and event ids)"
    expected: "No match. (The verifier already confirmed that golden.json holds exactly provenance, header, inner digest and public PEM, that TestFixtureLeakScan passes with an empty allowlist, that no commit message or planning doc contains the golden t, digest or signature, and that CI uses no secrets.)"
    why_human: "Planner-deferred human-check from 02-03 Task 2 (privacy prohibition D-01). The body's identifiers are not in the repo, so only someone holding the body can search for them"
---

# Phase 2: Inbound Webhooks Verification Report

**Phase Goal:** Developer can accept Bridge webhook deliveries and act only on authentic, fresh, typed events, using a `webhook` package that needs no API client.
**Verified:** 2026-12-04T09:05:00Z
**Status:** human_needed
**Re-verification:** No. This is the first VERIFICATION.md. The UAT gap G-02-17 was checked directly in code and tests.

Context: plans 02-01 and 02-03 to 02-08 were built by the software factory (merges 1d8ab1f to 2fbff10) and have no SUMMARY.md. They were judged against the code only. Gap plan 02-09 (G-02-17) was checked against code, tests and its RED evidence.

## Goal Achievement

### Observable Truths

Roadmap success criteria (SC1 to SC5) come first, followed by plan must-haves that add detail.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: The real-Bridge signature in `golden.json` verifies over its committed digest and fails as a single hash. Verify accepts the openssl vector and rejects a single hash, a seconds `t`, a re-serialized body and a wrong key. A two-key Verifier (SPKI or PKCS#1, literal `\n`) accepts a delivery signed by either key | VERIFIED | `TestGolden`, `TestOpenSSLVector`, `TestVerify_Negative` (5 subtests, including the re-serialized-bytes-differ guard) and `TestVerify_Rotation` (A is SPKI, B is PKCS#1 with literal `\n`, C is rejected) all pass. **Independent oracle:** OpenSSL 3.6.4 `pkeyutl -verify` reports "Signature Verified Successfully" for the openssl vector over SHA256(SHA256(t.body)) and for golden.json over SHA256(inner), and "bad signature" for golden over the single hash |
| 2 | SC2: A delivery whose `t` is outside the tolerance window (default 10 min, configurable) is rejected, with tests driven by an injected clock | VERIFIED | `signature.go:44-48` uses Before/After bounds, so it cannot overflow. `TestVerify_Freshness` covers ±10m (accepted), ±10m1ms (rejected), a custom 60s window, last-option-wins, `t=MaxInt64`, `t=0`, and stale checked before the signature. `TestVerify_DefaultClock` uses the synctest bubble clock |
| 3 | SC3: A verified delivery becomes `webhook.Event` with Type raw and `Action()` prefix-stripped. `DecodeObject[T]` decodes `event_object`. An unknown type decodes without error. `webhook` imports only `shared` | VERIFIED | `event.go:79-92` calls Verify before `json.Unmarshal`. `TestConstructEvent` (vector fields, verify-first, invalid envelopes, unknown category with `IsKnown()==false`), `TestAction` and `TestDecodeObject` pass. `go list -deps ./webhook` shows only `shared` from the module, and `TestImportDirection` passes. Real-envelope decode is not tested: see Human Verification 1 |
| 4 | SC4: Handler answers 401 (missing or bad signature), 400 (stale), 413 (oversize), 500 (callback error), 405 (non-POST), 400 (undecodable envelope) and 200 otherwise | VERIFIED | `handler.go:39-97`. `TestHandler` runs every reject row (GET 405 + `Allow: POST`, oversize 413, missing/nonsense header 401, wrong key 401, stale 400, not-JSON 400, `{}` 400, zero verifier 401), plus the 200 path, callback error 500 and nil-callback panic |
| 5 | SC5: Deliveries signed with `webhook/webhooktest` are accepted by the handler, and the signer reproduces the openssl vector byte for byte | VERIFIED (byte check covered by an override) | `TestHandler_Webhooktest` gets 200, then 400 after the synctest clock passes the tolerance. `TestSignatureEncodedMessage` (always runs) shows webhooktest's PKCS#1 v1.5 encoded message equals the one recovered from the openssl signature. `TestSignatureOpenSSLBytes` skips here because the private key is gitignored (UAT 16 decision, see override) |
| 6 | `ParsePublicKey` accepts SPKI and PKCS#1, each with real or literal-`\n` newlines. It rejects ECDSA, private-key PEM, empty and garbage input, and errors never echo the input | VERIFIED | `key.go:25-45` uses fixed-text errors and never wraps the x509 error. `TestParsePublicKey` covers 4 accepted forms (checking N and E) and 4 rejected inputs with the MARKER-SENTINEL echo check |
| 7 | `NewVerifier` fails closed for nil, empty, `{nil}` and `{valid,nil}` | VERIFIED | `verifier.go:102-121`. `TestNewVerifier` also checks that `ErrNoKeys` is returned only for nil and empty slices |
| 8 | Verify checks in order: no keys, malformed header, stale `t`, then RSA over the double hash of the exact `t` text and raw body, with no body normalization | VERIFIED | `signature.go:36-53` and `signedDigest` hash the `t` text as sent. The re-serialized and altered-body negatives pass, and the golden single hash fails |
| 9 | Edge (concurrency): the Verifier is immutable, 32 goroutines are race-clean, and mutating the caller's key slice has no effect | VERIFIED (behavioral) | `TestVerify_Concurrent` passes under `go test -race -count=1 ./...`. The `keys[0] = keyC` mutation still verifies (`slices.Clone`) |
| 10 | `testdata/webhook/**` is `-text`, the leak scan passes with an empty `leakAllowances`, and `webhook` imports only `shared` | VERIFIED | `git check-attr` gives `text: unset`. `leakAllowances = []leakAllowance{}` (fixtures_leak_test.go:25). `TestFixtureLeakScan` and `TestImportDirection` pass |
| 11 | The header grammar table passes (first-`=` split, trimming, unknown names, several `v0`, bad/duplicate/signed/20-digit `t`, 17 `v0` malformed, non-strict base64 skipped), and a valid `v0` verifies first, middle or last among decoys | VERIFIED | `TestParseHeader` and `TestVerify_SignatureOrder` (first, middle, last, decoys only) pass. `maxSignatures = 16` |
| 12 | `WithTolerance(d<=0)` returns an error and a nil Verifier, so the window cannot be switched off by a zero or negative value | VERIFIED | `verifier.go:117-119`. `TestNewVerifier_Tolerance` covers zero and negative. There is no upper cap (review WR-03); the user accepted this as deferred in UAT test 18 |
| 13 | Event printed with every fmt verb or through slog never shows Object or ObjectChanges. `String()` shows only id, category, type, object id and status | VERIFIED | `redact.go`. `TestRedactEvent` covers value, pointer and zero Event, a nested struct (slog-json excepted, as documented), the exact String text and LogValue keys |
| 14 | DecodeObject: nil, empty, `null` or whitespace-`null` gives an error. `{}` gives the zero value. RawJSON is a byte-exact copy. Errors name only the type. The godoc maps 13 categories | VERIFIED | `decode.go:50-66`. The `TestDecodeObject` subtests pass, including the transfer probe with amount `Equal` to 10.50 |
| 15 | Handler: verification and decoding come before `fn`, and `fn` is never called on a non-200. A body of exactly MaxBodyBytes gets 200 and one byte more gets 413. Bodies are `StatusText+"\n"` with no leak. WithErrorHandler gets one typed error per non-200 and none on 200. 16 goroutines are race-clean | VERIFIED (behavioral) | `TestHandler` (`calls != 0` check on every reject, "body at the cap"), `TestHandler_ErrorHandler` (per-case checks, no body or signature in the error, nil handler) and `TestHandler_Concurrent` (64 errors recorded) pass under `-race` |
| 16 | G-02-17 (02-09): a zero Verifier makes Handler answer 401 `Unauthorized\n` and never call `fn`. `ErrNoKeys` is exported with an unchanged message, returned by NewVerifier (empty only), Verify and ConstructEvent. The error handler gets `errors.Is(err, ErrNoKeys)`. Only 3 sentinels map to 401 and the default arm stays 500. The godoc says 401 | VERIFIED | `verifier.go:36,104`, `signature.go:37-38`, `handler.go:25,85-96`, `verifier.go:84`. The `"zero verifier"` row expects 401 (handler_test.go:118) and its error check is `errors.Is(err, webhook.ErrNoKeys)` (handler_errors_test.go:57). A missing check now fails the test (line 87-89). The default-arm structural check returns 1. The CHANGELOG has a WHK-06 line. No godoc pairs 500 with a keyless Verifier |
| 17 | 02-02: the REQUIREMENTS WHK-02/04/06/07, ROADMAP SC1/4/5 and Research line, and ARCHITECTURE wording follow D-01 to D-04 and D-11 | VERIFIED | REQUIREMENTS.md:53 says "over its committed digest (body withheld, D-01)". ROADMAP SC5 says "reproduces the openssl vector byte for byte". ARCHITECTURE.md:140 and :391 describe golden.json as header, digest and PEM with the body withheld |

**Score:** 17/17 truths verified (0 present but behavior-unverified; 1 override applied for the private-key wording)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `webhook/key.go` | ParsePublicKey | VERIFIED | 45 lines, wired (tests, webhooktest test, golden test) |
| `webhook/verifier.go` | Verifier, NewVerifier, options, sentinels incl. ErrNoKeys | VERIFIED | 121 lines |
| `webhook/signature.go` | Verify, parseHeader, signedDigest, verifyDigest | VERIFIED | `verifyDigest(v.keys` key link present |
| `webhook/event.go`, `category.go`, `redact.go` | Event, ConstructEvent, Category (13), redaction | VERIFIED | |
| `webhook/decode.go` | DecodeObject[T] + category table | VERIFIED | calls `shared.AttachRawJSON(&value, e.Object)` |
| `webhook/handler.go` | Handler, MaxBodyBytes, eventStatus | VERIFIED | calls `v.ConstructEvent(r.Header.Get(SignatureHeader), body)` |
| `webhook/webhooktest/webhooktest.go` | GenerateKey, Signature, NewRequest | VERIFIED | uses `webhook.SignatureHeader` and generates its key in-process |
| `webhook/webhooktest/webhooktest_test.go` | `TestSignature` (per the plan) | VERIFIED (override) | `verify.artifacts` reports "Missing pattern: func TestSignature". It was split into `TestSignatureOpenSSLBytes` and `TestSignatureEncodedMessage` by the UAT 16 decision |
| `testdata/webhook/golden.json` | 4 fields, no body | VERIFIED | keys in order: provenance, header, inner_digest_sha256_hex, public_key_pem. TestGolden decodes it with DisallowUnknownFields |
| `testdata/webhook/openssl_vector.json`, `openssl_body.json`, `test_key.pub.pem` | openssl fixtures | VERIFIED | `test_key.pem` is gitignored (.gitignore:9) and has never been in history |

`gsd-tools verify.artifacts`: every plan passes except 02-06 (1/2, the override above). `verify.key-links`: 18/18 verified across all 9 plans.

### Key Link Verification

| From | To | Via | Status |
|------|----|-----|--------|
| signature.go Verify | verifyDigest | `verifyDigest(v.keys, signedDigest(...))` | WIRED |
| golden_internal_test.go | signature.go | `parseHeader` + `verifyDigest` (same path as Verify) | WIRED |
| event.go ConstructEvent | signature.go Verify | `v.Verify(header, body)` before Unmarshal | WIRED |
| event.go | shared/timestamp.go | `shared.Timestamp` | WIRED |
| decode.go | shared/raw.go | `shared.AttachRawJSON` | WIRED |
| handler.go | event.go | `v.ConstructEvent(r.Header.Get(SignatureHeader), body)` | WIRED |
| handler.go | verifier.go | `v.errorHandler` in reject; `errors.Is(err, ErrNoKeys)` in eventStatus | WIRED |
| handler_test.go | webhooktest | `webhooktest.NewRequest(` | WIRED |
| webhooktest_test.go / verify_test.go / negative_test.go | openssl_vector.json | `loadOpenSSLVector` | WIRED |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|----------|------|--------|-----------|--------|
| Handler -> fn | `*Event` | `io.ReadAll(MaxBytesReader(r.Body))` -> ConstructEvent -> json.Unmarshal of verified bytes | Yes (request body) | FLOWING |
| Event.Object -> DecodeObject | `T` | `e.Object` (a copy of the verified body's `event_object`) | Yes | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Vet | `go vet ./...` | clean | PASS |
| Full suite, race | `go test -race -count=1 ./...` | all `ok`, no DATA RACE | PASS |
| Go 1.26 floor | `GOTOOLCHAIN=go1.26.11 go vet ./... && go test -count=1 ./webhook/... .` | ok | PASS |
| Lint | `golangci-lint run ./...` | 0 issues | PASS |
| Tidy | `go mod tidy -diff` | no diff | PASS |
| Leak scan / imports | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection' .` | PASS / PASS | PASS |
| Independent oracle (openssl vector) | `openssl pkeyutl -verify -pubin -inkey test_key.pub.pem` over SHA256(SHA256(t.body)) | Signature Verified Successfully | PASS |
| Independent oracle (golden) | same over SHA256(inner) vs over inner | Verified / bad signature | PASS |
| webhook test list | `go test -v ./webhook/...` | 26 top-level PASS, 1 SKIP (`TestSignatureOpenSSLBytes`, private key absent by design) | PASS |

### Probe Execution

Step 7c: no probes are declared in the PLANs or SUMMARYs, and the repo has no `scripts/*/tests/probe-*.sh`. Not applicable.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| WHK-01 | 02-01 | ParsePublicKey (SPKI, PKCS#1 fallback, `\n`), multi-key Verifier | SATISFIED | Truths 1, 6, 7, 9 |
| WHK-02 | 02-01, 02-02, 02-03 | Verify header grammar, double hash, golden + openssl + negatives | SATISFIED | Truths 1, 8, 11; OpenSSL cross-check |
| WHK-03 | 02-04 | Tolerance window, default 10m, configurable, injectable clock | SATISFIED | Truths 2, 12 |
| WHK-04 | 02-02, 02-05 | ConstructEvent into `*webhook.Event`, raw + stripped type, open set | SATISFIED | Truths 3, 13 (real envelope: Human 1) |
| WHK-05 | 02-07 | DecodeObject[T], category godoc, imports only shared | SATISFIED | Truths 3, 14, 10 |
| WHK-06 | 02-02, 02-08, 02-09 | Handler status mapping, WithErrorHandler | SATISFIED | Truths 4, 15, 16 |
| WHK-07 | 02-02, 02-06 | webhooktest GenerateKey/Signature/NewRequest, openssl byte identity | SATISFIED (override) | Truth 5 |

No orphaned requirements. REQUIREMENTS.md maps exactly WHK-01 to WHK-07 to Phase 2, and every one is claimed by at least one plan.

### Prohibitions

| Plan | Prohibition | Tier | Enforcement | Disposition |
|------|-------------|------|-------------|-------------|
| 02-01 | Verify never accepts without an RSA verify over the double hash | test | TestNewVerifier, TestHandler zero verifier, TestVerify_Negative, TestGolden single-hash | holds |
| 02-01 | No body normalization before verify | test | TestVerify_Negative re-serialized and altered body | holds |
| 02-02 | No doc instructs committing the Blinx body | test | grep of REQUIREMENTS, ROADMAP and ARCHITECTURE (this run) | holds |
| 02-03 | No byte or identifier of the Blinx body committed, in plans/summaries/commits, or as a CI secret | test | TestGolden strict 4-field decode, leak scan, no golden value in commit messages or planning docs, `ci.yml` uses no secrets | holds for everything checkable; the body-identifier search is Human 2 |
| 02-04 | Freshness cannot be switched off | test | TestNewVerifier_Tolerance (zero, negative) | holds as specified; no upper cap (WR-03, deferred by the user in UAT 18) |
| 02-05 | Event fmt/slog never prints object; no body in errors | test | TestRedactEvent, eventTestInvalid | holds |
| 02-05 | No Event for a failed signature or timestamp | test | eventTestVerifyFirst | holds |
| 02-06 | No committed or constant private key in webhooktest | test | code generates its key with `rsa.GenerateKey`; `git log --all` never added test_key.pem | holds |
| 02-07 | DecodeObject errors never contain object bytes | test | decodeTestFailure | holds |
| 02-08 | fn never called on failed paths; no dedupe or retry | test | TestHandler `calls != 0` on every reject | holds |
| 02-08 / 02-09 | No body, event_object or signature in responses or reported errors (including keyless) | test | handlerExpectRejected, handlerErrorsExpectOne (zero verifier row) | holds |
| 02-09 | 401 never widened to unknown errors | test | default arm structural check (re-run: 1) plus callback-error 500 test. The default arm cannot be reached through the public API, so no behavioral test covers it | holds (structural) |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| webhook/*.go, webhooktest/*.go | none | TBD/FIXME/XXX/TODO/HACK | none | No debt markers |
| webhook/handler_test.go | 21 | `//nolint:errname,staticcheck` | Info | Test-only; UAT 18 follow-up (rename) |
| webhook/event.go | 83-90 | Strict envelope decode (review WR-01) | Warning | A real Bridge field-shape mismatch would 400 every delivery of that kind. Not exercised against a real body; see Human 1 |
| webhook/signature.go, handler.go | 36-38, 69-71 | Nil `*Verifier` panics (review WR-02) | Warning | Fails closed by panic (net/http recovers and drops the connection). The 02-09 truth is scoped to the zero `Verifier{}`, so no must-have is broken |
| webhook/verifier.go | 117-119 | No tolerance upper cap (review WR-03) | Warning | Accepted as deferred in UAT 18; the godoc wording "cannot be disabled" is now too strong |
| webhook/key.go, handler.go, decode.go | various | IN-01 to IN-04 (small keys, unexported 405 error, `DecodeObject[*T]` RawJSON, nil Body) | Info | Advisory; review disposition is `open` |
| .planning/ROADMAP.md | Phase 2 plan list | 02-01 and 02-03 to 02-08 unchecked, "2/9 plans executed" | Info | Bookkeeping only: the code for those plans is on main (factory merges). The orchestrator should tick them |

### Human Verification Required

### 1. Real Bridge envelope decodes through ConstructEvent

**Test:** Run the withheld real sandbox delivery body (kept outside the repo) through `Verifier.ConstructEvent` with the golden public key and the clock fixed at its `t`, then `DecodeObject[map[string]any]`.
**Expected:** A non-nil `*webhook.Event` with ID, Category, Type and CreatedAt filled. No `ErrInvalidEvent`.
**Why human:** Every decode test uses the synthetic, spec-shaped body. The decode is strict on `event_sequence` (int64) and `event_created_at` (RFC 3339 or ms). Only the developer holds a real body. If it fails, WR-01 becomes a blocker.

### 2. No Blinx body identifier anywhere in history

**Test:** Search `git log --all --format=%B`, the phase SUMMARYs and `testdata/` for the real body's ids.
**Expected:** No match.
**Why human:** This is the planner-deferred check from 02-03. The verifier confirmed every part that can be checked without the body.

### Gaps Summary

No gaps. Every roadmap success criterion and plan must-have is backed by passing tests on Go 1.27 (with `-race`) and Go 1.26.11, lint is clean, and an independent OpenSSL check confirms both signature fixtures use the double hash. G-02-17 is closed: a keyless Verifier answers 401, `webhook.ErrNoKeys` is exported and reaches the error handler, and the default arm stays 500. The status is `human_needed` rather than `passed` for two reasons. The phase's typed-event path has never decoded a real Bridge envelope (the core value is "works against real Bridge", and the only real artifact is digest-only). And the 02-03 privacy check needs the withheld body. The three review warnings are advisory and break no must-have. WR-03 was already deferred by the user in UAT 18.

---

_Verified: 2026-12-04T09:05:00Z_
_Verifier: Claude (gsd-verifier)_
