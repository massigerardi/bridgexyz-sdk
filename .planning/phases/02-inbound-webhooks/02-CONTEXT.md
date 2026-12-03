# Phase 2: Inbound Webhooks - Context

**Gathered:** 2026-12-03
**Status:** Ready for planning

<domain>
## Phase Boundary

A client-free `webhook` package (imports only `shared`) and its `webhook/webhooktest` helper package. Together they let a developer verify Bridge's RSA double-hash webhook signatures across several public keys (rotation), reject stale deliveries, decode the event envelope into `*webhook.Event`, decode `event_object` with `DecodeObject[T]`, and mount a verifying `http.Handler`. Requirements WHK-01..07. Webhook endpoint management (`webhooks` service package) is Phase 6, not here.

</domain>

<decisions>
## Implementation Decisions

### Golden fixture (WHK-02, WHK-07)
- **D-01:** The real Bridge delivery (`/Users/massi/Projects/blinx/service/test/fixtures/bridge/q01-webhook-golden.json`) is **not** committed. Its raw body holds Blinx sandbox identifiers (`event_developer_id`, `on_behalf_of` customer id, external account id, wallet addresses, IMAD/OMAD/trace numbers). The signature covers the exact bytes, so the body cannot be scrubbed. Commit only the **minimal proof** in `testdata/webhook/golden.json`: `t`, the inner digest `SHA256("<t>." + rawBody)` (hex or base64), the `v0` signature, and the endpoint's public PEM. Include a provenance note: captured in the Bridge sandbox on 2026-10-27, body withheld because it carries account identifiers. No body and no ids. No GitHub secret either: the full delivery is not stored anywhere in this repo or its CI. — **Reversibility:** one-way. Anything committed to the public repo can't be recalled, so the planner must check that no id from the body reaches the committed file (the leak scan in `fixtures_leak_test.go` must pass without an allowlist entry for it).
- **D-02:** The golden test proves that **Bridge signs `SHA256(inner)`** (the double hash): it verifies the committed `v0` against the PEM over `SHA256(innerDigest)` and shows that a single hash fails. To do that it calls an unexported digest-level verify step inside `package webhook` (internal test), so the public `Verify(header, body)` path and the golden test share the same RSA/digest code. The full `Verify(header, body)` path is proven end-to-end against real bytes by the **openssl vector** (D-03).
- **D-03:** The openssl vector is committed: a throwaway test key `testdata/webhook/test_key.pem` with a header comment saying it is a test key, a synthetic body, `t` and the openssl-produced header. Record the generating command (`printf '%s' "$t.$body" | openssl dgst -sha256 -binary | openssl dgst -sha256 -sign key.pem | base64`) next to it. PKCS#1 v1.5 signatures are deterministic, so `webhooktest` signing the same `t` and body with the same key must produce **byte-identical** output. That is what WHK-07's "reproduces the golden vector" means: we never had Bridge's private key.
- **D-04:** Requirement and roadmap wording must be updated to match D-01..D-03. WHK-02 and Phase 2 success criterion 1 ("accepts the captured real Bridge delivery in `testdata/webhook/golden.json`") become "verifies the committed real-Bridge signature over its committed digest, and accepts the openssl vector through `Verify`". Success criterion 5 / WHK-07 "reproduces the golden vector" becomes "reproduces the openssl vector byte for byte". Also drop the ROADMAP's "It must be scrubbed before commit" line about the golden body.
- **D-05:** Phase 2 needs **no** sandbox API key and no GitHub secret. Every test is offline and runs in plain `go test ./...`.

