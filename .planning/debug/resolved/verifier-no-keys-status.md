---
status: resolved
trigger: "verifier-no-keys-status: A Verifier with no usable keys makes Handler answer 401 (not 500)"
created: 2026-12-03T17:10:00Z
updated: 2026-12-11T14:50:00Z
goal: find_and_fix (continuation); the first run was find_root_cause_only
---

## Current Focus

hypothesis: CONFIRMED and already fixed on main. Verify returned the unexported errNoKeys for a keyless Verifier; eventStatus had no case for it, so it fell to `default: 500`. GSD gap-closure plan 02-09 (G-02-17) exported ErrNoKeys and added it to the 401 arm on 2026-12-04, after this session's diagnosis. The continuation run found nothing left to change.
test: done (validation suite, golangci-lint v2.15.0, overlay scratch test of the zero Verifier)
expecting: n/a
next_action: none (session resolved, archived to .planning/debug/resolved/)
bug_class: Bohrbug (deterministic spec/decision mismatch, not a code defect)
reasoning_checkpoint:
  hypothesis: "Handler answers 500 for a zero Verifier because Verify returns unexported errNoKeys and eventStatus's default branch maps unmatched errors to 500"
  confirming_evidence:
    - "overlay test: zero Verifier signed/unsigned/garbage POST -> 500; error handler receives errNoKeys text"
    - "handler.go:94-95 default branch; no errNoKeys arm; spec.md Assumption + 02-08-PLAN line 81 record 500 as intended"
  falsification_test: "a zero Verifier POST answering anything other than 500, or a different error reaching the error handler -> not observed"
  fix_rationale: "an explicit errNoKeys -> 401 arm changes exactly this case without widening 401 to unknown errors"
  blind_spots: "Bridge's real retry policy for 401 vs 500 is not sandbox-verified (SDK docs assume any non-2xx is redelivered); nil *Verifier panics and is outside the 401 change unless the plan opts in"
  candidate_causes:
    - "code: eventStatus default branch catches errNoKeys (confirmed)"
    - "config/decision: plan 02-08 + factory spec Assumption chose 500 (confirmed, upstream origin)"
    - "data: unusable but present keys (zero/small rsa.PublicKey) -> eliminated, they already answer 401"
  and_gate: "yes, two conditions together: the design decision (500) AND the implementation choosing a catch-all default rather than an explicit arm; changing the decision requires editing code, tests and docs together"

## Symptoms

