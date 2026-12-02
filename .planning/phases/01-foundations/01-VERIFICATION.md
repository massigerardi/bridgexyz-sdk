---
phase: 01-foundations
verified: 2026-12-02T15:10:00Z
status: gaps_found
score: 7/8 must-haves verified
covered_files: [".env.test.example",".gitattributes",".github/workflows/ci.yml",".gitignore",".golangci.yml",".planning/phases/01-foundations/01-01-PLAN.md",".planning/phases/01-foundations/01-02-PLAN.md",".planning/phases/01-foundations/01-03-PLAN.md",".planning/phases/01-foundations/01-04-PLAN.md",".planning/phases/01-foundations/01-05-PLAN.md",".planning/phases/01-foundations/01-06-PLAN.md",".planning/phases/01-foundations/01-07-PLAN.md",".planning/phases/01-foundations/01-08-PLAN.md",".planning/phases/01-foundations/01-09-PLAN.md",".planning/phases/01-foundations/01-10-PLAN.md",".planning/phases/01-foundations/01-11-PLAN.md",".planning/phases/01-foundations/01-12-PLAN.md",".planning/phases/01-foundations/01-13-PLAN.md",".planning/phases/01-foundations/01-14-PLAN.md",".planning/phases/01-foundations/01-15-PLAN.md",".planning/phases/01-foundations/01-16-PLAN.md",".planning/phases/01-foundations/01-17-PLAN.md",".planning/phases/01-foundations/01-18-PLAN.md",".planning/phases/01-foundations/01-19-PLAN.md",".planning/phases/01-foundations/01-20-PLAN.md",".planning/phases/01-foundations/01-21-PLAN.md","AGENTS.md","CHANGELOG.md","associatedpersons/associatedpersons.go","bridge.go","bridge_test.go","client_do_test.go","customers/customers.go","do.go","doc.go","docs/CONTRACT-DECISIONS.md","docs/SCHEMA-MAP.md","exchangerates/exchangerates.go","exchangerates/exchangerates_test.go","externalaccounts/externalaccounts.go","fixtures_leak_test.go","go.mod","go.sum","imports_test.go","internal/cmd/scrubfixtures/main.go","internal/cmd/scrubfixtures/scrub.go","internal/cmd/scrubfixtures/scrub_test.go","internal/cmd/specdrift/compare.go","internal/cmd/specdrift/errors_test.go","internal/cmd/specdrift/fetch.go","internal/cmd/specdrift/fetch_test.go","internal/cmd/specdrift/fixtures_test.go","internal/cmd/specdrift/main.go","internal/cmd/specdrift/run_test.go","internal/cmd/specdrift/scope.go","internal/cmd/specdrift/vendored_test.go","internal/dotenv/dotenv.go","internal/dotenv/dotenv_test.go","internal/fakeserver/fakeserver.go","internal/fakeserver/fakeserver_test.go","internal/fakeserver/rules.go","internal/pagination/control_test.go","internal/pagination/pagination.go","internal/pagination/pagination_test.go","internal/request/query.go","internal/request/query_test.go","internal/request/request.go","internal/request/request_test.go","internal/sandboxtest/sandboxtest.go","internal/sandboxtest/sandboxtest_test.go","internal/schemamap/schemamap.go","internal/schemamap/schemamap_test.go","internal/testkit/redact.go","internal/testkit/redact_test.go","internal/testkit/root.go","internal/transport/apierror.go","internal/transport/apierror_fixture_test.go","internal/transport/apierror_test.go","internal/transport/client.go","internal/transport/client_test.go","internal/transport/limits_test.go","internal/transport/policy.go","internal/transport/policy_test.go","internal/transport/raw_test.go","internal/transport/redact.go","internal/transport/redact_test.go","internal/transport/send.go","internal/transport/send_policy_test.go","internal/transport/send_test.go","internal/transport/simulate_test.go","internal/transport/verbs.go","internal/transport/verbs_test.go","internal/transport/version.go","kyclinks/kyclinks.go","liquidationaddresses/liquidationaddresses.go","nobaseurl_test.go","options.go","options_test.go","prefundedaccounts/prefundedaccounts.go","redact.go","redact_test.go","sandbox_gate_test.go","shared/address.go","shared/address_test.go","shared/amount.go","shared/amount_test.go","shared/cursor.go","shared/cursor_test.go","shared/date.go","shared/date_test.go","shared/enums.go","shared/enums_test.go","shared/errors.go","shared/errors_test.go","shared/idempotency.go","shared/idempotency_test.go","shared/nullable.go","shared/nullable_test.go","shared/page.go","shared/page_test.go","shared/predicates.go","shared/predicates_test.go","shared/rails.go","shared/raw.go","shared/raw_test.go","shared/recovery.go","shared/recovery_test.go","shared/redact_test.go","shared/timestamp.go","shared/timestamp_test.go","spec/README.md","spec/bridge-openapi.json","staticmemos/staticmemos.go","testdata/README.md","testdata/errors/400_invalid_parameters_key_object.json","testdata/errors/400_invalid_parameters_key_string.json","testdata/errors/401_not_allowed.json","testdata/errors/403_developer_limits_exceeded.json","testdata/errors/404_not_found.json","testdata/errors/409_resource_state_conflict.json","testdata/errors/422_bad_idempotency_key.json","testdata/errors/429_rate_limited.json","testdata/errors/500_empty.json","testdata/errors/500_unexpected.json","testdata/sandbox/exchangerates/get_usd_mxn.json","testdata/spec/exchangerates/get.json","transfers/transfers.go","virtualaccounts/virtualaccounts.go","wallets/wallets.go","webhooks/webhooks.go","wiring_test.go"]
covered_digest: "v4:sha256:91f6f0ff2c7bc4946b223141f544ffff6fbfdfe3b00b608f498a387d4f53b0d9"
behavior_unverified: 0
overrides_applied: 0
gaps:
  - truth: "After the reported sandbox pass, docs/CONTRACT-DECISIONS.md marks CD-20 `yes (<run date>, FX-01)`, appends sandbox evidence to CD-11, CD-17, CD-18 and CD-19 without flipping them, and changes no other row (plan 01-21 must_have; REQUIREMENTS Definition of Done items 3-4)"
    status: failed
    reason: "The human sandbox gate passed (01-UAT.md test 23), but the post-gate follow-up was never done. docs/CONTRACT-DECISIONS.md has one commit (ce837de, SPEC-02 seed). CD-20's Sandbox-verified cell is still `no`. CD-11, CD-17, CD-18 and CD-19 have no gate-run evidence. No `yes (` value appears anywhere in the file."
    artifacts:
      - path: "docs/CONTRACT-DECISIONS.md"
        issue: "Line 30 (CD-20) Sandbox-verified = `no`; lines 21, 27, 28, 29 (CD-11, CD-17, CD-18, CD-19) carry no 'observed in sandbox (2026-12-02, FX-01)' evidence"
    missing:
      - "Set CD-20 Sandbox-verified to `yes (2026-12-02, FX-01)` with the gate run as Evidence"
      - "Append sandbox evidence (not flipping the cell) to CD-11 (401 `not_allowed` envelope decoded, RequestID present), CD-17 (Content-Type on a bodiless GET accepted), CD-18 (rates arrived as decimal strings and decoded losslessly) and CD-19 (updated_at decoded as RFC 3339)"
      - "Append CD-31 only if the gate run showed a contract difference; otherwise change no other row (append-only rule)"
