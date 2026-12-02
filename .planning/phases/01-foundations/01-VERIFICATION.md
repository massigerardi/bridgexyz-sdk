---
phase: 01-foundations
verified: 2026-12-02T16:46:16Z
status: passed
score: 8/8 must-haves verified
covered_files: [".env.test.example",".gitattributes",".github/workflows/ci.yml",".gitignore",".golangci.yml",".planning/phases/01-foundations/01-01-PLAN.md",".planning/phases/01-foundations/01-01-SUMMARY.md",".planning/phases/01-foundations/01-02-PLAN.md",".planning/phases/01-foundations/01-02-SUMMARY.md",".planning/phases/01-foundations/01-03-PLAN.md",".planning/phases/01-foundations/01-03-SUMMARY.md",".planning/phases/01-foundations/01-04-PLAN.md",".planning/phases/01-foundations/01-04-SUMMARY.md",".planning/phases/01-foundations/01-05-PLAN.md",".planning/phases/01-foundations/01-05-SUMMARY.md",".planning/phases/01-foundations/01-06-PLAN.md",".planning/phases/01-foundations/01-06-SUMMARY.md",".planning/phases/01-foundations/01-07-PLAN.md",".planning/phases/01-foundations/01-07-SUMMARY.md",".planning/phases/01-foundations/01-08-PLAN.md",".planning/phases/01-foundations/01-08-SUMMARY.md",".planning/phases/01-foundations/01-09-PLAN.md",".planning/phases/01-foundations/01-09-SUMMARY.md",".planning/phases/01-foundations/01-10-PLAN.md",".planning/phases/01-foundations/01-10-SUMMARY.md",".planning/phases/01-foundations/01-11-PLAN.md",".planning/phases/01-foundations/01-11-SUMMARY.md",".planning/phases/01-foundations/01-12-PLAN.md",".planning/phases/01-foundations/01-12-SUMMARY.md",".planning/phases/01-foundations/01-13-PLAN.md",".planning/phases/01-foundations/01-13-SUMMARY.md",".planning/phases/01-foundations/01-14-PLAN.md",".planning/phases/01-foundations/01-14-SUMMARY.md",".planning/phases/01-foundations/01-15-PLAN.md",".planning/phases/01-foundations/01-15-SUMMARY.md",".planning/phases/01-foundations/01-16-PLAN.md",".planning/phases/01-foundations/01-16-SUMMARY.md",".planning/phases/01-foundations/01-17-PLAN.md",".planning/phases/01-foundations/01-17-SUMMARY.md",".planning/phases/01-foundations/01-18-PLAN.md",".planning/phases/01-foundations/01-18-SUMMARY.md",".planning/phases/01-foundations/01-19-PLAN.md",".planning/phases/01-foundations/01-19-SUMMARY.md",".planning/phases/01-foundations/01-20-PLAN.md",".planning/phases/01-foundations/01-20-SUMMARY.md",".planning/phases/01-foundations/01-21-PLAN.md",".planning/phases/01-foundations/01-21-SUMMARY.md","AGENTS.md","CHANGELOG.md","associatedpersons/associatedpersons.go","bridge.go","bridge_test.go","client_do_test.go","customers/customers.go","do.go","doc.go","docs/CONTRACT-DECISIONS.md","docs/SCHEMA-MAP.md","exchangerates/exchangerates.go","exchangerates/exchangerates_test.go","externalaccounts/externalaccounts.go","fixtures_leak_test.go","go.mod","go.sum","imports_test.go","internal/cmd/scrubfixtures/main.go","internal/cmd/scrubfixtures/scrub.go","internal/cmd/scrubfixtures/scrub_test.go","internal/cmd/specdrift/compare.go","internal/cmd/specdrift/errors_test.go","internal/cmd/specdrift/fetch.go","internal/cmd/specdrift/fetch_test.go","internal/cmd/specdrift/fixtures_test.go","internal/cmd/specdrift/main.go","internal/cmd/specdrift/run_test.go","internal/cmd/specdrift/scope.go","internal/cmd/specdrift/vendored_test.go","internal/dotenv/dotenv.go","internal/dotenv/dotenv_test.go","internal/fakeserver/fakeserver.go","internal/fakeserver/fakeserver_test.go","internal/fakeserver/rules.go","internal/pagination/control_test.go","internal/pagination/pagination.go","internal/pagination/pagination_test.go","internal/request/query.go","internal/request/query_test.go","internal/request/request.go","internal/request/request_test.go","internal/sandboxtest/sandboxtest.go","internal/sandboxtest/sandboxtest_test.go","internal/schemamap/schemamap.go","internal/schemamap/schemamap_test.go","internal/testkit/redact.go","internal/testkit/redact_test.go","internal/testkit/root.go","internal/transport/apierror.go","internal/transport/apierror_fixture_test.go","internal/transport/apierror_test.go","internal/transport/client.go","internal/transport/client_test.go","internal/transport/limits_test.go","internal/transport/policy.go","internal/transport/policy_test.go","internal/transport/raw_test.go","internal/transport/redact.go","internal/transport/redact_test.go","internal/transport/send.go","internal/transport/send_policy_test.go","internal/transport/send_test.go","internal/transport/simulate_test.go","internal/transport/verbs.go","internal/transport/verbs_test.go","internal/transport/version.go","kyclinks/kyclinks.go","liquidationaddresses/liquidationaddresses.go","nobaseurl_test.go","options.go","options_test.go","prefundedaccounts/prefundedaccounts.go","redact.go","redact_test.go","sandbox_gate_test.go","shared/address.go","shared/address_test.go","shared/amount.go","shared/amount_test.go","shared/cursor.go","shared/cursor_test.go","shared/date.go","shared/date_test.go","shared/enums.go","shared/enums_test.go","shared/errors.go","shared/errors_test.go","shared/idempotency.go","shared/idempotency_test.go","shared/nullable.go","shared/nullable_test.go","shared/page.go","shared/page_test.go","shared/predicates.go","shared/predicates_test.go","shared/rails.go","shared/raw.go","shared/raw_test.go","shared/recovery.go","shared/recovery_test.go","shared/redact_test.go","shared/timestamp.go","shared/timestamp_test.go","spec/README.md","spec/bridge-openapi.json","staticmemos/staticmemos.go","testdata/README.md","testdata/errors/400_invalid_parameters_key_object.json","testdata/errors/400_invalid_parameters_key_string.json","testdata/errors/401_not_allowed.json","testdata/errors/403_developer_limits_exceeded.json","testdata/errors/404_not_found.json","testdata/errors/409_resource_state_conflict.json","testdata/errors/422_bad_idempotency_key.json","testdata/errors/429_rate_limited.json","testdata/errors/500_empty.json","testdata/errors/500_unexpected.json","testdata/sandbox/exchangerates/get_usd_mxn.json","testdata/spec/exchangerates/get.json","transfers/transfers.go","virtualaccounts/virtualaccounts.go","wallets/wallets.go","webhooks/webhooks.go","wiring_test.go"]
covered_digest: "v4:sha256:af6d16c92037ecb5fe46ecca922d69aef16f8d91bb3288d3436e1b52b7d0586d"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 8/8
  reason: "Staleness refresh only. 21 retroactive completion records (01-01-SUMMARY.md to 01-21-SUMMARY.md) were added for the factory-built plans, which changed the fingerprint digest. No implementation file changed since 879442e."
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 1: Foundations Verification Report

