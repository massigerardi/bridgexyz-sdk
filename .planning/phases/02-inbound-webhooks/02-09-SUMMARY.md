---
phase: 02-inbound-webhooks
plan: 09
subsystem: webhooks
tags: [go, webhook, rsa, http-handler, errors]
gap_closure: true
gap_ids: [G-02-17]

requires:
  - phase: 02-inbound-webhooks
    provides: "Verifier.Handler, eventStatus and WithErrorHandler from plan 02-08 (factory job 027, merge 2fbff10)"
provides:
  - "Exported sentinel webhook.ErrNoKeys (same message as the old unexported no-keys error)"
  - "eventStatus maps ErrNoKeys to 401; the default arm stays 500"
  - "Handler, WithErrorHandler, Verify and eventStatus godoc describe a keyless Verifier as 401 / ErrNoKeys"
  - "TestHandler and TestHandler_ErrorHandler cover the zero Verifier; TestNewVerifier pins ErrNoKeys"
affects: [phase-02-verification, WHK-06, webhook-integrators]

actuals:
  tokens: 2235
  tasks: 2
  commits: 4
plan_head_before: b6bac2ede61f73f6b13840954b68a8934b048ca7
plan_head_after: 8cb78d2a6f422a8ba19e42a193efedab9da631e3

tech-stack:
  added: []
  patterns:
    - "Every Handler rejection reaches WithErrorHandler as an exported sentinel matchable with errors.Is"
    - "Every reject case in handlerRejectCases must have an error check; a missing check fails the test"

key-files:
  created:
    - .planning/phases/02-inbound-webhooks/red-evidence/02-09-red.json
  modified:
    - webhook/verifier.go
    - webhook/signature.go
    - webhook/handler.go
    - webhook/handler_test.go
    - webhook/handler_errors_test.go
    - webhook/key_test.go
    - CHANGELOG.md

key-decisions:
  - "A Verifier without keys answers 401 (UAT test 17 ruling), superseding plan 02-08's keyless-500 choice; 02-08-PLAN.md stays unedited"
  - "The no-keys sentinel is exported as webhook.ErrNoKeys so integrators can tell misconfiguration from forgery through WithErrorHandler"
  - "Only an explicit errors.Is(err, ErrNoKeys) arm joins the 401 case; unknown errors still answer 500 (D-09)"

patterns-established:
  - "Reject-case completeness: TestHandler_ErrorHandler fails with t.Fatalf on any reject case without an entry in handlerErrorsChecks"

requirements-completed: [WHK-06]

coverage:
  - id: D1
    description: "A zero Verifier's Handler answers 401 with the generic body and never calls the callback"
    requirement: WHK-06
    verification:
      - kind: unit
        ref: "webhook/handler_test.go#TestHandler/zero_verifier"
        status: pass
    human_judgment: false
  - id: D2
    description: "WithErrorHandler on a zero Verifier gets exactly one error per rejected POST, matching errors.Is(err, webhook.ErrNoKeys), with no body or signature in its text; a nil error handler still answers 401"
    requirement: WHK-06
    verification:
      - kind: unit
        ref: "webhook/handler_errors_test.go#TestHandler_ErrorHandler/zero_verifier"
        status: pass
      - kind: unit
        ref: "webhook/handler_errors_test.go#TestHandler_ErrorHandler/nil_error_handler"
        status: pass
    human_judgment: false
  - id: D3
    description: "NewVerifier returns ErrNoKeys for nil and empty key slices only; nil-entry slices report the nil-key error"
    requirement: WHK-06
    verification:
      - kind: unit
        ref: "webhook/key_test.go#TestNewVerifier"
        status: pass
    human_judgment: false
  - id: D4
    description: "Every other Handler status is unchanged (405, 413, 401, 400, callback error 500) and eventStatus's default arm stays 500"
    requirement: WHK-06
    verification:
      - kind: unit
        ref: "webhook/handler_test.go#TestHandler"
        status: pass
      - kind: other
        ref: "awk '/^func eventStatus/,/^}/' webhook/handler.go | grep -A1 'default:' | grep -c StatusInternalServerError == 1"
        status: pass
    human_judgment: false
  - id: D5
    description: "Handler, WithErrorHandler and Verify godoc plus one CHANGELOG line describe 401 / ErrNoKeys for a keyless Verifier"
    requirement: WHK-06
    verification:
      - kind: other
        ref: "Task 2 <automated> grep gates (G0217_OK)"
        status: pass
    human_judgment: true
    rationale: "The grep gates prove the exact wording is present; whether the godoc reads clearly to an integrator is a human judgment"

