---
gsd_state_version: "1.0"
milestone: v0.1.0
current_phase: 03
current_phase_name: Onboarding
status: executing
stopped_at: Completed 03-01-PLAN.md
last_updated: "2026-12-04T15:00:58.084Z"
last_activity: 2026-12-04
last_activity_desc: Phase 03 execution started
state_head: 8f2fff10f6e0b8f080df3a54d139fe8382591db4
progress:
  total_phases: 7
  completed_phases: 2
  total_plans: 56
  completed_plans: 31
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-04)

**Core value:** Every SDK call works against the real Bridge sandbox (`https://api.sandbox.bridge.xyz/v0`): auth, idempotency, paths and request/response shapes match what Bridge actually accepts and returns.
**Current focus:** Phase 03 — Onboarding

## Current Position

Phase: 03 (Onboarding) — EXECUTING
Plan: 2 of 26
Status: Ready to execute
Last activity: 2026-12-04 — Phase 03 execution started

Progress: [███░░░░░░░] 29%

## Performance Metrics

**Velocity:**
- Total plans completed: 30
- Average duration: -
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 21 | - | - |
| 02 | 9 | - | - |

**Recent Trend:**
- Last 5 plans: -
- Trend: -

*Updated after each plan completion*
**Per-Plan Metrics:**

| Plan | Duration | Tasks | Files |
|------|----------|-------|-------|
| Phase 02 P09 | 3 min | 2 tasks | 7 files |
| Phase 03 P01 | 3 min | 3 tasks | 4 files |

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- [Roadmap]: 7 phases following the research build order. SPEC-01..03 sit in Foundations because SPEC-01 feeds FND-06.
- [Roadmap]: Phase 2 (Inbound Webhooks) has no phase-level dependency. WHK-01 waits on FND-04 and FND-05 only, so it runs alongside the late Foundations work.
- [Roadmap]: `Depends on` lines name direct phase dependencies only, because the factory makes every requirement wait on every unticked requirement of each named phase.
- [Roadmap]: Within each service the create requirement goes first (it defines the resource type). CUS-08 goes first in Phase 3 because it gates sandbox tests in Phases 3 to 5.
- [Roadmap]: Queue waits added beyond the REQUIREMENTS.md list: `FND-04 → FND-03 → FND-08`, `{FND-06, FND-16} → FX-01`, `SPEC-01 → WHK-05`, `WHK-03 → WHK-06`.
- [Phase 1]: Built through the software factory; GSD SUMMARY.md files are written retroactively from factory jobs so `phase.complete` can close the phase. Never run `/gsd-execute-phase` on a factory-built phase.
- [Phase 1]: `IdempotencyKey` refuses JSON encoding; SDK types holding an `Address` must implement `LogValue`; resource ids stay in error text (UAT 25–27).
- [Phase 1]: Sandbox gate passed 2026-12-02 (CD-20 sandbox-verified); CI green on Go 1.26.x/1.27.x after `main` was pushed to `origin`.
- [Phase 02 / 02-09]: A Verifier without keys answers 401 (UAT test 17 ruling, G-02-17), superseding 02-08's keyless-500; the cause is exported as webhook.ErrNoKeys and reaches WithErrorHandler; eventStatus default stays 500
- [Phase 2]: Built through the factory (jobs 021-027) plus gap closure 02-09; retroactive SUMMARYs as in Phase 1. Golden proof is digest-only (D-01); the private test key is never committed (UAT 16). UAT 21 tests (20 pass, 1 resolved), SECURITY 33/33 closed, verification passed.
- [Phase 03]: Phase 3 prerequisites FND-17..FND-20 queue ahead of CUS-08; CUS-01 split into CUS-01, CUS-10, CUS-11, CUS-12 (D-02)
- [Phase 03]: docs/CONTRACT-DECISIONS.md and testdata/README.md are merge=union; jobs only append to union-merged files

### Pending Todos

None yet.

### Blockers/Concerns

- [Phase 4]: Research needed on the history cursor fields, the `simulate_deposit` response shapes, and the cursor/time-filter exclusion beyond transfers and virtual account history.
- [Phase 5]: Research needed on the real list shapes for drains, prefunded history and liquidation address balances, and on the terminal sets. A dry run after a real create with the same key is unprobed.
- [Phase 6]: The `POST /webhooks/{id}/send` idempotency-key behaviour must be probed in the sandbox.
- [All]: The live key prefix is unverified. The guard only tells `sk-test` from everything else (accepted risk AR-6 in 01-SECURITY.md).
- [Release]: Module path `github.com/massigerardi/bridge-sdk` does not match the GitHub repo `massigerardi/bridgexyz-sdk`; decide before the first tag.
- [Phase 3]: Before service methods accept untrusted ids, refuse path segments whose unescaped text contains `/` (01-SECURITY R1); before porting customer/KYC captures, make the scrub tool and leak scan catch personal names in `message` text (R5).
- [Phase 1 follow-ups, non-blocking]: `withoutQuery` recursion depth cap (R4); dotenv gate-flag check case-sensitive on Windows (U1); `TestClient_WithFlagReturnsClient` loads `.env.test` in-process (U6); vendored spec has drifted (specdrift exits 1); CD-21 provenance needs a correcting row; plan 01-09 revive wording; `01-VALIDATION.md` still draft with three filters that match no tests; `development` branch behind `main`.

- [Phase 2 follow-ups, non-blocking]: review WR-01 strict envelope decode (real delivery decodes, UAT 20), WR-02 nil `*Verifier` panics, WR-03 `WithTolerance` has no upper cap; doc notes from UAT 18 (DecodeObject value-type T, Handler logging/rate-limit guidance, rename `handlerCallbackErr`); `02-VALIDATION.md` still draft (nyquist audit not run).

### Quick Tasks Completed

| # | Description | Date | Commit | Directory |
|---|-------------|------|--------|-----------|
| 261202-mj4 | Add the CONTRACT-DECISIONS rows | 2026-12-02 | b4c30bb | [261202-mj4-add-the-contract-decisions-rows](./quick/261202-mj4-add-the-contract-decisions-rows/) |

## Deferred Items

Items acknowledged and deferred at milestone close, most recent first:

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| *(none)* | | | | |

## Session Continuity

Last session: 2026-12-04T15:00:57.956Z
Stopped at: Completed 03-01-PLAN.md
Resume file: None