**Phase Goal:** Every request the SDK sends is authenticated, sent to the right host, idempotency-checked, validated and decoded correctly, proven by one real GET against the Bridge sandbox, and every service can then be built in its own package without touching shared files.
**Verified:** 2026-12-02T16:46:16Z
**Status:** passed
**Re-verification:** Yes. This is a staleness refresh of the passed 8/8 report (879442e, 15:55:57Z). Since that report, 21 retroactive completion records were added: `01-01-SUMMARY.md` to `01-21-SUMMARY.md`. Phase 1 was built by the software factory, not by `/gsd-execute-phase`, and each SUMMARY maps its plan to the factory job, the merge commit and the tick commit. Because the fingerprint includes the phase's PLAN and SUMMARY files, the digest changed. This run audits the new records and re-runs the offline regression. The findings of the previous report carry over unchanged.

**Evidence base for this run.**

- `git diff --stat 879442e HEAD -- . ':(exclude).planning'` is empty, so nothing outside `.planning/` was committed since the last verification (HEAD = `main` = 656685a, which only adds `01-SECURITY.md`). `git diff --stat 3f7fe04 HEAD` outside `.planning/` lists only `docs/CONTRACT-DECISIONS.md`.
- Working tree: `git status --porcelain` shows the 21 new SUMMARYs, the staged deletion of `.continue-here.md`, and an uncommitted edit to `factory/backlog.md`. That edit ticks the 20 Phase 1 backlog items with their job ids and is factory runtime state, not implementation. Its ID-to-job mapping is identical to the SUMMARYs' (20 pairs, `diff` empty), and no Phase 1 item is left unticked.
- `go build ./... && go vet ./...` on go1.27.3: OK.
- `go test -count=1 -v ./...` with `BRIDGE_SANDBOX`/`BRIDGE_SANDBOX_WRITE` unset and `HTTPS_PROXY`/`HTTP_PROXY` set to a dead port: exit 0. 13 packages ok, 11 stub packages with no test files, 0 FAIL lines, 8 `set BRIDGE_SANDBOX=1` skip messages. `TestSandboxExchangeRatesGet` and `TestSandboxUnauthorized` both SKIP. These counts are identical to the previous run.
- `GOPROXY=off go mod tidy -diff`: exit 0. `go list -m all`: 2 lines.
- Not re-run this time, because no code changed: the go1.26.11 toolchain row and golangci-lint. Both passed in the previous run on identical code, and CI run 46909668133 is green on both rows for the same code (see below).

