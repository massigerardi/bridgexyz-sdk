---
phase: 01-foundations
verified: 2026-12-02T15:55:57Z
status: passed
score: 8/8 must-haves verified
covered_files: [".env.test.example",".gitattributes",".github/workflows/ci.yml",".gitignore",".golangci.yml",".planning/phases/01-foundations/01-01-PLAN.md",".planning/phases/01-foundations/01-02-PLAN.md",".planning/phases/01-foundations/01-03-PLAN.md",".planning/phases/01-foundations/01-04-PLAN.md",".planning/phases/01-foundations/01-05-PLAN.md",".planning/phases/01-foundations/01-06-PLAN.md",".planning/phases/01-foundations/01-07-PLAN.md",".planning/phases/01-foundations/01-08-PLAN.md",".planning/phases/01-foundations/01-09-PLAN.md",".planning/phases/01-foundations/01-10-PLAN.md",".planning/phases/01-foundations/01-11-PLAN.md",".planning/phases/01-foundations/01-12-PLAN.md",".planning/phases/01-foundations/01-13-PLAN.md",".planning/phases/01-foundations/01-14-PLAN.md",".planning/phases/01-foundations/01-15-PLAN.md",".planning/phases/01-foundations/01-16-PLAN.md",".planning/phases/01-foundations/01-17-PLAN.md",".planning/phases/01-foundations/01-18-PLAN.md",".planning/phases/01-foundations/01-19-PLAN.md",".planning/phases/01-foundations/01-20-PLAN.md",".planning/phases/01-foundations/01-21-PLAN.md","AGENTS.md","CHANGELOG.md","associatedpersons/associatedpersons.go","bridge.go","bridge_test.go","client_do_test.go","customers/customers.go","do.go","doc.go","docs/CONTRACT-DECISIONS.md","docs/SCHEMA-MAP.md","exchangerates/exchangerates.go","exchangerates/exchangerates_test.go","externalaccounts/externalaccounts.go","fixtures_leak_test.go","go.mod","go.sum","imports_test.go","internal/cmd/scrubfixtures/main.go","internal/cmd/scrubfixtures/scrub.go","internal/cmd/scrubfixtures/scrub_test.go","internal/cmd/specdrift/compare.go","internal/cmd/specdrift/errors_test.go","internal/cmd/specdrift/fetch.go","internal/cmd/specdrift/fetch_test.go","internal/cmd/specdrift/fixtures_test.go","internal/cmd/specdrift/main.go","internal/cmd/specdrift/run_test.go","internal/cmd/specdrift/scope.go","internal/cmd/specdrift/vendored_test.go","internal/dotenv/dotenv.go","internal/dotenv/dotenv_test.go","internal/fakeserver/fakeserver.go","internal/fakeserver/fakeserver_test.go","internal/fakeserver/rules.go","internal/pagination/control_test.go","internal/pagination/pagination.go","internal/pagination/pagination_test.go","internal/request/query.go","internal/request/query_test.go","internal/request/request.go","internal/request/request_test.go","internal/sandboxtest/sandboxtest.go","internal/sandboxtest/sandboxtest_test.go","internal/schemamap/schemamap.go","internal/schemamap/schemamap_test.go","internal/testkit/redact.go","internal/testkit/redact_test.go","internal/testkit/root.go","internal/transport/apierror.go","internal/transport/apierror_fixture_test.go","internal/transport/apierror_test.go","internal/transport/client.go","internal/transport/client_test.go","internal/transport/limits_test.go","internal/transport/policy.go","internal/transport/policy_test.go","internal/transport/raw_test.go","internal/transport/redact.go","internal/transport/redact_test.go","internal/transport/send.go","internal/transport/send_policy_test.go","internal/transport/send_test.go","internal/transport/simulate_test.go","internal/transport/verbs.go","internal/transport/verbs_test.go","internal/transport/version.go","kyclinks/kyclinks.go","liquidationaddresses/liquidationaddresses.go","nobaseurl_test.go","options.go","options_test.go","prefundedaccounts/prefundedaccounts.go","redact.go","redact_test.go","sandbox_gate_test.go","shared/address.go","shared/address_test.go","shared/amount.go","shared/amount_test.go","shared/cursor.go","shared/cursor_test.go","shared/date.go","shared/date_test.go","shared/enums.go","shared/enums_test.go","shared/errors.go","shared/errors_test.go","shared/idempotency.go","shared/idempotency_test.go","shared/nullable.go","shared/nullable_test.go","shared/page.go","shared/page_test.go","shared/predicates.go","shared/predicates_test.go","shared/rails.go","shared/raw.go","shared/raw_test.go","shared/recovery.go","shared/recovery_test.go","shared/redact_test.go","shared/timestamp.go","shared/timestamp_test.go","spec/README.md","spec/bridge-openapi.json","staticmemos/staticmemos.go","testdata/README.md","testdata/errors/400_invalid_parameters_key_object.json","testdata/errors/400_invalid_parameters_key_string.json","testdata/errors/401_not_allowed.json","testdata/errors/403_developer_limits_exceeded.json","testdata/errors/404_not_found.json","testdata/errors/409_resource_state_conflict.json","testdata/errors/422_bad_idempotency_key.json","testdata/errors/429_rate_limited.json","testdata/errors/500_empty.json","testdata/errors/500_unexpected.json","testdata/sandbox/exchangerates/get_usd_mxn.json","testdata/spec/exchangerates/get.json","transfers/transfers.go","virtualaccounts/virtualaccounts.go","wallets/wallets.go","webhooks/webhooks.go","wiring_test.go"]
covered_digest: "v4:sha256:49f21758aed68e30a2b228cba1a40027f6d9f7ff785bc588374497f0ae6e638c"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 7/8
  gaps_closed:
    - "After the reported sandbox pass, docs/CONTRACT-DECISIONS.md marks CD-20 `yes (<run date>, FX-01)`, appends sandbox evidence to CD-11, CD-17, CD-18 and CD-19 without flipping them, and changes no other row (plan 01-21 must_have)"
  gaps_remaining: []
  regressions: []
