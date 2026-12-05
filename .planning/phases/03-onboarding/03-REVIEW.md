---
phase: 03-onboarding
reviewed: 2026-12-05T11:07:50Z
depth: standard
files_reviewed: 55
files_reviewed_list:
  - associatedpersons/associatedpersons.go
  - associatedpersons/delete.go
  - associatedpersons/get.go
  - associatedpersons/list.go
  - associatedpersons/params.go
  - associatedpersons/paths.go
  - associatedpersons/person.go
  - associatedpersons/redact.go
  - associatedpersons/update.go
  - associatedpersons/update_params.go
  - customers/business_kyb.go
  - customers/business_person.go
  - customers/customer.go
  - customers/customers.go
  - customers/delete.go
  - customers/enums_business.go
  - customers/enums_business_kyb.go
  - customers/enums_individual.go
  - customers/get.go
  - customers/kyc_link.go
  - customers/links.go
  - customers/list.go
  - customers/observed.go
  - customers/params_business.go
  - customers/params_individual.go
  - customers/paths.go
  - customers/redact.go
  - customers/redact_business.go
  - customers/redact_update.go
  - customers/requirements.go
  - customers/selfie.go
  - customers/simulate.go
  - customers/status.go
  - customers/update.go
  - customers/validate.go
  - customers/validate_business.go
  - customers/validate_business_kyb.go
  - customers/validate_individual.go
  - customers/validate_individual_kyc.go
  - internal/cmd/scrubfixtures/scrub.go
  - internal/request/request.go
  - internal/sandboxtest/approved.go
  - kyclinks/get.go
  - kyclinks/kyclinks.go
  - kyclinks/link.go
  - kyclinks/list.go
  - kyclinks/params.go
  - kyclinks/redact.go
  - kyclinks/status.go
  - shared/document_purpose.go
  - shared/identification_type.go
  - shared/identification_type_more.go
  - shared/identity.go
  - shared/identity_redact.go
  - shared/kycstatus.go
findings:
  critical: 0
  warning: 2
  info: 6
  total: 8
  necessity: 0
status: issues_found
---

# Phase 3: Code Review Report

**Reviewed:** 2026-12-05T11:07:50Z
**Depth:** standard
**Files Reviewed:** 55
**Status:** issues_found

## Narrative Findings (AI reviewer)

## Summary

This pass covered the whole phase: customers, associated persons, KYC links, the shared identity and status types, the `PathSegment` hardening, the scrub tool changes and the sandbox approved-customer helper. The focus was on how the files fit together.

Cross-file checks that passed:

- **Path segments.** Every caller-supplied id goes through `request.PathSegment` before any I/O. That covers all 14 path-bearing methods across the three services.
- **Validation before I/O.** Every params type is validated before the network call, and nil params are refused. That holds for untyped interface nil and for typed-nil receivers (`customers.Create` and `Update`, `associatedpersons.Create` and `put`, `kyclinks.Create`).
- **Redaction.** Every PII-bearing type has value-receiver `Format`, `String` and `LogValue`, and each one has a `TestRedact*` test. That includes the params types, nested request types (`BusinessAssociatedPerson`, `RegulatedActivity`, `LivenessSelfie`, `IdentifyingInformation`, `Document`, `PlaceOfBirth`, `Address`) and the response types.
- **Pagination.** `customers.All` and `kyclinks.All` follow the AGENTS.md cursor contract: Validate, refuse caller cursors, copy the params, overwrite `CursorParams`. `associatedpersons.List` correctly has no `All` (CD-41).
- **Enums.** Every enum's `IsKnown` matches its constant set. A script confirmed this for all 145 `IdentificationType` values. The status, ToS, endorsement, capability and KYC enums match the vendored spec.
- **Spec coverage.** The params and response field sets match the spec. The only differences are the ones already recorded in CD-35 and CD-37.

No blocker was found. The main gap is a spec disagreement on customer update (the `type` discriminator) that the sandbox accepts but no contract decision records. The rest are robustness and consistency items.

The behaviours accepted in 03-UAT.md (CD-44 paging, the `{}` empty update, `associated_persons` on business update, slog JSON on caller containers, the CD-45 empty delete) are not reported again.

## Warnings

### WR-01: Customer update omits the spec's required `type` discriminator, and no CD row records it