No test ran with `BRIDGE_SANDBOX` set, no call went to Bridge or GitHub, and `.env.test` was not read.

## Completion Records Audit (new in this run)

Each of the 21 SUMMARYs was checked against its PLAN and against git on `main`.

| Check | Method | Result |
|---|---|---|
| `requirements-completed` equals the PLAN's `requirements` | frontmatter compared for all 21 pairs | 21/21 match (01-01 and 01-02 are FND-01; 01-06 and 01-07 are FND-05; 01-09 is SPEC-02 and SPEC-03; 01-12 is FND-08 and FND-09; 01-13 and 01-14 are FND-11; 01-16 is FND-15 and FND-16; 01-20 and 01-21 are FX-01) |
| Merge commit is `Merge factory/<job>` on `main` | `git log -1 --format=%s`, `git merge-base --is-ancestor <c> main`, `git log main --oneline --grep="Merge factory/<job>"` | 20/20 distinct merges: subject correct, on main, and the grep returns exactly that one commit |
| Tick commit is `Mark <ID> complete` on `main` | the same three commands with `--grep="Mark <ID> complete"` | 20/20: subject correct, on main, unique. Each touches only `.planning/REQUIREMENTS.md` and adds exactly one `[x]`, for its own ID |
| Merges carry the requirement's code | `git diff --name-only <m>^1 <m>` sampled on bbfcef3 (FX-01), 930e66f (FND-15), 1acff64 (FND-08), 77f744a (SPEC-02), ff19be3 (FND-14) | Each touches the expected files: `exchangerates/`, `sandbox_gate_test.go`; `do.go`, `client_do_test.go`; `transport/policy.go`, `send.go`, `verbs.go`; `docs/CONTRACT-DECISIONS.md`; `bridge.go` plus the stub packages |
| Factory job records exist | `factory/jobs/<job>/decision.md` for all 20 job ids | 20/20 present |
| Plan objective is quoted faithfully | first `<objective>` line compared on 01-01, 01-09, 01-12, 01-16 and 01-21 | verbatim |
| 01-21: quick task 261202-mj4 commits | `git log -1` and ancestry check for d4e9272 and b4c30bb; cross-checked with `.planning/quick/261202-mj4-…/261202-mj4-SUMMARY.md` | d4e9272 `docs: mark CD-20 sandbox-verified by the FX-01 gate` and b4c30bb `docs: add FX-01 sandbox evidence to CD-11, CD-17, CD-18 and CD-19`. Both are on main, both touch only `docs/CONTRACT-DECISIONS.md`, and the quick SUMMARY lists them as tasks 1 and 2 |
| 01-21: gate run | 01-UAT.md test 23 | It specifies `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` with both tests expected to PASS, and records `result: pass`. Matches the SUMMARY |
| 01-21: CI run 46909668133 | 01-UAT.md test 24 records `result: pass` for CI green on the 1.26.x and 1.27.x rows. The local session record (no network call) holds the `gh run watch`/`gh run view` output from 2026-12-02T15:03Z: `✓ main CI · 46909668133`, triggered by the push of 3f7fe04, with `✓ lint`, `✓ test (1.27.x)` and `✓ test (1.26.x)` | Accurate. Since 3f7fe04, only `docs/CONTRACT-DECISIONS.md` changed outside `.planning/`, so the run covers the current code. See the Info row below for how the id is attributed |
| Shared "Verification" lines | 01-VERIFICATION (879442e) passed 8/8; 01-UAT `status: complete`, `total: 27`, `passed: 27`, `issues: 0`; 01-SECURITY `status: verified`, `threats_open: 0`, 58/58 closed | accurate |