---

# Phase 1: Foundations Verification Report

**Phase Goal:** Every request the SDK sends is authenticated, sent to the right host, idempotency-checked, validated and decoded correctly, proven by one real GET against the Bridge sandbox, and every service can then be built in its own package without touching shared files.
**Verified:** 2026-12-02T15:10:00Z
**Status:** gaps_found (one documentation gap; all code and behaviour must-haves verified)
**Re-verification:** No, this is the initial verification.

**Evidence base.** The software factory built this phase (jobs 001-020, each merged `--no-ff` and followed by a "Mark <ID> complete" commit, all 20 present on `main`). There are no SUMMARY.md files. Claims were checked against the code on `main` (f309b56), the job specs and decisions, and these runs made in this session:

- `go build ./... && go vet ./...` on go1.27.3: OK
- `go test -race -shuffle=on -count=1 -v ./...` with `HTTPS_PROXY`/`HTTP_PROXY` set to a dead port: all 14 test packages ok. 8 skip lines contain `set BRIDGE_SANDBOX=1`, and both gate tests SKIP.
- `GOTOOLCHAIN=go1.26.11 go vet ./... && go test -count=1 ./...`: all ok
- `go list -m all`: exactly 2 lines (module, `shopspring/decimal v1.6.0`). `go mod tidy -diff`: exit 0.
- `golangci-lint` v2.15.0: `config verify` OK, `run ./...` reported 0 issues
- An adversarial probe: a scratch module outside the repo with a `replace` directive and a counting RoundTripper. 36/36 checks passed (details under Behavioral Spot-Checks).
- `specdrift -current`: identical spec exits 0. A copy with a renamed `/exchange_rates` path exits 1 and reports added and removed operations.
- `shasum -a 256 spec/bridge-openapi.json` matches the pin in `spec/README.md`.

