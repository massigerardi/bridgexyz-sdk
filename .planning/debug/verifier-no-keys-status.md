---
status: diagnosed
trigger: "verifier-no-keys-status: A Verifier with no usable keys makes Handler answer 401 (not 500)"
created: 2026-12-03T17:10:00Z
updated: 2026-12-03T17:25:00Z
goal: find_root_cause_only
---

## Current Focus

hypothesis: CONFIRMED. Verify returns the unexported errNoKeys for a keyless Verifier; handler.go eventStatus has no case for it, so it falls to `default: 500`. The 500 is a plan 02-08 / factory-027 design decision, pinned by tests and godoc.
test: done (overlay scratch test + code trace)
expecting: n/a
next_action: return ROOT CAUSE FOUND to orchestrator (goal: find_root_cause_only)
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

## Resolution

root_cause: "Design decision, not a code defect. Plan 02-08 (must_have line 25, behaviour line 81, test line 114, threat T-02-25) and the factory 027 spec Assumption ('server misconfiguration, so Bridge retrying ... is the useful outcome') chose 500 for a keyless Verifier. In code this is implicit: Verify (webhook/signature.go:37-38) returns the unexported errNoKeys first for any Verifier with len(keys)==0, ConstructEvent passes it through unchanged, and eventStatus (webhook/handler.go:88-96) has no case for it, so it falls into `default: return http.StatusInternalServerError`. The only integrator-reachable keyless Verifier is the zero value (webhook.Verifier{} / new(webhook.Verifier) / var v webhook.Verifier), because NewVerifier refuses empty and nil-containing key slices and keys is unexported."
fix: "(diagnose-only; not applied) Suggested: export the sentinel (e.g. ErrNoKeys, reused by NewVerifier) and add an explicit `errors.Is(err, ErrNoKeys)` arm to the 401 case of eventStatus, so the catch-all default stays 500 for genuinely unknown errors; update godoc and tests listed in Evidence."
verification: ""
files_changed: []
