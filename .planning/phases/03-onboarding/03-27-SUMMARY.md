---
phase: 03-onboarding
plan: "27"
status: complete
completion_source: software-factory
retroactive: true
gap_closure: true
gap_ids: [G-03-24]
requirements-completed: [CUS-11]
---

# Plan 03-27 — completion record

> Retroactive completion record. This gap-closure plan was not run by `/gsd-execute-phase --gaps-only`; it was built by the software factory as a plain feature job (no requirement tick: CUS-11 was already complete), through spec → build → security/ux/ui/code review → approver → `git merge --no-ff` into `main`. The job's spec, build report, reviews and decision live in `factory/jobs/052-sandbox-person-typed-get/` (gitignored runtime state).

**Plan objective:** Close UAT gap G-03-24: the CUS-11 sandbox test reads its associated person through `associatedpersons.Service.Get` (ids checked and escaped by `request.PathSegment`) instead of a hand-built `/customers/{id}/associated_persons/{apId}` path on the raw transport.

## Delivered by

| Gap | Factory job | Build commit | Merge commit |
|-----|-------------|--------------|--------------|
| G-03-24 | `052-sandbox-person-typed-get` | `b801ea7` | `3f7f694` |

## What changed

- `customers/sandbox_business_test.go`: `assertSandboxPersonFlags` takes a `*associatedpersons.Service` and calls `service.Get(t.Context(), customerID, personID)`; the caller passes `associatedpersons.NewService(client)`. The anonymous struct, the concatenated path and the `internal/transport` import are gone. The CD-40 non-nil flag assertions and the id-only log line are unchanged.
- No CHANGELOG entry (test-only; CUS-11 already has its line). No public API change.

## Verification

- Round 1 reviews (security, ux, ui, code): all PASS. Approver: APPROVE.
- Builder: full AGENTS.md validation list (build, vet, offline and race tests, Go 1.26.11 floor, golangci-lint 0 issues, `go mod tidy -diff`, `TestImportDirection`) and `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run '^TestSandboxCreateBusiness$' ./customers`: PASS.