No test ran with `BRIDGE_SANDBOX` set, no call went to Bridge, and `.env.test` was not read. `git check-ignore -v .env.test` shows it is ignored by `.gitignore:6:.env*`.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: with `.env.test` and `BRIDGE_SANDBOX=1`, `ExchangeRates.Get` succeeds against the sandbox and returns rates as `Amount` and `updated_at` as `Timestamp` (the foundations gate). Without the flag, `go test ./...` makes no network call and every sandbox test skips with a clear message. | ✓ VERIFIED | The human ran the gate (01-UAT.md test 23: `TestSandboxExchangeRatesGet` and `TestSandboxUnauthorized` PASS). `exchangerates.Rate` has `shared.Amount` x3 + `shared.Timestamp` + embedded `shared.Raw`. In the offline run with a dead proxy, the gate tests SKIP with `set BRIDGE_SANDBOX=1`. `sandboxtest.APIKey` reads the flag from the environment only, and `dotenv.Load` never sets `BRIDGE_SANDBOX*` (FX-01 fix 5811273, `TestLoad_NeverSetsGateFlags`). |
| 2 | SC2: each local refusal happens before any network call, through service methods and `Client.Do` alike: blank key, `sk-test` key on live, non-`sk-test` key on sandbox, a POST with a blank key, a blank/`.`/`..` id, `simulate_*` on live. Verify never sends a key. Bodiless keyed POSTs send a key and no body. GET/PUT/DELETE never send a key. | ✓ VERIFIED | `transport.New` guard (client.go). `checkPolicy` runs before `http.NewRequestWithContext` (send.go). It checks the path (unescaped `.`/`..`/control characters), the method, the body, simulate (whole path unescaped and lower-cased) and idempotency. The anchored keyless regex is in policy.go. `Do` delegates to `Send` (do.go). `request.PathSegment` refuses blank/`.`/`..`. The probe confirmed every refusal with a request count of 0. It also showed verify sends no key and no body, a keyed bodiless POST sends `Idempotency-Key` with an empty body, and simulate is allowed on sandbox. Tests: `TestPolicy`, `TestSend_Policy`, `TestSimulate*`, `TestDo_*`, `TestVerbs*`, `TestNew_Guard`. |
| 3 | SC3: a Bridge error is a `*shared.APIError` whose `Error()` shows method, path, status, code and request id but never the message or body. The predicates work on wrapped errors. Raw JSON is readable but never printed. The Client and credential/PII types never leak through `%v %+v %#v`, slog or a wrapped `*url.Error`. | ✓ VERIFIED | apierror.go decodes all envelope shapes (code/error/errors[0], source.key as object or string, top-level name). In the probe, `Error()` read exactly `bridge: GET /exchange_rates: HTTP 400 invalid_parameters (request req_abc) fields=amount`. The message and reason sentinels did not appear under 7 verbs, slog JSON or slog text. IsValidation, IsIdempotencyConflict, IsNotFound, IsConflict, IsRateLimited and IsUnauthorized held on wrapped errors. `rate.RawJSON()` exposed an unmodelled field that never printed. The Client printed no key. `withoutQuery` strips queries recursively. Tests: `TestRedact*`, `TestRedactionOutputs`, `TestErrorFixtures`, `TestIsPredicates`, `TestIsOverlaps`. |
| 4 | SC4: `Amount` encodes as a scale-keeping JSON string whatever the decimal globals. `Timestamp` decodes RFC 3339 and Unix ms. Unknown enums decode with `IsKnown()==false`. `pagination.All` iterates, stops on a short or empty page, detects a stalled cursor and refuses forbidden filter combinations. | ✓ VERIFIED | In the probe, `MarshalJSONWithoutQuotes=true` still gave `{"A":"1.50"}`, Timestamp handled both ms and RFC 3339, and `Currency("zzz")` decoded with IsKnown false. pagination.go uses the stop rule `len(Data) < pageLimit`, tracks every used cursor, sends the limit explicitly, and refuses forbidden filters through `pagination.Fail`, which services call (job 017 Assumption 9, CD-25). Named tests passed: `TestAllStalledCursor`, `TestAllForbiddenFilterFails`, `TestAllStopRules`, `TestAllUnsetLimitSendsMax`. |
| 5 | SC5: the vendored spec is pinned by date and SHA-256. SCHEMA-MAP covers every in-scope operation. CONTRACT-DECISIONS is seeded. The drift script exits non-zero on drift. AGENTS.md has the layout, naming, import and fixture rules. The Client is wired with 12 services. The fake server enforces independent header rules. The module builds, vets and tests on 1.26 and 1.27 with decimal as its only dependency. | ✓ VERIFIED | SHA matches the pin. `TestVendoredSpec`/`TestSchemaMap`/`TestParse` pass. CONTRACT-DECISIONS has CD-1..CD-30 covering all ten SPEC-02 seeds (UAT test 2). specdrift exited 0 on the identical file and 1 on drift (run above). AGENTS.md has all 12 sections and names every helper (`fakeserver.New`, `sandboxtest.*`, `request.PathSegment`, `pagination.All/Fail`). bridge.go wires 12 fields (`TestWiring`). `fakeserver/rules.go` has its own keyless regex and header rules (`TestFakeServerReportsRuleViolations`). The 1.26.11 and 1.27.3 runs pass, and there are 2 module lines. |
| 6 | Goal clause: every service can be built in its own package without touching shared files. | ✓ VERIFIED | 11 stub packages, each with a package doc, `Service` and `NewService(*transport.Client)`, already wired in `bridge.New`. Cross-service enums and `Address` are pre-seeded in `shared` (enums.go, rails.go, address.go). `TestImportDirection` enforces `root → services → internal → shared` with exact-path matching. `.gitattributes` sets `CHANGELOG.md merge=union`. One CHANGELOG line exists per requirement (20/20). |
| 7 | Plan 01-02: CI runs tidy, vet and race tests on Go 1.26.x/1.27.x plus golangci-lint v2.15, with `contents: read`, no secrets, no sandbox job and no drift job. The lint config bans `http.DefaultClient`, the decimal globals and the path-join helper. | ✓ VERIFIED (config) | The content of `.github/workflows/ci.yml` and `.golangci.yml` forbidigo matches. A green Actions run has not been observed (see Human Verification). |
| 8 | Plan 01-21: after the gate pass, CONTRACT-DECISIONS marks CD-20 sandbox-verified and appends evidence to CD-11/17/18/19. | ✗ FAILED | Not done. CD-20 is still `no`, no row carries gate evidence, and the file's only commit is ce837de (the seed). See Gaps. |