**File:** `customers/update.go:10-19, 46-61, 84`
**Issue:** In the spec, `PUT /customers/{customerID}` takes a `oneOf` of `UpdateIndividualCustomerPayload` and `UpdateBusinessCustomerPayload`, with `discriminator.propertyName: "type"` (`spec/bridge-openapi.json`, `paths./customers/{customerID}.put.requestBody`). The SDK never sends `type` on update ("a customer's type cannot change"). `TestSandboxUpdate` shows the sandbox accepts this, so nothing breaks today.

The problem is the record. This is a spec-versus-sandbox disagreement, and DoD item 4 requires a row in `docs/CONTRACT-DECISIONS.md`. CD-32 to CD-45 have no such row, and the update godoc cites no CD id. The only planning reference is 03-RESEARCH.md line 39, which covers `type` on create only.

There is a second consequence. Without the discriminator, neither the SDK nor Bridge can tell when a caller passes `*UpdateIndividualParams` for a business customer, or the reverse. The body goes out unchecked, and what Bridge does with the fields of the other customer type is unknown.
**Fix:** Append a CD row (next free id) recording: the spec says `type` is the discriminator; the sandbox accepts a body without it (TestSandboxUpdate, 2026-12-05); the SDK omits it. Cite the row in the `UpdateParams` godoc. If the row should also address the wrong-kind case, add one sandbox probe: send `UpdateIndividualParams{FirstName: ...}` to a business customer and record the answer. Alternatively, send `"type"` on update the same way `createBody` does, which matches the spec and lets Bridge reject a mismatch:
```go
type individualUpdateBody struct {
	Type string `json:"type"`
	*CreateIndividualParams
}

func (p *UpdateIndividualParams) updateBody() any {
	return individualUpdateBody{Type: string(TypeIndividual), CreateIndividualParams: (*CreateIndividualParams)(p)}
}
```
Changing the wire format this way needs a sandbox re-run of TestSandboxUpdate first.

### WR-02: `Address.State` is sent unchecked to Bridge fields that only read `subdivision`

**File:** `associatedpersons/params.go:182-196`, `customers/validate.go:34-51`
**Issue:** Every address in this phase is an `Address2025WinterRefresh`. That covers `residential_address`, `transliterated_residential_address`, `registered_address`, `physical_address` and the transliterated business addresses. The spec schema for it has no `state` property, and its `subdivision` "must be supplied for US addresses".

`shared.Address` carries both `State` and `Subdivision`. The godoc says "uses Subdivision, not State", but both `validateAddress` functions ignore `State`. A caller who reuses an address built for an external account, with `State: "NY"`, passes Validate. The SDK then sends `"state":"NY"`, which Bridge ignores, and the US address goes out with no subdivision. The caller gets a 4xx from Bridge, or the address is stored without its subdivision, when the SDK could have refused locally. Refusing a property the target schema does not have is a structural check, so it fits D-03.
**Fix:** In both `validateAddress` helpers, refuse a set `State`:
```go
if address.State != "" {
	return &shared.ValidationError{Field: field + ".state", Message: "is not read here; set subdivision"}
}
```
Add a test row for each package.

## Info

### IN-01: `PathSegment`'s double-decode guard covers "/" but not dot segments

**File:** `internal/request/request.go:20-26`
**Issue:** The new `%2f` refusal defends against an edge that decodes percent-escapes twice. `url.PathEscape` already turns `%2f` into `%252f`, so a single decode cannot produce "/". The same threat model also applies to `%2e%2e` and `%2e`.

`PathSegment("customer_id", "%2e%2e")` returns `%252e%252e`. `transport.checkPath` unescapes once, gets `%2e%2e`, which is not `..`, and accepts it. An edge that decodes twice would see `/customers/..`. The impact is limited, because every route uses one API key's own resources. Still, the guard is applied unevenly.
**Fix:** Either extend the refusal to values whose single-decoded form is `.` or `..`:
```go
if decoded, err := url.PathUnescape(value); err == nil && (decoded == "." || decoded == "..") { /* refuse */ }
```
or note in the godoc that only "/" is guarded against double decoding.

### IN-02: `GetKYCLink` params are never validated, unlike `kyclinks.CreateParams`