---

# Phase 1: Foundations Verification Report

**Phase Goal:** Every request the SDK sends is authenticated, sent to the right host, idempotency-checked, validated and decoded correctly, proven by one real GET against the Bridge sandbox, and every service can then be built in its own package without touching shared files.
**Verified:** 2026-12-02T15:55:57Z
**Status:** passed
**Re-verification:** Yes. This run follows the gap closure in quick task 261202-mj4 (commits d4e9272 and b4c30bb on `main`, HEAD ef8db26).

**Evidence base for this run.** The first run (3f7fe04, 15:10Z) verified the code and behaviour in depth; see the git history of this file. Since then, the only file outside `.planning/` that changed is `docs/CONTRACT-DECISIONS.md` (`git diff --stat 3f7fe04 HEAD -- . ':(exclude).planning'` lists only that file, 5 lines changed). So this run checks the failed must-have in full and re-runs the regression checks for the rest:

- `go build ./... && go vet ./...` on go1.27.3: OK
- `go test -count=1 -v ./...` with `BRIDGE_SANDBOX` unset and `HTTPS_PROXY`/`HTTP_PROXY` set to a dead port: exit 0. All 13 packages with tests report ok, with 0 FAIL lines and 8 skip messages containing `set BRIDGE_SANDBOX=1`. `TestSandboxExchangeRatesGet` and `TestSandboxUnauthorized` both SKIP. The first report said "14 test packages", which was a miscount: `go list` shows 24 packages, 11 of them stubs with no test files.
- With the cached go1.26.11 toolchain (`GOPROXY=off`, no download), `go vet ./...` and the dead-proxy `go test -count=1 ./...` passed: 13 ok.
- `go mod tidy -diff`: exit 0. `go list -m all`: 2 lines.
- `$(go env GOPATH)/bin/golangci-lint` v2.15.0: `config verify` OK, and `run ./...` reported 0 issues.

