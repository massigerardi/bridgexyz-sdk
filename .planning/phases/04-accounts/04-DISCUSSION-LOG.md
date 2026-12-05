# Phase 4: Accounts - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-05
**Phase:** 04-accounts
**Areas discussed:** External account shapes, What may be printed, Sandbox coverage depth, Funded-account helper

---

## External account shapes

| Option | Description | Selected |
|--------|-------------|----------|
| Sealed, struct per type | One params struct per spec create input behind a sealed `CreateParams`; the SDK writes `account_type`; per-type `Validate()` | ✓ |
| One struct, account_type switch | A single params struct with every field; `Validate()` switches on `account_type` | |

| Option | Description | Selected |
|--------|-------------|----------|
| One struct, typed sub-structs | One `ExternalAccount` with shared fields, an open `AccountType` enum and per-type detail pointers; unknown types keep the shared fields plus raw JSON | ✓ |
| Interface with typed variants | `ExternalAccount` as an interface with one concrete type per variant | |

| Option | Description | Selected |
|--------|-------------|----------|
| No, only account.* | US params send only the nested `account` object | ✓ |
| Expose both, marked Deprecated | Also send the top-level `account_number`/`routing_number` | |

**User's choice:** Sealed struct per type; one response struct with typed sub-structs; only `account.*`.

---

## What may be printed

| Option | Description | Selected |
|--------|-------------|----------|
| Redact | VA deposit instructions redacted; VirtualAccount prints ids, status, currencies and rails | ✓ |
| Print them | They're payment instructions meant to be shared, not secrets; easier debugging, but they'd end up in logs | |

| Option | Description | Selected |
|--------|-------------|----------|
| Ids, type, status, last_4 | ExternalAccount prints id, customer_id, account_type, currency, active, deactivation_reason, last_4 | ✓ |
| Ids and status only | Strictest: no last_4 either; harder to tell which account a log line is about | |

| Option | Description | Selected |
|--------|-------------|----------|
| Address yes, balances no | Wallets print id, customer_id, chain and address; balances and history amounts are redacted | ✓ |
| Both printable | Neither is identity PII; balances help debugging, but amounts would appear in logs | |

**User's choice:** Redact; ids, type, status, last_4; address yes, balances no.

---

## Sandbox coverage depth

| Option | Description | Selected |
|--------|-------------|----------|
| Every type, CD row if refused | A sandbox create per external account type (both Pix forms); a refused type gets a CD row plus offline coverage | ✓ |
| US plus one non-US | Sandbox-test us and iban only; the other types offline-only from spec examples | |

| Option | Description | Selected |
|--------|-------------|----------|
| USD on ApprovedCustomer, others best effort | Every VAC endpoint sandbox-tested with USD; other source currencies through dedicated customers with simulated endorsements, else CD row plus fixtures | ✓ |
| USD only | Sandbox-test USD only; other deposit-instruction variants decode from spec fixtures alone | |
| Every currency required | Every source currency must pass in the sandbox before the phase closes; can block on sandbox limits | |

| Option | Description | Selected |
|--------|-------------|----------|
| One EVM chain plus Solana | Sandbox wallets on `base` and `solana`; every chain covered offline by `IsKnown` | ✓ |
| Every chain | A wallet on all 12 chains in the sandbox; leaves 12 wallets per run | |
| One chain only | A single chain in the sandbox; everything else offline | |

**User's choice:** Every type with CD rows on refusal; USD plus best effort; one EVM chain plus Solana.

---

## Funded-account helper

| Option | Description | Selected |
|--------|-------------|----------|
| FundedWallet(t) here | `sandboxtest.FundedWallet(t)` on raw transport, one wallet per binary on ApprovedCustomer, funded by simulate_deposit; no VA helper | ✓ |
| Wallet and virtual account helpers | Also `FundedVirtualAccount(t)` | |
| No helper, Phase 5 builds its own | Phase 4 only tests SimulateDeposit | |

| Option | Description | Selected |
|--------|-------------|----------|
| Bounded poll in tests only | Test code polls until the deposit shows (about 60 s timeout); the SDK never waits; settle time recorded in a CD row | ✓ |
| No waiting | Only check that simulate_deposit returned success | |

**User's choice:** FundedWallet(t) in Phase 4; bounded poll in test code only.

---

## Claude's Discretion

- FundedWallet return shape, funded amount and currency.
- Names of per-type detail structs and history event types.
- Poll interval and timeout within about 60 s.
- Whether wallet and VA history event types share one enum.

## Deferred Ideas

- `sandboxtest.FundedVirtualAccount(t)`: left to Phase 5 if a fiat-start flow needs it.
