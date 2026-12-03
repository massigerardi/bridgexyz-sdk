---
phase: "2"
slug: "inbound-webhooks"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-03"
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: `02-RESEARCH.md` § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing`, `testing/synctest`, `net/http/httptest`; no assertion libraries) |
| **Config file** | none |
| **Quick run command** | `go test -count=1 ./webhook/...` |
| **Full suite command** | `go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && golangci-lint run ./... && go mod tidy -diff` |
| **Estimated runtime** | ~10 seconds (quick), ~120 seconds (full) |

All Phase 2 tests are offline (D-05): no sandbox key, no GitHub secret.

---

## Sampling Rate

- **After every task commit:** Run `go vet ./webhook/... && go test -count=1 ./webhook/... && go test -count=1 -run 'TestFixtureLeakScan|TestImportDirection' .`
- **After every plan wave:** Run `go test -race -count=1 ./... && golangci-lint run ./...`
- **Before `/gsd-verify-work`:** Full suite must be green on both toolchains
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

Filled in from the PLAN.md files once planning completes. Requirement → test map from research:

| Requirement | Behavior | Test Type | Automated Command | File Exists | Status |
|-------------|----------|-----------|-------------------|-------------|--------|
| WHK-01 | `ParsePublicKey` (SPKI, PKCS#1, literal `\n`, rejects EC/private/garbage); `NewVerifier` nil/zero keys and `WithTolerance(<=0)` error | unit | `go test -count=1 -run 'TestParsePublicKey\|TestNewVerifier' -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-01 | Rotation: delivery signed by either of two keys accepted | unit | `go test -count=1 -run TestVerify_Rotation -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-02 | Golden: committed `v0` verifies over SHA256(committed inner digest); single hash fails | unit (internal) | `go test -count=1 -run TestGolden -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-02 | openssl vector accepted via `Verify`; single hash, seconds `t`, re-serialized body, wrong key rejected | unit | `go test -count=1 -run 'TestOpenSSLVector\|TestVerify_Negative' -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-02 | Header grammar table (first-`=` split, several `v0`, bad `t`, strict base64) | unit (internal) | `go test -count=1 -run TestParseHeader -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-03 | ±tolerance boundaries, custom tolerance, far-future `t` overflow-safe, synctest default clock | unit | `go test -count=1 -run 'TestVerify_Freshness\|TestVerify_DefaultClock' -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-04 | `ConstructEvent` fields, `Action()` stripping, unknown category/type OK, `Category.IsKnown` | unit | `go test -count=1 -run 'TestConstructEvent\|TestAction\|TestCategory' -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-04 | `Event` redaction never prints `Object`/`ObjectChanges` | unit | `go test -count=1 -run TestRedactEvent -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-05 | `DecodeObject[T]` decode + `AttachRawJSON`; nil/empty/`null` object errors | unit | `go test -count=1 -run TestDecodeObject -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-05 | `webhook` imports only `shared` | existing | `go test -count=1 -run TestImportDirection .` | ✅ | ⬜ pending |
| WHK-06 | Handler 405/413/401/400/500/200, error handler sees sentinels, response body is status text only | unit | `go test -count=1 -run TestHandler -v ./webhook` | ❌ W0 | ⬜ pending |
| WHK-07 | `webhooktest.Signature` reproduces openssl header byte for byte; `NewRequest` accepted by `Handler`; `GenerateKey` cached | unit | `go test -count=1 -v ./webhook/webhooktest` | ❌ W0 | ⬜ pending |
| all | Leak scan passes on `testdata/webhook/` with no allowlist entry | existing | `go test -count=1 -run TestFixtureLeakScan .` | ✅ | ⬜ pending |
| all | Concurrent `Verify`/`Handler` on one Verifier | unit | `go test -race -count=1 -run TestVerify_Concurrent ./webhook` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `testdata/webhook/golden.json` — minimal real-Bridge proof (`t`, inner digest, `v0`, public PEM), extracted by a scratch program that is not committed (WHK-02)
- [ ] `testdata/webhook/test_key.pem`, openssl body and vector files with the generating command recorded (WHK-02, WHK-07)
- [ ] `.gitattributes` — `testdata/webhook/** -text`
- [ ] `webhook/export_test.go` — clock seam for external tests
- [ ] `testdata/README.md` — `webhook/` entry and provenance rows

---

## Manual-Only Verifications

All phase behaviors have automated verification.

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
