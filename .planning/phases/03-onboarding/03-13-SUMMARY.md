---
phase: 03-onboarding
plan: "13"
status: complete
completion_source: software-factory
retroactive: true
requirements-completed: [CUS-06]
---

# Plan 03-13 — completion record

> Retroactive completion record. This plan was not run by `/gsd-execute-phase`; its requirement(s) were built by the software factory (one job per requirement: spec → build → security/ux/ui/code review → approver → `git merge --no-ff` into `main`). Each job's spec, build report, reviews and decision live in `factory/jobs/<job-id>/` (gitignored runtime state). Any deliberate departure from this plan's text is recorded in that job's `spec.md` Assumptions and accepted in `decision.md`.

**Plan objective:** Developers get a ToS link for a new customer and the ToS acceptance link of an existing one (CUS-06), through one `customers.Link` result type that CUS-07 reuses for the KYC link.

## Delivered by

| Requirement | Factory job | Merge commit | Ticked in |
|-------------|-------------|--------------|-----------|
| CUS-06 | `040-customer-tos-links` | `97f1051` | `4a973ea` |

## Verification

- `03-VERIFICATION.md` and `03-UAT.md`: written by `/gsd-verify-work 3`.
