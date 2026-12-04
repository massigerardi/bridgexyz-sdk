---
phase: 03-onboarding
plan: 01
subsystem: planning
tags: [requirements, roadmap, factory-queue, gitattributes, merge-union]

requires:
  - phase: 03-onboarding (planning)
    provides: "03-CONTEXT.md decisions D-02, D-08, D-10 and 03-RESEARCH.md findings (b), (c), Pitfalls 3, 4, 13"
provides:
  - "REQUIREMENTS.md: FND-17..FND-20 and CUS-10..CUS-12 registered (unticked, Phase 3 traceability rows), CUS-01 narrowed to the individual create core, CUS-09 reworded with separate customer and KYC terminal sets, intra-phase dependencies extended, 114 v1 requirements"
  - "ROADMAP.md Phase 3: 24-id Requirements line, criterion 3 with both terminal sets, Factory queue with exact --after flags, Research line marked done"
  - ".gitattributes: merge=union for docs/CONTRACT-DECISIONS.md and testdata/README.md"
  - "AGENTS.md: union-merge bullet covering three files plus the append-only rule"
affects: [03-onboarding factory jobs, "/factory from-gsd 3", factory Merge step]

actuals:
  tokens: 1900
  tasks: 3
  commits: 3
plan_head_before: 7fb7d2fe884f11f6c6216d0d03de5d5f5e95dc75
plan_head_after: 8f2fff10f6e0b8f080df3a54d139fe8382591db4

tech-stack:
  added: []
  patterns:
    - "Repo-wide prerequisites a service job may not touch (shared types, internal/request, scrub tool, root leak test) are registered as separately queued FND requirements before the service jobs"
    - "Append-only shared tables (CHANGELOG.md, CONTRACT-DECISIONS.md, testdata/README.md) are union-merged; jobs only append to them"

key-files:
  created: []
  modified:
    - .planning/REQUIREMENTS.md
    - .planning/ROADMAP.md
    - .gitattributes
    - AGENTS.md

key-decisions:
  - "Phase 3 prerequisites FND-17 (shared.KYCStatus), FND-18 (PathSegment refuses /), FND-19 (scrub tool and leak scan, R5) and FND-20 (shared identity inputs) are queued ahead of CUS-08 and the service jobs"
  - "CUS-01 is split into CUS-01 (individual core), CUS-10 (remaining individual fields), CUS-11 (business create with associated persons) and CUS-12 (remaining business fields), together covering both spec create payloads (D-02)"
  - "docs/CONTRACT-DECISIONS.md and testdata/README.md are merge=union, and factory jobs only append to the three union-merged files"

patterns-established:
  - "Phase queue lines in ROADMAP.md carry the literal factory/bin/gsd backlog command with every --after flag"

requirements-completed: [CUS-01, CUS-09, CUS-10, CUS-11, CUS-12, FND-17, FND-18, FND-19, FND-20]

coverage:
  - id: D1
    description: "REQUIREMENTS.md registers FND-17..FND-20 and CUS-10..CUS-12 with Phase 3 traceability rows, rewords CUS-01 and CUS-09 (D-08), extends dependencies and counts 114"
    requirement: FND-17
    verification:
      - kind: other
        ref: "Task 1 <automated> grep chain (prints REQ_DOCS_OK)"
        status: pass
    human_judgment: false
  - id: D2
    description: "ROADMAP.md Phase 3 lists 24 ids, states both terminal sets, and gives the exact --after queue command; factory/bin/gsd backlog 3 --dry-run --force resolves all 24"
    requirement: CUS-09
    verification:
      - kind: other
        ref: "Task 2 <automated> grep chain plus factory/bin/gsd backlog 3 --dry-run --force (prints ROADMAP_DOCS_OK, 24 lines)"
        status: pass
    human_judgment: false
  - id: D3
    description: "git check-attr reports merge: union for CHANGELOG.md, docs/CONTRACT-DECISIONS.md and testdata/README.md; webhook fixtures keep text: unset; AGENTS.md states the append-only rule"
    verification:
      - kind: other
        ref: "Task 3 <automated> git check-attr and AGENTS.md grep chain (prints UNION_MERGE_OK)"
        status: pass
    human_judgment: false
  - id: D4
    description: "The CUS-01/CUS-10/CUS-11/CUS-12 split together names every property of both spec create payloads (plan prohibition, verification: judgment)"
    requirement: CUS-01
    verification: []
    human_judgment: true
    rationale: "Plan marks this prohibition as judgment-verified; a reviewer compares the four requirement lines against CreateIndividualCustomerPayload and CreateBusinessCustomerPayload in spec/bridge-openapi.json"

