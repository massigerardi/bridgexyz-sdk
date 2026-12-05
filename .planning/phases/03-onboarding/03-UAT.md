---
status: complete
phase: 03-onboarding
source: [03-01-SUMMARY.md, 03-02-SUMMARY.md … 03-26-SUMMARY.md (retroactive, factory jobs 028-051), 03-VALIDATION.md, REQUIREMENTS.md, ROADMAP.md Phase 3 success criteria]
started: 2026-12-05T10:22:34Z
updated: 2026-12-05T10:59:57Z
---

## Current Test

[testing complete]

## Tests

Automated rows were run on 2026-12-05 at `d51042d`. Offline: `go vet ./...`, `go test -count=1 ./...` (all packages ok), golangci-lint v2.15 (0 issues), `go mod tidy -diff` (clean). Sandbox: `BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -p 1 -run Sandbox ./customers ./associatedpersons ./kyclinks ./internal/sandboxtest`: 21/21 PASS, none skipped.

### 1. FND-17: `shared.KYCStatus` decodes, IsKnown, IsTerminal (approved, rejected, offboarded)
expected: KYC status tests pass (`go test -count=1 -run 'TestKYCStatus' ./shared`)
result: pass
source: automated
coverage_id: FND-17

### 2. FND-18: `request.PathSegment` refuses `/`, literal or percent-decoded, before any network call
expected: Path segment tests pass (`go test -count=1 -run 'TestPathSegment|TestPath' ./internal/request`)
result: pass
source: automated
coverage_id: FND-18

### 3. FND-19: Scrub keeps onboarding enums and replaces names in messages; leak scan catches names
expected: Scrub and leak-scan tests pass (`go test -count=1 -run 'TestScrub|TestFixtureLeakScan|TestLeakScanDetects' ./...`)
result: pass
source: automated
coverage_id: FND-19

### 4. FND-20: Shared identity inputs (IdentifyingInformation, Document, PlaceOfBirth) encode, validate, redact
expected: Identity tests pass (`go test -count=1 -run 'TestIdentity|TestIdentificationTypeSpecValues|TestDocumentPurposeSpecValues|TestRedactIdentityTypes|TestIsCountryCode' ./shared`)
result: pass
source: automated
coverage_id: FND-20

### 5. CUS-08: SimulateKYCApproval returns `{success, customer_id, kyc_status, message}`, refused on a live client; `sandboxtest.ApprovedCustomer` gives an approved customer
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestSimulateKYCApproval' ./customers`; `TestSandboxSimulateKYCApproval`, `TestSandboxApprovedCustomer`)
result: pass
source: automated
coverage_id: CUS-08

### 6. CUS-01: Create individual customer (sealed CreateParams, `type` written by the SDK, required key, Validate before network, redaction)
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestCreateIndividual|TestValidateIndividual|TestRedactCreateIndividualParams|TestRedactCustomer' ./customers`; `TestSandboxCreateIndividual`)
result: pass
source: automated
coverage_id: CUS-01

### 7. CUS-10 / CUS-12: Every property of the spec's individual and business create payloads is sendable
expected: `CreateIndividualParams` covers all 31 properties of `CreateIndividualCustomerPayload` and `CreateBusinessParams` all 48 of `CreateBusinessCustomerPayload` (only extra field: `has_accepted_terms_of_service`, recorded as CD-35). Update params alias the create params, so `UpdateIndividualCustomerPayload` / `UpdateBusinessCustomerPayload` are covered too. Sandbox: `TestSandboxCreateIndividualQuestionnaire`, `TestSandboxCreateBusinessKYB`
result: pass
source: automated
coverage_id: CUS-10, CUS-12
note: "Spec-vs-JSON-tag comparison script run during this UAT, resolving the pending human field-coverage check from the CUS-01/10/11/12 jobs"

### 8. CUS-11: Create business customer through the same `Create`
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestCreateBusiness|TestValidateBusiness|TestBusinessTypeIsKnown|TestRedactCreateBusinessParams' ./customers`; `TestSandboxCreateBusiness`)
result: pass
source: automated
coverage_id: CUS-11

### 9. CUS-02: Get customer with status, endorsements and requirements decoded
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestGet' ./customers`; `TestSandboxGet`). The plan's unclassified edge-probe row is covered by the sandbox decode of a real customer
result: pass
source: automated
coverage_id: CUS-02

### 10. CUS-03: List customers by email, cursor params, `All` iterator
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestList|TestAll|TestRedactListParams' ./customers`; `TestSandboxList`)
result: pass
source: automated
coverage_id: CUS-03

### 11. CUS-04: Update any subset of fields; unset fields never sent; `middle_name` clearable with `null`
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestUpdate|TestRedactUpdateParams' ./customers`; `TestSandboxUpdate`)
result: pass
source: automated
coverage_id: CUS-04

### 12. CUS-05: Delete customer
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestDelete' ./customers`; `TestSandboxDelete`)
result: pass
source: automated
coverage_id: CUS-05

### 13. CUS-06: ToS link (bodiless, keyed) and ToS acceptance link
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestCreateTosLink|TestGetTosAcceptanceLink|TestRedactLink' ./customers`; `TestSandboxTosLinks`)
result: pass
source: automated
coverage_id: CUS-06

