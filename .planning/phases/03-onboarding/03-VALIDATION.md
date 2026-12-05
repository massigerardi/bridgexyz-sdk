---
phase: "3"
slug: "onboarding"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-12-04"
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: `03-RESEARCH.md` § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing`, `net/http/httptest` via `internal/fakeserver`; no assertion libraries) |
| **Config file** | none |
| **Quick run command** | `go vet ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/... && go test -count=1 ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/...` |
| **Full suite command** | `go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && $(go env GOPATH)/bin/golangci-lint run ./... && go mod tidy -diff` |
| **Sandbox command** | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -p 1 -run Sandbox ./customers/... ./associatedpersons/... ./kyclinks/... ./internal/sandboxtest/...` |
| **Guards** | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection\|TestWiring' . && go test -count=1 ./internal/schemamap` |
| **Estimated runtime** | ~15 seconds (quick), ~150 seconds (full), sandbox depends on Bridge latency |

Offline tests run without `.env.test`. Sandbox tests skip cleanly when `BRIDGE_SANDBOX`/`BRIDGE_SANDBOX_WRITE` are unset.

---

## Sampling Rate

- **After every task commit:** Run the quick command plus `go test -count=1 -run 'TestFixtureLeakScan|TestImportDirection' .`
- **After every plan wave:** Run `go test -race -count=1 ./... && $(go env GOPATH)/bin/golangci-lint run ./...`
- **Before `/gsd-verify-work`:** Full suite green on both toolchains, plus the sandbox command run locally with `.env.test`
- **Max feedback latency:** 30 seconds (quick command)

---

## Per-Task Verification Map

