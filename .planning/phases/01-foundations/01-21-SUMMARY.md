---
phase: 01-foundations
plan: "21"
status: complete
completion_source: software-factory
retroactive: true
requirements-completed: [FX-01]
---

# Plan 01-21 — completion record

> Retroactive completion record. This plan was not run by `/gsd-execute-phase`; its requirement(s) were built by the software factory (one job per requirement: spec → build → security/ux/ui/code review → approver → `git merge --no-ff` into `main`). Each job's spec, build report, reviews and decision live in `factory/jobs/<job-id>/` (gitignored runtime state). Any deliberate departure from this plan's text is recorded in that job's `spec.md` Assumptions and accepted in `decision.md`.

**Plan objective:** Run the foundations gate (FX-01, ROADMAP "Gate"): once a human has put a sandbox key in `.env.test`, prove the whole transport path against the real Bridge sandbox, re-run the full offline matrix and the no-network proof, and record the sandbox-verified contract decisions.

## Delivered by

| Requirement | Factory job | Merge commit | Ticked in |
|-------------|-------------|--------------|-----------|
| FX-01 | `020-exchange-rates-gate` | `bbfcef3` | `fcec495` |

## Gate run

- Human ran `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` on 2026-12-02: TestSandboxExchangeRatesGet and TestSandboxUnauthorized both PASS (01-UAT.md test 23). Key never printed.
- Post-gate CONTRACT-DECISIONS update (CD-20 flip; evidence on CD-11/17/18/19) done by quick task `261202-mj4` (commits `d4e9272`, `b4c30bb`).
- CI green on Go 1.26.x and 1.27.x: GitHub Actions run 46909668133 (01-UAT.md test 24).

## Verification

- `01-VERIFICATION.md`: passed (8/8 must-haves).
- `01-UAT.md`: complete, 27/27 passed (per-requirement automated commands from `01-VALIDATION.md`, sandbox gate, CI, accepted decisions).
- `01-SECURITY.md`: verified, threats_open 0 (58/58 closed).
