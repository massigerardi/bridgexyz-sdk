---
gsd_state_version: "1.0"
milestone: v0.1.0
current_phase: 07
current_phase_name: Release
status: tag_pending
stopped_at: All 7 phases' requirements merged; v0.1.0 tag not cut
last_updated: "2026-12-12T10:46:51.000Z"
last_activity: 2026-12-12
last_activity_desc: REL-07 merged, module renamed to bridgexyz-sdk
state_head: 3189f1034c6f53fd6a64b8cdd70b2e7fbdf548fc
progress:
  total_phases: 7
  completed_phases: 6
  total_plans: 85
  completed_plans: 85
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-12)

**Core value:** Every SDK call works against the real Bridge sandbox (`https://api.sandbox.bridge.xyz/v0`): auth, idempotency, paths and request/response shapes match what Bridge actually accepts and returns.
**Current focus:** Phase 7 — Release (all requirements merged; the `v0.1.0` tag is not cut yet)

## Current Position

Phase: 07 (Release) — all 7 requirements merged, tag pending
Plan: None (Phases 5 to 7 were built through the factory without GSD plans)
Status: Waiting for the pre-tag checklist and the `v0.1.0` tag, a human step
Last activity: 2026-12-12 — REL-07 merged, module renamed to `bridgexyz-sdk`

Progress: [█████████░] 86%

## Performance Metrics

**Velocity:**
- Total plans completed: 85
- Average duration: -
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 21 | - | - |
| 02 | 9 | - | - |
| 3 | 27 | - | - |
| 4 | 28 | - | - |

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
- [Phase 3]: Built through the factory (jobs 028-051) plus gap closure 03-27 (job 052) and security fix job 053 (`shared.Page[T].LogValue`, T-03-48); retroactive SUMMARYs as before. UAT 25 tests (24 pass, 1 resolved by 03-27), SECURITY 49/49 closed, VALIDATION nyquist-compliant, verification passed 32/32 (re-verified after job 053).
- [Phase 4]: GSD planned 28 plans but the phase was built through the factory, one job per requirement. Only 04-01 has a SUMMARY.md: no retroactive SUMMARYs were written for 04-02..04-28, unlike Phases 1 to 3. All 25 requirements merged 2026-12-05 to 2026-12-06.
- [Phase 5]: Built through the factory straight from the requirements, with no GSD plans. All 27 requirements merged 2026-12-06 to 2026-12-07.
- [Phase 6]: Built through the factory as jobs 107 to 113 (WHM-01..07), merged 2026-12-11 to 2026-12-12. `POST /webhooks/{id}/send` needs an idempotency key (sandbox probe, CD-104), so the transport is unchanged.
- [Phase 7]: Jobs 114 to 120 (REL-01..07), merged 2026-12-12. The `v0.1.0` tag is deliberately left to a human after the pre-tag checklist in the REL-07 spec, so Phase 7 is not marked complete.

### Pending Todos

None yet.

### Blockers/Concerns

- [Phases 4 and 6]: The research items listed here earlier (history cursor fields, `simulate_deposit` shapes, cursor/time-filter exclusion, the `/send` idempotency-key probe) were settled by the factory jobs and recorded in `docs/CONTRACT-DECISIONS.md` (for example CD-104).
- [Phase 5]: A dry run after a real create with the same key is still unprobed (CD-76 records only the reverse order, a real create that reuses a dry-run key).
- [All]: The live key prefix is unverified. The guard only tells `sk-test` from everything else (accepted risk AR-6 in 01-SECURITY.md).
- [Release]: Before tagging: confirm CI is green on the tagged commit (`origin/main` was last pushed at the end of Phase 5), run `git ls-files testdata/webhook/test_key.pem` and expect no output, and fix or accept the flaky redaction tests `TestRedactVirtualAccount` and `TestRedactUpdateParams`.
- [Release]: Module path renamed from `github.com/massigerardi/bridge-sdk` to `github.com/massigerardi/bridgexyz-sdk` to match the GitHub repo (2026-12-12); resolved before the first tag.
- [Phase 1 follow-ups, non-blocking]: `withoutQuery` recursion depth cap (R4); dotenv gate-flag check case-sensitive on Windows (U1); `TestClient_WithFlagReturnsClient` loads `.env.test` in-process (U6); vendored spec has drifted (specdrift exits 1); CD-21 provenance needs a correcting row; plan 01-09 revive wording; `01-VALIDATION.md` still draft with three filters that match no tests; `development` branch behind `main`.

- [Phase 2 follow-ups, non-blocking]: review WR-01 strict envelope decode (real delivery decodes, UAT 20), WR-02 nil `*Verifier` panics, WR-03 `WithTolerance` has no upper cap; doc notes from UAT 18 (DecodeObject value-type T, Handler logging/rate-limit guidance, rename `handlerCallbackErr`); `02-VALIDATION.md` still draft (nyquist audit not run).
- [Phase 3 follow-ups, non-blocking]: 03-REVIEW WR-01 customer update omits the spec `type` discriminator with no CD row (CONTEXT D-04 asked for one), WR-02 `Address.State` not refused while onboarding addresses read only `subdivision`; IN-01 `%2e%2e` double-decode residual (R1), IN-02 `GetKYCLink` params unvalidated, IN-03 redaction text inconsistent (kyclinks params log the type name), IN-04 duplicated AssociatedPerson schema with no drift test, IN-05 scrubber name residuals (R5), IN-06 whitespace-only optional strings in associatedpersons; test-only raw paths in `customers/sandbox_delete_test.go:39` and `internal/sandboxtest/approved.go:86`; all dispositions `open` in 03-REVIEW-DISPOSITION.md.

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

Last session: 2026-12-12T10:46:51.000Z
Stopped at: All 7 phases' requirements merged; the `v0.1.0` tag is not cut
Resume file: None
