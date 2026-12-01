# Phase 1: Foundations - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-01
**Phase:** 01-foundations
**Areas discussed:** Raw JSON access, APIError shape, Fixture seeding, Spec drift tooling

---

## Raw JSON access

| Option | Description | Selected |
|--------|-------------|----------|
| Embedded shared.Raw | Promoted `RawJSON() []byte`, unexported bytes, own formatter | ✓ |
| Public Raw field | `Raw json.RawMessage` with `json:"-"`, each type needs a formatter | |
| Transport-level only | Raw bytes only via `Do` | |

| Scope option | Description | Selected |
|--------|-------------|----------|
| Top-level responses only | Returned resource and page items | ✓ |
| Every decoded struct | Nested types too | |
| You decide | | |

| Page option | Description | Selected |
|--------|-------------|----------|
| Items only | Envelope is just `{count, data}` | ✓ |
| Envelope too | `Page[T].RawJSON()` | |

**User's choice:** Embedded `shared.Raw`, top-level only, items only.

---

## APIError shape

| Option | Description | Selected |
|--------|-------------|----------|
| Parsed + reasons map | `Location`, `Fields`, `FieldReasons`, reasons kept out of `Error()` | ✓ |
| Parsed, reasons dropped | ARCHITECTURE.md as written | |
| Raw Source struct | `Source{Location; Key json.RawMessage}` | |

| Extra predicates (multi-select) | Selected |
|--------|----------|
| IsForbidden | ✓ |
| IsDeveloperLimitsExceeded | ✓ |
| IsServerError | ✓ |
| Exported sentinels | ✓ |

| Error() format | Selected |
|--------|----------|
| Sibling style + `fields=` suffix | ✓ |
| Without field names | |

**User's choice:** Parsed source with reasons map, all extra predicates and sentinels, sibling-style `Error()`.

---

## Fixture seeding

| Option | Description | Selected |
|--------|-------------|----------|
| Port Blinx captures, re-scrubbed | Per-requirement, reproducible allowlist scrub tool in repo | ✓ |
| Fresh sandbox captures only | No Blinx material in public repo | |
| Mix | Blinx as reference only | |

| Phase 1 set | Selected |
|--------|----------|
| Errors + exchange rate | ✓ |
| Bulk-seed everything now | |

| CI scan | Selected |
|--------|----------|
| Yes, offline Go test over testdata/ | ✓ |
| Manual script only | |

**User's choice:** Port and re-scrub Blinx captures per job, error fixtures plus an exchange-rate fixture in Phase 1, leak scan in `go test`.

---

## Spec drift tooling

| Question | Options | Selected |
|--------|-------------|----------|
| Form | Go command / Shell script | Go command |
| Cadence | Weekly scheduled CI / Manual only / Every PR | Manual only |
| Drift rule | In-scope diff only / Any SHA change | In-scope diff only |
| Scope source | Derived from SCHEMA-MAP.md / Hard-coded prefixes | Derived from SCHEMA-MAP.md |

**User's choice:** `go run ./internal/cmd/specdrift`, run manually, exit 1 only on in-scope drift, scope parsed from SCHEMA-MAP.md.

## Claude's Discretion

- IdempotencyKey API surface, ExchangeRates.Get signature, User-Agent version source, Nullable[T] encoding, scrub tool location and which job hosts the leak scan.

## Deferred Ideas

None.
