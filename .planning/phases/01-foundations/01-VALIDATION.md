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

Task IDs are filled in once plans exist. Rows are keyed by requirement until then.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| TBD | TBD | TBD | SPEC-01 | — | Vendored spec SHA-256 pinned | unit | `go test ./internal/schemamap -run 'TestVendoredSpec\|TestSchemaMap' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | SPEC-02 | — | N/A | static | `for t in verify simulate_deposit payment_rails simulate_kyc_approval DELETE event_type drain 201 128; do grep -qi "$t" docs/CONTRACT-DECISIONS.md \|\| echo MISSING $t; done` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | SPEC-03 | — | N/A | unit | `go test ./internal/cmd/specdrift -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-01 | — | Single runtime dependency | build + static | `test "$(go list -m all \| wc -l)" -eq 2 && grep -qx 'go 1.26' go.mod && GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./... && GOTOOLCHAIN=go1.27.4 go test ./... && golangci-lint config verify` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-02 | — | Import direction enforced | static + unit | `grep -qE '^## (Architecture rules\|Naming grammar\|Testing rules)' AGENTS.md && go test . -run TestImportDirection -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-03 | key/host guard | Key/host mismatch refused; no redirects followed; 10 MiB response cap; no base-URL option | unit | `go test . ./internal/transport -run 'TestNew\|TestWithHTTPClient\|TestSend_Headers\|TestSend_Redirect\|TestSend_ResponseCap' -count=1 && ! grep -rniE 'BaseURL\s*(string\|option)\|WithBaseURL' --include='*.go' .` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-04 | error leakage | `Error()`/`%#v`/slog never contain message, reasons or body | unit | `go test ./shared ./internal/transport -run 'TestAPIError\|TestNewAPIError\|TestIs\|TestRetryAfter\|TestUnreadable' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-05 | — | N/A | unit | `go test ./shared -run 'TestAmount\|TestTimestamp\|TestDate\|TestNullable' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-06 | PII | `Address` redacted | unit | `go test ./shared -run 'TestEnum\|TestAddress' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-07 | path traversal | Blank, `.`, `..` refused; segments escaped; no `url.JoinPath` | unit + static | `go test ./internal/request ./internal/transport -run 'TestPathSegment\|TestQuery\|TestCheckPath' -count=1 && ! grep -rn 'url.JoinPath' --include='*.go' .` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-08 | duplicate money movement | Blank key refused with 0 requests; one attempt only | unit | `go test ./internal/transport -run 'TestPolicy\|TestSend_Idempotency\|TestSend_NoRetry' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-09 | simulate on live | `simulate_*` on live → `ErrSandboxOnly`, 0 requests | unit | `go test . ./internal/transport -run 'TestSimulate\|TestDo_Simulate' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-10 | secret/PII leakage | No secret in any verb, slog, hex or decimal-byte form, or wrapped `*url.Error` | unit | `go test ./... -run 'Redact' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-11 | fixture PII leakage | Leak scan fails on planted PII | unit | `go test ./internal/fakeserver ./internal/cmd/scrubfixtures -count=1 && go test . -run TestFixtureLeakScan -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-12 | secret in repo | `.env.test` ignored; dotenv errors omit line text | unit + static | `go test ./internal/dotenv ./internal/sandboxtest -count=1 && git ls-files --error-unmatch .env.test.example && git check-ignore -q .env.test` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-13 | — | N/A | unit | `go test ./shared ./internal/pagination -run 'TestPage\|TestCursorParams\|TestAll\|TestFail' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-14 | — | N/A | unit | `go test . -run TestWiring -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-15 | guard bypass | `Do` applies every guard | unit | `go test . -run TestDo -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FND-16 | raw body leakage | Raw bytes in no formatter verb | unit | `go test ./shared ./internal/transport -run 'TestRaw\|TestSend_AttachesRaw' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | FX-01 | — | No `Idempotency-Key` on GET | unit + sandbox | `go test ./exchangerates -count=1` ; `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` | ❌ W0 | ⬜ pending |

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