**Score:** 7/8 truths verified (0 present-but-behaviour-unverified)

### Recorded departures from plan must_haves (all justified)

Each departure is recorded in the job's spec.md Assumptions and accepted in decision.md (APPROVE, or ESCALATE that a human resolved, which the merge commits on `main` show). None weakens the goal:

| Requirement | Plan said | Code does | Where justified |
|---|---|---|---|
| FND-04 | (REQUIREMENTS) single `Source` field | `Location`, `Fields`, `FieldReasons` | job 006 Assumption 1, D-04 / CD-22 |
| FND-13 | `pagination.Limit` clamps 500 to 100; fetch takes a bare cursor string | No exported `Limit`. `All` refuses a limit outside 0..100 through `CursorParams.Validate`, defaults 0 to 100, and fetch takes `CursorParams`. Stall detection tracks every used cursor, not just the previous one. | job 017 Assumptions 1, 2, 5 |
| FND-14 | `//nolint:unused` on stub fields | omitted (would trip nolintlint; lint is clean) | job 015 Assumption 1 |
| FND-16 | D-01 wording: Raw has String/GoString/Format/LogValue | no formatter or JSON methods; bytes behind two pointers | job 016 Assumption "D-01 wording", CD-23; `TestRedactRaw` and the probe confirm nothing prints |
| FX-01 | — | `dotenv.Load` never sets `BRIDGE_SANDBOX*` | job 020 Assumption 3 (closes gate bypass through `.env.test`) |
| FND-05/FND-10 | IdempotencyKey JSON redacts | `MarshalJSON` returns an error | job 019 Assumption 1; UAT test 25 accepted |
| FND-10 | slog JSON never prints PII in any container | caller-defined containers of `Address` are the caller's responsibility; SDK types must implement LogValue (AGENTS.md) | job 019 Assumption 2; UAT test 26 accepted |
| FND-03 | only outer `*url.Error` stripped | stripped recursively (stricter) | commit 941761a (FND-10) |
| FND-12 | sandboxtest uses `bridge.New` | uses `transport.New(key, true, …)` (same guard; avoids an import cycle) | job 014 Assumption 1 |

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `go.mod` / `go.sum` | `go 1.26`, only decimal v1.6.0 | ✓ VERIFIED | no toolchain line; go.sum holds the two pinned hashes |
| `bridge.go`, `options.go`, `do.go`, `redact.go`, `doc.go` | New, options, 12 services, Do, redaction, idempotency godoc | ✓ VERIFIED | wired; Do → Send |
| `internal/transport/{client,send,policy,verbs,apierror,redact,version}.go` | single choke point and guards | ✓ VERIFIED | every verb and `Do` call `Send`, which calls `checkPolicy` first |
| `shared/*.go` | value types, errors, predicates, enums, Address, Raw, Page, CursorParams | ✓ VERIFIED | substantive; tests in every file |
| `internal/request`, `internal/pagination` | PathSegment/Path/query helpers; All/Fail | ✓ VERIFIED | used by exchangerates (SetString) and the tests |
| `internal/fakeserver`, `internal/cmd/scrubfixtures`, `fixtures_leak_test.go`, `testdata/` | offline harness, scrub tool, leak scan, 10 error fixtures + 2 FX fixtures | ✓ VERIFIED | `TestErrorFixtures` decodes all 10; leak scan passes |
| `internal/dotenv`, `internal/sandboxtest`, `.env.test.example`, `sandbox_gate_test.go` | sandbox harness and gate | ✓ VERIFIED | example tracked, `.env.test` ignored |
| `spec/`, `docs/SCHEMA-MAP.md`, `internal/schemamap`, `internal/cmd/specdrift` | pinned spec, map, drift tool | ✓ VERIFIED | |
| `docs/CONTRACT-DECISIONS.md` | CD-1..CD-30, plus post-gate updates | ⚠️ PARTIAL | seed complete; the 01-21 sandbox-verified updates are missing (gap) |
| 11 stub service packages | `Service` + `NewService` | ✓ VERIFIED (stubs by design) | intentionally empty for later phases; FND-14 asks for stubs |
| `AGENTS.md`, `CHANGELOG.md`, `.gitattributes`, `.golangci.yml`, `.github/workflows/ci.yml` | guide, changelog, union merge, lint, CI | ✓ VERIFIED | |