### Verifier construction and clock (WHK-01, WHK-03)
- **D-06:** Keys go in parsed: `webhook.ParsePublicKey(pem string) (*rsa.PublicKey, error)` (SPKI, PKCS#1 fallback, literal-`\n` unescaping), then `webhook.NewVerifier(keys []*rsa.PublicKey, opts ...Option) (*Verifier, error)`. There is no PEM-string convenience constructor. Zero keys or a nil key gives an error (fail closed).
- **D-07:** No exported clock option. The `now func() time.Time` field stays unexported; package-internal tests set it and/or use `testing/synctest` (`synctest.Wait` only, never 1.27-only `synctest.Sleep`). This meets WHK-03's "injectable clock" and success criterion 2. Integrators sign test deliveries at `time.Now()` with `webhooktest`.
- **D-08:** `WithTolerance(d)` with `d <= 0` makes `NewVerifier` return an error. The freshness check can't be switched off. Default `DefaultTolerance = 10 * time.Minute`, applied in both directions (past and future `t`).

### Handler rejection and observability (WHK-06)
- **D-09:** Status codes stay as WHK-06 states them: 401 for a missing, malformed or bad signature, 400 for stale `t`. The rest as ARCHITECTURE.md Pattern 6: 405 non-POST, 413 over 1 MiB (`http.MaxBytesReader`), 400 for an unparseable verified envelope, 500 when the callback errors, 200 otherwise. STACK.md's "400 on bad signature" note is superseded.
- **D-10:** Add an optional Verifier option `WithErrorHandler(func(r *http.Request, err error))`. The Handler calls it on every non-200 outcome with the sentinel or wrapped error (`ErrMalformedHeader`, `ErrStaleTimestamp`, `ErrBadSignature`, a size error, a decode error, or the callback's error). The default is silent. The error must never contain body bytes, `event_object` content or the signature value. Response bodies are generic status text only, never `err.Error()`.

### Event shape and callback (WHK-04, WHK-05, WHK-06)
- **D-11:** Use `*Event` everywhere: `ConstructEvent(header string, body []byte) (*Event, error)`, `Handler(fn func(context.Context, *Event) error) http.Handler`, `DecodeObject[T any](e *Event) (T, error)`. WHK-06's `func(ctx, Event) error` text gets reworded to `*Event`.
- **D-12:** Field names are short Go names with the `event_` prefix dropped; json tags keep the wire names: `APIVersion`, `ID`, `DeveloperID`, `Sequence`, `Category`, `Type`, `ObjectID`, `ObjectStatus`, `Object`, `ObjectChanges`, `CreatedAt` (`shared.Timestamp`). `Object` and `ObjectChanges` are `json.RawMessage` and are never printed: `Event` implements `String`/`GoString`/`Format`/`LogValue` showing only id, category, type and object id/status (ARCHITECTURE.md Pattern 7).
- **D-13:** `type Category string` with exported constants for the categories Bridge documents (derive the list from the vendored spec and Bridge's webhook docs, e.g. `customer`, `kyc_link`, `transfer`, `virtual_account.activity`, `liquidation_address.drain`, `static_memo.activity`, …). It is an open set: unknown categories decode without error and are never rejected.
- **D-14:** `func (e *Event) Action() string` returns `Type` with the `<Category>.` prefix stripped (e.g. `virtual_account.activity.created` → `created`, `transfer.updated.status_transitioned` → `updated.status_transitioned`). If the prefix does not match, it returns `Type` unchanged. `Type` stays the raw field. No closed enum (CD-7).

### Carried forward (already decided upstream, do not re-open)
- Header parsing: `strings.Cut` on the first `=`, several `v0` values allowed, `t` all digits (ms), `base64.StdEncoding.Strict()`. RSA PKCS#1 v1.5 over `SHA256(SHA256("<t>." + raw))`. Any key × any `v0` passing means accept.
- Sentinels `ErrMalformedHeader`, `ErrStaleTimestamp`, `ErrBadSignature`; `SignatureHeader = "X-Webhook-Signature"`.
- Verify raw bytes before any JSON decode. The handler never deduplicates. Godoc tells integrators to dedup on `event_id` and treat the payload as a hint (re-read the object through the API).
- `DecodeObject[T]` instead of typed accessors. `webhook` imports only `shared`, `webhooktest` only `webhook` + `shared` (already enforced in `imports_test.go`). Godoc maps each category to the SDK type named in `docs/SCHEMA-MAP.md` (types land in Phases 3–6; REL-04 confirms).
- `webhooktest`: `GenerateKey(t testing.TB) (*rsa.PrivateKey, string)` (2048-bit, cached per process), `Signature(key, at time.Time, body) string`, `NewRequest(t, key, body) *http.Request` (ARCHITECTURE.md Pattern 6).
- No 1.27-only APIs (`httptest.NewTestServer`, `synctest.Sleep`, stdlib `uuid`). Don't assert on JSON error strings.

### Claude's Discretion
- Digest encoding in `golden.json` (hex vs base64) and its exact JSON field names.
- Whether `WithErrorHandler` lives on the Verifier (as an `Option`) or as a Handler-only option, as long as the public name and semantics match D-10.
- Exact category constant names and list (D-13), as long as each is backed by the spec or Bridge docs.
- Whether the Handler's 1 MiB limit is exposed as a constant (no option was requested).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Requirements and scope
- `.planning/REQUIREMENTS.md` — WHK-01..07 (wording to amend per D-04, D-11), dependency queue line 217.
- `.planning/ROADMAP.md` §Phase 2 — success criteria (amend 1 and 5 per D-04) and factory queue.
- `.planning/PROJECT.md` — webhook scope line and Blinx reference-implementation notes (double hash).

### Design
- `.planning/research/ARCHITECTURE.md` §Pattern 6 (webhook verification as a pure, client-free package), §Pattern 7 (redaction by type), package table rows for `webhook` and `webhook/webhooktest`.
- `.planning/research/STACK.md` / `.claude/CLAUDE.md` §Key Patterns 3 (webhook signature verification), §7 (Go-version feature table). Note: D-09 supersedes "400 on bad signature".
- `docs/CONTRACT-DECISIONS.md` CD-7 — `event_type` prefix form; open string plus strip helper.
- `docs/SCHEMA-MAP.md` — category → SDK type names for the `DecodeObject` godoc.

### Evidence (outside this repo, read only, never copy the body)
- `/Users/massi/Projects/blinx/service/test/fixtures/bridge/q01-webhook-golden.json` — the real delivery. Extract only `t`, inner digest, `v0`, PEM (D-01).
- `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/webhooks/signature.ts` — Blinx verifier: multiple `v0`, first-`=` split, literal-`\n` PEM fallback, fail-closed key loading.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `shared.Timestamp` (`shared/timestamp.go`): `Event.CreatedAt`; accepts RFC 3339 and ms.
- `internal/testkit.RedactionOutputs` / `ContainsSecret` (`internal/testkit/redact.go`): assert `Event` never prints `Object`/`ObjectChanges` through `%v`, `%+v`, `%#v`, `%s`, slog text/JSON.
- `internal/testkit.Path` (`internal/testkit/root.go`): locate `testdata/webhook/*` from package tests.
- `internal/cmd/scrubfixtures`: not needed for the golden (no body committed), but its leak rules must pass on `testdata/webhook/`.

### Established Patterns
- `imports_test.go` already encodes `webhook → shared` and `webhook/webhooktest → {webhook, shared}`; new code must keep it green.
- `fixtures_leak_test.go` walks `testdata/` for leak patterns. `testdata/webhook/` must pass with no allowlist entry (D-01). The test key PEM is a private key, so check whether the scan flags PEM private keys and allowlist `test_key.pem` explicitly if it does.
- Redaction via `String`/`GoString`/`Format`/`LogValue` on value receivers (root `redact.go`, `shared/redact_test.go`).

### Integration Points
- New directories `webhook/` and `webhook/webhooktest/`; `testdata/webhook/`.
- `webhooks/webhooks.go` (Phase 6 service) package doc already cross-references `webhook`; the new `webhook` package doc must cross-reference `webhooks` in its first sentence.

</code_context>

<specifics>
## Specific Ideas

- The user's rule for this project: sensitive material lives in GitHub secrets, and only the minimal set of information is kept in clear. For Phase 2 that means no body and no ids committed. No secret is needed, because the minimal proof carries no sensitive data.

</specifics>

<deferred>
## Deferred Ideas

- Capturing a fresh, synthetic real-Bridge delivery (throwaway sandbox endpoint, public receiver) so a full-body golden could be committed. That needs Phase 6's webhook endpoint management and a tunnel. Not planned; consider it only if the digest-level proof turns out to be insufficient.

</deferred>

---

*Phase: 02-inbound-webhooks*
*Context gathered: 2026-12-03*
