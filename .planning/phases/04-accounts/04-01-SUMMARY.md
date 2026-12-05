---
phase: 04-accounts
plan: 01
subsystem: planning
tags: [requirements, roadmap, factory-queue, agents-md, sandbox-helpers]

requires:
  - phase: 04-accounts (planning)
    provides: "04-CONTEXT.md decisions D-12, D-14 and 04-RESEARCH.md Pitfalls 2, 3, 8, 11, 12, 13, Pattern 6"
provides:
  - "REQUIREMENTS.md: FND-21..FND-23 registered (unticked, Phase 4 traceability rows), WAL-06 names sandboxtest.FundedWallet(t), VAC-07 states Bridge's at-most-one cursor/time filter rule, VAC-09 names virtualaccounts.EventType with thirteen values, Phase 4 intra-phase dependency line, 117 v1 requirements"
  - "ROADMAP.md Phase 4: 25-id Requirements line, criteria 3 and 4 reworded, Factory queue with exact --after flags, Research line marked done"
  - "AGENTS.md: shared row lists Receipt, TransferRailReference, DeveloperRejection; Sandbox tests section documents sandboxtest.FundedWallet(t) returning sandboxtest.Wallet{CustomerID, ID}"
affects: [04-accounts factory jobs, "/factory from-gsd 4", "Phase 5 transfers (shared Receipt, TransferRailReference, DeveloperRejection; FundedWallet money source)"]

actuals:
  tokens: 1800
  tasks: 3
  commits: 3
plan_head_before: d8b03ee81f419010dd475e8b6837f1c4d92658b3
plan_head_after: 2cbc84b88b10760d2d7f4041ba5dc4434c460626

tech-stack:
  added: []
  patterns:
    - "Work a service job may not touch (sandboxtest helper body, scrub tool, leak scan, shared types) is registered as separately queued FND requirements ahead of the service openers"
    - "Binding helper and type names go into AGENTS.md before any factory job implements them"

key-files:
  created: []
  modified:
    - .planning/REQUIREMENTS.md
    - .planning/ROADMAP.md
    - AGENTS.md

key-decisions:
  - "Phase 4 prerequisites FND-21 (ApprovedCustomer residential address), FND-22 (account fixture scrub and leak scan) and FND-23 (ChainMonad, PaymentRailRTP, PaymentRailPrefunded, Receipt, TransferRailReference, DeveloperRejection in shared) are queued ahead of the EXT-01, WAL-01 and VAC-01 openers"
  - "Queue order WAL-01 -> WAL-06 -> {WAL-02..WAL-05} so wallet read tests run on a funded wallet (D-12); {VAC-08, VAC-09} -> VAC-06 because VAC-09 owns virtualaccounts.EventType; EXT-02 -> EXT-07"

patterns-established:
  - "Phase queue lines in ROADMAP.md carry the literal factory/bin/gsd backlog command with every --after flag"

requirements-completed: [FND-21, FND-22, FND-23, WAL-06, VAC-07, VAC-09]

coverage:
  - id: D1
    description: "REQUIREMENTS.md registers FND-21..FND-23 with Phase 4 traceability rows, rewords WAL-06, VAC-07 and VAC-09, extends dependencies and counts 117"
    requirement: FND-21
    verification:
      - kind: other
        ref: "Task 1 <automated> grep chain (prints REQ04_DOCS_OK)"
        status: pass
    human_judgment: false
  - id: D2
    description: "ROADMAP.md Phase 4 lists 25 ids, criteria 3 and 4 carry the FundedWallet and at-most-one wording, and the Factory queue line holds the exact --after command; factory/bin/gsd backlog 4 --dry-run --force resolves all 25 with EXT-01 after FND-21, FND-22"
    requirement: VAC-07
    verification:
      - kind: other
        ref: "Task 2 <automated> grep chain plus factory/bin/gsd backlog 4 --dry-run --force (prints ROADMAP04_DOCS_OK, 25 items)"
        status: pass
    human_judgment: false
  - id: D3
    description: "AGENTS.md documents sandboxtest.FundedWallet(t) and lists the three new shared type names; TestImportDirection still passes"
    requirement: WAL-06
    verification:
      - kind: other
        ref: "Task 3 <automated> AGENTS.md grep chain plus go test -run TestImportDirection (prints AGENTS04_OK)"
        status: pass
    human_judgment: false
  - id: D4
    description: "No requirement line drops a capability COVERAGE.md marks INTEGRATE (plan prohibition, verification: judgment)"
    requirement: VAC-07
    verification: []
    human_judgment: true
    rationale: "The rewording only adds detail: WAL-06 still names simulate_deposit, VAC-07 still names GET /virtual_accounts/history and both updated_*_ms filters, VAC-09 still names activated and deactivated. A reviewer confirms against COVERAGE.md"

