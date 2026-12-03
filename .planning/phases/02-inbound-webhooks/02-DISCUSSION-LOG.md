# Phase 2: Inbound Webhooks - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-03
**Phase:** 2-Inbound Webhooks
**Areas discussed:** Golden fixture vs scrub, Verifier construction & clock, Rejection observability, Event shape & callback

---

## Golden fixture vs scrub

Context: the real golden delivery is in Blinx's repo, not this one. Its body carries Blinx sandbox ids, and scrubbing breaks the signature.

User clarifications along the way:
- "the sandbox key has to be saved as a github secret, only the minimal set of information saved in clear. where the golden delivery body is saved in the repo?" Answer: it isn't in this repo yet; it's only in Blinx's fixtures.
- "what is the GOLDEN ?" Explained: a real Bridge-signed delivery used as the reference that catches a shared signer/verifier mistake.
- "is the sandbox key required for testing?" Answer: no. Verification is offline (body, header, public PEM).

| Option | Description | Selected |
|--------|-------------|----------|
| Commit verbatim + allowlist | Full body, header, PEM; leak-scan allowlist; Blinx sandbox ids become public | |
| Fresh synthetic capture | New delivery from a throwaway sandbox endpoint; needs Phase 6 work + tunnel | |
| Commit minimal proof only | t, inner SHA256("t."+body), v0, PEM; no body, no ids | ✓ |
| Body as GitHub secret / local-only | Full-body test only where the secret or file is present | |

**User's choice:** "commit only the minimal proof, no ids"
**Notes:** Full `Verify(header, body)` is proven by the openssl vector; WHK-07's "golden vector" means the openssl vector.

---

## Verifier construction & clock

| Option | Description | Selected |
|--------|-------------|----------|
| Parsed keys only | ParsePublicKey then NewVerifier([]*rsa.PublicKey) | ✓ |
| Both: keys + PEM shortcut | Add NewVerifierFromPEM | |

| Option | Description | Selected |
|--------|-------------|----------|
| Unexported clock, synctest | No public clock option | ✓ |
| Exported WithClock | Integrators can replay fixed-time deliveries | |

| Option | Description | Selected |
|--------|-------------|----------|
| Reject tolerance <= 0 | Freshness can't be disabled | ✓ |
| Zero disables the check | stripe-go IgnoreTolerance style | |

---

## Rejection observability

| Option | Description | Selected |
|--------|-------------|----------|
| Keep WHK-06: 401 for bad signature | 400 only for stale | ✓ |
| 400 for both (STACK.md wording) | Rewording needed | |

| Option | Description | Selected |
|--------|-------------|----------|
| Optional error hook | WithErrorHandler(func(*http.Request, error)), silent default | ✓ |
| *slog.Logger option | Handler logs itself | |
| Nothing | Use ConstructEvent directly | |

---

## Event shape & callback

| Option | Description | Selected |
|--------|-------------|----------|
| *Event everywhere | ConstructEvent, callback, DecodeObject | ✓ |
| Event value everywhere | Matches WHK-06 literally | |

| Option | Description | Selected |
|--------|-------------|----------|
| Short Go names | ID, Sequence, Category, Type, … | ✓ |
| Mirror wire names | EventID, EventType, … | |

| Option | Description | Selected |
|--------|-------------|----------|
| Named string + known consts | `type Category string`, open set | ✓ |
| Plain string | No constants | |

| Option | Description | Selected |
|--------|-------------|----------|
| e.Action() | Stripped type | ✓ |
| e.ShortType() | Same behaviour | |
| You decide | | |

---

## Claude's Discretion

- Digest encoding and field names in golden.json; where WithErrorHandler hangs (Verifier option vs Handler); exact category constant list; whether the 1 MiB limit is an exported constant.

## Deferred Ideas

- Fresh synthetic real-Bridge capture for a full-body golden (needs Phase 6 + tunnel).
