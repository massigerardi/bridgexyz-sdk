---
phase: 261202-mj4-add-the-contract-decisions-rows
plan: 01
subsystem: docs/contract-log
tags: [contract-decisions, sandbox-gate, FX-01, docs-only]
status: complete
requires:
  - FX-01 sandbox gate run on 2026-12-02 (UAT test 23, pass)
provides:
  - CD-20 sandbox-verified `yes (2026-12-02, FX-01)`
  - FX-01 gate evidence on CD-11, CD-17, CD-18, CD-19 (Sandbox-verified cells unchanged)
affects:
  - .planning/phases/01-foundations/01-VERIFICATION.md (gap truth 8 resolved in file; verifier re-run flips status)
tech-stack:
  added: []
  patterns: []
key-files:
  created: []
  modified:
    - docs/CONTRACT-DECISIONS.md
decisions:
  - "Committed on branch quick/261202-mj4-contract-decisions instead of main: the GSD pre-commit guard reports main as protected and git.allow_default_branch_commits is unset"
requirements: [FX-01]
metrics:
  duration: ~3 min
  completed: 2026-12-02
actuals:
  tokens: 3400
  tasks: 2
  commits: 2
plan_head_before: e6dbb3f468038b9dfcdcf2b8823159598ae4ecbe
plan_head_after: b4c30bbed0635a7d18ac574a3ea971f65e249ff8
---

# Quick Task 261202-mj4 Plan 01: Add the CONTRACT-DECISIONS rows Summary

This task records the passing 2026-12-02 FX-01 sandbox gate in docs/CONTRACT-DECISIONS.md. CD-20 is now `yes (2026-12-02, FX-01)`. CD-11, CD-17, CD-18 and CD-19 each gained one evidence item, and their Sandbox-verified cells did not change. Each item restates only what TestSandboxExchangeRatesGet and TestSandboxUnauthorized assert.

## Tasks

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 (tracer) | Flip CD-20 to sandbox-verified with FX-01 gate evidence | d4e9272 | docs/CONTRACT-DECISIONS.md |
| 2 | Append FX-01 gate evidence to CD-11, CD-17, CD-18, CD-19 | b4c30bb | docs/CONTRACT-DECISIONS.md |

## Verification

- The precondition held: the contract log was byte-identical to ce837de, and the evidence sources had not changed since 641b798.
- The Task 1 gate printed CD20_FLIP_OK. That also served as the tracer gate (an automated re-run), so expansion continued.
- The Task 2 gate printed CD_EVIDENCE_OK. Every line outside the five rows is byte-identical to ce837de, the file still has 30 ordered and well-formed rows, and no appended item contains an over-claim phrase.
- SCOPE_OK, BACKLOG_UNTOUCHED_OK and NO_TRAILERS_OK all printed.
- I checked the code facts each appended item relies on:
  - `RequestID` comes from the `X-Request-Id` header (internal/transport/apierror.go:51).
  - `Content-Type: application/json` is set on every request (internal/transport/send.go:77).
  - `IsUnauthorized` means status 401 (shared/predicates.go:24).
- No sandbox test was run, no network call was made and .env.test was never read.

## Deviations from Plan

**1. [Rule 3 - Blocking] Committed on a branch rather than main**
- **Found during:** Task 1 commit.
- **Issue:** HEAD was on `main`. `gsd_run query git.base-branch --is-protected main` returned `true`, and `git.allow_default_branch_commits` is not set, so the mandatory pre-commit guard refuses commits on main.
- **Fix:** Created `quick/261202-mj4-contract-decisions` from main (e6dbb3f) and made both task commits there. HEAD is left on that branch. Merging it into main is up to the orchestrator or user.
- **Files modified:** none beyond the plan's file.

No other deviations. The file content matches the plan's texts exactly.

## Known Stubs

None.

## Self-Check: PASSED

- FOUND: docs/CONTRACT-DECISIONS.md
- FOUND: d4e9272 (ancestor of HEAD)
- FOUND: b4c30bb (ancestor of HEAD)
