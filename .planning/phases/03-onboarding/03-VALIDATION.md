---
phase: "3"
slug: "onboarding"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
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

Seeded per requirement from research; task IDs are bound once PLAN.md files exist.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| TBD | TBD | 1 | (pre) KYCStatus | — | N/A | unit | `go test -count=1 -run 'TestKYCStatus' ./shared` | ❌ W0 | ⬜ pending |
| TBD | TBD | 1 | (pre) R1 | path traversal | `PathSegment` refuses `/` in value | unit | `go test -count=1 -run TestPathSegment ./internal/request` | ✅ file, ❌ case | ⬜ pending |
| TBD | TBD | 1 | (pre) scrub R5 | PII in fixtures | onboarding keys kept, names in `message` scrubbed | unit | `go test -count=1 ./internal/cmd/scrubfixtures` | ✅ file, ❌ cases | ⬜ pending |
| TBD | TBD | — | CUS-01 | PII in logs | `Validate` refuses before any request | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestValidate' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-02 | PII in logs | redacted formatting | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-03 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-04 | integrity | unset fields never sent | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-05 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-06 | URL leak | ToS URL never printed | unit + sandbox | `go test -count=1 -run 'TestCreateTosLink\|TestGetTosAcceptanceLink\|TestSandboxTos' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-07 | URL leak | KYC URL never printed | unit + sandbox | `go test -count=1 -run 'TestGetKYCLink\|TestSandboxGetKYCLink' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-08 | EoP | live client `ErrSandboxOnly` with 0 calls | unit + sandbox | `go test -count=1 -run 'TestSimulate' ./customers && go test -count=1 -run 'TestApprove' ./internal/sandboxtest` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | CUS-09 | — | N/A | unit | `go test -count=1 -run 'TestStatus' ./customers` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | APR-01 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestSandboxList' ./associatedpersons` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | APR-02 | PII in logs | `false` flags sent | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./associatedpersons` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | APR-03 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./associatedpersons` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | APR-04 | integrity | partial bodies | unit + sandbox | `go test -count=1 -run 'TestUpdate\|TestSandboxUpdate' ./associatedpersons` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | APR-05 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestDelete\|TestSandboxDelete' ./associatedpersons` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | KYC-01 | URL leak | link URL redacted | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestSandboxCreate' ./kyclinks` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | KYC-02 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestGet\|TestSandboxGet' ./kyclinks` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | KYC-03 | — | N/A | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll\|TestSandboxList' ./kyclinks` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | all | PII in logs | every PII type redacted under all formatters | unit | `go test -count=1 -run TestRedact ./customers ./associatedpersons ./kyclinks` | ❌ W0 | ⬜ pending |
| TBD | TBD | — | all | fixture leak | leak scan, import direction, schema map | existing | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection' . && go test -count=1 ./internal/schemamap` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `shared` `KYCStatus` type with `IsKnown`/`IsTerminal` (D-10), queued before CUS-08
- [ ] `internal/request.PathSegment` refuses `/` in the value (R1), queued before any service job
- [ ] `internal/cmd/scrubfixtures` keeps onboarding enum keys and scrubs names in `message` (R5), plus `leakAllowances` entries for spec fixtures used, queued before any fixture port
- [ ] `testdata/sandbox/{customers,associatedpersons,kyclinks}/` and `testdata/spec/...` fixtures with provenance rows (per job)
- [ ] Test files: `customers/*_test.go`, `associatedpersons/*_test.go`, `kyclinks/*_test.go`, `internal/sandboxtest/approved_test.go`

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Every endpoint passes against the real sandbox | all (success criterion 5) | Needs a sandbox API key in `.env.test`; never run in PR CI | Run the sandbox command above locally with `.env.test` present; every `TestSandbox*` must PASS, none SKIP |
| Simulate approves the customer shape `ApprovedCustomer` creates | CUS-08 | Sandbox behaviour unverified for a bare individual (research open question 1) | Run `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run TestSandboxApprovedCustomer ./internal/sandboxtest`; if it fails, switch to the business-customer fallback |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