duration: 3min
completed: 2026-12-04
status: complete
---

# Phase 2 Plan 09: Keyless Verifier answers 401 with ErrNoKeys Summary

**A Verifier without keys now makes `Verifier.Handler` answer 401 instead of 500. The cause reaches `WithErrorHandler` as the newly exported `webhook.ErrNoKeys`, and unknown errors still answer 500.**

## Performance

- **Duration:** 3 min
- **Started:** 2026-12-04T08:31:44Z
- **Completed:** 2026-12-04T08:34:58Z
- **Tasks:** 2
- **Files modified:** 7 (plus the RED evidence record)

## Accomplishments

- Exported the no-keys sentinel as `webhook.ErrNoKeys` with its message unchanged. `NewVerifier` returns it for an empty or nil key slice, and `Verify` returns it for a Verifier without keys.
- Added `errors.Is(err, ErrNoKeys)` to the 401 case of `eventStatus`. The default arm still returns 500, so unknown errors are never treated as auth failures (D-09, T-02-30).
- The zero Verifier now goes through the full error-handler test, and any reject case without an error check fails the test instead of being skipped.
- The Handler, WithErrorHandler, Verify and eventStatus doc comments and one `[Unreleased]` CHANGELOG line now describe 401 / ErrNoKeys.

## Task Commits

1. **Task 1: a keyless Verifier answers 401 and reports ErrNoKeys (tracer, TDD)**
   - RED: `7602db1` (test)
   - GREEN: `0c2743b` (feat)
2. **Task 2: godoc, the NewVerifier pin and the CHANGELOG line**
   - `1676861` (test: TestNewVerifier pins ErrNoKeys)
   - `8cb78d2` (docs: godoc and CHANGELOG)

**Plan metadata:** recorded in the docs commit that follows this SUMMARY.

## TDD Record

- **RED (Task 1):** At commit `7602db1` the test files alone fail to build (`undefined: webhook.ErrNoKeys`). Under tdd.md that run is `build_failure` and does not count as RED. To get valid evidence I exported `ErrNoKeys` in `verifier.go` and `signature.go` and left `eventStatus` untouched, then re-ran the target tests. Both `TestHandler/zero_verifier` and `TestHandler_ErrorHandler/zero_verifier` failed with `status = 500, want 401`. `gsd-tools check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`, format `go-test`). The record is at `.planning/phases/02-inbound-webhooks/red-evidence/02-09-red.json`.
- **Semantic assessment:** The package compiled, and the target subtests ran and failed on the planned status assertion. `callback_error` also failed, but only as a side effect: the zero_verifier subtest called `t.Fatalf` before `recorder.take()`, which left one extra record. There was no build, setup or fixture fault, so the RED is valid.
- **GREEN (Task 1):** Adding the `ErrNoKeys` arm to the 401 case made all of TestHandler and TestHandler_ErrorHandler pass, and `G0217_TRACER_OK` printed.
- **Task 2 (unexpected GREEN, investigated):** The `TestNewVerifier` pin passed on its first run. That is expected: the plan's Task 1 GREEN step already made `NewVerifier` return `ErrNoKeys`. The test pins existing behaviour, and no further implementation was needed.
- **REFACTOR:** None needed.

## Files Created/Modified

