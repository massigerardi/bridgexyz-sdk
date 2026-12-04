---
phase: 02-inbound-webhooks
verified: 2026-12-04T11:16:23Z
status: passed
score: 17/17 must-haves verified
covered_files: [".gitattributes", ".gitignore", ".planning/phases/02-inbound-webhooks/02-01-PLAN.md", ".planning/phases/02-inbound-webhooks/02-01-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-02-PLAN.md", ".planning/phases/02-inbound-webhooks/02-02-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-03-PLAN.md", ".planning/phases/02-inbound-webhooks/02-03-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-04-PLAN.md", ".planning/phases/02-inbound-webhooks/02-04-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-05-PLAN.md", ".planning/phases/02-inbound-webhooks/02-05-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-06-PLAN.md", ".planning/phases/02-inbound-webhooks/02-06-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-07-PLAN.md", ".planning/phases/02-inbound-webhooks/02-07-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-08-PLAN.md", ".planning/phases/02-inbound-webhooks/02-08-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-09-PLAN.md", ".planning/phases/02-inbound-webhooks/02-09-SUMMARY.md", ".planning/phases/02-inbound-webhooks/02-UAT.md", "CHANGELOG.md", "docs/CONTRACT-DECISIONS.md", "fixtures_leak_test.go", "imports_test.go", "testdata/README.md", "testdata/webhook/golden.json", "testdata/webhook/openssl_body.json", "testdata/webhook/openssl_vector.json", "testdata/webhook/test_key.pub.pem", "webhook/category.go", "webhook/decode.go", "webhook/decode_test.go", "webhook/doc.go", "webhook/event.go", "webhook/event_test.go", "webhook/export_test.go", "webhook/freshness_test.go", "webhook/golden_internal_test.go", "webhook/handler.go", "webhook/handler_errors_test.go", "webhook/handler_test.go", "webhook/key.go", "webhook/key_test.go", "webhook/negative_test.go", "webhook/redact.go", "webhook/redact_test.go", "webhook/rotation_test.go", "webhook/signature.go", "webhook/signature_internal_test.go", "webhook/verifier.go", "webhook/verify_test.go", "webhook/webhooktest/webhooktest.go", "webhook/webhooktest/webhooktest_test.go"]
covered_digest: "v4:sha256:7e98ca74ad4e5585f2a73aec5e55244914ca0742b5b11effa9f77b08a1892cb4"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "The committed throwaway private test key testdata/webhook/test_key.pem signs the openssl vector, and webhooktest.Signature with the committed test key returns the committed openssl header byte for byte (02-01 truth 1, 02-06 truth 1 and artifact TestSignature)"
    reason: "UAT test 16 decision: the private test key is never committed (overrides D-03). Only test_key.pub.pem is committed. The byte-for-byte check (TestSignatureOpenSSLBytes) runs only where the gitignored private key exists; the always-running TestSignatureEncodedMessage proves webhooktest's PKCS#1 v1.5 encoded message equals the one inside the openssl signature, which with deterministic PKCS#1 v1.5 signing fixes the output bytes for the same key. Accepted as meeting WHK-07."
    accepted_by: "developer (02-UAT.md test 16)"
    accepted_at: "2026-12-03T17:00:55Z"
re_verification:
  previous_status: human_needed
  previous_score: 17/17
  gaps_closed: []
  human_items_resolved:
    - "Real Bridge envelope decodes through ConstructEvent: 02-UAT.md test 20, result pass"
    - "No Blinx body identifier anywhere in history: 02-UAT.md test 21, result pass"
  gaps_remaining: []
  regressions: []
---

# Phase 2: Inbound Webhooks Verification Report

**Phase Goal:** Developer can accept Bridge webhook deliveries and act only on authentic, fresh, typed events, using a `webhook` package that needs no API client.
**Verified:** 2026-12-04T11:16:23Z
**Status:** passed
**Re-verification:** Yes. The report was regenerated because seven retroactive completion records (02-01 and 02-03 to 02-08 SUMMARY.md, commit 0fcebac) made the earlier fingerprint stale, and because the earlier report's two human-verification items have now been done.