Bound to plans after execution (factory jobs 028-053). Every command was run green on 2026-12-05 at `86e1d82`; sandbox rows also passed (21/21, 03-UAT.md).

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 03-02-T1 | 03-02 | 2 | FND-17 | — | N/A | unit | `go test -count=1 -run 'TestKYCStatus' ./shared` | ✅ | ✅ green |
| 03-03-T1 | 03-03 | 2 | FND-18 | path traversal (T-03-03) | `PathSegment` refuses `/` and `%2f` before any request | unit | `go test -count=1 -run TestPathSegment ./internal/request ./internal/transport` | ✅ | ✅ green |
| 03-04-T1 | 03-04 | 2 | FND-19 | PII in fixtures (T-03-04) | onboarding keys kept, names in `message` scrubbed | unit | `go test -count=1 ./internal/cmd/scrubfixtures` | ✅ | ✅ green |
| 03-05-T1 | 03-05 | 3 | FND-20 | PII in logs (T-03-06) | identity inputs validate and redact | unit | `go test -count=1 -run 'TestIdentity\|TestIdentificationTypeSpecValues\|TestDocumentPurposeSpecValues\|TestRedactIdentityTypes\|TestIsCountryCode' ./shared` | ✅ | ✅ green |
| 03-06-T1 | 03-06 | 3 | CUS-08 | EoP (T-03-08) | live client `ErrSandboxOnly` with 0 calls | unit + sandbox | `go test -count=1 -run 'TestSimulate' ./customers && go test -count=1 -run 'TestApprove' ./internal/sandboxtest` | ✅ | ✅ green |
| 03-07, 03-26-T1 | 03-07, 03-26 | 4 | CUS-01 | PII in logs (T-03-11) | `Validate` refuses before any request | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestValidate' ./customers` | ✅ | ✅ green |
| 03-08-T1 | 03-08 | 4 | APR-02 | PII in logs (T-03-14) | `false` flags sent | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./associatedpersons` | ✅ | ✅ green |
| 03-09-T1 | 03-09 | 4 | KYC-01 | URL leak (T-03-16) | link URL redacted | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./kyclinks` | ✅ | ✅ green |
| 03-10-T1 | 03-10 | 5 | CUS-02 | PII in logs (T-03-18) | redacted formatting | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./customers` | ✅ | ✅ green |
| 03-11-T1 | 03-11 | 5 | CUS-03 | query leak (T-03-20) | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./customers` | ✅ | ✅ green |
| 03-12-T1 | 03-12 | 5 | CUS-05 | path traversal (T-03-22) | N/A | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./customers` | ✅ | ✅ green |
| 03-13-T1 | 03-13 | 5 | CUS-06 | URL leak (T-03-23) | ToS URL never printed | unit + sandbox | `go test -count=1 -run 'TestCreateTosLink\|TestGetTosAcceptanceLink\|TestSandboxTos' ./customers` | ✅ | ✅ green |
| 03-14-T1 | 03-14 | 5 | CUS-09 | — | N/A | unit | `go test -count=1 -run 'TestStatus' ./customers` | ✅ | ✅ green |
| 03-15-T1 | 03-15 | 5 | CUS-10 | PII in logs (T-03-25) | questionnaire fields and selfie redacted | unit + sandbox | `go test -count=1 -run 'TestCreateIndividualQuestionnaire\|TestValidateIndividualQuestionnaire\|TestValidateIndividualAcceptsAllFields\|TestIndividualEnumsSpecValues\|TestRedactIndividualQuestionnaireFields\|TestRedactLivenessSelfie' ./customers` | ✅ | ✅ green |
| 03-16-T1 | 03-16 | 5 | CUS-11 | PII in logs (T-03-26) | business params redacted, false owner flags sent | unit + sandbox | `go test -count=1 -run 'TestCreateBusiness$\|TestCreateBusinessSendsOnlySetFields\|TestValidateBusiness$\|TestValidateBusinessAcceptsFullParams\|TestBusinessTypeIsKnown\|TestRedactCreateBusinessParams' ./customers` | ✅ | ✅ green |
| 03-17-T1 | 03-17 | 5 | APR-01 | PII in logs (T-03-28) | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestSandboxList' ./associatedpersons` | ✅ | ✅ green |
| 03-18-T1 | 03-18 | 6 | APR-03 | path traversal (T-03-29) | N/A | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./associatedpersons` | ✅ | ✅ green |
| 03-19-T1 | 03-19 | 6 | APR-04 | integrity (T-03-30) | partial bodies | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./associatedpersons` | ✅ | ✅ green |
| 03-20-T1 | 03-20 | 6 | APR-05 | path traversal (T-03-32) | N/A | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./associatedpersons` | ✅ | ✅ green |
| 03-21-T1 | 03-21 | 6 | KYC-02 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./kyclinks` | ✅ | ✅ green |
| 03-22-T1 | 03-22 | 6 | KYC-03 | query leak (T-03-34) | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./kyclinks` | ✅ | ✅ green |
| 03-23-T1 | 03-23 | 6 | CUS-07 | URL leak (T-03-36) | KYC URL never printed | unit + sandbox | `go test -count=1 -run 'TestGetKYCLink\|TestSandboxGetKYCLink' ./customers` | ✅ | ✅ green |
| 03-24-T1 | 03-24 | 7 | CUS-04 | integrity (T-03-38) | unset fields never sent | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./customers` | ✅ | ✅ green |
| 03-25-T1 | 03-25 | 7 | CUS-12 | PII in logs (T-03-40) | KYB fields redacted | unit + sandbox | `go test -count=1 -run 'TestCreateBusinessKYB\|TestBusinessKYBEnumsSpecValues\|TestValidateBusinessKYB\|TestRedactBusinessKYBFields' ./customers` | ✅ | ✅ green |
| 03-27-T1 | 03-27 | 1 (gap) | CUS-11 (G-03-24) | path traversal (T-03-45) | sandbox test reads person via typed Get | sandbox | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run '^TestSandboxCreateBusiness$' ./customers` | ✅ | ✅ green |
| all-T1 | all | — | all | PII in logs (T-03-48) | every PII type and list page redacted under all formatters | unit | `go test -count=1 -run TestRedact ./customers ./associatedpersons ./kyclinks ./shared` | ✅ | ✅ green |
| all-T1 | all | — | all | fixture leak | leak scan, import direction, schema map | existing | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection' . && go test -count=1 ./internal/schemamap` | ✅ | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `shared` `KYCStatus` type with `IsKnown`/`IsTerminal` (D-10), queued before CUS-08
- [x] `internal/request.PathSegment` refuses `/` in the value (R1), queued before any service job
- [x] `internal/cmd/scrubfixtures` keeps onboarding enum keys and scrubs names in `message` (R5), plus `leakAllowances` entries for spec fixtures used, queued before any fixture port
- [x] `testdata/sandbox/{customers,associatedpersons,kyclinks}/` and `testdata/spec/...` fixtures with provenance rows (per job)
- [x] Test files: `customers/*_test.go`, `associatedpersons/*_test.go`, `kyclinks/*_test.go`, `internal/sandboxtest/approved_test.go`

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Every endpoint passes against the real sandbox | all (success criterion 5) | Needs a sandbox API key in `.env.test`; never run in PR CI | Run the sandbox command above locally with `.env.test` present; every `TestSandbox*` must PASS, none SKIP. **Done 2026-12-05: 21/21 PASS, none skipped (03-UAT.md)** |
| Simulate approves the customer shape `ApprovedCustomer` creates | CUS-08 | Sandbox behaviour unverified for a bare individual (research open question 1) | Run `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxApprovedCustomer ./internal/sandboxtest`; if it fails, switch to the business-customer fallback. **Done 2026-12-05: PASS (03-UAT.md test 5)** |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 30s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated 2026-12-05

## Validation Audit 2026-12-05

| Metric | Count |
|---|---|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |
