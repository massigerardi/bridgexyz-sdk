---
phase: "4"
slug: "accounts"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-05"
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: `04-RESEARCH.md` § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing`, `internal/fakeserver`, `internal/testkit`, `internal/sandboxtest`; no assertion libraries) |
| **Config file** | none (`.golangci.yml` for lint) |
| **Quick run command** | `go vet ./externalaccounts/... ./wallets/... ./virtualaccounts/... ./internal/sandboxtest/... && go test -count=1 ./externalaccounts/... ./wallets/... ./virtualaccounts/... ./internal/sandboxtest/...` |
| **Full suite command** | `go build ./... && go vet ./... && go test -race -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && $(go env GOPATH)/bin/golangci-lint run ./... && go mod tidy -diff` |
| **Sandbox command** | `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -p 1 -run Sandbox ./externalaccounts/... ./wallets/... ./virtualaccounts/... ./internal/sandboxtest/...` |
| **Guards** | `go test -count=1 -run 'TestFixtureLeakScan\|TestImportDirection\|TestWiring' . && go test -count=1 ./internal/schemamap` |
| **Estimated runtime** | ~15 seconds (quick), ~150 seconds (full), sandbox depends on Bridge latency |

Offline tests run without `.env.test`. Sandbox tests skip cleanly when `BRIDGE_SANDBOX`/`BRIDGE_SANDBOX_WRITE` are unset. `golangci-lint` lives at `$(go env GOPATH)/bin` and is not on `PATH`.

---

## Sampling Rate

- **After every task commit:** Run the quick command for the touched package plus `go test -count=1 -run 'TestFixtureLeakScan|TestImportDirection' .`
- **After every plan wave:** Run the full suite command
- **Before `/gsd-verify-work`:** Full suite green on both toolchains, plus the sandbox command run locally with `.env.test`, with every refusal recorded as a CD row
- **Max feedback latency:** 30 seconds (quick command)

---

## Per-Task Verification Map

Seeded from `04-RESEARCH.md`; the planner refines Task IDs per plan.

| Requirement | Behavior | Test Type | Automated Command | File Exists | Status |
|-------------|----------|-----------|-------------------|-------------|--------|
| EXT-01 | per-type create bodies, key present, `Validate` refusals send nothing | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestValidate' ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-02 | per-type decode, unknown type keeps shared fields, redaction | unit + sandbox | `go test -count=1 -run 'TestGet\|TestDecode\|TestRedact' ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-03 | list query bytes, `All` paging and refusals | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll' ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-04 | PUT sends only set fields, no key | unit + sandbox | `go test -count=1 -run TestUpdate ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-05 | DELETE, no key, no body | unit + sandbox | `go test -count=1 -run TestDelete ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-06 | bodiless keyed deactivate/reactivate | unit + sandbox | `go test -count=1 -run 'TestDeactivate\|TestReactivate' ./externalaccounts` | ❌ W0 | ⬜ pending |
| EXT-07 | verify: no key, no body; 409 → `IsConflict` | unit + sandbox | `go test -count=1 -run TestVerify ./externalaccounts` | ❌ W0 | ⬜ pending |
| WAL-01 | create body `{"chain":...}`, key present | unit + sandbox | `go test -count=1 -run TestCreate ./wallets` | ❌ W0 | ⬜ pending |
| WAL-02 | `Get`/`GetByID`, balances as `Amount` | unit + sandbox | `go test -count=1 -run TestGet ./wallets` | ❌ W0 | ⬜ pending |
| WAL-03 | per-customer and cross-customer list/`All` | unit + sandbox | `go test -count=1 -run 'TestList\|TestAll' ./wallets` | ❌ W0 | ⬜ pending |
| WAL-04 | total balances bare-array decode | unit + sandbox | `go test -count=1 -run TestTotalBalances ./wallets` | ❌ W0 | ⬜ pending |
| WAL-05 | history time window, `All` keeps filters | unit + sandbox | `go test -count=1 -run 'TestHistory\|TestAllHistory' ./wallets` | ❌ W0 | ⬜ pending |
| WAL-06 | simulate deposit, live refusal, `FundedWallet` | unit + sandbox | `go test -count=1 -run 'TestSimulate\|TestFunded' ./wallets ./internal/sandboxtest` | ❌ W0 | ⬜ pending |
| VAC-01 | create body, deposit instructions decode (string/array rails) | unit + sandbox | `go test -count=1 -run 'TestCreate\|TestInstructions' ./virtualaccounts` | ❌ W0 | ⬜ pending |
| VAC-02..05 | get, list by status, partial PUT, bodiless actions | unit + sandbox | `go test -count=1 -run 'TestGet\|TestList\|TestAll\|TestUpdate\|TestDeactivate\|TestReactivate' ./virtualaccounts` | ❌ W0 | ⬜ pending |
| VAC-06 | history filters, `deposit_id` XOR `deposit_ids[]`, `All` paging | unit + sandbox | `go test -count=1 -run 'TestHistory\|TestAllHistory' ./virtualaccounts` | ❌ W0 | ⬜ pending |
| VAC-07 | at-most-one cursor/time refusal, `All` refuses time filters | unit + sandbox | `go test -count=1 -run TestHistoryAcrossCustomers ./virtualaccounts` | ❌ W0 | ⬜ pending |
| VAC-08 | simulate body, `{success, message}` decode, live refusal | unit + sandbox | `go test -count=1 -run TestSimulateDeposit ./virtualaccounts` | ❌ W0 | ⬜ pending |
| VAC-09 | `IsKnown` for status and event type | unit | `go test -count=1 -run 'TestEventType\|TestStatus' ./virtualaccounts` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `externalaccounts/helpers_test.go`, `wallets/helpers_test.go`, `virtualaccounts/helpers_test.go`, created by each package's opener job, copied from `associatedpersons/helpers_test.go`
- [ ] `*/sandbox_helpers_test.go` per package
- [ ] `testdata/sandbox/{externalaccounts,wallets,virtualaccounts}/` scrubbed captures, after the scrub-keys prerequisite
- [ ] Prerequisites on `main`: `ApprovedCustomer` address, scrub kept keys and leak allowances, `shared` enum additions

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Sandbox endpoint behaviour | all | Needs `.env.test` with a sandbox key; never runs in CI on PRs | Run the sandbox command above locally |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
