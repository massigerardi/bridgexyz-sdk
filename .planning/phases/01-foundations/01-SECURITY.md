---
phase: "01"
slug: "foundations"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-02"
---

# Phase 01 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register authored at plan time (21 PLAN `<threat_model>` blocks, 58 threats). Phase 1 was built by the software factory, so the per-job security reviews in `factory/jobs/0NN-*/round-*/review-security.md` stand in for SUMMARY threat flags. Audited against `main` at `879442e` by gsd-security-auditor (ASVS L1, block_on: high).

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Caller code → SDK | Integrator supplies API key, ids, params, idempotency keys, `Client.Do` paths | API key (secret), resource ids, PII in params |
| SDK → Bridge API (network) | Every request leaves through one guarded `transport.Send` to a fixed host (live or sandbox) | `Api-Key` header, request bodies (PII), responses (PII) |
| Caller's `http.Client` / RoundTripper | Supplied via `WithHTTPClient`; treated as trusted (sees `Api-Key`) | All request headers and bodies |
| SDK → caller logs/errors | Formatters, slog, `error` text, wrapped `*url.Error` | Anything printed: must never carry key, PII or bodies |
| Repo / CI | Committed fixtures, vendored spec, CI workflow, gitignored `.env.test` | Sandbox captures (scrubbed), sandbox key (never committed) |
| Maintainer tooling → internet | `specdrift` fetches Bridge's public `latest.json` | Public spec (untrusted input, size-capped) |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-01-01 | Information disclosure | bridge.New / host selection | high | mitigate | Two host constants chosen by `sandbox` bool (transport/client.go:15-17,73-78); only WithSandbox/WithHTTPClient options; TestNoBaseURLOption | closed |
| T-01-02 | Information disclosure | .github/workflows/ci.yml | high | mitigate | push/pull_request only, `contents: read`, no secrets, no pull_request_target, no sandbox job | closed |
| T-01-03 | Tampering | shared.Amount | high | mitigate | `StringFixed(max(0,-exp))` keeps scale (amount.go:34-36); no floats in library code | closed |
| T-01-04 | Elevation of privilege | Package boundaries | medium | mitigate | TestImportDirection (imports_test.go:55-75) | closed |
| T-01-05 | Information disclosure | Agent fixtures and commits | high | mitigate | AGENTS.md fixture rules (scrub tool, provenance, leak scan) and `.env.test` ban | closed |
| T-01-06 | Tampering | spec/bridge-openapi.json | medium | mitigate | SHA-256 pinned in spec/README.md, checked by TestVendoredSpec | closed |
| T-01-07 | Tampering | SCHEMA-MAP grammar | low | mitigate | schemamap.go:128-183 rejects malformed/duplicate rows; TestParse | closed |
| T-01-08 | Information disclosure | APIError formatters | high | mitigate | Error/Format/GoString/LogValue/MarshalJSON omit Message, FieldReasons, RawBody (errors.go:84-144); TestRedactAPIError | closed |
| T-01-09 | Spoofing | newAPIError status | medium | mitigate | Status taken from HTTP only (apierror.go:46-48) | closed |
| T-01-10 | Denial of service | parseRetryAfter | low | mitigate | Clamped 0..24h (apierror.go:131-144); SDK never sleeps/retries | closed |
| T-01-11 | Tampering | shared.Amount globals | high | mitigate | TestAmountGlobalImmunity; forbidigo bans decimal globals (.golangci.yml:40) | closed |
| T-01-12 | Denial of service | Amount decode | low | mitigate | Exponent cap (amount.go:16,60-62) | closed |
| T-01-13 | Tampering | IdempotencyKey header | medium | mitigate | Control characters refused (idempotency.go:35-40), enforced before I/O (policy.go:131) | closed |
| T-01-14 | Information disclosure | IdempotencyKey printing | low | mitigate | `[REDACTED]` in Format/LogValue; MarshalJSON refuses | closed |
| T-01-15 | Tampering | request.PathSegment | high | mitigate | Blank/`.`/`..` refused, rest PathEscaped (request.go:16-21). Residual R1 | closed |
| T-01-16 | Tampering | Query building | medium | mitigate | url.Values only, `Query.Encode()` (send.go:69) | closed |
| T-01-17 | Denial of service | specdrift fetch | low | mitigate | 32 MiB cap, 30 s timeout, non-200 refused (fetch.go) | closed |
| T-01-18 | Tampering | spec and SCHEMA-MAP | medium | mitigate | specdrift is read-only; spec pinned | closed |
| T-01-19 | Repudiation | CONTRACT-DECISIONS.md | low | mitigate | Append-only rules; CD-1..CD-30 ordered | closed |
| T-01-20 | Information disclosure | shared.Address | high | mitigate | Redacted in every formatter (address.go:43-56); TestRedactAddress. Residual R3 | closed |
| T-01-21 | Denial of service | Enum decoding | medium | mitigate | Open string types, no custom (Un)MarshalJSON, IsKnown() | closed |
| T-01-22 | Information disclosure | Redirect handling | high | mitigate | `ErrUseLastResponse` on copied client (client.go:56-70); TestSend_Redirect. Residual R6 | closed |
| T-01-23 | Spoofing | Key/host pairing | high | mitigate | Guard before any I/O (client.go:47-52); TestNew_Guard. Residual R8 | closed |
| T-01-24 | Denial of service | Response body | medium | mitigate | 10 MiB cap (send.go:126-135); 30 s default timeout | closed |
| T-01-25 | Information disclosure | Transport errors | medium | mitigate | `withoutQuery` (send.go:143-152); TestRedactTransportError. Residual R4 | closed |
| T-01-26 | Tampering | Caller's http.Client | low | mitigate | Client copied by value (client.go:56) | closed |
| T-01-27 | Information disclosure | Base-URL override | high | mitigate | AST test rejects any exported base-URL option (nobaseurl_test.go) | closed |
| T-01-28 | Tampering | POST idempotency | critical | mitigate | Key required before encoding/I/O (policy.go:131); single HTTP call site; TestSend_NoRetry, TestDo_NoRetry | closed |
| T-01-29 | Tampering | Keyless allowlist | high | mitigate | One anchored regex (policy.go:17-19) | closed |
| T-01-30 | Tampering | simulate_* on live | high | mitigate | Unescape + lowercase + segment-prefix check, fail closed (policy.go:41,75-86); TestDo_Simulate. Residual R2 | closed |
| T-01-31 | Tampering | Bodiless/keyless POST bodies | medium | mitigate | verbs.go / policy.go body rules; TestVerbs_PostNilBody | closed |
| T-01-32 | Tampering | Path traversal via Do | high | mitigate | checkPath (policy.go:52-68) incl. control chars; TestDo_Refusals 0 requests. Residual R1 | closed |
| T-01-33 | Information disclosure | testdata/ fixtures | critical | mitigate | Allowlist scrubber, fail-closed TestFixtureLeakScan, provenance rows. Residual R5 | closed |
| T-01-34 | Spoofing | Fake server rule checks | medium | mitigate | Independent rule table (rules.go) | closed |
| T-01-35 | Information disclosure | Fake server RoundTripper | medium | mitigate | Requires https + sandbox host + /v0/ (fakeserver.go:184-215) | closed |
| T-01-36 | Elevation of privilege | Service wiring | medium | mitigate | One guarded transport for all 12 services; TestWiring | closed |
| T-01-37 | Tampering | bridge.go hotspot | low | mitigate | All 12 fields pre-wired; AGENTS.md forbids service jobs editing bridge.go | closed |
| T-01-38 | Elevation of privilege | Client.Do | high | mitigate | `#` refused, query parsed, single transport.Send (do.go:31-46) | closed |
| T-01-39 | Information disclosure | shared.Raw bytes | high | mitigate | Two-pointer storage, no formatter/JSON methods, RawJSON clones (raw.go) | closed |
| T-01-40 | Tampering | Do query smuggling | medium | mitigate | Query re-encoded (do.go:32-39, send.go:69) | closed |
| T-01-41 | Information disclosure | .env.test | high | mitigate | Gitignored, never in history; example uses placeholder | closed |
| T-01-42 | Information disclosure | Test output / dotenv errors | medium | mitigate | Errors name path+line only (dotenv.go); constant failure text | closed |
| T-01-43 | Spoofing | Live key in sandbox tests | high | mitigate | sk-test prefix required; sandbox-only transport (sandboxtest.go:55-66) | closed |
| T-01-44 | Information disclosure | Network in `go test ./...` | medium | mitigate | Exact `"1"` gate read before file load; dotenv never sets gate flags | closed |
| T-01-45 | Denial of service | pagination.All loop | medium | mitigate | ctx check, short/empty page stop, ErrCursorStalled on any repeated cursor | closed |
| T-01-46 | Tampering | Cursor + time filter | low | mitigate | CursorParams.Validate + pagination.Fail | closed |
| T-01-47 | Information disclosure | Client, transport.Client, services | high | mitigate | Key behind `*credentials`; redacting formatters; TestRedactClient, TestRedactServices | closed |
| T-01-48 | Information disclosure | APIError, IdempotencyKey, Address, Raw | high | mitigate | shared/redact_test.go; harness teeth test | closed |
| T-01-49 | Information disclosure | Transport errors | medium | mitigate | Email in Do query never reaches error text (redact_test.go:90-132) | closed |
| T-01-50 | Information disclosure | Sandbox exchangerates fixture | medium | mitigate | Rates + timestamp only; provenance row; leak scan | closed |
| T-01-51 | Information disclosure | Gate test output | medium | mitigate | Status-only logging; key only via sandboxtest.APIKey | closed |
| T-01-52 | Repudiation | Rate presented as a quote | low | accept | Godoc states indicative, ~30 s refresh, not a quote (exchangerates.go:44-46). See AR-1 | closed |
| T-01-53 | Information disclosure | Sandbox key handling | high | mitigate | `.env.test` ignored, never committed; placeholders only in tracked files | closed |
| T-01-54 | Spoofing | Gate run against live | high | mitigate | WithSandbox in gate tests; two-way key/host check | closed |
| T-01-55 | Repudiation | Contract log accuracy | low | mitigate | Only CD-20 flipped to `yes (2026-12-02, FX-01)` | closed |
| T-01-56 | Information disclosure | testdata/errors fixtures | critical | mitigate | Placeholders only; provenance rows. Residual R5 | closed |
| T-01-57 | Tampering | .gitattributes union merge | low | mitigate | Single rule for CHANGELOG.md | closed |
| T-01-SC | Tampering | go.mod and tool installs | high | mitigate (01-01, 01-02) / accept (01-03..01-21) | One exact require, go.sum matches, `go mod verify` passes; tools as binaries / `pkg@version`. See AR-2, Residual R7 | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-1 | T-01-52 | Exchange rates are indicative; Bridge offers no binding quote on this endpoint. Mitigated by godoc wording only. | Plan 01-20 threat register (accept disposition) | 2026-12-02 |
| AR-2 | T-01-SC (plans 01-03..01-21) | Later plans add no dependencies; supply-chain control lives in 01-01/01-02 (single runtime dep, binaries-only tooling). | Plan threat registers (accept disposition) | 2026-12-02 |
| AR-3 | T-01-20 (residual R3) | A caller-defined struct holding `shared.Address` without its own `LogValue` prints it under slog's JSON handler, because Address's JSON is Bridge's request body. Every SDK type holding an Address must implement LogValue (AGENTS.md). | User (UAT test 26) | 2026-12-02 |
| AR-4 | T-01-22 (residual R6) | A caller-supplied transport that follows redirects itself, or an environment proxy, still sees `Api-Key`; the caller's transport is documented as trusted. | User (factory job 007 approval) | 2026-12-01 |
| AR-5 | T-01-SC (residual R7) | GitHub Actions pinned to major tags, not SHAs; golangci-lint resolves to latest v2.15.x. Revisit when the secrets-bearing sandbox workflow lands. | User (factory job 001 approval) | 2026-12-01 |
| AR-6 | T-01-23 (residual R8) | Key/host guard only distinguishes `sk-test` from everything else (live key prefix unverified), so any non-sk-test key is accepted on the live host. | User (factory job 007 approval) | 2026-12-01 |

