---
phase: 02
review: 02-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: open
    title: "A verified delivery is rejected for the shape of fields the SDK does not need, which makes Bridge retry it until it gives up"
  - id: WR-02
    severity: warning
    disposition: open
    title: "A nil `*Verifier` panics, although the API promises to fail closed with `ErrNoKeys`"
  - id: WR-03
    severity: warning
    disposition: open
    title: "`WithTolerance` lets callers turn off the freshness check, which its godoc says is impossible"
  - id: IN-01
    severity: info
    disposition: open
    title: "Undersized RSA keys are accepted at construction and then fail every delivery as `ErrBadSignature`"
  - id: IN-02
    severity: info
    disposition: open
    title: "The 405 error cannot be matched with `errors.Is`, and the godoc tells callers to match on its message prefix"
  - id: IN-03
    severity: info
    disposition: open
    title: "`DecodeObject[*T]` silently leaves out `RawJSON`"
  - id: IN-04
    severity: info
    disposition: open
    title: "`Handler` panics on a request with a nil `Body`"
open: 7
total: 7
recorded: 2026-12-04T08:42:00.763Z
---

# Phase 02: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
