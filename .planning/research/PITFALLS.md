# Pitfalls Research

**Domain:** Go client SDK for the Bridge (bridge.xyz) stablecoin orchestration API: KYC/KYB customers, external accounts, custodial wallets, virtual accounts, transfers and webhooks
**Researched:** 2026-12-01
**Confidence:** HIGH for the Bridge wire behaviour (most of it was verified against the live sandbox by Blinx between 2026-10-27 and 2026-11-20). MEDIUM for the Go-specific traps (from Go standard library semantics and the yellowcard-sdk post-mortem, not yet exercised in this repo). LOW for rate limits (Bridge publishes none).

**Evidence levels used below:**
- **SANDBOX-VERIFIED**: observed on `api.sandbox.bridge.xyz` by Blinx, with committed fixtures or UAT records (`blinx/service/.planning/workstreams/bridge/PROBES.md`, and code comments under `blinx/service/src/services/transfers/bridge/`).
- **DOCUMENTED**: stated in Bridge's public docs or OpenAPI spec, or in Go standard library docs, but not verified in the sandbox.
- **INFERRED**: follows from the two above or from the yellowcard-sdk post-mortem (`ambulando/yellowcard-sdk/.planning/codebase/CONCERNS.md`), but has not been observed.

**Phase names** used below are suggestions that follow the PROJECT.md requirement groups, because no roadmap exists yet: *Foundations* (transport, errors, Amount, timestamps, paths, redaction, key/host guard), *Idempotency*, *Resource services* (Customers through Exchange Rates), *Webhooks (incoming)*, *Webhooks (management)*, *Extras* (iterators, `Client.Do`, status enums), *Sandbox integration*, *Release*.

---

## Critical Pitfalls

### Pitfall 1: Tests that round-trip the SDK's own structs (the yellowcard-sdk bug class)

**What goes wrong:**
The unit tests pass while every real call fails. In yellowcard-sdk the httptest servers encoded responses with `json.NewEncoder(w).Encode(sdkStruct)`, so the tests reused the SDK's own struct tags and never saw the real wire shape. Five known defects had passing tests: a bare array instead of the `{"networks":[...]}` envelope, millisecond timestamps decoded as `time.Time`, integer amounts where the API sends decimals, a wrong path prefix accepted by a suffix-only assertion, and a signature checked only for determinism.

**Why it happens:**
Writing the fixture from the struct is the quickest test to write, and it always agrees with the code. The webhook test helper has the same trap: if the signer and the verifier share one wrong construction (for example a single SHA-256 hash), they agree with each other and both fail against Bridge.

**How to avoid:**
- Every response fixture is a **literal JSON file** (`testdata/*.json`), captured from the sandbox or copied from the vendored OpenAPI example. No fixture is produced by `json.Marshal` of an SDK type.
- Every request assertion compares the **exact bytes on the wire** (or a canonicalised form of a literal JSON string) and the **exact path and query**, never a suffix and never a re-decoded struct.
- The webhook verifier is tested against at least one vector the SDK did not produce. Examples: a signature made with `openssl dgst` from a throwaway key and committed as a file, or a real sandbox delivery captured with the endpoint's public key (Blinx has a redacted golden of this kind, `q01-webhook-golden.json`). Negative vectors are required too: a single-hash signature, a re-serialised body, a timestamp in seconds, a stale timestamp and the wrong key.
- A Foundations requirement forbids `json.NewEncoder(w).Encode(<sdk type>)` in test handlers. Make it a review-lens rule and, if cheap, a grep check in CI.

**Warning signs:**
`Encode(&Customer{...})` or `Encode(resp)` in an `httptest` handler. `strings.HasSuffix(r.URL.Path, ...)`. A signing test that asserts only "non-empty" or "deterministic". The webhook test helper imported by the verifier's own tests and nothing else.

**Phase to address:** Foundations (test conventions and fixture layout), enforced in every service phase and in Webhooks (incoming).
**Evidence:** INFERRED from yellowcard-sdk (CONCERNS.md, "Test Coverage Gaps": "Five of the known defects above are covered by passing tests").

---

### Pitfall 2: The webhook signature "double hash" means something different in Go

**What goes wrong:**
Every real delivery fails verification. Bridge signs `SHA256(SHA256("<t>." + raw body))` with RSA PKCS#1 v1.5. Node's `crypto.verify('sha256', digest, ...)` hashes its input, so in Node you pass the **single** digest. Go's `rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed, sig)` does **not** hash its input, so in Go you must pass the **double** digest: `h1 := sha256.Sum256(t + "." + raw); h2 := sha256.Sum256(h1[:]); rsa.VerifyPKCS1v15(pub, crypto.SHA256, h2[:], sig)`. A literal port of the Blinx TypeScript (one hash in user code) fails in Go. So does verifying the raw string.

**Why it happens:**
The rule is usually stated as "pass the digest to the verifier". Whether that is right depends on whether the library hashes its input. Bridge's own page says that Go's `rsa.VerifyPKCS1v15` "does not hash its input at all".

**How to avoid:**
- Write the construction in one tiny function (`signedDigest(t, raw) [32]byte` returns h2), with a comment that cites Bridge's signature page and explains the Go/Node difference.
- Golden vector test as in Pitfall 1. The test helper signs with `rsa.SignPKCS1v15(rand, key, crypto.SHA256, h2)` and the same function. That is why an independent vector is mandatory: a helper and a verifier that share a bug still agree.
- Verify over the **raw request bytes**. Never re-marshal a decoded event.

**Warning signs:**
`sha256.Sum256` called once before `VerifyPKCS1v15`. `json.Marshal(event)` anywhere in the verify path. The verifier tests pass but there is no fixture file.

**Phase to address:** Webhooks (incoming).
**Evidence:** SANDBOX-VERIFIED (PROBES Q1/Q7: a real sandbox delivery verified in digest form with the endpoint key). DOCUMENTED (apidocs.bridge.xyz, webhooks/signature: "Bridge hashes the payload twice", and the Go note). Blinx research STACK.md C-1: "an RSA verify over the raw string fails 100% of real deliveries".

---

### Pitfall 3: Webhook verification details beyond the hash: ms clock, lenient base64, escaped PEM, key rotation, body re-reading

**What goes wrong:**
- `t` is **milliseconds**. `time.Unix(t, 0)` puts the event about 55,000 years in the future, so a `|now - t|` check marks every event stale, or a one-sided check accepts every replay.
- Go's `base64.StdEncoding.DecodeString` **ignores `\r` and `\n`**, so it is not the "strict base64 decoding" Bridge asks for.
- The endpoint `public_key` comes back from `POST /webhooks` as a PEM with real newlines (sandbox Q7). Operators usually paste it into env vars or secret managers with literal `\n` escapes, and then `pem.Decode` returns nil.
- The header can carry several `v0=` values, and a rotation can leave two valid keys. A verifier that takes only the first `v0` and one key drops deliveries during a rotation.
- In an `http.Handler`, middleware that has already read `r.Body`, or a handler that decodes before it verifies, leaves no raw bytes to verify. An unbounded `io.ReadAll(r.Body)` on a public endpoint is a memory DoS.
- A stale or malformed delivery must get **400**: Bridge documents 400 as the signal to retry, and it stamps a **new `t` on every retry**.