### Key Link Verification

| From | To | Via | Status |
|---|---|---|---|
| `bridge.New` | `transport.New` | the key/host guard runs before any field is built; returns nil on error | ✓ WIRED |
| 12 service fields | the shared `*transport.Client` | `NewService(httpTransport)` (`TestWiring` checks pointer identity) | ✓ WIRED |
| `Client.Do` | `transport.Send` | no Do-only policy except the `#` and query parse | ✓ WIRED |
| `ExchangeRates.Get` | `transport.Get` → `Send` | `request.SetString`, `url.Values` | ✓ WIRED |
| `Send` | `shared.AttachRawJSON` | after a successful decode | ✓ WIRED |
| `Send` | `newAPIError` / `UnreadableResponseError` | status ≥300 / unreadable 2xx or 5xx | ✓ WIRED |
| `Page[T].UnmarshalJSON` | per-item `AttachRawJSON` | element bytes | ✓ WIRED |
| `sandboxtest.APIKey` | `dotenv.Load` | the env-only flag is checked before loading | ✓ WIRED |
| `specdrift` | `schemamap.Parse` | scope source (D-15) | ✓ WIRED |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|---|---|---|---|---|
| `exchangerates.Rate` | rates, updated_at, RawJSON | HTTP body → `json.Unmarshal` → `AttachRawJSON` | yes: the sandbox gate returned positive rates (UAT 23), and the probe decoded `20.100251` losslessly | ✓ FLOWING |
| `shared.APIError` | Code, Fields, RequestID, RetryAfter | response body + headers | yes: the real 401 decoded to `not_allowed` with a RequestID (UAT 23) | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Offline suite, no network | `HTTPS_PROXY=… go test -race -shuffle=on -count=1 -v ./...` | 14 ok, 8 skip lines with `set BRIDGE_SANDBOX=1` | ✓ PASS |
| Go 1.26 floor | `GOTOOLCHAIN=go1.26.11 go vet ./... && go test ./...` | all ok | ✓ PASS |
| Single runtime dep / tidy | `go list -m all`; `go mod tidy -diff` | 2 lines; exit 0 | ✓ PASS |
| Lint | `golangci-lint config verify && run ./...` | 0 issues | ✓ PASS |
| Guards, Do, redaction, Amount, enums, Raw | scratch probe module (36 checks) | 36/36 PASS | ✓ PASS |
| Drift detection | `go run ./internal/cmd/specdrift -current <drifted copy>` | `added operation: GET /exchange_rates_v2`, `removed operation: GET /exchange_rates`, exit 1 | ✓ PASS |
| Pagination invariants | `go test -run 'TestAllStalledCursor\|TestAllForbiddenFilterFails' ./internal/pagination` | PASS | ✓ PASS |
| No retry / policy order | `go test -run 'TestSend_NoRetry\|TestSend_Policy\|TestVerbs$' ./internal/transport` | PASS | ✓ PASS |
| Real sandbox GET | `BRIDGE_SANDBOX=1 go test -count=1 -run TestSandbox -v .` | not run by the verifier (constraint); human-run PASS in 01-UAT.md test 23 | ✓ PASS (human evidence) |

