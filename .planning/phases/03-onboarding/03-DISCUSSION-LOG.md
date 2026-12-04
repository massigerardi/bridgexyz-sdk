# Phase 3: Onboarding - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-04
**Phase:** 03-onboarding
**Areas discussed:** Create/Update params shape, Customer response depth, Status enums & terminal set, ApprovedCustomer helper

---

## Create/Update params shape

| Option | Description | Selected |
|--------|-------------|----------|
| Two types, one method | Create{Individual,Business}Params behind a sealed CreateParams; SDK sets `type` | ✓ |
| Two methods | CreateIndividual / CreateBusiness; breaks the verb grammar | |
| One flat struct | Single CreateParams with Type and every field | |

| Option | Description | Selected |
|--------|-------------|----------|
| Full spec coverage | Every payload field, nested types included | ✓ |
| Core + named groups | CUS-01's named fields plus identity basics | |
| Blinx-used only | Only what Blinx sends | |

| Option | Description | Selected |
|--------|-------------|----------|
| Structural only | nil, well-formed values, nested spec-required | ✓ |
| Structural + per-endorsement | Also encode Bridge KYC rules | |
| Minimal | Type and nil only | |

| Option | Description | Selected |
|--------|-------------|----------|
| Mirror create: 2 types | Sealed UpdateParams; pointer+omitempty; Nullable only where spec-nullable | ✓ |
| One flat UpdateParams | Union of fields, no discriminator | |
| Nullable everywhere | Every field Nullable[T] | |

**User's choice:** All recommended options.

---

## Customer response depth

| Option | Description | Selected |
|--------|-------------|----------|
| Typed shell, raw leaves | Complete/Pending/Issues []json.RawMessage, Missing json.RawMessage | ✓ |
| Fully typed union | Custom string-or-object items, recursive missing tree | |
| Whole requirements raw | Only name and status typed | |

| Option | Description | Selected |
|--------|-------------|----------|
| Spec + observed, keep deprecated | Spec fields + sandbox-only fields, deprecated with godoc | ✓ |
| Spec only | Undocumented via RawJSON() | |
| Spec + observed, drop deprecated | Skip requirements_due, capabilities, rejection_reasons | |

| Option | Description | Selected |
|--------|-------------|----------|
| Ids + statuses only | No names, emails, addresses, URLs | ✓ |
| LogValue only | %v still prints everything | |
| Masked PII | Partially masked values | |

**User's choice:** All recommended options.

---

## Status enums & terminal set

| Option | Description | Selected |
|--------|-------------|----------|
| Onboarding outcome | Customer: active/rejected/offboarded; KYC: approved/rejected/offboarded | ✓ |
| Only truly final | rejected/offboarded only | |
| Literal CUS-09 | approved/rejected/offboarded on both types | |

| Option | Description | Selected |
|--------|-------------|----------|
| Separate types, simulate as KYCStatus | `active` decodes, IsKnown false | ✓ |
| One merged type | Union of both sets | |
| Separate, simulate as CustomerStatus | Matches observed value, not the field name | |

| Option | Description | Selected |
|--------|-------------|----------|
| shared, new requirement | shared.KYCStatus queued separately, before CUS-08 | ✓ |
| Duplicate per package | Two identical types | |
| Fold into CUS-09 | CUS-09 job edits shared once | |

| Option | Description | Selected |
|--------|-------------|----------|
| IsKnown only for the rest | No IsTerminal beyond the two status types | ✓ |
| Also endorsement status | approved/revoked terminal | |

**User's choice:** All recommended options.

---

## ApprovedCustomer helper

| Option | Description | Selected |
|--------|-------------|----------|
| One per process, cached | sync.Once; mutating tests make their own | ✓ |
| Fresh per call | Create + approve + delete each test | |
| Env override + cache | BRIDGE_SANDBOX_CUSTOMER_ID reuse | |

| Option | Description | Selected |
|--------|-------------|----------|
| ID string, minimal individual | Create, simulate, GET confirms active; RequireWrite | ✓ |
| ID + ToS accepted | Also obtain signed_agreement_id | |
| Small struct | {ID, Email} | |

| Option | Description | Selected |
|--------|-------------|----------|
| No cleanup | Leave cached customer in sandbox | ✓ |
| Best-effort delete in TestMain | Per-package TestMain hook | |

| Option | Description | Selected |
|--------|-------------|----------|
| APR tests create their own | Business customer made in test code | ✓ |
| sandboxtest.ApprovedBusinessCustomer(t) | Second cached helper | |

**User's choice:** All recommended options.
**Notes:** Blinx captures (2026-10-27) show simulate approves a not_started customer with no ToS accepted.

---

## Claude's Discretion

- ToS/KYC-link method and result type names (`Tos` vs `ToS`), kept in sync with SCHEMA-MAP.
- File split for the large params types; business associated_persons type inside create params.
- Typing of document/selfie data URIs.
- Associated-person create (`bool`) vs update (`*bool`) flag types.

## Deferred Ideas

- `BRIDGE_SANDBOX_CUSTOMER_ID` env override.
- `IsTerminal()` on endorsement status.
- `sandboxtest.ApprovedBusinessCustomer(t)`.