duration: 3min
completed: 2026-12-04
status: complete
---

# Phase 3 Plan 01: Register Onboarding Requirements and Union-Merge Tables Summary

**Seven new Phase 3 requirements (FND-17..FND-20 prerequisites, CUS-10..CUS-12 payload split), the D-08 terminal sets, a 24-id roadmap queue with exact `--after` flags, and `merge=union` for the contract-decision and fixture-provenance tables**

## Performance

- **Duration:** about 3 min
- **Started:** 2026-12-04T14:57:36Z
- **Completed:** 2026-12-04T15:00:30Z
- **Tasks:** 3
- **Files modified:** 4

## Accomplishments
- REQUIREMENTS.md now names every Phase 3 factory job: FND-17 (`shared.KYCStatus`, D-10), FND-18 (PathSegment `/` refusal, R1), FND-19 (scrub tool and leak scan, R5), FND-20 (shared identity inputs), and the CUS-01 split into CUS-01, CUS-10, CUS-11 and CUS-12 (D-02). CUS-09 states `active`/`rejected`/`offboarded` for customers and `approved`/`rejected`/`offboarded` for KYC (D-08). 27 ticked requirements stay ticked; 114 total.
- ROADMAP.md Phase 3 lists 24 requirement ids, and its Factory queue line holds the literal `factory/bin/gsd backlog 3 --force --after ...` command. The dry run resolves all 24 ids without error and does not touch `factory/backlog.md`.
- `.gitattributes` union-merges `docs/CONTRACT-DECISIONS.md` and `testdata/README.md` next to `CHANGELOG.md`, and AGENTS.md tells every job to only append to those three files.

## Task Commits

1. **Task 1: Add FND-17..FND-20 and CUS-10..CUS-12, reword CUS-01 and CUS-09** - `242382d` (docs)
2. **Task 2: Update ROADMAP.md Phase 3 Requirements, criterion 3, Factory queue, Research** - `cd34cfd` (docs)
3. **Task 3: Union merge for docs/CONTRACT-DECISIONS.md and testdata/README.md** - `8f2fff1` (chore)

## Files Created/Modified
- `.planning/REQUIREMENTS.md` - new requirement lines, reworded CUS-01/CUS-09, dependency lines, 7 traceability rows, coverage 114
- `.planning/ROADMAP.md` - Phase 3 Requirements, criterion 3, Factory queue, Research lines
- `.gitattributes` - comment plus two `merge=union` lines
- `AGENTS.md` - union-merge bullet in "Contract decisions and changelog" now covers three files and the append-only rule

## Decisions Made
None beyond the plan. The requirement wording, ids and queue flags were applied verbatim.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- `requirements-completed` lists the plan's ids because the template requires a verbatim copy. This plan only registers those requirements. The shared-ID gate (`requirements.ready-ids`) reported all nine as blocked by sibling plans, so none was ticked in REQUIREMENTS.md; the factory ticks each one when its job merges.
- `factory/bin/gsd backlog 3 --dry-run` warns that GSD planned phase 3 but did not execute it; this is expected for the factory handoff.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Queue the phase with the command in ROADMAP.md's Phase 3 Factory queue line (`factory/bin/gsd backlog 3 --force --after ...`), then `/factory from-gsd 3`.
- The union-merge attributes are on `main` before any Phase 3 factory job branches.

## Self-Check: PASSED
- FOUND: .planning/REQUIREMENTS.md, .planning/ROADMAP.md, .gitattributes, AGENTS.md
- FOUND commits: 242382d, cd34cfd, 8f2fff1 (all ancestors of HEAD)
- REQ_DOCS_OK, ROADMAP_DOCS_OK, UNION_MERGE_OK printed; plan commits change only the four planned files

---
*Phase: 03-onboarding*
*Completed: 2026-12-04*