### 14. CUS-07: Customer hosted KYC link with `endorsement`, `redirect_uri`, `dedicated`
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestGetKYCLink' ./customers`; `TestSandboxGetKYCLink`)
result: pass
source: automated
coverage_id: CUS-07

### 15. CUS-09: `customers.Status` IsKnown / IsTerminal (active, rejected, offboarded); sets in CD-32
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestStatusIsTerminal|TestCustomerEnumsIsKnown' ./customers`; `TestSandboxStatusTerminal`). The plan's unclassified edge-probe row is covered by the sandbox status check
result: pass
source: automated
coverage_id: CUS-09

### 16. APR-02: Create associated person; `false` flags always sent
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestCreatePerson|TestValidatePerson|TestRedact' ./associatedpersons`; `TestSandboxCreatePerson`)
result: pass
source: automated
coverage_id: APR-02

### 17. APR-01: List associated persons (`{data}` envelope, no cursor)
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestList' ./associatedpersons`; `TestSandboxList`)
result: pass
source: automated
coverage_id: APR-01

### 18. APR-03 / APR-04 / APR-05: Get, partially update, delete — customer-scoped and top-level
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestGet|TestUpdate|TestValidateUpdate|TestDelete' ./associatedpersons`; `TestSandboxGet`, `TestSandboxUpdate`, `TestSandboxDelete`)
result: pass
source: automated
coverage_id: APR-03, APR-04, APR-05

### 19. KYC-01: Create KYC link (required key) with KYC and ToS URLs and statuses
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestCreateLink|TestValidateLink|TestLinkEnumsIsKnown' ./kyclinks`; `TestSandboxCreateLink`)
result: pass
source: automated
coverage_id: KYC-01

### 20. KYC-02: Get KYC link by id
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestGet' ./kyclinks`; `TestSandboxGet`)
result: pass
source: automated
coverage_id: KYC-02

### 21. KYC-03: List KYC links by `customer_id` or `email`, cursor params, `All`
expected: Offline and sandbox tests pass (`go test -count=1 -run 'TestList|TestAll' ./kyclinks`; `TestSandboxList`)
result: pass
source: automated
coverage_id: KYC-03

### 22. CUS-04: empty update sends `{}` and `associated_persons` is left for Bridge to reject
expected: Developer accepts both choices: (a) an update that sets no field sends `{}` rather than being refused client-side; (b) `UpdateBusinessParams` carries `associated_persons` and the SDK leaves its rejection to Bridge
result: pass

### 23. KYC-03: `KYCLinks.All` pages by `customer_id` (CD-44)
expected: Developer accepts the known limit: because Bridge's cursor is a customer id, a customer with several KYC links can have links skipped at a page boundary, or `All` stops with `shared.ErrCursorStalled`. Untested in the sandbox. Filtering by `customer_id` usually returns one customer's links on a single page
result: pass

### 24. CUS-11 sandbox test builds an associated-person URL without escaping
expected: Developer decides whether `customers/sandbox_business_test.go:99` (raw `client.Get("/customers/"+customerID+"/associated_persons/"+personID)`) is acceptable test-only code, or should switch to APR-03's typed `AssociatedPersons.Get` now that it exists
result: issue
reported: "issue"
severity: minor

### 25. Redaction: slog's JSON handler bypasses nested redaction when the caller's struct has no `LogValue`
expected: Developer accepts the documented limit: SDK types redact through `String`/`Format`/`GoString`/`LogValue`, but slog's JSON handler encodes a caller-owned container that has no `LogValue` with `json.Marshal`, which is the SDK type's wire format, so a nested address or identity value is logged in full. Callers must give such containers their own `LogValue` (documented in the `shared.Address` godoc and AGENTS.md Redaction; pinned by `TestRedactAddress`)
result: pass

## Summary

total: 25
passed: 24
issues: 1
pending: 0
skipped: 0
blocked: 0

## Gaps

- gap_id: G-03-24
  truth: "Sandbox tests address associated persons through the typed, segment-checked API rather than hand-built paths"
  status: resolved
  resolved_by: 03-27-PLAN.md
  resolved_at: 2026-12-05
  reason: "User reported: issue (customers/sandbox_business_test.go:99 builds /customers/{id}/associated_persons/{apId} by string concatenation via transport.Client.Get, bypassing request.PathSegment validation and escaping)"
  severity: minor
  test: 24
  root_cause: "assertSandboxPersonFlags was written in job 044 (CUS-11) before APR-03 (job 046) added AssociatedPersons.Get, so it used a raw transport call"
  artifacts:
    - path: "customers/sandbox_business_test.go"
      issue: "raw client.Get with concatenated customerID and personID (line 99)"
  missing:
    - "Replace the raw transport call in assertSandboxPersonFlags with associatedpersons Service.Get(ctx, customerID, personID); keep the *bool non-nil-true checks (CD-40); drop the transport import if it becomes unused"
  debug_session: ""  # not needed: root cause read directly from the code during UAT (one call site, cause in git history: job 044 merged before job 046)