duration: 2min
completed: 2026-12-05
status: complete
---

# Phase 4 Plan 01: Register Account Prerequisites and Write the Phase 4 Queue Summary

**Three new Phase 4 prerequisites (FND-21 ApprovedCustomer address, FND-22 account fixture scrub and leak scan, FND-23 account-phase shared types), FundedWallet / at-most-one-filter / EventType wording for WAL-06, VAC-07 and VAC-09, a 25-id roadmap queue with exact `--after` flags, and the binding helper and type names in AGENTS.md**

## Performance

- **Duration:** about 2 min
- **Started:** 2026-12-05T17:04:00Z
- **Completed:** 2026-12-05T17:06:05Z
- **Tasks:** 3
- **Files modified:** 3

## Accomplishments
- REQUIREMENTS.md names every Phase 4 factory job: FND-21 (residential address on `sandboxtest.ApprovedCustomer`, user answer 1), FND-22 (scrub keeps account enums, leak scan learns account names, Pitfalls 3 and 11), FND-23 (`ChainMonad`, `PaymentRailRTP`, `PaymentRailPrefunded`, `Receipt`, `TransferRailReference`, `DeveloperRejection`, user answer 2 and Pitfall 13). WAL-06 names `sandboxtest.FundedWallet(t)`, VAC-07 states Bridge's at-most-one rule (Pitfall 8), VAC-09 names `virtualaccounts.EventType` with thirteen values (Pitfall 12). 51 ticked requirements stay ticked; 117 total.
- ROADMAP.md Phase 4 lists 25 requirement ids, and its Factory queue line holds the literal `factory/bin/gsd backlog 4 --force --after ...` command. The dry run resolves all 25 ids and shows EXT-01 waiting on FND-21 and FND-22. The Plans block is unchanged.
- AGENTS.md lists `Receipt`, `TransferRailReference` and `DeveloperRejection` in the `shared` row and documents `sandboxtest.FundedWallet(t)` returning `sandboxtest.Wallet{CustomerID, ID}` (D-12, D-14).

## Task Commits

1. **Task 1: Add FND-21..FND-23, reword WAL-06, VAC-07 and VAC-09** - `188c6f5` (docs)
2. **Task 2: Update ROADMAP.md Phase 4 Requirements, criteria 3 and 4, Factory queue, Research** - `cc085b0` (docs)
3. **Task 3: Name FundedWallet and the new shared types in AGENTS.md** - `2cbc84b` (docs)

## Files Created/Modified
- `.planning/REQUIREMENTS.md` - three new requirement lines, reworded WAL-06/VAC-07/VAC-09, Phase 4 dependency line, WAL-06 TRF dependency note, 3 traceability rows, coverage 117
- `.planning/ROADMAP.md` - Phase 4 Requirements, criteria 3 and 4, Factory queue, Research lines
- `AGENTS.md` - three shared type names and the FundedWallet bullet

## Decisions Made
None beyond the plan. The requirement wording, ids and queue flags were applied verbatim.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- `requirements-completed` lists the plan's ids because the template requires a verbatim copy. This plan only registers or rewords those requirements; none was ticked in REQUIREMENTS.md, and the factory ticks each one when its job merges.
- STATE.md was not updated, per the orchestrator's instruction for this run.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- Queue the phase with the command in ROADMAP.md's Phase 4 Factory queue line (`factory/bin/gsd backlog 4 --force --after ...`), then `/factory from-gsd 4`.
- FND-21..FND-23 must merge before the EXT-01, WAL-01 and VAC-01 openers start; the `--after` flags enforce that.

## Self-Check: PASSED
- FOUND: .planning/REQUIREMENTS.md, .planning/ROADMAP.md, AGENTS.md
- FOUND commits: 188c6f5, cc085b0, 2cbc84b (all ancestors of HEAD)
- REQ04_DOCS_OK, ROADMAP04_DOCS_OK, AGENTS04_OK printed; each task commit changes only its own planned file

---
*Phase: 04-accounts*
*Completed: 2026-12-05*
