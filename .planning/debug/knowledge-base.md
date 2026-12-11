# GSD Debug Knowledge Base

Resolved debug sessions. Used by `gsd-debugger` to surface known-pattern hypotheses at the start of new investigations.

---

## verifier-no-keys-status — webhook Handler answered 500 instead of 401 for a Verifier with no keys
- **Date:** 2026-12-11
- **Error patterns:** 500, 401, Internal Server Error, Verifier without keys, zero Verifier, webhook.Verifier{}, errNoKeys, ErrNoKeys, eventStatus, default arm, Handler status mapping
- **Root cause(s):** Plan 02-08 and the factory 027 spec chose 500 for a keyless Verifier (design decision, not a code defect); in code, Verify returned the unexported errNoKeys first for any Verifier with len(keys)==0 and eventStatus had no case for it, so it fell into `default: 500`. Only the zero-value Verifier is keyless for an integrator, because NewVerifier refuses empty and nil-containing key slices.
- **Fix:** Export the sentinel as webhook.ErrNoKeys (same message, returned by NewVerifier and Verify) and add `errors.Is(err, ErrNoKeys)` to the 401 case of eventStatus; the default arm stays 500 for unknown errors and callback errors. Applied by GSD plan 02-09 (gap G-02-17) on main, commits 0c2743b and 8cb78d2.
- **Files changed:** webhook/handler.go, webhook/verifier.go, webhook/signature.go, webhook/handler_test.go, webhook/handler_errors_test.go, webhook/key_test.go, CHANGELOG.md
- **Why not caught:** no gate existed for this class: the 500 was a deliberate, documented decision pinned by its own test and godoc, so every automated gate agreed with it; only the user's UAT review of the decision (test 17) caught it.
- **Recurrence guard:** regression tests at webhook/handler_test.go (TestHandler, row "zero verifier" expects 401), webhook/handler_errors_test.go (handlerErrorsChecks "zero verifier" requires errors.Is(err, ErrNoKeys), and a reject case without a check fails the test) and webhook/key_test.go (TestNewVerifier pins ErrNoKeys); all pass on main.
---