- `webhook/verifier.go`: exported `ErrNoKeys` in the Verify sentinel block, `NewVerifier` returns it, and the WithErrorHandler bullets list it under 401
- `webhook/signature.go`: `Verify` returns `ErrNoKeys` first for a keyless Verifier, and its godoc says so
- `webhook/handler.go`: `ErrNoKeys` arm in the 401 case of `eventStatus`, plus the Handler status list and the eventStatus comment
- `webhook/handler_test.go`: the zero-verifier row applies the test options and expects 401
- `webhook/handler_errors_test.go`: a `"zero verifier"` check with `errors.Is(err, webhook.ErrNoKeys)`, and a missing check now fails the test
- `webhook/key_test.go`: TestNewVerifier pins `ErrNoKeys` for nil and empty slices only
- `CHANGELOG.md`: one new WHK-06 line
- `.planning/phases/02-inbound-webhooks/red-evidence/02-09-red.json`: the RED evidence record

## Decisions Made

- I followed the plan as written. Keyless 401 comes from the UAT test 17 ruling. ErrNoKeys is exported so integrators can still detect misconfiguration. The default arm stays 500.

## Deviations from Plan

### Process deviations

**1. [Rule 3 - Blocking] RED evidence captured on an intermediate working tree**
- **Found during:** Task 1 RED
- **Issue:** The plan's RED commit (test files only) cannot compile until `ErrNoKeys` exists, and tdd.md rejects a build failure as RED evidence.
- **Fix:** I kept the plan's commit split: test files only in `7602db1`, all implementation in `0c2743b`. The RED evidence run was taken after exporting the sentinel (part of GREEN) and before adding the `eventStatus` arm, so the target failed on its assertion.
- **Files modified:** none beyond the plan
- **Verification:** `RED_EVIDENCE_OK`
- **Committed in:** the evidence record is committed with this SUMMARY

**2. [Orchestrator instruction] Commits made directly on `main`**
- The executor's commit guard reports `main` as protected (`git.base-branch --is-protected main` = true). The orchestrator's `<sequential_execution>` block states that `main` is intended (`branching_strategy: none`), so I committed on `main` without changing `.planning/config.json`.

**3. Verify output redirected**
- In Task 2's automated command, the output of the full `go test -race ./...` and the go1.26.11 `go test ./...` went to scratch files rather than the terminal. Exit codes and the gating are unchanged. Both logs show 15 `ok` packages and 0 `FAIL` / `DATA RACE`.

---

**Total deviations:** 1 process auto-fix (Rule 3), plus 2 procedural notes. **Impact on plan:** None on scope or code. Every file and line matches the plan.

## Issues Encountered

None.

## Verification

- Task 1 `<automated>`: `G0217_TRACER_OK`, with both `zero_verifier` PASS lines counted (2).
- Task 2 `<automated>`: `G0217_OK`. This covers `go vet ./...`, `go test -race -count=1 ./...`, go1.26.11 vet and tests, golangci-lint v2.15.0 with 0 issues, a clean `go mod tidy -diff`, and passing `TestFixtureLeakScan` and `TestImportDirection`.
- Tracer gate: interactive run with `human_verify_mode: end-of-phase` and a verify that is automated only. The re-run passed, so I expanded without a checkpoint.

## User Setup Required

None. No external service configuration is required.

## Next Phase Readiness

- G-02-17 is closed in code and tests. `/gsd-verify-work 02` can re-check UAT test 17 against the 401 expectation.
- The nil `*Verifier` panic and the UAT test 18 documentation follow-ups are still out of scope, as the plan stated.

---
*Phase: 02-inbound-webhooks*
*Completed: 2026-12-04*

## Self-Check: PASSED

- FOUND: webhook/verifier.go, webhook/signature.go, webhook/handler.go, webhook/handler_test.go, webhook/handler_errors_test.go, webhook/key_test.go, CHANGELOG.md, .planning/phases/02-inbound-webhooks/red-evidence/02-09-red.json
- FOUND commits: 7602db1, 0c2743b, 1676861, 8cb78d2