### Probe Execution

No `scripts/*/tests/probe-*.sh` exists and no plan declares one. Step 7c: not applicable.

### Requirements Coverage

| Requirement | Source Plan | Status | Evidence |
|---|---|---|---|
| SPEC-01 | 01-04 | ✓ SATISFIED | spec SHA pin matches; SCHEMA-MAP parsed and resolved by tests |
| SPEC-02 | 01-09 | ✓ SATISFIED | CD-1..CD-30 with the ten seeds and a Sandbox-verified column (the follow-up updates are the separate 01-21 gap) |
| SPEC-03 | 01-09 | ✓ SATISFIED | specdrift exit 0 / 1 shown; exit 2 covered by `TestRunOperationalErrors` |
| FND-01 | 01-01, 01-02 | ✓ SATISFIED | go 1.26, single dep, 1.26/1.27 local runs, lint bans |
| FND-02 | 01-03 | ✓ SATISFIED | AGENTS.md + `TestImportDirection`/`TestImportViolations` |
| FND-03 | 01-11 | ✓ SATISFIED | guard, no base-URL option (`TestNoBaseURLOption`), copied client, 30 s timeout, redirects refused, 10 MiB cap |
| FND-04 | 01-05 | ✓ SATISFIED | APIError (Source → Location/Fields/FieldReasons per CD-22), ValidationError, UnreadableResponseError, predicates |
| FND-05 | 01-06, 01-07 | ✓ SATISFIED | Amount, Timestamp, Date, Nullable, IdempotencyKey |
| FND-06 | 01-10 | ✓ SATISFIED | open enums with IsKnown, redacted Address, `TestEnumSchemaMapCoverage` |
| FND-07 | 01-08, 01-12 | ✓ SATISFIED | PathSegment/Path, url.Values helpers, JoinPath grep empty + forbidigo |
| FND-08 | 01-12 | ✓ SATISFIED | one Send, key policy, anchored keyless allowlist, PostBodiless, no retry, keep-alive godoc |
| FND-09 | 01-12, 01-16 | ✓ SATISFIED | simulate refusal in checkPolicy; `TestDo_Simulate`; probe |
| FND-10 | 01-19 | ✓ SATISFIED | redaction harness + formatter tests per type (container caveat accepted in UAT 26) |
| FND-11 | 01-13, 01-14 | ✓ SATISFIED | fake server with independent rules, scrub tool, leak scan, error fixtures |
| FND-12 | 01-17 | ✓ SATISFIED | dotenv (env wins), gates, helpers, example tracked, `.env.test` ignored |
| FND-13 | 01-18 | ✓ SATISFIED | Page/CursorParams/All/Fail (refuse-not-clamp departure justified) |
| FND-14 | 01-15 | ✓ SATISFIED | 12 fields wired to stubs |
| FND-15 | 01-16 | ✓ SATISFIED | Client.Do through Send |
| FND-16 | 01-16 | ✓ SATISFIED | shared.Raw / RawJSON, never printed |
| FX-01 | 01-01, 01-20, 01-21 | ✓ SATISFIED (code + gate); ✗ 01-21 doc follow-up open | offline tests plus human sandbox gate PASS; CONTRACT-DECISIONS not updated |