No inaccuracy found. No record claims a requirement, commit or result that git or the phase artifacts do not show.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: sandbox gate `ExchangeRates.Get` passes against the real sandbox. Offline, `go test ./...` makes no network call and the sandbox tests skip with a clear message. | ✓ VERIFIED | Human gate pass (01-UAT.md test 23). This run's dead-proxy suite passed with both gate tests SKIP and 8 `set BRIDGE_SANDBOX=1` messages. `sandbox_gate_test.go` is unchanged. |
| 2 | SC2: every local refusal happens before any network call (key/host guard, path ids, simulate on live, idempotency policy), through service methods and `Client.Do`. | ✓ VERIFIED (regression) | The code is unchanged since the first run (3f7fe04), which proved this with the probe module and named tests. The suite still passes. |
| 3 | SC3: `*shared.APIError` formatting and predicates, raw JSON never printed, and no leaks through formatters, slog or `*url.Error`. | ✓ VERIFIED (regression) | Code unchanged; the redaction and error-fixture tests pass. |
| 4 | SC4: `Amount` encodes as a JSON string that keeps the scale, `Timestamp` accepts both formats, open enums report `IsKnown`, and the `pagination.All` invariants hold. | ✓ VERIFIED (regression) | Code unchanged; the `shared` and `internal/pagination` packages pass. |
| 5 | SC5: spec pin, SCHEMA-MAP, CONTRACT-DECISIONS, the drift script, AGENTS.md, the 12-service client, the independent fake server, both toolchains and the single dependency. | ✓ VERIFIED (regression) | Two module lines and a clean tidy check. CI 46909668133 passed on both toolchains for this code. CONTRACT-DECISIONS is unchanged since 879442e. |
| 6 | Goal clause: every service can be built in its own package without touching shared files. | ✓ VERIFIED (regression) | Still 11 stub packages wired in `bridge.New`. `TestImportDirection` passes. |
| 7 | Plan 01-02 CI: tidy, vet, race and lint on 1.26.x/1.27.x, `contents: read`, no secrets. | ✓ VERIFIED | The config is unchanged. UAT test 24 records CI green on both rows. The run behind it is 46909668133 (push of 3f7fe04), whose recorded `gh run view` output shows lint, test (1.26.x) and test (1.27.x) all green. |
| 8 | Plan 01-21: after the gate pass, CONTRACT-DECISIONS marks CD-20 `yes (<run date>, FX-01)`, appends sandbox evidence to CD-11/17/18/19 without flipping them, and changes no other row. | ✓ VERIFIED (regression) | `docs/CONTRACT-DECISIONS.md` is unchanged since 879442e, where it was fully verified: CD-20 reads `yes (2026-12-02, FX-01)`; CD-11/17/18/19 evidence is append-only and their Sandbox-verified cells are unchanged; every other line is byte-identical to ce837de; 30 ordered rows; no CD-31. |

**Score:** 8/8 truths verified (0 present-but-behaviour-unverified)

### Evidence wording departure from 01-21 (justified, recorded; carried over)

Plan 01-21 Task 2 suggested evidence text that claimed wire details the gate never captured. Quick plan 261202-mj4 replaced it with items that restate only what `TestSandboxExchangeRatesGet` and `TestSandboxUnauthorized` assert, and recorded why. The previous report checked each item against the tests and the code facts behind them (`IsPositive()` on the three rates, `UpdatedAt` non-zero and at most 1 h in the future, `RawJSON()` containing `"midmarket_rate"`, `IsUnauthorized`, `Code == "not_allowed"`, a non-empty `RequestID` from `X-Request-Id`, and `Content-Type: application/json` on every request). This matches 01-21's threat T-01-55 and strengthens the must-have. Nothing has changed since.

### Recorded departures from plan must_haves (carried from the first run, unchanged)

The departures for FND-04, FND-13, FND-14, FND-16, FX-01 (dotenv gate flags), FND-05/FND-10 (IdempotencyKey JSON), FND-10 (caller containers), FND-03 (recursive `*url.Error` strip) and FND-12 (`transport.New` in sandboxtest) are still justified as listed in the first report (git history of this file, 3f7fe04). None of the code involved changed. The new SUMMARYs point to `factory/jobs/<job>/spec.md` and `decision.md` for these departures, and those files exist for all 20 jobs.

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `01-01-SUMMARY.md` … `01-21-SUMMARY.md` | Completion record per plan: requirements, factory job, merge and tick commits | ✓ VERIFIED | New in this run; see Completion Records Audit |
| `docs/CONTRACT-DECISIONS.md` | CD-1..CD-30 plus the post-gate updates | ✓ VERIFIED (regression) | Unchanged since 879442e |
| All other phase artifacts | (see first report) | ✓ VERIFIED (regression) | Unchanged since 3f7fe04. Build, vet and tests pass |