No test ran with `BRIDGE_SANDBOX` set, no call went to Bridge or GitHub, and `.env.test` was not read.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: sandbox gate `ExchangeRates.Get` passes against the real sandbox. Offline, `go test ./...` makes no network call and the sandbox tests skip with a clear message. | ✓ VERIFIED | Human gate pass (01-UAT.md test 23). This run's dead-proxy suite passed with both gate tests SKIP and 8 `set BRIDGE_SANDBOX=1` messages. `sandbox_gate_test.go` is unchanged. |
| 2 | SC2: every local refusal happens before any network call (key/host guard, path ids, simulate on live, idempotency policy), through service methods and `Client.Do`. | ✓ VERIFIED (regression) | The code is unchanged since the first run. That run's full evidence came from the probe module and named tests, and the suite still passes on 1.26.11 and 1.27.3. |
| 3 | SC3: `*shared.APIError` formatting and predicates, raw JSON never printed, and no leaks through formatters, slog or `*url.Error`. | ✓ VERIFIED (regression) | Code unchanged; the redaction and error-fixture tests pass. |
| 4 | SC4: `Amount` encodes as a JSON string that keeps the scale, `Timestamp` accepts both formats, open enums report `IsKnown`, and the `pagination.All` invariants hold. | ✓ VERIFIED (regression) | Code unchanged; the `shared` and `internal/pagination` packages pass. |
| 5 | SC5: spec pin, SCHEMA-MAP, CONTRACT-DECISIONS, the drift script, AGENTS.md, the 12-service client, the independent fake server, both toolchains and the single dependency. | ✓ VERIFIED (regression) | Two module lines and a clean tidy check. Both toolchains pass. CONTRACT-DECISIONS still has 30 ordered rows (see truth 8). |
| 6 | Goal clause: every service can be built in its own package without touching shared files. | ✓ VERIFIED (regression) | Still 11 stub packages wired in `bridge.New`. `TestImportDirection` passes. |
| 7 | Plan 01-02 CI: tidy, vet, race and lint on 1.26.x/1.27.x, `contents: read`, no secrets. | ✓ VERIFIED | The config is unchanged and lint is clean locally. UAT test 24 recorded a green GitHub Actions run (46909668133) on both rows. The first run had marked this "config only, pending CI"; the human run closed that. |
| 8 | Plan 01-21: after the gate pass, CONTRACT-DECISIONS marks CD-20 `yes (<run date>, FX-01)`, appends sandbox evidence to CD-11/17/18/19 without flipping them, and changes no other row. | ✓ VERIFIED | The 01-21 grep `^\| CD-20 \|.*\| yes \(20[0-9]{2}-…, FX-01\) \|` matches, and the cell reads `yes (2026-12-02, FX-01)`. The Sandbox-verified cells of CD-11 (`n/a (offline behaviour)`) and CD-17/18/19 (`no`) are unchanged from ce837de. A per-cell awk against ce837de shows every cell except Evidence unchanged in those 5 rows (Sandbox-verified also changed on CD-20 only), with each Evidence cell being its seed text plus one appended `…observed in sandbox on 2026-12-02 (FX-01, TestSandbox…)` item. Every line outside the 5 rows is byte-identical to ce837de. Plan 01-09's ordered-rows awk passes with 30 rows. There is no CD-31 (the gate found no contract difference). No TBD/FIXME/XXX. |

**Score:** 8/8 truths verified (0 present-but-behaviour-unverified)

### Evidence wording departure from 01-21 (justified, recorded)

Plan 01-21 Task 2 step 3 suggested evidence text that claimed wire details ("rate fields as decimal strings", "updated_at RFC 3339 with milliseconds", "401 {code, message} with x-request-id"). The quick plan 261202-mj4 replaced it on purpose and recorded why. The objective says the human reported only "pass" and no response bodies were captured. Its context notes that `shared.Amount` and `shared.Timestamp` accept several encodings, so a passing decode proves no wire form, and that `Code` falls back across `code`/`error`/`errors[0].code`. The plan's verify gate rejects over-claim phrases (`decimal string|millisecond|rfc 3339|{code`).

I checked each appended item against `sandbox_gate_test.go` and the code facts it cites:

- **CD-20 and CD-18:** `TestSandboxExchangeRatesGet` asserts `IsPositive()` on all three rates.
- **CD-20 and CD-19:** the same test asserts `!UpdatedAt.IsZero()` and that `UpdatedAt` is no more than 1 h in the future.
- **CD-20:** the same test asserts that `RawJSON()` contains `"midmarket_rate"`.
- **CD-11:** `TestSandboxUnauthorized` asserts `IsUnauthorized` (status 401, `shared/predicates.go:24`), `errors.AsType[*shared.APIError]`, `Code == "not_allowed"` and a non-empty `RequestID`. `RequestID` comes only from `X-Request-Id` (`internal/transport/apierror.go:51`).
- **CD-17:** `Content-Type: application/json` is set on every request (`internal/transport/send.go:77`), and the gate GET succeeded.

No item claims more than the tests show. This matches 01-21's own threat T-01-55 ("a cell never claims more than the sandbox showed"), so the departure strengthens the must-have and does not weaken it.

### Recorded departures from plan must_haves (carried from the first run, unchanged)

The departures for FND-04, FND-13, FND-14, FND-16, FX-01 (dotenv gate flags), FND-05/FND-10 (IdempotencyKey JSON), FND-10 (caller containers), FND-03 (recursive `*url.Error` strip) and FND-12 (`transport.New` in sandboxtest) are still justified as listed in the first report (git history of this file, 3f7fe04). None of the code involved changed.

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `docs/CONTRACT-DECISIONS.md` | CD-1..CD-30 plus the post-gate updates | ✓ VERIFIED | Previously ⚠️ PARTIAL. It now contains `yes (2026-12-02, FX-01)` and gate evidence on 5 rows. |
| All other phase artifacts | (see first report) | ✓ VERIFIED (regression) | Unchanged since 3f7fe04. Build, vet, tests and lint pass. |

### Key Link Verification

