---
phase: 02-inbound-webhooks
plan: 02
subsystem: planning
tags: [webhooks, requirements, roadmap, golden-fixture, privacy]
status: complete

requires:
  - phase: 02-inbound-webhooks
    provides: "02-CONTEXT.md decisions D-01..D-04, D-11 and 02-RESEARCH.md wording section"
provides:
  - "WHK-02, WHK-04, WHK-06, WHK-07 text matching the digest-only golden proof and the *webhook.Event API"
  - "Phase 2 success criteria 1, 4, 5 and Research line matching D-01..D-04"
  - "ARCHITECTURE.md golden.json descriptions that no longer mention a committed delivery body"
affects: [factory-backlog, 02-03, 02-05, 02-06, 02-08]

actuals:
  tokens: 2400
  tasks: 1
  commits: 1
plan_head_before: aee8654dd4ee46fd8159d725143711a52b0967b7
plan_head_after: 3f0b1c307661e9313ebda7f76706297a41ffa522

tech-stack:
  added: []
  patterns: []

key-files:
  created: []
  modified:
    - .planning/REQUIREMENTS.md
    - .planning/ROADMAP.md
    - .planning/research/ARCHITECTURE.md

key-decisions:
  - "Adopted RESEARCH's optional WHK-04, WHK-06 and criterion 4 edits so the docs describe the 405 and undecodable-envelope answers built in 02-08"

patterns-established: []

# This plan only rewords requirement text; WHK-* checkboxes are ticked by the factory on merge.
requirements-completed: []

duration: 2min
completed: 2026-12-03
---

# Phase 2 Plan 02: WHK Requirement and Roadmap Rewording Summary

WHK-02/04/06/07, Phase 2 criteria 1, 4 and 5, the Research line and two ARCHITECTURE golden.json descriptions now describe the digest-only golden proof (body withheld, D-01), the byte-identical openssl vector (D-04) and the `*webhook.Event` API (D-11).

## Performance

- **Duration:** about 2 min
- **Started:** 2026-12-03T11:23:47Z
- **Completed:** 2026-12-03T11:24:34Z
- **Tasks:** 1
- **Files modified:** 3

## Accomplishments

- REQUIREMENTS.md: WHK-02 says the committed real-Bridge signature verifies over its committed digest and that an openssl vector is accepted through `Verify`. WHK-04 names `*webhook.Event`. WHK-06 names `Verifier.Handler(func(context.Context, *webhook.Event) error)` and its 405, undecodable-envelope and `WithErrorHandler` behaviour. WHK-07 names `GenerateKey`, `Signature(key, at, body)` and `NewRequest`, and says the signer reproduces the openssl vector byte for byte.
- ROADMAP.md Phase 2: criteria 1, 4 and 5 reworded. The Research line now reads "Done (02-RESEARCH.md)" and no longer asks for the golden body to be scrubbed and committed.
- ARCHITECTURE.md: the tree comment and the "Symmetry trap" paragraph describe golden.json as a minimal proof (header, inner digest, public PEM) with the body withheld.
- All seven WHK checkboxes are still unticked.

## Task Commits

1. **Task 1: Reword WHK lines, Phase 2 criteria, Research line and ARCHITECTURE golden text**: `3f0b1c3` (docs)

## Files Created/Modified

- `.planning/REQUIREMENTS.md`: WHK-02, WHK-04, WHK-06, WHK-07 wording
- `.planning/ROADMAP.md`: Phase 2 criteria 1, 4, 5 and the Research line
- `.planning/research/ARCHITECTURE.md`: line 140 tree comment and line 391 Symmetry trap paragraph

## Verification

- The plan's `<automated>` gate printed `WHK_DOCS_OK`. Every positive gate matches at least once, every negative gate matches 0 times, and 7 unticked WHK checkboxes remain.
- `git show --stat HEAD` for `3f0b1c3` lists only the three files above.
- No value from the Blinx capture appears in any edited file.

## Decisions Made

- Adopted the optional WHK-04, WHK-06 and criterion 4 edits from RESEARCH, as the plan specifies.

## Deviations from Plan

None. The plan ran exactly as written.

Execution note: the agent worktree was branched from a commit before the phase 2 plan reached `main`, so it was fast-forwarded to `main` (`aee8654`) before execution. The branch had no commits of its own, and nothing was rewritten.

## Issues Encountered

None.

## Next Phase Readiness

- `/factory from-gsd 2` can now copy the WHK lines into the backlog without telling any job to commit the delivery body.
- STATE.md and ROADMAP.md plan tracking were not updated here (worktree mode). The orchestrator handles them after the merge.

## Self-Check: PASSED

- FOUND: .planning/REQUIREMENTS.md, .planning/ROADMAP.md, .planning/research/ARCHITECTURE.md
- FOUND: commit 3f0b1c3 is an ancestor of HEAD