### Key Link Verification

| From | To | Via | Status |
|---|---|---|---|
| Each SUMMARY's Delivered-by row | `main` history | `Merge factory/<job>` and `Mark <ID> complete` commits, each unique per grep | ✓ WIRED (20/20) |
| CONTRACT-DECISIONS Evidence cells of CD-11/17/18/19/20 | `sandbox_gate_test.go` | each item names a gate test and restates only its assertions | ✓ WIRED (unchanged) |
| All links from the first report (`bridge.New`→guard, services→shared client, `Do`→`Send`, `Get`→`Send`, `AttachRawJSON`, `newAPIError`, `Page` item raw, `sandboxtest`→`dotenv`, specdrift→schemamap) | | | ✓ WIRED (code unchanged; tests pass) |

### Data-Flow Trace (Level 4)

Same as in the first run. `exchangerates.Rate` and `shared.APIError` both carry real data (UAT 23). No code change.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| No implementation change | `git diff --stat 879442e HEAD -- . ':(exclude).planning'` | empty | ✓ PASS |
| Build and vet | `go build ./... && go vet ./...` (go1.27.3) | OK | ✓ PASS |
| Offline suite, no network | `env -u BRIDGE_SANDBOX -u BRIDGE_SANDBOX_WRITE HTTPS_PROXY=… HTTP_PROXY=… go test -count=1 -v ./...` | exit 0; 13 ok, 0 FAIL, 8 skip messages | ✓ PASS |
| Tidy / single dependency | `GOPROXY=off go mod tidy -diff`; `go list -m all \| wc -l` | exit 0; 2 | ✓ PASS |
| Completion records vs git | per-requirement `git log main --grep` for merge and tick commits | 40/40 unique and correct | ✓ PASS |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exists and no plan declares one, so Step 7c does not apply.

### Requirements Coverage

| Requirement | Source Plan | Status | Evidence |
|---|---|---|---|
| SPEC-01, SPEC-03, FND-01..FND-16 | 01-01..01-20 | ✓ SATISFIED | as in the first report; code unchanged, regression checks pass; the completion records match the tick commits |
| SPEC-02 | 01-09 | ✓ SATISFIED | 30 ordered rows; file unchanged since 879442e |
| FX-01 | 01-01, 01-20, 01-21 | ✓ SATISFIED | Human sandbox gate PASS (UAT 23), offline skip proof holds, CD-20 `yes (2026-12-02, FX-01)`. Ticked in fcec495 |

All 20 phase IDs are declared in plan frontmatter, claimed by the SUMMARYs' `requirements-completed`, and ticked by exactly one `Mark <ID> complete` commit each. None is orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `01-*-SUMMARY.md` | — | TBD/FIXME/XXX | — | none found |
| `01-21-SUMMARY.md` | Gate run, 3rd bullet | The CI run id is cited next to "(01-UAT.md test 24)", but UAT test 24 records only `result: pass`, not the id. The id comes from the session's `gh run view` output, and the previous report used the same wording | ℹ️ Info | the claim itself is accurate, so this is not a gap |
| `.planning/phases/01-foundations/01-VALIDATION.md` | frontmatter, FND-08/FND-13 rows | `status: draft`; stale regex alternatives | ℹ️ Info | carried over: the doc is stale, the code is fine |
| `internal/dotenv/dotenv.go` | 14, 38 | gate-flag key match is case-sensitive | ℹ️ Info | carried over: only matters on Windows |
| `do.go` / `send.go` | — | a typed-nil body through `Do` is sent as JSON `null` | ℹ️ Info | carried over: documented choice |

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None.

### Open decision outside the phase score (informational, not a gap; carried over)

**Module path vs repository name.** `go.mod` declares `github.com/massigerardi/bridge-sdk`, but `origin` is `massigerardi/bridgexyz-sdk`. You need to decide before the first public tag: rename the repository or change the module path. This is recorded as pending in PROJECT.md and does not affect the Phase 1 goal.

### Gaps Summary

None. All 21 completion records are accurate: each lists its PLAN's requirements, and each merge and tick commit exists on `main` with the right subject, is the only match for its job or ID, and ticks only its own requirement. The 01-21 citations hold: d4e9272 and b4c30bb are the 261202-mj4 commits, UAT test 23 is the gate pass, and run 46909668133 is green on both rows for the current code. No implementation file changed since 879442e. Build, vet, the offline no-network suite and the tidy/single-dependency checks all still pass. The phase goal is still achieved.

---

_Verified: 2026-12-02T16:46:16Z_
_Verifier: Claude (gsd-verifier)_