| From | To | Via | Status |
|---|---|---|---|
| CONTRACT-DECISIONS Evidence cells of CD-11/17/18/19/20 | `sandbox_gate_test.go` | each item names `TestSandboxExchangeRatesGet` or `TestSandboxUnauthorized` and restates only that test's assertions | ✓ WIRED |
| All links from the first report (`bridge.New`→guard, services→shared client, `Do`→`Send`, `Get`→`Send`, `AttachRawJSON`, `newAPIError`, `Page` item raw, `sandboxtest`→`dotenv`, specdrift→schemamap) | | | ✓ WIRED (code unchanged; tests pass) |

### Data-Flow Trace (Level 4)

Same as in the first run. `exchangerates.Rate` and `shared.APIError` both carry real data (UAT 23). No code change.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| 01-21 CD-20 gate | `grep -qE '^\| CD-20 \|.*\| yes \(20[0-9]{2}-[0-9]{2}-[0-9]{2}, FX-01\) \|' docs/CONTRACT-DECISIONS.md` | exit 0 | ✓ PASS |
| Append-only, unchanged cells | per-cell awk vs `git show ce837de:docs/CONTRACT-DECISIONS.md` over CD-11/17/18/19/20 | edited=5, all prefixes intact, no over-claim | ✓ PASS |
| No other line changed | `diff` of ce837de and HEAD with the 5 rows removed | identical | ✓ PASS |
| Ordered rows (plan 01-09) | ordered-rows awk | rows=30, no errors | ✓ PASS |
| Offline suite, no network | `env -u BRIDGE_SANDBOX HTTPS_PROXY=… HTTP_PROXY=… go test -count=1 -v ./...` | 13 ok, 0 FAIL, 8 skip messages | ✓ PASS |
| Go 1.26 floor | `GOPROXY=off GOTOOLCHAIN=go1.26.11 go vet ./... && go test -count=1 ./...` | 13 ok | ✓ PASS |
| Tidy / single dependency | `go mod tidy -diff`; `go list -m all \| wc -l` | exit 0; 2 | ✓ PASS |
| Lint | `golangci-lint config verify && run ./...` | 0 issues | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exists and no plan declares one, so Step 7c does not apply.

### Requirements Coverage

| Requirement | Source Plan | Status | Evidence |
|---|---|---|---|
| SPEC-01, SPEC-03, FND-01..FND-16 | 01-01..01-20 | ✓ SATISFIED | as in the first report; code unchanged, regression checks pass |
| SPEC-02 | 01-09 | ✓ SATISFIED | 30 ordered rows. Rules paragraph and append-only rule respected by the 261202-mj4 edit. |
| FX-01 | 01-01, 01-20, 01-21 | ✓ SATISFIED | Human sandbox gate PASS (UAT 23), and the offline skip proof holds. The 01-21 doc follow-up is now done (CD-20 `yes (2026-12-02, FX-01)`). REQUIREMENTS.md marks it `[x]` / Complete. |

All 20 phase IDs are declared in plan frontmatter and mapped to Phase 1 in REQUIREMENTS.md. None is orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `docs/CONTRACT-DECISIONS.md` | — | TBD/FIXME/XXX | — | none found |
| `.planning/phases/01-foundations/01-VALIDATION.md` | frontmatter, FND-08/FND-13 rows | `status: draft`; stale regex alternatives | ℹ️ Info | carried over: the doc is stale, the code is fine |
| `internal/dotenv/dotenv.go` | 14, 38 | gate-flag key match is case-sensitive | ℹ️ Info | carried over: only matters on Windows |
| `do.go` / `send.go` | — | a typed-nil body through `Do` is sent as JSON `null` | ℹ️ Info | carried over: documented choice |

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None. The first run's CI item was closed by UAT test 24 (run 46909668133, green on 1.26.x and 1.27.x).

### Open decision outside the phase score (informational, not a gap)

**Module path vs repository name.** `go.mod` declares `github.com/massigerardi/bridge-sdk`, but `origin` is `massigerardi/bridgexyz-sdk`, so `go get github.com/massigerardi/bridge-sdk` will not resolve against that repository. You need to decide before the first public tag: rename the repository or change the module path. A breaking change is allowed before v1.0.0. This is recorded as pending in PROJECT.md and does not affect the Phase 1 goal.

### Gaps Summary

No gaps remain. Quick task 261202-mj4 closed the single gap from the first run, the post-gate update in plan 01-21. CD-20 is sandbox-verified with the FX-01 run date. CD-11, CD-17, CD-18 and CD-19 carry evidence that stays within what the gate tests assert, and their Sandbox-verified cells are unchanged. The rest of the file is byte-identical to the seed. The code has not changed since the first verification. The offline suite, the Go 1.26 floor, the tidy and dependency checks and lint all still pass. The phase goal is achieved.

---

_Verified: 2026-12-02T15:55:57Z_
_Verifier: Claude (gsd-verifier)_
