---
phase: 03
review: 03-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: open
    title: "Customer update omits the spec's required `type` discriminator, and no CD row records it"
  - id: WR-02
    severity: warning
    disposition: open
    title: "`Address.State` is sent unchecked to Bridge fields that only read `subdivision`"
  - id: IN-01
    severity: info
    disposition: open
    title: "`PathSegment`'s double-decode guard covers \"/\" but not dot segments"
  - id: IN-02
    severity: info
    disposition: open
    title: "`GetKYCLink` params are never validated, unlike `kyclinks.CreateParams`"
  - id: IN-03
    severity: info
    disposition: open
    title: "Redaction text and docs are inconsistent across packages"
  - id: IN-04
    severity: info
    disposition: open
    title: "Two copies of the AssociatedPerson schema and its validators, with no drift test"
  - id: IN-05
    severity: info
    disposition: open
    title: "The scrubber's name rule has residuals beyond the documented sentence-start case"
  - id: IN-06
    severity: info
    disposition: open
    title: "`associatedpersons` optional strings accept whitespace-only values, while `customers` refuses them"
---

# Phase 03: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