All 20 phase IDs are declared in plan frontmatter and mapped to Phase 1 in REQUIREMENTS.md. None is orphaned.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| (all non-test .go) | — | TBD/FIXME/XXX/TODO/HACK | — | none found |
| `docs/CONTRACT-DECISIONS.md` | 30 | CD-20 `no` after a passed gate | ⚠️ Warning (backs the gap) | the sandbox-verified status of the contract log is stale |
| `.planning/phases/01-foundations/01-VALIDATION.md` | frontmatter, FND-08/FND-13 rows | `status: draft`, `nyquist_compliant: false`; the regex alternatives `TestSend_Idempotency`, `TestSend_Bodiless`, `TestLimit` match no test | ℹ️ Info | coverage really comes from `TestPolicy`/`TestVerbs`/`TestAll*`; the doc is stale, not the code |
| `internal/dotenv/dotenv.go` | 14, 38 | gate-flag key match is case-sensitive | ℹ️ Info | only matters on Windows (security-review note in job 020); not a Phase 1 platform |
| `do.go` / `send.go` | — | a typed-nil body on PUT/POST through `Do` is sent as JSON `null` | ℹ️ Info | documented choice (job 018 Assumption); `Post` itself refuses typed-nil |

### Human Verification Required

These are not counted in the score and do not change the status (gaps_found takes precedence). They are listed so they are not lost:

1. **CI green on Go 1.26.x / 1.27.x.** Test: push a branch and watch `ci.yml`. Expected: both matrix rows and the lint job pass, govulncheck included. Why human: needs GitHub Actions. Note: UAT test 24 was blocked because there was no remote, but `git remote -v` now shows `origin git@github.com:massigerardi/bridgexyz-sdk.git`, so the push can be done once you ask for it. Roadmap Phase 7 SC1 also owns CI on every push.
2. **Module path vs repository name.** The module is `github.com/massigerardi/bridge-sdk` (FND-01, PROJECT.md "Pending"), but `origin` points to `github.com/massigerardi/bridgexyz-sdk`. If the code is published there, `go get github.com/massigerardi/bridge-sdk` will not resolve. Decide before the first public push: rename the repo or change the module path (a breaking change is allowed before v1.0.0).

### Gaps Summary

The phase goal is achieved in code. Every request goes through one guarded `transport.Send`. The key/host guard, redirect refusal, 10 MiB cap, path validation, method and body rules, simulate refusal and idempotency policy all run before any I/O, for service methods and `Client.Do` alike. The adversarial probe and the full offline suite confirmed this on Go 1.26.11 and 1.27.3. Decoding is lossless and errors are redacted. A human ran the real sandbox GET and it passed. Later services can be built in their own pre-wired packages without touching shared files.

One plan must-have is open. Plan 01-21's post-gate follow-up was never applied to `docs/CONTRACT-DECISIONS.md`. CD-20 is still `Sandbox-verified: no`, and CD-11, CD-17, CD-18 and CD-19 carry no gate evidence. Closing it is a small append-only doc edit (see `gaps.missing`) and needs no code change. No later phase covers it, so it is not deferred.

---

_Verified: 2026-12-02T15:10:00Z_
_Verifier: Claude (gsd-verifier)_
