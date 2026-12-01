---
phase: "1"
slug: "foundations"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-01"
---

# Phase 1 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: `01-RESEARCH.md` § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (stdlib `testing`, `net/http/httptest`; no assertion libraries) |
| **Config file** | none — `.golangci.yml` created by FND-01 |
| **Quick run command** | `go test ./... -count=1` |
| **Full suite command** | `go vet ./... && go test -race -shuffle=on -count=1 ./... && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test -count=1 ./... && golangci-lint run` |
| **Sandbox gate** | `BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox -v ./...` (needs `.env.test`) |
| **No-network proof** | `HTTPS_PROXY=http://127.0.0.1:9 HTTP_PROXY=http://127.0.0.1:9 go test -count=1 -v ./... 2>&1 \| grep -c 'set BRIDGE_SANDBOX=1'` |
| **Estimated runtime** | ~30 seconds (quick), ~120 seconds (full) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./<touched packages> -count=1 && go vet ./...`
- **After every plan wave:** Run the full suite command
- **Before `/gsd-verify-work`:** Full suite green on go1.26.11 and go1.27.4, no-network proof passes, sandbox gate run by a human with `.env.test`
- **Max feedback latency:** 120 seconds

---

## Per-Task Verification Map

Task IDs are `<phase>-<plan>-<task>` (for example `01-03-02` = plan 01-03, Task 2). Threat refs point to each plan's `<threat_model>`. Each plan's task `<verify>` blocks hold the exact gate commands. The commands below are the per-requirement summary.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 01-04-01, 01-04-02 | 01-04 | 4 | SPEC-01 | T-01-06, T-01-07 | Vendored spec SHA-256 pinned; malformed SCHEMA-MAP rows refused | unit | `go test ./internal/schemamap -run 'TestVendoredSpec\|TestSchemaMap\|TestParse' -count=1` | ❌ W0 | ⬜ pending |
| 01-09-01 | 01-09 | 5 | SPEC-02 | T-01-19 | Append-only log, ids never renumbered | static | `for t in verify simulate_deposit payment_rails simulate_kyc_approval DELETE event_type drain 201 128; do grep -qi "$t" docs/CONTRACT-DECISIONS.md \|\| echo MISSING $t; done` | ❌ W0 | ⬜ pending |
| 01-09-02, 01-09-03 | 01-09 | 5 | SPEC-03 | T-01-17, T-01-18 | Read-only tool, capped and timed-out fetch | unit | `go test ./internal/cmd/specdrift -count=1` | ❌ W0 | ⬜ pending |
| 01-01-01, 01-02-01, 01-02-02 | 01-01, 01-02 | 1, 2 | FND-01 | T-01-SC, T-01-02, T-01-57 | Single runtime dependency; CI without secrets; union merge limited to CHANGELOG.md | build + static | `test "$(go list -m all \| wc -l)" -eq 2 && grep -qx 'go 1.26' go.mod && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./... && GOTOOLCHAIN=go1.27.4 go test ./... && golangci-lint config verify && git check-attr merge CHANGELOG.md` | ❌ W0 | ⬜ pending |
| 01-03-01, 01-03-02 | 01-03 | 3 | FND-02 | T-01-04, T-01-05 | Import direction enforced | static + unit | `grep -qx '## Architecture rules' AGENTS.md && go test . -run 'TestImportDirection\|TestImportViolations' -count=1` | ❌ W0 | ⬜ pending |
| 01-11-01, 01-11-02, 01-11-03 | 01-11 | 5 | FND-03 | T-01-22, T-01-23, T-01-24, T-01-25, T-01-27 | Key/host mismatch refused; no redirects followed; 10 MiB response cap; no base-URL option | unit | `go test -race . ./internal/transport -run 'TestNew\|TestWithHTTPClient\|TestSend_Headers\|TestSend_Redirect\|TestSend_ResponseCap\|TestSend_TransportError\|TestNoBaseURLOption' -count=1` | ❌ W0 | ⬜ pending |
| 01-05-01, 01-05-02 | 01-05 | 4 | FND-04 | T-01-08, T-01-09, T-01-10 | `Error()`/`%#v`/slog never contain message, reasons or body | unit | `go test ./shared ./internal/transport -run 'TestAPIError\|TestNewAPIError\|TestIs\|TestRetryAfter\|TestUnreadable' -count=1` | ❌ W0 | ⬜ pending |
| 01-06-01, 01-06-02, 01-07-01 | 01-06, 01-07 | 4 | FND-05 | T-01-11, T-01-12, T-01-13, T-01-14 | Lossless Amount; key refuses CR/LF and never prints | unit | `go test ./shared -run 'TestAmount\|TestTimestamp\|TestDate\|TestNullable\|TestIdempotencyKey' -count=1` | ❌ W0 | ⬜ pending |
| 01-10-01, 01-10-02 | 01-10 | 5 | FND-06 | T-01-20, T-01-21 | `Address` redacted; open enums | unit | `go test ./shared -run 'TestEnum\|TestAddress' -count=1` | ❌ W0 | ⬜ pending |
| 01-08-01, 01-08-02, 01-12-01 | 01-08, 01-12 | 5, 6 | FND-07 | T-01-15, T-01-16, T-01-32 | Blank, `.`, `..` refused; segments escaped; no net/url path join | unit + static | `go test ./internal/request ./internal/transport -run 'TestPathSegment\|TestPath\|TestSet\|TestAddStrings\|TestCheckPath' -count=1 && ! (grep -rn --include='*.go' 'JoinPath' . \| grep -vE ':[0-9]+:[[:space:]]*//')` | ❌ W0 | ⬜ pending |
| 01-12-01, 01-12-02 | 01-12 | 6 | FND-08 | T-01-28, T-01-29, T-01-31 | Blank key refused with 0 requests; one attempt only | unit | `go test -race ./internal/transport -run 'TestPolicy\|TestSend_Idempotency\|TestSend_NoRetry\|TestSend_Bodiless\|TestVerbs' -count=1` | ❌ W0 | ⬜ pending |
| 01-12-01, 01-16-02 | 01-12, 01-16 | 6, 7 | FND-09 | T-01-30 | `simulate_*` on live → `ErrSandboxOnly`, 0 requests | unit | `go test . ./internal/transport -run 'TestSimulate\|TestDo_Simulate' -count=1` | ❌ W0 | ⬜ pending |
| 01-19-01, 01-19-02, 01-19-03 | 01-19 | 8 | FND-10 | T-01-47, T-01-48, T-01-49 | No secret in any verb, slog, hex or decimal-byte form, or wrapped `*url.Error` | unit | `go test ./... -run 'Redact' -count=1` | ❌ W0 | ⬜ pending |
| 01-13-01, 01-13-02, 01-14-01, 01-14-02 | 01-13, 01-14 | 7, 8 | FND-11 | T-01-33, T-01-34, T-01-35, T-01-56 | Leak scan fails on planted PII; fake server never reaches the network; fixtures only through the scrub tool | unit | `go test ./internal/fakeserver ./internal/cmd/scrubfixtures -count=1 && go test . -run 'TestFixtureLeakScan\|TestLeakScanDetects' -count=1 && go test ./internal/transport -run TestErrorFixtures -count=1` | ❌ W0 | ⬜ pending |
| 01-17-01, 01-17-02 | 01-17 | 8 | FND-12 | T-01-41, T-01-42, T-01-43, T-01-44 | `.env.test` ignored; dotenv errors omit line text | unit + static | `go test ./internal/dotenv ./internal/sandboxtest -count=1 && git ls-files --error-unmatch .env.test.example && git check-ignore -q .env.test` | ❌ W0 | ⬜ pending |
| 01-18-01, 01-18-02 | 01-18 | 8 | FND-13 | T-01-45, T-01-46 | Iterator always terminates | unit | `go test -race ./shared ./internal/pagination -run 'TestPage\|TestCursorParams\|TestAll\|TestFail\|TestLimit' -count=1` | ❌ W0 | ⬜ pending |
| 01-15-01, 01-15-02 | 01-15 | 7 | FND-14 | T-01-36 | All services share the guarded transport | unit | `go test . -run TestWiring -count=1` | ❌ W0 | ⬜ pending |
| 01-16-02 | 01-16 | 7 | FND-15 | T-01-38, T-01-40 | `Do` applies every guard | unit | `go test . -run TestDo -count=1` | ❌ W0 | ⬜ pending |
| 01-16-01 | 01-16 | 7 | FND-16 | T-01-39 | Raw bytes in no formatter verb | unit | `go test ./shared ./internal/transport -run 'TestRaw\|TestSend_AttachesRaw' -count=1` | ❌ W0 | ⬜ pending |
| 01-01-01, 01-20-01, 01-20-02, 01-21-02 | 01-01, 01-20, 01-21 | 1, 9, 10 | FX-01 | T-01-50, T-01-51, T-01-53, T-01-54 | No `Idempotency-Key` on GET; key only in gitignored `.env.test` | unit + sandbox | `go test ./exchangerates -count=1` ; `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] golangci-lint v2.15 installed locally (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`), or CI accepted as the only lint gate
- [ ] No test files exist yet (greenfield). Each requirement job creates its own tests in queue order: in-file `roundTripFunc` doubles (FND-03/FND-08), then `internal/fakeserver` (FND-11), then `internal/sandboxtest` (FND-12)
- [ ] `internal/testkit` — `root.go` (`Root`, `Path`) in FND-02; `redact.go` (`RedactionOutputs`, extended verbs `%s %q %x %d`, hex/decimal-byte detection) in FND-10

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| `ExchangeRates.Get` succeeds against the real sandbox | FX-01 | Needs a human-provided `sk-test` key in `.env.test` (not committed, absent today) | Create `.env.test` with `BRIDGE_API_KEY=sk-test-…`, run `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` |
| CI green on Go 1.26 and 1.27 rows | FND-01 | Needs GitHub Actions run | Push branch when asked; check the `ci.yml` matrix |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 120s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