expected: When `webhook.Verifier.Handler` is served by a Verifier that has no usable keys, the response is 401 Unauthorized (the user's UAT ruling; overrides the WHK-06 factory spec, which chose 500 so Bridge would keep retrying).
actual: The shipped handler answers 500 in that case; the user wants 401.
errors: None reported
reproduction: Test 17 in UAT (.planning/phases/02-inbound-webhooks/02-UAT.md)
started: Introduced by factory job 027-webhook-handler (merge 2fbff10 on main); the 500 mapping is a spec decision in factory/jobs/027-webhook-handler/spec.md.

## Eliminated

## Evidence

- timestamp: 2026-12-03T17:12:00Z
  checked: .planning/debug/knowledge-base.md
  found: does not exist; no prior resolutions
  implication: no known-pattern candidate

- timestamp: 2026-12-03T17:13:00Z
  checked: webhook/signature.go:36-39 Verify
  found: `if len(v.keys) == 0 { return errNoKeys }` is the FIRST check, before parseHeader, freshness and RSA
  implication: a keyless Verifier returns errNoKeys for every POST, including unsigned/forged ones; header is never inspected

- timestamp: 2026-12-03T17:13:30Z
  checked: webhook/verifier.go:37-43, 95-119
  found: errNoKeys is unexported ("bridge: webhook verifier needs at least one public key"), shared with NewVerifier's empty-slice error. NewVerifier rejects len(keys)==0 (errNoKeys) and any nil element (errNilKey). Verifier.keys is unexported, so outside the package a keyless Verifier can only be the zero value (`webhook.Verifier{}`, `new(webhook.Verifier)`, `var v webhook.Verifier`, or an embedded/uninitialised struct field)
  implication: the "no usable keys" case reachable by integrators is the zero Verifier

- timestamp: 2026-12-03T17:14:00Z
  checked: webhook/event.go:79-82 ConstructEvent
  found: returns Verify's error unchanged
  implication: errNoKeys reaches Handler as-is

- timestamp: 2026-12-03T17:14:30Z
  checked: webhook/handler.go:54-57, 85-97 eventStatus
  found: eventStatus maps ErrMalformedHeader/ErrBadSignature -> 401, ErrStaleTimestamp/ErrInvalidEvent -> 400, `default: return http.StatusInternalServerError`. There is no explicit errNoKeys case; errNoKeys hits the default branch. Comment at 85-87 says "500 for anything else, such as a Verifier without keys"
  implication: the 500 is produced by the catch-all default, which is the single code site to change (plus docs/tests)

- timestamp: 2026-12-03T17:15:00Z
  checked: factory/jobs/027-webhook-handler/spec.md (Requirement 2.3, Assumptions line 225-227), build.md, decision.md; .planning/phases/02-inbound-webhooks/02-08-PLAN.md lines 25, 81, 114, 159, 199
  found: 500 for a zero Verifier was a deliberate assumption ("server misconfiguration, so Bridge retrying after the integrator fixes the keys is the useful outcome"), originating in plan 02-08 (must_have line 25, behaviour line 81, test line 114, threat T-02-25 line 199). REQUIREMENTS.md WHK-06 and ROADMAP SC-4 do NOT mention the keyless case; CONTEXT D-09 does not either
  implication: root cause is a design decision introduced at plan 02-08 and carried into the factory spec; the requirement itself is silent, so changing to 401 needs no REQUIREMENTS/ROADMAP edit

- timestamp: 2026-12-03T17:16:00Z
  checked: grep for 500/no-keys pins across webhook/, CHANGELOG.md, .planning/
  found: |
    Code: webhook/handler.go:95 (default branch -> 500).
    Godoc: webhook/handler.go:27 ("500 for a Verifier without keys or when fn returns an error"); webhook/handler.go:85-87 (eventStatus comment); webhook/verifier.go:82-83 (WithErrorHandler: "500: the callback's own error, or a "bridge: webhook" error for a Verifier without keys"); webhook/verifier.go:50-51 and webhook/signature.go:34-35 say a zero/keyless Verifier "rejects every delivery" (status-neutral, still true); webhook/doc.go has no status text.
    Tests: webhook/handler_test.go:114 row {"zero verifier", &webhook.Verifier{}, signed(fixture.body), http.StatusInternalServerError}; this row is also consumed by TestHandler_ErrorHandler "nil error handler" subtest (handler_errors_test.go:119-124) which asserts testCase.want (500). handler_errors_test.go:44 and :88 comments say the zero Verifier "cannot hold an error handler" and skip it.
    CHANGELOG.md:35 lists "401, 400, 405, 413 and 500" (still true: 500 remains for callback errors; no keyless mention).
    Planning: 02-08-PLAN.md lines 25, 81, 114, 159, 199; 02-UAT.md test 17
  implication: full change list for the fix plan

- timestamp: 2026-12-03T17:20:00Z
  checked: scratch test via `go test -overlay` (scratchpad file, no repo edits), go1.27.3
  found: |
    zero Verifier, signed POST -> 500 "Internal Server Error\n"
    zero Verifier, POST with no header -> 500; with header "nonsense" -> 500 (keys check runs before header parse)
    zero Verifier, GET -> 405 (method check precedes verification)
    zero Verifier + `webhook.WithErrorHandler(fn)(&webhook.Verifier{})` applied directly -> 500, fn receives *errors.errorString "bridge: webhook verifier needs at least one public key" (errNoKeys)
    nil *Verifier (NewVerifier error ignored) -> PANIC nil pointer dereference on both POST and GET (Handler(fn) itself does not panic at setup)
    NewVerifier([]*rsa.PublicKey{{}}) (zero rsa.PublicKey) -> accepted by NewVerifier; delivery answers 401 with ErrBadSignature
    NewVerifier with a 512-bit modulus -> accepted; delivery answers 401 with ErrBadSignature
  implication: the ONLY path that yields 500 for "no usable keys" is a keyless (zero) Verifier -> errNoKeys -> eventStatus default. Unusable-but-present keys already answer 401. A nil *Verifier panics instead of answering anything (separate scope question). The test comment "zero Verifier cannot hold an error handler" is false: Option is an exported func type and can be applied to a zero Verifier, exactly as the test helper handlerVerifier already does.

- timestamp: 2026-12-03T17:21:00Z
  checked: `go test -count=1 -run TestHandler ./webhook` baseline
  found: ok (passes), i.e. handler_test.go:114 currently asserts 500 and passes
  implication: that row (and the "nil error handler" subtest that reuses it) will fail once status becomes 401 and must be updated together with the code

- timestamp: 2026-12-03T17:22:00Z
  checked: .planning/research/ARCHITECTURE.md:380, :607; webhook/handler.go:35-37 godoc
  found: the SDK's own model is "Bridge redelivers on any non-2xx answer"; stale -> 400 is justified as "so Bridge retries"
  implication: the factory rationale for 500 ("so Bridge retries once keys are fixed") is equally satisfied by 401 under the SDK's documented model; switching to 401 does not change redelivery (not sandbox-verified)

- timestamp: 2026-12-11T14:40:00Z
  checked: continuation run, find_and_fix. Read webhook/handler.go before editing; git log, git branch --contains
  found: |
    The fix is already on main. webhook/handler.go eventStatus has `errors.Is(err, ErrNoKeys)` in the 401 arm and `default: 500` is kept; ErrNoKeys is exported (webhook/verifier.go:36) and returned by NewVerifier (verifier.go:104) and Verify (signature.go:38).
    Commits: 7602db1 (failing test), 0c2743b (feat: map a keyless Verifier to 401 with exported ErrNoKeys, 2026-12-04 09:33), 1676861 (pin ErrNoKeys in TestNewVerifier), 8cb78d2 (godoc + CHANGELOG), all from GSD plan 02-09, gap G-02-17.
    02-UAT.md: gap G-02-17 status resolved, resolved_by 02-09-PLAN.md, resolved_at 2026-12-04; UAT complete at 2026-12-04T11:14Z.
    This session's diagnosis (2026-12-03) pre-dates the fix by about 16 hours; the debug file was stale.
  implication: nothing to implement. No fix branch was created and no code was changed in this run.

- timestamp: 2026-12-11T14:44:00Z
  checked: stale pins of the 500 for a keyless Verifier. grep -rnE "500|InternalServerError|without keys|zero verifier|keyless|no keys|errNoKeys|ErrNoKeys" webhook/ ; same terms in CHANGELOG.md, README.md, docs/, examples/
  found: |
    Remaining 500s are only the callback-error path (handler.go:27 godoc, :60 code; handler_test.go:211) and the default arm for unknown errors (handler.go:95). handler.go:25 godoc and :85-87 comment say 401 for a Verifier without keys. WithErrorHandler godoc (verifier.go:84-85) lists ErrNoKeys under 401. handler_test.go:118 row "zero verifier" expects 401; handler_errors_test.go:57 checks errors.Is(err, ErrNoKeys); key_test.go:107 pins ErrNoKeys for NewVerifier. CHANGELOG.md:36 has the single WHK-06 line for ErrNoKeys. docs/CONTRACT-DECISIONS.md has no keyless-Verifier row (CD rows are for spec-versus-sandbox disagreements; none applies), and README/examples/doc.go carry no status text.
  implication: no test, godoc or doc line still pins the 500 for this case; no CD row or CHANGELOG line needs adding.

- timestamp: 2026-12-11T14:47:00Z
  checked: validation on main (go1.26.0) - go build ./..., go vet ./..., go test -race -count=1 ./webhook/..., go test ./..., golangci-lint v2.15.0 run ./..., go mod tidy -diff
  found: all pass; golangci-lint "0 issues". The system golangci-lint at /usr/local/bin is a 2023 v1 binary that cannot read the repo's `version: "2"` config, so v2.15.0 was installed with GOBIN in the scratchpad (go.mod untouched). git status clean after all runs.
  implication: the shipped fix passes the full guardrail set.

- timestamp: 2026-12-11T14:48:00Z
  checked: overlay scratch test (go test -overlay, scratchpad file, no repo edits) driving (&webhook.Verifier{}).Handler directly
  found: |
    zero Verifier POST with header "t=1,v0=abc" -> 401
    zero Verifier POST with no header -> 401
    zero Verifier POST with header "nonsense" -> 401
    zero Verifier GET -> 405 (method check still precedes verification)
    zero Verifier with WithErrorHandler applied -> 401 and errors.Is(seen, ErrNoKeys) == true
  implication: the original symptom (500) no longer reproduces; the integrator can tell misconfiguration from forgery through the error handler. 401 is not widened: handler_test.go:211 (callback error) still asserts 500 and passes.

## Resolution

root_cause: "Design decision, not a code defect. Plan 02-08 (must_have line 25, behaviour line 81, test line 114, threat T-02-25) and the factory 027 spec Assumption ('server misconfiguration, so Bridge retrying ... is the useful outcome') chose 500 for a keyless Verifier. In code this is implicit: Verify (webhook/signature.go:37-38) returns the unexported errNoKeys first for any Verifier with len(keys)==0, ConstructEvent passes it through unchanged, and eventStatus (webhook/handler.go:88-96) has no case for it, so it falls into `default: return http.StatusInternalServerError`. The only integrator-reachable keyless Verifier is the zero value (webhook.Verifier{} / new(webhook.Verifier) / var v webhook.Verifier), because NewVerifier refuses empty and nil-containing key slices and keys is unexported."
fix: "Applied outside this session by GSD plan 02-09 (gap G-02-17), commits 7602db1, 0c2743b, 1676861, 8cb78d2 on main: export the sentinel as webhook.ErrNoKeys (same message; returned by NewVerifier and Verify) and add `errors.Is(err, ErrNoKeys)` to the 401 case of eventStatus; the default arm stays 500 for unknown errors and for callback errors. Godoc (Handler, WithErrorHandler, Verify), tests and one CHANGELOG line updated. The continuation run made no change."
verification: "On main, go1.26.0: go build ./..., go vet ./..., go test -race -count=1 ./webhook/..., go test ./..., golangci-lint v2.15.0 (0 issues) and go mod tidy -diff all pass. An overlay scratch test shows a zero Verifier answering 401 to every POST and 405 to GET, with ErrNoKeys reaching the error handler. UAT gap G-02-17 is recorded resolved by 02-09 (02-UAT.md, complete 2026-12-04). guardrail_verdict: accepted (no new diff to mutate or revert; the regression test at handler_test.go:118 and the RED evidence in .planning/phases/02-inbound-webhooks/red-evidence/02-09-red.json were produced by plan 02-09). The human-verify checkpoint was not re-run: the user's own UAT ruling is the source of the change and the orchestrator directed resolved status."
oracle_type: specified (the user's UAT ruling: a Verifier with no usable keys answers 401)
files_changed:
  - webhook/handler.go
  - webhook/verifier.go
  - webhook/signature.go
  - webhook/handler_test.go
  - webhook/handler_errors_test.go
  - webhook/key_test.go
  - CHANGELOG.md