Context for this re-verification:
- `git diff --stat 19e5c7f HEAD` (19e5c7f is the commit of the previous report) touches only `.planning/` files: the seven new SUMMARYs, 02-SECURITY.md, 02-UAT.md and 02-VERIFICATION.md. No Go source, fixture, CHANGELOG or doc changed. The working tree changes are `.planning/config.json` and `factory/backlog.md` only.
- The new SUMMARYs were treated as claims and checked independently. All 14 commit hashes they cite resolve and are ancestors of HEAD. Each merge's subject names the claimed factory job, and each merge's changed files match the `files_modified` of the plan it is said to deliver (021 to 02-01, 022 to 02-03, 023 to 02-04, 024 to 02-05, 025 to 02-07, 026 to 02-06, 027 to 02-08).
- All 17 truths were re-checked in this run: vet, the full race suite, the webhook test list, the artifact and key-link tools, lint, tidy, the Go 1.26.11 floor and the independent OpenSSL oracle. None relies only on the previous report.

## Goal Achievement

### Observable Truths

Roadmap success criteria (SC1 to SC5) come first, then plan must-haves that add detail.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: The real-Bridge signature in `golden.json` verifies over its committed digest and fails as a single hash. Verify accepts the openssl vector and rejects a single hash, a seconds `t`, a re-serialized body and a wrong key. A two-key Verifier (SPKI or PKCS#1, literal `\n`) accepts a delivery signed by either key | VERIFIED | `TestGolden`, `TestOpenSSLVector`, `TestVerify_Negative` and `TestVerify_Rotation` pass. **Independent oracle, re-run here:** OpenSSL 3.6.4 `pkeyutl -verify` prints "Signature Verified Successfully" for the openssl vector over SHA256(SHA256(t.body)) and for golden.json over SHA256(inner). It prints "Signature Verification Failure" (bad signature) for golden over the single hash |
| 2 | SC2: A delivery whose `t` is outside the tolerance window (default 10 min, configurable) is rejected, and tests drive this with an injected clock | VERIFIED | `signature.go:44-48` uses Before/After bounds, so a far-future `t` cannot overflow. `TestVerify_Freshness` (boundaries ±10m and ±10m1ms, a custom window, `t=MaxInt64`, `t=0`, stale checked before RSA) and `TestVerify_DefaultClock` (synctest bubble) pass |
| 3 | SC3: A verified delivery becomes a `webhook.Event` with `Type` raw and `Action()` stripped of its prefix. `DecodeObject[T]` decodes `event_object`. An unknown type decodes without error. `webhook` imports only `shared` | VERIFIED | `event.go:79-92` calls Verify before `json.Unmarshal`. `TestConstructEvent`, `TestAction`, `TestCategory` and `TestDecodeObject` pass. `go list -deps ./webhook ./webhook/webhooktest` lists only `shared`, `webhook` and `webhooktest` from the module. **Real envelope:** 02-UAT.md test 20 records that the developer ran the withheld real Bridge delivery through ConstructEvent and DecodeObject: pass (this was Human item 1 of the previous report) |
| 4 | SC4: Handler answers 401 (missing or bad signature), 400 (stale), 413 (oversize), 500 (callback error), 405 (non-POST), 400 (undecodable envelope) and 200 otherwise | VERIFIED | `handler.go:39-97` re-read. `TestHandler` covers every reject row plus 200, the callback error (500) and the nil-callback panic |
| 5 | SC5: Deliveries signed with `webhook/webhooktest` are accepted by the handler, and the signer reproduces the openssl vector byte for byte | PASSED (override) | `TestHandler_Webhooktest` passes: 200, then 400 once the synctest clock passes the tolerance. `TestSignatureEncodedMessage` passes. `TestSignatureOpenSSLBytes` SKIPs because the private key is gitignored by design (UAT 16 override) |
| 6 | `ParsePublicKey` accepts SPKI and PKCS#1, each with real or literal-`\n` newlines. It rejects ECDSA, private-key PEM, empty and garbage input, and errors never echo the input | VERIFIED | `TestParsePublicKey` passes |
| 7 | `NewVerifier` fails closed for nil, empty, `{nil}` and `{valid,nil}` | VERIFIED | `TestNewVerifier` passes, including that `ErrNoKeys` is returned only for nil and empty |
| 8 | Verify checks in order: no keys, malformed header, stale, then RSA over the double hash of the exact `t` text and raw body | VERIFIED | `signature.go:36-53` re-read: the order and `signedDigest(parsed.timestamp, body)` are as specified. The re-serialized and altered-body negatives pass |
| 9 | Edge (concurrency): the Verifier is immutable, 32 goroutines are race-clean, and mutating the caller's key slice has no effect | VERIFIED (behavioral) | `TestVerify_Concurrent` passes under `go test -race -count=1 ./...` (this run) |
| 10 | `testdata/webhook/**` is `-text`, the leak scan passes with an empty `leakAllowances`, and `webhook` imports only `shared` | VERIFIED | `git check-attr` gives `text: unset`. `fixtures_leak_test.go:25` is `[]leakAllowance{}`. The root package tests pass under the race suite |
| 11 | The header grammar table passes, and a valid `v0` verifies first, middle or last among decoys | VERIFIED | `TestParseHeader` and `TestVerify_SignatureOrder` pass |
| 12 | `WithTolerance(d<=0)` returns an error and a nil Verifier | VERIFIED | `TestNewVerifier_Tolerance` passes. There is no upper cap (WR-03), deferred by the user in UAT 18 |
| 13 | Event printed with any fmt verb or through slog never shows Object or ObjectChanges | VERIFIED | `TestRedactEvent` passes |
| 14 | DecodeObject: nil, empty or `null` gives an error, `{}` gives the zero value, RawJSON is a byte-exact copy, errors name only the type, and the godoc maps 13 categories | VERIFIED | `TestDecodeObject` passes. The `shared.AttachRawJSON(&value, e.Object)` link is verified |
| 15 | Handler: verification and decoding come before `fn`. A body of exactly MaxBodyBytes gets 200 and one byte more gets 413. Bodies are generic. WithErrorHandler gets one typed error per non-200. 16 goroutines are race-clean | VERIFIED (behavioral) | `TestHandler`, `TestHandler_ErrorHandler` and `TestHandler_Concurrent` pass under `-race` |
| 16 | G-02-17 (02-09): a zero Verifier makes Handler answer 401 and never call `fn`. `ErrNoKeys` is exported, the error handler gets `errors.Is(err, ErrNoKeys)`, and the default arm stays 500 | VERIFIED | `handler.go:87-96` re-read: `ErrNoKeys` is in the 401 arm and the default arm is still 500. `signature.go:37-38` returns `ErrNoKeys`. The `TestHandler` and `TestHandler_ErrorHandler` zero-verifier rows pass. The CHANGELOG has a second WHK-06 line |
| 17 | 02-02: the REQUIREMENTS, ROADMAP and ARCHITECTURE wording follows D-01 to D-04 and D-11 | VERIFIED | `verify.artifacts` for 02-02 gives 2/2. REQUIREMENTS.md:53 says "over its committed digest (body withheld, D-01)". ROADMAP SC5 says "reproduces the openssl vector byte for byte" |

**Score:** 17/17 truths verified (16 VERIFIED, 1 PASSED (override); 0 present but behavior-unverified)

### Required Artifacts

`gsd-tools verify.artifacts`, re-run on all 9 plans: every plan passes except 02-06, which gives 1/2 ("Missing pattern: func TestSignature(t *testing.T)"). The UAT 16 split into `TestSignatureOpenSSLBytes` and `TestSignatureEncodedMessage` explains it, and the override covers it.

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `webhook/key.go` | ParsePublicKey | VERIFIED | Wired through the tests and webhooktest |
| `webhook/verifier.go` | Verifier, NewVerifier, options, sentinels including ErrNoKeys | VERIFIED | |
| `webhook/signature.go` | Verify, parseHeader, signedDigest, verifyDigest | VERIFIED | |
| `webhook/event.go`, `category.go`, `redact.go` | Event, ConstructEvent, Category (13), redaction | VERIFIED | |
| `webhook/decode.go` | DecodeObject[T] and the category table | VERIFIED | |
| `webhook/handler.go` | Handler, MaxBodyBytes, eventStatus | VERIFIED | |
| `webhook/webhooktest/webhooktest.go` | GenerateKey, Signature, NewRequest | VERIFIED | |
| `webhook/webhooktest/webhooktest_test.go` | `TestSignature` | PASSED (override) | Split per UAT 16 |
| `testdata/webhook/golden.json` | 4 fields, no body | VERIFIED | `jq keys_unsorted` gives provenance, header, inner_digest_sha256_hex, public_key_pem |
| `testdata/webhook/openssl_*.json`, `test_key.pub.pem` | openssl fixtures | VERIFIED | Tracked files are the 4 listed. `git log --all -- testdata/webhook/test_key.pem` returns 0 commits |

### Key Link Verification

`gsd-tools verify.key-links`: 18/18 verified across the 9 plans (this run).

| From | To | Via | Status |
|------|----|-----|--------|
| signature.go Verify | verifyDigest | `verifyDigest(v.keys, signedDigest(...))` | WIRED |
| golden_internal_test.go | signature.go | `parseHeader` + `verifyDigest` | WIRED |
| event.go ConstructEvent | signature.go Verify | `v.Verify(header, body)` before Unmarshal | WIRED |
| event.go | shared/timestamp.go | `shared.Timestamp` | WIRED |
| decode.go | shared/raw.go | `shared.AttachRawJSON` | WIRED |
| handler.go | event.go | `v.ConstructEvent(r.Header.Get(SignatureHeader), body)` | WIRED |
| handler.go | verifier.go | `v.errorHandler`; `errors.Is(err, ErrNoKeys)` | WIRED |
| handler_test.go | webhooktest | `webhooktest.NewRequest(` | WIRED |
| verify/negative/webhooktest tests | openssl_vector.json | `loadOpenSSLVector` | WIRED |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|----------|------|--------|-----------|--------|
| Handler -> fn | `*Event` | `io.ReadAll(MaxBytesReader(r.Body))` -> ConstructEvent -> `json.Unmarshal` of the verified bytes | Yes (request body; a real Bridge body was confirmed in UAT 20) | FLOWING |
| Event.Object -> DecodeObject | `T` | `e.Object` (a copy of the verified `event_object`) | Yes | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Vet | `go vet ./...` | clean | PASS |
| Full suite, race (one run) | `go test -race -count=1 ./...` | all `ok` | PASS |
| webhook test list | `go test -count=1 -v ./webhook/...` | 25 PASS, 1 SKIP (`TestSignatureOpenSSLBytes`, private key absent by design) | PASS |
| Go 1.26 floor | `GOTOOLCHAIN=go1.26.11 go vet ./webhook/... && go test -count=1 ./webhook/...` | ok | PASS |
| Lint | `golangci-lint run ./...` | 0 issues | PASS |
| Tidy | `go mod tidy -diff` | no diff | PASS |
| Oracle (openssl vector) | `openssl pkeyutl -verify` over SHA256(SHA256(t.body)) | Verified Successfully | PASS |
| Oracle (golden) | same over SHA256(inner) vs inner | Verified / Failure | PASS |
| Factory provenance | `git log` and `git diff --name-only m^1 m` for the 7 merges and 7 tick commits | all 14 hashes resolve; file sets match the plans | PASS |

### Probe Execution

Step 7c: no probes are declared in any PLAN or SUMMARY, and the repo has no `scripts/*/tests/probe-*.sh`. Not applicable.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| WHK-01 | 02-01 | ParsePublicKey, multi-key Verifier | SATISFIED | Truths 1, 6, 7, 9 |
| WHK-02 | 02-01, 02-02, 02-03 | Header grammar, double hash, golden + openssl + negatives | SATISFIED | Truths 1, 8, 11; OpenSSL oracle |
| WHK-03 | 02-04 | Tolerance window, injectable clock | SATISFIED | Truths 2, 12 |
| WHK-04 | 02-02, 02-05 | ConstructEvent, raw + stripped type, open set | SATISFIED | Truths 3, 13; real envelope UAT 20 |
| WHK-05 | 02-07 | DecodeObject[T], category godoc, imports only shared | SATISFIED | Truths 3, 10, 14 |
| WHK-06 | 02-02, 02-08, 02-09 | Handler status mapping, WithErrorHandler | SATISFIED | Truths 4, 15, 16 |
| WHK-07 | 02-02, 02-06 | webhooktest, openssl byte identity | SATISFIED (override) | Truth 5 |

Every requirement ID in plan frontmatter (WHK-01 to WHK-07) maps to REQUIREMENTS.md, where each is ticked and traced to Phase 2. No orphaned requirements. The SUMMARY `requirements-completed` fields together cover WHK-01 to WHK-07, and each requirement has exactly one CHANGELOG line (WHK-06 has two: 02-08 and 02-09).

### Prohibitions

| Plan | Prohibition | Tier | Enforcement | Disposition |
|------|-------------|------|-------------|-------------|
| 02-01 | Verify never accepts without RSA over the double hash | test | TestNewVerifier, TestHandler zero verifier, TestVerify_Negative, TestGolden single hash | holds |
| 02-01 | No body normalization before verify | test | TestVerify_Negative re-serialized/altered body | holds |
| 02-02 | No doc instructs committing the Blinx body | test | grep of REQUIREMENTS, ROADMAP, ARCHITECTURE | holds |
| 02-03 | No Blinx body byte or identifier in the repo, plans, summaries, commits or CI secrets | test + human | TestGolden strict 4-field decode, leak scan, no CI secrets; body-identifier search done by the developer (UAT 21: pass). The 7 new SUMMARYs contain only plan text, job names and commit hashes | holds |
| 02-04 | Freshness cannot be switched off | test | TestNewVerifier_Tolerance | holds as specified (WR-03 upper cap deferred, UAT 18) |
| 02-05 | Event fmt/slog never prints object; no body in errors | test | TestRedactEvent, ConstructEvent invalid cases | holds |
| 02-05 | No Event on failed signature or timestamp | test | TestConstructEvent verify-first | holds |
| 02-06 | No committed or constant private key in webhooktest | test | key generated in-process; test_key.pem never in history | holds |
| 02-07 | DecodeObject errors never contain object bytes | test | TestDecodeObject failure cases | holds |
| 02-08 | fn never called on failed paths; no dedupe or retry | test | TestHandler `calls != 0` on every reject | holds |
| 02-08 / 02-09 | No body, event_object or signature in responses or reported errors | test | TestHandler, TestHandler_ErrorHandler | holds |
| 02-09 | 401 never widened to unknown errors | test | default arm re-read (500) plus the callback-error 500 test | holds (structural) |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| webhook/*.go, webhooktest/*.go | none | TBD/FIXME/XXX/TODO/HACK | none | No debt markers (grep re-run) |
| webhook/event.go | 83-90 | Strict envelope decode (review WR-01) | Warning | The real Bridge delivery decoded fine (UAT 20), so this is no longer a suspected blocker. A future Bridge field-shape change would still 400 every delivery of that shape. Disposition is `open` |
| webhook/signature.go, handler.go | 36-38 | Nil `*Verifier` panics (review WR-02) | Warning | Fails closed by panic. Outside the 02-09 scope (zero Verifier) |
| webhook/verifier.go | WithTolerance | No upper cap (review WR-03) | Warning | Deferred by the user in UAT 18 |
| webhook/key.go, handler.go, decode.go | various | IN-01 to IN-04 | Info | Advisory; review disposition `open` |
| 02-01, 02-03..02-08-SUMMARY.md | Verification section | Stale claims: "02-VERIFICATION.md: passed" (written when the report on disk said human_needed) and "19 tests: 18 passed" (UAT now has 21 tests, 20 passed) | Info | Bookkeeping only. The claims were not used as evidence. Refresh the counts when convenient |
| .planning/ROADMAP.md | Phase 2 | 02-01 and 02-03 to 02-08 unchecked, "2/9 plans executed", Phase 2 line unchecked | Info | Bookkeeping only: the code is on main and every plan now has a SUMMARY. The orchestrator should tick them |

### Human Verification Required

None outstanding. The previous report's two items were done by the developer and recorded in 02-UAT.md:

1. **Real Bridge envelope decodes through ConstructEvent.** UAT test 20: pass.
2. **No Blinx body identifier anywhere in history.** UAT test 21: pass.

### Gaps Summary

No gaps. All five roadmap success criteria and every plan must-have are backed by passing tests on Go 1.27 (with `-race`) and Go 1.26.11. Lint and tidy are clean. An independent OpenSSL check confirms that both signature fixtures use the double hash and that the golden signature fails as a single hash. The seven retroactive SUMMARYs check out against git: every cited merge and tick commit exists, names the right factory job and changed the files its plan names. The two human items that kept the previous report at `human_needed` are now recorded as passed (UAT 20 and 21), so the status moves to `passed`. One override (UAT 16, the uncommitted private test key) carries over. The three review warnings (WR-01 to WR-03) stay advisory: none breaks a must-have, and WR-03 was explicitly deferred.

---

_Verified: 2026-12-04T11:16:23Z_
_Verifier: Claude (gsd-verifier)_