**How to avoid:**
Parse `t` with `strconv.ParseInt` and convert with `time.UnixMilli`. Split each header part on the **first** `=` only (base64 padding is `=`). Decode with `base64.StdEncoding.Strict()` and refuse when re-encoding does not reproduce the input. Load the key from `pem` as delivered, then with `\n` unescaped, and parse it as PKIX (SPKI), falling back to PKCS#1. Accept a list of keys and every `v0` value. In the handler, read through `http.MaxBytesReader` before any decode. Use an injectable clock with a default max age of about 10 minutes. Fail closed when no key is configured.

**Warning signs:**
`time.Unix(` near the signature code. `base64.StdEncoding.DecodeString` without `.Strict()`. One `PublicKey` field instead of a slice. `json.NewDecoder(r.Body)` before verification.

**Phase to address:** Webhooks (incoming).
**Evidence:** SANDBOX-VERIFIED (Q1 header form `t=<ms>,v0=<base64>`; Q7 PEM with real newlines that also loads after `\n` unescaping). DOCUMENTED (Bridge: ms timestamp, strict base64, 400 to request a retry, new timestamp per retry; Go `encoding/base64` docs on ignored newlines). INFERRED (key rotation; Blinx vendor question B23 is still open).

---

### Pitfall 4: Idempotency-Key rules are per-route and asymmetric, and one route refuses the key

