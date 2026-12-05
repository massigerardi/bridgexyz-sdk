---
phase: 03-onboarding
plan: "04"
status: complete
completion_source: software-factory
retroactive: true
requirements-completed: [FND-19]
---

# Plan 03-04 — completion record

> Retroactive completion record. This plan was not run by `/gsd-execute-phase`; its requirement(s) were built by the software factory (one job per requirement: spec → build → security/ux/ui/code review → approver → `git merge --no-ff` into `main`). Each job's spec, build report, reviews and decision live in `factory/jobs/<job-id>/` (gitignored runtime state). Any deliberate departure from this plan's text is recorded in that job's `spec.md` Assumptions and accepted in `decision.md`.

**Plan objective:** Close 01-SECURITY residual R5 before the first customer, KYC link or associated-person capture is ported: the scrub tool must keep the onboarding enum values tests assert on (RESEARCH Pitfall 3 showed endorsement names becoming `X5` and `tos_status` becoming `X8`) and must replace personal names inside `message`; the leak scan must catch personal names it misses today; and the verbatim spec examples the onboarding jobs need (every one holds an email or the spec's placeholder UUID, RESEARCH Pitfall 4) get reasoned allowances now, because `fixtures_leak_test.go` is outside every service job's file set.

## Delivered by

| Requirement | Factory job | Merge commit | Ticked in |
|-------------|-------------|--------------|-----------|
| FND-19 | `030-fixture-scrub-onboarding` | `8af6ceb` | `1931b2c` |

## Verification

- `03-VERIFICATION.md` and `03-UAT.md`: written by `/gsd-verify-work 3`.