**File:** `customers/kyc_link.go:16-33, 46-60`
**Issue:** `kyclinks.CreateParams.Validate` refuses a `redirect_uri` without a scheme and a blank endorsement. `KYCLinkGetParams` has no `Validate`, so the same kind of value goes into the query unchecked. A whitespace-only `Endorsement` (`"  "`) passes `SetString`'s empty check and is sent. A relative `RedirectURI` is sent too. The two KYC-link entry points disagree on what is malformed.
**Fix:** Add `func (p KYCLinkGetParams) Validate() error` that applies the same scheme check to `RedirectURI` and the blank check to `Endorsement`. Call it after `PathSegment` in `GetKYCLink`.

### IN-03: Redaction text and docs are inconsistent across packages

**File:** `customers/list.go:16-17`, `customers/redact.go:98-101`, `kyclinks/redact.go:73-77, 118-122`
**Issue:** The `customers.ListParams` godoc says "String, Format and LogValue print customers.ListParams{[REDACTED]}". `LogValue` actually returns `[REDACTED]`. In `kyclinks`, `CreateParams.LogValue` and `ListParams.LogValue` return the type-prefixed text (`kyclinks.ListParams{[REDACTED]}`), while every `customers`, `associatedpersons` and `shared` params type returns bare `[REDACTED]`. Nothing leaks either way, but log output differs by package, and the customers godoc describes behaviour the code does not have.
**Fix:** Pick one convention; bare `[REDACTED]` is the majority. Align `kyclinks` with it, or update the `customers.ListParams` godoc to say slog prints `[REDACTED]`.

### IN-04: Two copies of the AssociatedPerson schema and its validators, with no drift test

**File:** `customers/business_person.go:17-90`, `customers/validate_business.go:106-171`, `associatedpersons/params.go:23-201`
**Issue:** The import rules forbid one service importing another, so `customers.BusinessAssociatedPerson` duplicates `associatedpersons.CreateParams` (28 fields). Its validation duplicates `validateIdentity`, `validateOptional` and `validateAddress`. The godoc promises "the same fields as associatedpersons.CreateParams" and "the checks of associatedpersons.CreateParams.Validate". No test pins either type's JSON tag set to `components.schemas.AssociatedPerson`. `customers/business_kyb_test.go` and `individual_kyc_test.go` check enum values only. A field added to one copy will silently diverge from the other.
**Fix:** Add one offline test per package that reads `spec/bridge-openapi.json` and compares the struct's JSON tags to `AssociatedPerson.properties`, as the UAT check for CUS-10/12 did by hand. Alternatively, move the shared validation rules into `shared` behind a small helper. That would need a separately queued shared requirement under AGENTS.md.

### IN-05: The scrubber's name rule has residuals beyond the documented sentence-start case

**File:** `internal/cmd/scrubfixtures/scrub.go:52-54, 134-166`
**Issue:** `capitalizedWord` is `^\p{Lu}\p{Ll}+$`, so several personal names in a `message` survive the scrub: names with an inner capital (`McDonald`, `DeLuca`), all-caps names (`JOHN SMITH`), lowercase names, and single-letter initials. The godoc names only "a name that starts a sentence" as a residual. The all-caps case is stated as a definition ("All-caps words ... are not capitalized words"), not flagged as a leak risk. `TestFixtureLeakScan` is the backstop, but its name heuristic shares the same blind spots.
**Fix:** List these residuals next to R5 in the godoc, or widen the match to `^\p{Lu}[\p{L}'-]+$` and skip known all-caps tokens such as `USD` and `ACH` through an allowlist.

### IN-06: `associatedpersons` optional strings accept whitespace-only values, while `customers` refuses them

**File:** `associatedpersons/params.go:27-39, 50, 69`, `customers/business_person.go:21-33`
**Issue:** In `customers`, a set-but-blank string is refused with `must not be blank when set` (`validateSetString`). In `associatedpersons.CreateParams` and `customers.BusinessAssociatedPerson`, the optional strings are plain `string` with `omitempty`: `MiddleName`, `Phone`, the transliterated names, `Nationality` and `Title`. A value such as `"  "` is not empty, so it is sent, and nothing validates it. The spec gives these fields `minLength: 1`, so Bridge will probably store the whitespace. The same input is refused by one constructor and sent by the other.
**Fix:** Give the optional strings in both person types the same blank check that `associatedpersons.UpdateParams.validateNames` applies to required names: refuse `strings.TrimSpace(v) == "" && v != ""`.

---

_Reviewed: 2026-12-05T11:07:50Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