*Accepted risks do not resurface in future audit runs.*

---

## Residual Risks and Follow-Ups (non-blocking, not yet accepted)

None of these reopens a registered threat; all are below the `high` block threshold in effect. Each should be fixed or explicitly accepted before the phase that depends on it.

| Ref | Threat Ref | Finding | Suggested action / when |
|-----|------------|---------|-------------------------|
| R1 | T-01-15, T-01-32 | A segment decoding to `../x` (e.g. `%2E%2E%2F`) passes checkPath; only a traversal if Bridge's edge decodes `%2F` then resolves dot segments. Host fixed, caller's own key. | Refuse segments whose unescaped text contains `/` before service methods accept untrusted ids (Phase 3). |
| R2 | T-01-30 | `%20simulate_x` passes the simulate check; a normal server would not route it to a simulate endpoint. | Trim/normalise before the prefix check. |
| R4 | T-01-25, T-01-49 | `withoutQuery` recursion has no depth cap; an error wrapping the URL via `fmt.Errorf` from the caller's transport still echoes the query. SDK-produced errors are stripped. | Add a depth cap; optionally scrub `?…` from error text. |
| R5 | T-01-33, T-01-50, T-01-56 | Scrub tool keeps `message` words, so personal names survive; leak scan has no name pattern. All committed fixtures are clean today. | Close before the first customer / KYC / associated-person capture is ported (Phase 3). |
| U1 | — (write gate) | dotenv's `BRIDGE_SANDBOX*` skip is case-sensitive; on Windows a lowercase line can open the write gate. | Use `strings.EqualFold`. |
| U2 | — | specdrift follows redirects and prints remote schema names unescaped (terminal control sequences). Maintainer-run, read-only. | Escape printed names; refuse cross-host redirects. |
| U3 | T-01-39 | `RawJSON()` returns unredacted bytes (PII) by design. | Per-service godoc must warn callers not to log it. |
| U4 | — | Resource ids appear in error text (UAT 27 decision). | None (recorded decision). |
| U5 | — | spec/bridge-openapi.json contains Bridge's documentation placeholder `sk-live-…`; may trip GitHub push protection. | None needed unless push protection blocks. |
| U6 | T-01-44 | `TestClient_WithFlagReturnsClient` sets `BRIDGE_SANDBOX=1` in-process, so `go test ./...` loads `.env.test` into that test process (nothing printed, no request). 01-VERIFICATION.md's "`.env.test` not read" claim is inaccurate for that process. | Use a temp dir / no-load path in that test. |

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-02 | 58 | 58 | 0 | gsd-security-auditor (ASVS L1, block_on high), against main@879442e |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-02