**What goes wrong:**
- `POST /customers/{c}/external_accounts/{e}/verify` answers **422 "Cannot set Idempotency-Key on this request"** when a key is set, and **200 without one**. An SDK that puts a key on every POST cannot verify an external account. (Bridge's docs do say `/verify` "does not require an Idempotency-Key", but not that it refuses one.)
- Every other POST, **including `dry_run: true`**, is refused with **422 "Missing Idempotency Key"** when the key is absent.
- Bridge says the key must **not** be sent on GET, PUT, PATCH or DELETE.
- A repeated `/verify` while a check is still running answers **409** (this is not an idempotency error). The sandbox also starts the check automatically on clabe, pix and bre_b accounts, so even the **first** `/verify` call can return 409.

**Why it happens:**
"Always attach an Idempotency-Key" sounds like the safe default, and the 422 on `/verify` is undocumented.

**How to avoid:**
- Enforce the rule in **one** transport choke point, before any network. POST takes a **required** key argument, refused when blank. A **closed allowlist** of keyless POST path patterns covers verify, and on that path a key **and** a body are both refused. GET, PUT and DELETE methods have no key parameter at all.
- Match the allowlist against the **escaped full path** with an anchored pattern over Bridge's id alphabet (`[A-Za-z0-9_-]+`). A looser match lets a crafted id make another route keyless (Blinx WR-01).
- Never send an empty `Idempotency-Key:` header. Omit the header entirely.
- `Client.Do` applies the same rules (PROJECT.md already requires this).
- Document on `Verify` that 409 means "check already in progress" and that callers should poll `account_verification.completed_at`.

**Warning signs:**
`req.Header.Set("Idempotency-Key", key)` outside the choke point. A `Verify(ctx, c, e, key)` signature. Tests that check "POST carries a key" but never "verify carries none".

**Phase to address:** Idempotency (choke point and allowlist), then External Accounts (Verify).
**Evidence:** SANDBOX-VERIFIED (G57-02, UAT 2026-10-29: 422 with a key, 200 without; Q10: dry run without a key gives 422 "Missing Idempotency Key"; Pitfall 3 in Blinx `external-accounts/verification.ts`: a second request gives 409). DOCUMENTED (idempotence page: no key on GET/PUT/PATCH/DELETE).

---

### Pitfall 5: A deterministic key whose body drifts fails permanently with 422

**What goes wrong:**
Bridge refuses a key reused with "changed, added, or removed fields": `422 {"error":"Bad Idempotency Key","message":"Your idempotency key has already been used on another request"}`. The docs promise replay for 24 h and a 422 after that. In the sandbox a key was **still held at 128 h**. So a caller that derives a deterministic key from entity ids, and then retries days later with a slightly different body, is refused **forever** under that key. The body drifts through a reordered `endorsements` array, a new optional field, a re-fetched exchange rate, or an SDK upgrade that now emits `"x": null` or `"x": ""`.

**Why it happens:**
Deterministic keys are the correct design (PROJECT.md requires caller-owned keys). They only work when the body is a pure function of the same inputs. Go's `encoding/json` is deterministic for structs and sorted for maps, but it cannot help with slice order built from map iteration, with SDK version changes to `omitempty` or `omitzero`, or with `Amount` canonicalisation changes.

**How to avoid:**
- Classify this error explicitly: `IsIdempotencyConflict(err)` keys on the `error` field ("Bad Idempotency Key"), because the body has **no `code`**. Keep it distinct from "Missing Idempotency Key" and from "Cannot set Idempotency-Key".
- Godoc on every write: retry with the **byte-identical** body. Build the body once and keep it. After a conflict, read back (list, get) before you mint a new key. Blinx's pattern: on a conflict, adopt what Bridge already lists, then use a `retry-N` key part.
- Pin request serialisation with golden **request** fixtures, so any SDK change that alters the bytes of an unchanged request fails a test (and goes into the CHANGELOG as a replay-breaking change).
- Never generate keys inside the SDK (already Out of Scope).

**Warning signs:**
A request type gains a field without `omitempty`/`omitzero`. `Amount.String()` output changes. A slice is built by ranging over a map.

**Phase to address:** Idempotency (error classification and request golden fixtures). Every service phase keeps its request goldens.
**Evidence:** SANDBOX-VERIFIED (Q5c changed body gives 422 `{error, message}` with no code; Q5e key held at 128 h; Blinx `rails.ts` Pitfall 1: reordered endorsements under the same key give 422). DOCUMENTED (24 h window, 422 after expiry).

---

### Pitfall 6: Dry run and real create: the documented risk is not what the sandbox shows

**What goes wrong:**
PROJECT.md says a dry run must use a different key "or the real create could replay the dry-run response". The sandbox **refutes the mechanism**: a real create that reused a dry-run key **created a real transfer** (201 `awaiting_funds`), because Bridge does not store a dry run under its key (Q10b). The **reverse order is unprobed**: a dry run sent after a create under the same key might replay the real 201 transfer, and a caller who expected `{state:"valid"}` would misread it. Separately, the dry-run response is **not a Transfer**. It is `200 {"state":"valid","notes":[]}` with no id, and `valid` is not a transfer state.

**How to avoid:**
- Keep the rule of separate keys (it is cheap and safe both ways), but correct the rationale in godoc and in PROJECT.md: separate keys protect the unprobed reverse case and Bridge behaviour that may change.
- `Transfers.DryRun` returns its own `DryRunResult{State, Notes}` type, never `*Transfer`.
- `DryRun` sets `dry_run: true` on a **copy** of the request and never mutates the caller's struct. A mutated request would then be sent by the later `Create`.

**Phase to address:** Transfers.
**Evidence:** SANDBOX-VERIFIED (Q10: dry run response shape and key required; Q10b: a create that reuses the dry-run key creates a real transfer).

---

### Pitfall 7: Go's strict decoding meets Bridge's shape drift: one mismatched field fails the whole response

**What goes wrong:**
TypeScript tolerates a field that is "sometimes a string, sometimes an array". `encoding/json` returns an error for the **entire** response. Sandbox-verified shape surprises that would break a naive Go struct:

| Field | Spec or naive type | What the sandbox returns |
|---|---|---|
| Virtual account `source_deposit_instructions.payment_rails` | OpenAPI: string (`"sepa"`) | **array** `["sepa"]` for EUR, `["ach_push","fednow","wire"]` for USD (P60-1) |
| Error `source.key` | string | **object** `{"<field>":"<reason>"}` (56-06 captures), sometimes a string |
| `simulate_kyc_approval` response | Customer | `{"success":true,"kyc_status":"active","message":...}` (Q8) |
| Virtual account `simulate_deposit` response | Virtual account | `{"success":true,"message":...}`, no deposit id (P60-4) |
| Wallet `simulate_deposit` response | Deposit | the **wallet with `balances[]`** (P13) |
| `DELETE /transfers/{id}` (and a repeated DELETE) | Transfer | **200 with an empty body** (Q5d) |
| `account_verification`, `beneficiary_address_valid`, `matched` | object or bool | `null` on several rails (s05) |
| Virtual account create `destination` | echoes `bridge_wallet_id` | echoes `address` instead; **`bridge_wallet_id` is not echoed** (P60-1) |
| Wallet create | `initiation_required` present | absent (P6) |
| Customer | has `kyc_status` / `tos_status` | **neither**; they live on the KYC link (q13/q08) |
| Transfer `state` | OpenAPI enum | also `error`, `pending`, `underfunded`, `missing_return_policy`, and dry-run `valid` (C-10) |

**How to avoid:**
- Union fields get small custom types (`StringOrList`, `RawFieldErrors`), or `json.RawMessage` where the SDK has no reason to interpret them.
- Every optional object or bool in a response is a pointer, so `null` decodes.
- Never use `DisallowUnknownFields`.
- Enums are `type TransferState string` with **no** validation on decode. `IsTerminal()` is true only for the documented terminal set (`payment_processed`, `refunded`, `refund_failed`, plus `canceled` and `returned` after checking the docs) and **false for unknown values and for `error`** (Bridge: "`error` is not terminal").
- An empty 2xx body decodes to the zero value or nil without `io.EOF`.
- Simulate methods and DryRun return their own small result types.

**Warning signs:**
`PaymentRails string`. `Key string` in the error source. `Simulate...` returning `*Customer`. A `switch` in `IsTerminal` with a `default: true`.

**Phase to address:** Foundations (union types, empty-body handling, error body), then each service phase (types from fixtures, not from the spec alone).
**Evidence:** SANDBOX-VERIFIED (each row cites a PROBES id). DOCUMENTED (C-10 states, from Bridge's transfer-states page).

---

### Pitfall 8: Amounts: strings, at most 2 decimals on many routes, canonicalised on echo, and a global switch in shopspring/decimal

**What goes wrong:**
- Bridge money is a **decimal string** (`"10.95"`, `"0.0"`). A `float64` loses precision, and an `int` fails to decode (the yellowcard-sdk bug).
- The docs' example amounts include `"1.234567"`, but the sandbox **refuses more than 2 decimals** on wallet-to-address USDC transfers, in `amount`, `source.amount` and `destination.amount` (`400 {"amount":"is only allowed 2 digits max of precision"}`). MXN `"100.505"` is refused, not rounded.
- Bridge **canonicalises echoes**: `"11"` comes back as `"11.0"` and `"10.00"` as `"10.0"`. Wallet history uses `"25.0"`, not the 6-decimal `"25.000000"` the docs show. String comparison of a sent amount against the echo fails.
- `shopspring/decimal` has a **package-level** `MarshalJSONWithoutQuotes` variable. Any other package in the consumer's binary can set it, and the SDK would then send JSON numbers instead of strings.
- `decimal.Decimal` is a struct, so **`omitempty` never omits it**. An unset amount goes out as `"0"`.
- Minimums are inclusive at the boundary on most routes ("must be at least $1.00 USD"), while the docs say "greater than $1". The sandbox even accepted 0.99 on one route (base) and refused it on another (ethereum).

**How to avoid:**
- Own the type: `type Amount struct{ d decimal.Decimal; set bool }` (or wrap the string), with its own `MarshalJSON` that always emits a quoted string, an `UnmarshalJSON` that accepts both a JSON string and a JSON number, and `IsZero()` meaning **unset** so that `omitzero` (Go ≥ 1.24, available at the go 1.26 floor) omits it while an explicit `"0"` is still sent.
- Never round, truncate or reformat a caller's amount. Decide the canonical output form once (pin it with a golden test, see Pitfall 5).
- Do **not** hard-code precision or minimums in the SDK: they are per-route and differ between the docs and the sandbox. Expose Bridge's 400 field errors cleanly. Godoc says "compare amounts as decimals, not strings".

**Warning signs:**
`float64` anywhere near money. `decimal.Decimal` used directly as a field type. `Amount` with `omitempty`. Tests that compare `resp.Amount == req.Amount` as strings.

**Phase to address:** Foundations (Amount type), Transfers (precision and minimum behaviour in godoc).
**Evidence:** SANDBOX-VERIFIED (P59-7 2-dp refusal; Q6 MXN; Q4/Q4b echo canonicalisation; P60-6 `"25.0"`; Q9/G15 minimums). DOCUMENTED (shopspring `MarshalJSONWithoutQuotes`; Go 1.24 `omitzero`; `omitempty` has no effect on struct types). INFERRED (the hijack risk in a shared binary).

---

### Pitfall 9: Zero values Bridge treats as meaningful, and three-state PUT fields

**What goes wrong:**
With Go's `omitempty`, "unset", "zero" and "null" all collapse into one. In Bridge they mean different things:
- **Explicit zero is a choice.** `developer_fee_percent: "0"` on a virtual account is accepted and echoed as `"0.0"` (P60-3). On a transfer, `developer_fee: "0"` may **override** a fee configured on the customer, while omitting it applies the configured fee (still open with Bridge, B18).
- **`false` is a choice.** `has_control`, `is_signer`, `has_ownership` on associated persons, `features.allow_any_from_address`, and `has_accepted_terms_of_service` under ToS reliance. `bool` with `omitempty` can never send `false`.
- **`null` clears.** `UpdateLiquidationAddress.destination_ach_reference`, `destination_wire_message`, `destination_sepa_reference`: "Send `null` to clear an existing reference". `custom_developer_fee_percent: null` means "use the default fee". Omitting the field leaves it unchanged.
- **An empty list is a value.** `PUT /webhooks/{id}` `event_categories` has `minItems: 0`. A nil slice with `omitempty` cannot send `[]`.

**How to avoid:**
- Request types: optional scalars are pointers (`*bool`, `*string`) or `omitzero` types whose zero means unset. Amount follows Pitfall 8.
- Add one generic `Nullable[T]` (states: unset, null, value) with `omitzero`, used **only** on fields Bridge documents as null-clearable. Do not use it everywhere.
- A golden request test per such field checks all three forms on the wire.

**Warning signs:**
`HasControl bool \`json:"has_control,omitempty"\``. `EventCategories []string \`json:",omitempty"\`` on an update type. A Clear method that sends `""`.

**Phase to address:** Foundations (`Nullable[T]` and the conventions), then Customers/Associated Persons, Liquidation Addresses, Virtual Accounts, Transfers and Webhooks (management).
**Evidence:** SANDBOX-VERIFIED (P60-3; P59-2; P3: persons without `has_control`/`is_signer`/`title` read back as `null`). DOCUMENTED (OpenAPI `UpdateLiquidationAddress`, `LiquidationAddressCustomDeveloperFeePercent`, `PutWebhookPayload`).

---

### Pitfall 10: PUT is a partial merge, so reusing create structs or GET-modify-PUT corrupts data

**What goes wrong:**
- `PUT /customers/{id}`: "It is generally valid to provide any subset of data." This is merge semantics. Reusing the **create** struct (required fields without `omitempty`) for an update sends `""`, `false` and `0` for everything the caller did not set, and overwrites stored KYB data. Blinx also learned that re-sending KYB overwrote compliance's corrections at Bridge (CR-02).
- **GET-modify-PUT is impossible** for some resources: Bridge **never returns the street lines** it stores for a customer address, and account numbers are **write-only** (only `last_4` comes back). A read-back address sent back by PUT is incomplete and either fails validation or wipes the stored lines.
- Not every PUT merges: `UpdateVirtualAccount.fee_config` "performs a full replacement", `event_categories` replaces the list, and associated persons **cannot** be changed through the customer PUT. The OpenAPI also types `PUT /associated_persons/{id}` with the full `AssociatedPerson` schema (required fields), although Blinx sends a subset successfully.

**How to avoid:**
Use separate `XxxUpdateRequest` types for every PUT, in which every field is optional (Pitfall 9 forms). Never alias them to the create or response types. Godoc on each Update says "merge: only the fields you set are sent". Name the replace-semantics fields explicitly in godoc.

**Warning signs:**
`Update(ctx, id, *CustomerCreateRequest)`. `Update(ctx, id, *Customer)`. An example that GETs, mutates and PUTs.

**Phase to address:** Customers, Associated Persons, External Accounts, Virtual Accounts, Liquidation Addresses, Static Memos, Transfers (update), Webhooks (management).
**Evidence:** DOCUMENTED (OpenAPI PUT descriptions). SANDBOX-VERIFIED (PROBES setup facts: street lines never returned; s05: only last 4 of account numbers). INFERRED (data-wipe consequence for Go zero values).

---

### Pitfall 11: Path building: escaping alone does not stop `..`, blank ids or `url.JoinPath` cleaning

**What goes wrong:**
- `url.PathEscape("..")` returns `..`. A server or proxy then resolves `/customers/../transfers` to `/transfers`, so a write lands on another route. Blinx found the TypeScript equivalent: `externalAccounts.create('..')` would POST to `/v0/external_accounts` (WR-03).
- A **blank** id turns `GET /customers/{id}` into `GET /customers`, a list that decodes into the wrong type or silently returns someone else's data. Worse, `DELETE /webhooks/` could hit an unexpected route.
- `url.JoinPath` **cleans** `./` and `../`, and it treats a `/` inside an id as a separator, so it rewrites paths instead of refusing them.
- Query values concatenated by hand (`"?from=" + from`) let `&` and `#` inject parameters (the yellowcard-sdk bug). Blinx's own exchange-rates call builds the query this way.

**How to avoid:**
One `seg(id string) (string, error)` helper refuses blank (after trim), `.`, `..` and (recommended) anything outside the `[A-Za-z0-9_-]` id alphabet, before any network, with a fixed message that does not echo the id. Then it applies `url.PathEscape`. Paths are built only through `seg`, never with `url.JoinPath`. Queries are built only with `url.Values`. Table tests cover `""`, `" "`, `.`, `..`, `a/b`, `a?b`, `a#b`, `%2e%2e` and `a\b`.

**Warning signs:**
`fmt.Sprintf("/customers/%s", id)`. `url.JoinPath`. A `+ "?"` string concatenation.

**Phase to address:** Foundations.
**Evidence:** SANDBOX-VERIFIED for the risk class only (Blinx WR-01/WR-03 code review findings, not a live exploit). DOCUMENTED (Go `url.JoinPath` cleans dot segments). INFERRED for Bridge's server-side normalisation.

---

### Pitfall 12: Secrets and PII leak through `%v`, transport errors and redirects

**What goes wrong:**
- `fmt.Printf("%+v", client)` prints **unexported fields**, including the API key. Wrapping the key in a type with a `String()` method does **not** help when that field is unexported: `fmt` cannot call methods on unexported fields (`CanInterface()` is false), so it prints the raw value.
- `*url.Error` from the transport includes the **full URL**. `GET /customers?email=...` puts a customer's email in every timeout log line.
- Go's `http.Client` **follows redirects by default**. It strips only `Authorization`, `Www-Authenticate` and `Cookie` headers on a cross-domain hop, so a custom **`Api-Key` header is forwarded** to whatever host the `Location` names (and a 307/308 also resends the body). Blinx's transport refuses redirects (`redirect: 'error'`) for this reason.
- Request types carry SSNs, EINs, ID numbers, birth dates, full bank account numbers and base64 ID images. Debug-logging the request struct leaks them.
- Bridge error messages echo ids ("External account not found with id ..."), and validation reasons can echo submitted values.

**How to avoid:**
- `Client` implements `String()`, `GoString()` and `slog.LogValuer`, all redacted. A test asserts that `fmt.Sprintf("%v|%+v|%#v", c)` does not contain the key.
- Wrap transport errors as `method + path template` (no query, no ids where practical) and keep the original reachable through `Unwrap` for callers who opt in.
- Shallow-copy the caller's `*http.Client` and set `CheckRedirect` to return `http.ErrUseLastResponse` or an error. Never mutate the caller's shared client.
- Sensitive request fields use a `Sensitive` string type (redacting `String`/`GoString`/`Format`, pass-through `MarshalJSON`) **and** the outer request types get a redacting `String()`, because of the unexported-field rule above.
- `APIError.Error()` carries status, Bridge `code` and `x-request-id`. Bridge's message is a field, not part of `Error()`. The PROJECT.md security constraint favours this; it is a trade-off against debuggability, so record the decision.

**Warning signs:**
`apiKey string` on an exported struct with no `String()`. `return nil, err` straight from `httpClient.Do`. No `CheckRedirect` anywhere. `log.Printf("%+v", req)` in examples.

**Phase to address:** Foundations (Client, errors, transport, Sensitive type), every service phase (request types with PII).
**Evidence:** DOCUMENTED (Go `fmt` and `net/http` redirect header semantics). SANDBOX-VERIFIED (Bridge echoes ids in error messages, Q10). INFERRED (the specific leak paths).

---

### Pitfall 13: Auto-pagination that breaks on page 2, or never stops

**What goes wrong:**
- On `GET /transfers` and `GET /virtual_accounts/history`, **at most one** of `starting_after`, `ending_before`, `updated_after_ms`, `updated_before_ms`, `created_after_ms`, `created_before_ms` is allowed: `400 "Cannot set more than one ..."`. An `iter.Seq2` that keeps the caller's `updated_after_ms` and adds `starting_after` for page 2 **fails on the second page**.
- **Wallet history is different**: `starting_time` + `ending_time` + `starting_after` work together. `starting_time` is inclusive, `ending_time` is **exclusive**, and an equal or reversed window gives 400.
- `count` is the number of rows **on this page**, not a total. Using it as a total ends the loop early or never.
- Order: lists are newest first, and `starting_after=<last id>` returns older rows. But `GET /webhook_events` is **not** newest first, and `historyAll` page order is **not strictly** by `created_at`.
- `limit` is 1 to 100 (default 10). There is no `client_reference_id` filter on customers or transfers, so "find mine" means scanning, which is unbounded on a large account.

**How to avoid:**
- Iterators exist only for list endpoints whose paging rules have been checked, and each iterator documents its rule. For the "one filter or cursor" endpoints, the iterator either takes **no** filter (cursor paging only) or pages with an advancing `updated_after_ms` **watermark** (start 1 ms early, de-duplicate by id). It never combines the two.
- Stop when a page is empty, when `len(data) < limit`, or when the cursor does not advance (protects against an infinite loop).
- `iter.Seq2` lets callers `break`. Document that, and do not prefetch.
- Each iterator gets a test against a recorded multi-page fixture set, including the 400 case.

**Phase to address:** Extras (iterators), with the per-endpoint rule recorded in each service phase.
**Evidence:** SANDBOX-VERIFIED (P59-6, P60-5, P60-8, P60-9a–e). DOCUMENTED (OpenAPI `LimitParameter` 1–100; cursor parameter descriptions).

---

### Pitfall 14: The key/host guard, and the sandbox-only endpoints that must never reach live

**What goes wrong:**
Sending an `sk-test` key to the live host, or a live key to the sandbox, gives a confusing 401 at best. At worst a test suite runs against production. The `simulate_deposit` endpoints on wallets and virtual accounts and `simulate_kyc_approval` **credit fake money or approve KYC**. They are **not in the public OpenAPI** (simulate_deposit), and a live call is undefined.

**How to avoid:**
- Choose the host only through an option, between two constants. There is no base-URL override (already decided). Tests inject `*http.Client` with a `RoundTripper` that rewrites to `httptest`.
- At `New()`, refuse a key whose `sk-test` prefix disagrees with the chosen host. **Do not assert a live prefix**: it is unverified.
- Every `Simulate*` method refuses a live client synchronously, independently of the constructor guard (defence in depth, as Blinx does).
- Mark undocumented endpoints in godoc ("undocumented by Bridge; sandbox-verified on <date>").
- `Client.Do` keeps the guard.

**Phase to address:** Foundations (guard), resource phases (Simulate methods).
**Evidence:** SANDBOX-VERIFIED (P13, E59-2, P60-4: simulate_deposit works on the sandbox; `sk-test` prefix). DOCUMENTED (C-5: sandbox host `api.sandbox.bridge.xyz`; data, webhooks and keys isolated per environment).

---

### Pitfall 15: Unbounded reads, missing timeouts, and error bodies that overwrite the status

**What goes wrong:**
`io.ReadAll(resp.Body)` with no limit lets a misbehaving proxy exhaust memory. `http.DefaultClient` has **no timeout**. Decoding the error body straight into `APIError` lets a `StatusCode`-like key in the JSON overwrite the HTTP status (yellowcard-sdk). Gateway HTML 502s give empty `Code`/`Message`. A body truncated by `io.LimitReader` gives a confusing JSON syntax error instead of "response too large".

**How to avoid:**
Read `limit+1` bytes and return a typed "response too large" error when the limit is exceeded. Use a default client timeout and always honour `ctx`. Decode errors into a private DTO; `APIError.StatusCode` comes only from the HTTP response (`json:"-"`). Keep a short raw snippet for non-JSON bodies, on a field and never in `Error()`. The `errors.As`-based helpers (`IsNotFound`, `IsConflict`, `IsIdempotencyConflict`, `IsRateLimited`) must work through `%w` wrapping (yellowcard-sdk bug).

**Phase to address:** Foundations.
**Evidence:** INFERRED from yellowcard-sdk (CONCERNS.md: security items and "`IsNotFound` misses wrapped errors"). SANDBOX-VERIFIED error envelopes (see the Integration Gotchas table).

---

## Moderate Pitfalls

### Pitfall 16: Bodiless POSTs sent with a body
Several POSTs take **no body**: `verify`, `deactivate`, `reactivate`, `simulate_kyc_approval` and `POST /customers/tos_links`. `json.Marshal(nil)` produces `null`, and many helpers send `{}`. Blinx sends no body at all and refuses one on the keyless path. A `null` or `{}` body is **unprobed**, so send `http.NoBody`. **Phase:** Foundations (transport), relevant services. **Evidence:** SANDBOX-VERIFIED (bodiless calls succeed, P60-7, G57-02). INFERRED (the effect of `null`).

### Pitfall 17: Timestamp formats are mixed
Resource timestamps are ISO-8601 UTC with milliseconds (`2026-10-27T05:47:48.123Z`). List filters `updated_after_ms` and similar are **epoch-milliseconds integers**. Wallet history `starting_time`/`ending_time` are **ISO-8601 strings**. Webhook `t` is ms. `birth_date`, `incorporation_date` and `relationship_established_at` are **`yyyy-mm-dd` dates**, which `time.Time`'s default RFC 3339 decoding rejects. Fields can be `null` or absent. Use a tolerant `Timestamp` type (RFC 3339 with or without fraction, null to zero), a separate `Date` type, and `int64` ms for filters, with `time.Time` helpers. **Phase:** Foundations. **Evidence:** SANDBOX-VERIFIED (fixture survey; P59-6; P60-9). DOCUMENTED (OpenAPI parameter descriptions).

### Pitfall 18: The error body has three shapes plus provider codes that are not what the status suggests
- Validation errors: `400 {"code":"invalid_parameters","message":...,"source":{"location":"body","key":{"field":"reason"}}}`.
- Idempotency errors: `{"error":...,"message":...}` with **no `code`**.
- The verify refusal: `422 {"message":...}` only.
- `401 {"code":"not_allowed"}` for a bad key.
- **`403 developer_limits_exceeded`**: account transaction limits, not a credentials problem, and not retryable.
- `400 has_not_accepted_tos` and `400 missing_address_data` on transfer and external-account creates.
- `422 unprocessable_entity` from simulate calls ("The virtual account is not active.").

Classify by `code`/`error` before status. Expose `Code`, `Location`, `FieldErrors` (names and reasons), `RequestID` (`x-request-id`) and `RetryAfter`. **Phase:** Foundations. **Evidence:** SANDBOX-VERIFIED (PROBES setup facts, Q5, G57-02, P60-4, P60-7). DOCUMENTED (B5 `developer_limits_exceeded`).

### Pitfall 19: Rate limits are undocumented
Bridge publishes no rate limits. Web searches only find bridgeapi.io, a different company. Blinx kept a 429 seed that is doc-derived only. Do not invent client-side throttling. Parse `Retry-After` (both delta-seconds and HTTP-date forms) onto `APIError` and provide `IsRateLimited`. Do not retry (already decided). **Phase:** Foundations. **Evidence:** LOW (absence of documentation; Blinx `seed-429-rate-limited.json` is doc-derived).

### Pitfall 20: 409 means different things on different routes
Repeat `/verify` while a check runs gives 409 (sandbox). Bridge documents `409 resource_state_conflict` on `POST /transfers` as transient and **retryable with the same key**. A double `DELETE /transfers/{id}` gives **200 both times** (not 409 or 404). Keep `Method` on `APIError` so callers can tell them apart, and say so in godoc per method. **Phase:** Foundations (error), Transfers, External Accounts. **Evidence:** SANDBOX-VERIFIED (Q5d, Pitfall 3). DOCUMENTED (C-6 409).

### Pitfall 21: Treating a webhook payload as authoritative, or as ordered
Bridge does not promise ordered delivery. It retries any non-2xx for up to about two days, with a new `t` each time. Events are `{event_id, event_category, event_type, event_object_id, event_object, event_object_changes, event_created_at, event_sequence, ...}`. The SDK's typed event parser should expose `event_object` as `json.RawMessage` plus typed decoders, and godoc should recommend re-reading the object (`GET /transfers/{id}`) and de-duplicating by `event_id`. **Phase:** Webhooks (incoming). **Evidence:** SANDBOX-VERIFIED (Q1 envelope). DOCUMENTED (retry behaviour, STACK C-2).

### Pitfall 22: Webhook endpoints are created disabled
`POST /webhooks` returns `status: disabled`. Nothing is delivered until `PUT /webhooks/{id} {"status":"active"}`. Changing `event_categories` only applies from that point on, and the maximum is 5 endpoints. An example or integration test that registers and then waits for events hangs. The OpenAPI also claims that the sandbox sends no events, but it does. **Phase:** Webhooks (management), Sandbox integration. **Evidence:** SANDBOX-VERIFIED (Q1, P60-8). DOCUMENTED (C-3, C-11).

### Pitfall 23: Transfer lifecycle surprises
- A wallet-sourced transfer starts in **`in_review`**, not `awaiting_funds`. The wallet balance is debited **at create**.
- `destination_tx_hash` appears only at `payment_processed`.
- `DELETE /transfers/{id}` works only in `awaiting_funds`.
- The deposit `to_address` is **shared** across transfers of a customer and chain, so it is not a join key.
- `GET /transfers?tx_hash=` accepts garbage and returns an empty list.
- `client_reference_id` is neither unique nor filterable.

These belong in godoc on the types and methods so callers do not build on wrong assumptions. **Phase:** Transfers. **Evidence:** SANDBOX-VERIFIED (P59-1, P59-4, P59-8, Q11, Q14). DOCUMENTED (C-7).

### Pitfall 24: Unknown fields silently disappear
Blinx gives every wire type an index signature so that fields Bridge adds survive. Go drops unknown fields, so a consumer porting Blinx code that reads an undocumented field finds it missing. Model every field seen in sandbox fixtures (not only the OpenAPI ones), and point to `Client.Do` (raw `json.RawMessage`) as the escape hatch. Do not add `Extra map[string]any` to every type (complexity, and number precision, see Pitfall 25). **Phase:** each service phase, Extras (`Do`). **Evidence:** SANDBOX-VERIFIED (Blinx types carry fields seen only in fixtures). INFERRED (Go impact).

### Pitfall 25: JSON number precision in generic decoding
Decoding into `any` turns every number into `float64`. Typed fields avoid this, but `Client.Do`, `event_object` and any `map[string]any` do not. Use `Decoder.UseNumber()` wherever the SDK decodes into `any`, and prefer returning `json.RawMessage`. **Phase:** Extras, Webhooks (incoming). **Evidence:** DOCUMENTED (Go `encoding/json`).

---

## Minor Pitfalls

### Pitfall 26: Sandbox data cannot be cleaned up, and the sandbox auto-advances
- Wallets, virtual accounts, external accounts and any transfer past `awaiting_funds` **cannot be deleted**.
- The sandbox moves an unfunded `awaiting_funds` transfer to `payment_processed` about 61 s after creation, with no deposit.
- Customer evaluation is asynchronous: requirements change about 20 minutes after approval.

Integration tests that create objects every run pollute the shared account, cancellation tests race the auto-advance (delete within seconds), and tests that assert state right after a write flake. Use one long-lived probe customer bootstrapped once (ids in `.env.test`), create-then-delete inside seconds for cancel tests, and poll with deadlines. **Phase:** Sandbox integration. **Evidence:** SANDBOX-VERIFIED (Q12, P3, P5, P60 notes).

### Pitfall 27: Sandbox bootstrap gaps that look like SDK bugs
- After `simulate_kyc_approval`, a hosted-KYB customer **still** fails every transfer with `400 has_not_accepted_tos` (ToS needs a human click).
- A customer without a full address fails every external-account create with `400 missing_address_data`.
- An EUR virtual account refuses `simulate_deposit` (422).
- The `has_accepted_terms_of_service` flag is `true` at creation for API-created business customers, so it does not tell you whether ToS was accepted.

Document these in CONTRIBUTING's sandbox setup so that a failing integration test is not "fixed" in the SDK. **Phase:** Sandbox integration, Release (docs). **Evidence:** SANDBOX-VERIFIED (PROBES setup facts, Q8, P1, P4, P60-4).

### Pitfall 28: Fixture redaction by denylist leaks
Blinx's redactor missed `destination_tx_hash`, `deposit_id`, `originator_name`, `originator_address`, `imad` and `bank_beneficiary_address` on first capture. Two capture runs had to be discarded. Fixtures committed to a **public** repo must be redacted by an **allowlist** of kept keys plus a leak scan (no `sk-`, no email, no IBAN/routing patterns). Do not copy Blinx fixtures without re-scanning them. **Phase:** Sandbox integration (fixture capture tooling). **Evidence:** SANDBOX-VERIFIED (P59 runs, P60 runs).

### Pitfall 29: Live behaviour is unproven for several sandbox facts
The minimum on base (G15-3), production idempotency-key expiry (B9), EUR→EURC delivery (B20), the `developer_fee` override (B18) and the production shape of wallet history (B22) are all open with Bridge. Godoc must not present sandbox observations as guarantees. Phrase them as "observed in sandbox on <date>". **Phase:** Release (docs). **Evidence:** SANDBOX-VERIFIED (open vendor questions listed in PROBES "Vendor letter").

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Test handlers encode SDK structs | Fast tests | Tests cannot detect wire mismatches (yellowcard-sdk) | Never |
| Types generated from the OpenAPI spec only | Wide coverage fast | Breaks on `payment_rails`, `source.key`, simulate shapes, missing enum values | Only as a starting draft, corrected against sandbox fixtures before merge |
| `float64` or `decimal.Decimal` directly as the amount field | No custom type | Precision loss, `omitempty` ignored, global marshal switch | Never |
| One struct for create, update and response | Fewer types | PUT wipes fields, `null` not expressible, write-only fields look readable | Never for PUT bodies. Acceptable for create plus response only when the shapes really match |
| Key parameter on every write method | Uniform API | `/verify` breaks (422) | Never |
| `omitempty` everywhere on request types | Short tags | Cannot send `false`, `"0"`, `[]`, `null` | Only on fields where the zero value is truly "not set" in Bridge's semantics |
| Creating sandbox objects on every test run | Isolated tests | Undeletable pollution, slow runs, flaky async state | Only for transfers that are deleted within seconds |
| SDK-generated idempotency keys "for convenience" | Easier API | Replays become unsafe; double-pay | Never (already Out of Scope) |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Bridge `/verify` | Sending an `Idempotency-Key` | Keyless, bodiless POST via the allowlist. 409 means "in progress". SANDBOX-VERIFIED |
| Bridge dry run | Omitting the key, or reusing the create key | A key is required. Use a distinct key and its own result type `{state, notes}`. SANDBOX-VERIFIED |
| Bridge idempotency | Assuming the key expires at 24 h, or retrying with a rebuilt body | The key can be held longer (128 h seen). Retry the identical body. Classify `{error:"Bad Idempotency Key"}`. SANDBOX-VERIFIED |
| Bridge webhooks in Go | Following the Node sample and hashing once | `VerifyPKCS1v15` over SHA256(SHA256(t.raw)). DOCUMENTED and SANDBOX-VERIFIED |
| Bridge webhook endpoint | Expecting deliveries right after create | `PUT {status:"active"}` first. SANDBOX-VERIFIED |
| Bridge lists | Adding `starting_after` to a filtered transfers or VA-history query | One cursor or filter per request; use a watermark. SANDBOX-VERIFIED |
| Bridge wallet history | Treating `ending_time` as inclusive | Exclusive: send end + 1 ms. Equal or reversed window gives 400. SANDBOX-VERIFIED |
| Bridge amounts | Sending 6-decimal token amounts | At most 2 dp on the probed routes. Compare echoes as decimals. SANDBOX-VERIFIED |
| Bridge VA create | Matching the response by `bridge_wallet_id` | Not echoed; `destination.address` is the wallet's address. SANDBOX-VERIFIED |
| Bridge customer | Reading `kyc_status` on the customer, or trusting `has_accepted_terms_of_service` | Use the KYC link status and the endorsement `requirements`. SANDBOX-VERIFIED |
| Go `http.Client` | Leaving default redirect following on | Copy the client and refuse redirects; `Api-Key` would be forwarded. DOCUMENTED (Go) |

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Unbounded scan of `GET /customers` or `/transfers` to find a `client_reference_id` | Slow provisioning, many calls | No server filter exists; caller-side bounds (age bound, max pages, as Blinx WR-09); iterator supports `break` | Accounts with thousands of customers or transfers |
| Reconciliation over `GET /transfers` without a time window | Pages the whole developer history at 100 per page | `updated_after_ms` watermark | Months of history |
| Re-parsing the webhook PEM per request | CPU per delivery | Parse keys once at verifier construction | High webhook bursts |
| Reading full response bodies with no limit | Memory spikes | `limit+1` bounded read | A misbehaving proxy, or huge history pages |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| API key printed by `%+v` on `Client` | Credential leak into logs | Redacting `String`/`GoString`/`LogValue` on `Client`; test all verbs |
| Redirects followed with the `Api-Key` header | Credential sent to a third-party host | Refuse redirects on a copy of the injected client |
| `*url.Error` returned raw | Email or ids in query strings leak into logs | Wrap with method plus path template |
| Simulate endpoints callable on live | Fake credits or approvals attempted in production | Synchronous refusal on a live client, plus the key/host guard |
| Ids not validated | Writes redirected to another route | `seg()` refusal plus escaping |
| Webhook verifier fails open when no key is configured | Forged events accepted | Fail closed. `no keys` is an error, never a pass |
| Webhook body read without a limit | DoS on a public endpoint | `http.MaxBytesReader` |
| PII in request types logged by examples | KYC data leak | `Sensitive` type plus redacting `String()` on request types; examples never log requests |
| Unredacted sandbox fixtures in a public repo | Leak of sandbox ids, names, addresses | Allowlist redaction plus leak scan before commit |

## UX Pitfalls (developer experience)

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| `Error()` echoes Bridge's free text | Leaks PII, unstable strings that callers parse | Stable `Code`, `FieldErrors`, `RequestID`; message as a field |
| No idempotency-conflict helper | Callers parse strings to detect 422 key reuse | `IsIdempotencyConflict(err)` |
| Godoc silent on sandbox-vs-docs differences | Integrators rediscover each trap | "Observed in sandbox (date)" notes on the affected methods |
| `IsTerminal()` true for unknown states | Callers stop polling a transfer that is still moving | Closed terminal set; unknown is false |
| Example GETs then PUTs | Wipes addresses or fails | Examples build fresh update requests |

## "Looks Done But Isn't" Checklist

- [ ] **Transport:** a POST without a key is refused before network. Verify carries **no** key and **no** body. PUT and DELETE never carry a key. Verified by wire-level tests.
- [ ] **Transport:** redirects are refused, and a test server that answers 307 to another host never sees `Api-Key`.
- [ ] **Client:** `fmt.Sprintf("%v %+v %#v", client)` and `slog` output do not contain the key.
- [ ] **Paths:** `""`, `" "`, `.`, `..`, `a/b`, `a?b`, `%2e%2e` are all refused before network for **every** id parameter (table test generated over all methods).
- [ ] **Amount:** marshals as a quoted string even with `decimal.MarshalJSONWithoutQuotes = true` set in the test. Unset is omitted and an explicit zero is sent. Unmarshals from both a string and a number.
- [ ] **PUT types:** every update request can send `false`, `"0"` and `[]`, and `null` where documented. Covered by golden request tests.
- [ ] **Decoding:** each response type decodes its recorded sandbox fixture, including `payment_rails` as an array, `source.key` as an object, `null` verification fields, and an empty DELETE body.
- [ ] **Errors:** `IsNotFound` and the other helpers work through `fmt.Errorf("%w")`. `StatusCode` cannot be overwritten by the body. HTML 502 handled. `x-request-id` captured.
- [ ] **Webhook verify:** an independent golden vector passes. Single-hash, re-serialised body, seconds timestamp, stale timestamp, wrong key, non-strict base64 and newline-in-signature all fail. A second key and a second `v0` pass. An escaped-`\n` PEM loads.
- [ ] **Iterators:** a recorded two-page fixture is walked with no 400, no overlap and no infinite loop when the cursor repeats.
- [ ] **Simulate methods:** refuse a live client with no network call.
- [ ] **Sandbox tests:** skip cleanly with no `.env.test`. Read and write are gated separately. No test leaves an `awaiting_funds` transfer behind for more than a few seconds.

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Round-trip tests shipped (P1) | MEDIUM | Capture sandbox fixtures per endpoint, replace the encoders, expect several decode fixes to surface at once |
| Wrong signature construction shipped (P2) | LOW (code) / HIGH (consumers dropped events) | Fix with a golden vector. Consumers redeliver missed events through `POST /webhooks/{id}/send` or reconcile through lists |
| Amount type wrong (P8) | HIGH | Breaking change before v1 (allowed). Pin the new canonical form with goldens. Warn in CHANGELOG that idempotent replays across the upgrade may 422 |
| PUT wiped customer data (P10) | HIGH (Bridge-side data) | Re-submit the full data from the caller's source of truth. The SDK cannot recover it because Bridge does not return street lines |
| Key leaked via logs (P12) | MEDIUM | Rotate the Bridge key, purge logs, add the redaction tests |
| Iterator 400 on page 2 (P13) | LOW | Switch that endpoint's iterator to watermark paging; add the recorded fixture |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| P1 Round-trip tests | Foundations (conventions), all phases | Review lens plus CI grep: no SDK-struct encoding in test handlers; fixtures are literal files |
| P2 Go double hash | Webhooks (incoming) | Independent golden vector plus single-hash negative test |
| P3 Webhook details | Webhooks (incoming) | ms, strict base64, PEM escaping, multi-key and multi-`v0`, `MaxBytesReader` tests |
| P4 Key rules and keyless verify | Idempotency, External Accounts | Wire tests on header presence per method and path; allowlist anchored-match tests |
| P5 Body drift → permanent 422 | Idempotency, all services | `IsIdempotencyConflict` test on the `{error,message}` shape; request goldens per POST |
| P6 Dry run | Transfers | Distinct result type; caller request not mutated; godoc rationale corrected |
| P7 Shape drift | Foundations, all services | Decode tests on recorded sandbox fixtures |
| P8 Amounts | Foundations | Amount tests incl. global-switch hijack, string/number decode, unset vs zero |
| P9 Meaningful zero and null | Foundations, services with PUT/optional fields | Golden request tests for `false`, `"0"`, `[]`, `null` |
| P10 PUT merge | Each service with PUT | Separate update types; no example GET-modify-PUT |
| P11 Paths | Foundations | Generated table test over every id parameter |
| P12 Secrets and PII | Foundations, services with PII | `%v`/`%+v`/`%#v`/slog tests; redirect test; transport error redaction test |
| P13 Pagination | Extras | Recorded multi-page fixtures; 400 case; repeated-cursor guard |
| P14 Guard and simulate | Foundations, resource phases | No-network refusal tests |
| P15 Reads, timeouts, errors | Foundations | Oversize body, HTML error, wrapped-error helper tests |
| P16–P25 | As listed per pitfall | Unit tests per item |
| P26–P29 | Sandbox integration, Release | CONTRIBUTING sandbox bootstrap; fixture leak scan; godoc wording review |

## Corrections to PROJECT.md surfaced by this research

1. **Dry-run rationale (Context bullet and Transfers requirement).** The sandbox shows that a real create reusing the dry-run key **creates a real transfer**; it does **not** replay the dry run (PROBES Q10b). Keep separate keys, but state the reason as "the reverse order is unprobed and Bridge's behaviour may change".
2. **Idempotency window.** The docs say 24 h. The sandbox still held a key at 128 h (Q5e). Do not promise the 24 h figure in godoc.
3. **Bodiless POST list.** Besides `verify`, `deactivate`, `reactivate`, `simulate_kyc_approval` and `POST /customers/tos_links` are bodiless but **keyed**. The transport needs a "keyed, no body" form as well as the keyless one.

## Sources

- Blinx sandbox probe verdicts: `/Users/massi/Projects/blinx/service/.planning/workstreams/bridge/PROBES.md` (Q1–Q14, P1–P13, P59-1..8, E59-1..4, G15-1..3, P60-1..9; captured 2026-10-27 to 2026-11-20). HIGH.
- Blinx transport and facade: `src/services/transfers/bridge/remote-client/{client,index,errors,idempotency,types}.ts` (G57-02, WR-01, WR-03, BCL-01/02, Pitfall 1 and 3 comments). HIGH.
- Blinx webhook verifier: `src/services/transfers/bridge/webhooks/signature.ts`. HIGH.
- Blinx research: `.planning/workstreams/bridge/research/STACK.md` (C-1..C-14 doc corrections) and `PITFALLS.md` (C1–C12). MEDIUM (doc-derived, partly sandbox-confirmed later).
- Vendored spec: `/Users/massi/Projects/blinx/service/docs/bridge/openapi.json` ("Bridge API" v1): `LimitParameter`, PUT schemas, `UpdateLiquidationAddress` null semantics, `verify` description. MEDIUM.
- yellowcard-sdk post-mortem: `/Users/massi/Projects/ambulando/yellowcard-sdk/.planning/codebase/CONCERNS.md`. HIGH (for the Go bug classes).
- Bridge idempotence docs: https://apidocs.bridge.xyz/api-reference/introduction/idempotence (fetched 2026-12-01). MEDIUM (cross-checked with sandbox).
- Bridge webhook signature docs: https://apidocs.bridge.xyz/platform/additional-information/webhooks/signature (fetched 2026-12-01; includes the Go `rsa.VerifyPKCS1v15` note). MEDIUM (cross-checked with sandbox Q1/Q7).
- Rate limits: no Bridge source found. Searches returned only bridgeapi.io, a different company ([docs.bridgeapi.io rate limits](https://docs.bridgeapi.io/v2019.2.18/docs/rate-limits)), which does not apply. LOW.
- Go standard library semantics (`fmt` unexported fields, `net/http` redirect header copying, `url.JoinPath` cleaning, `encoding/base64` newline handling, `omitempty`/`omitzero`). MEDIUM (from training knowledge of the Go docs, not re-fetched).

---
*Pitfalls research for: Go client SDK for the Bridge stablecoin API*
*Researched: 2026-12-01*
