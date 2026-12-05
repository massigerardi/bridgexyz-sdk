---
phase: "03"
slug: "onboarding"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-05"
---

# Phase 03 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.
> Register authored at plan time (27 PLAN `<threat_model>` blocks, 47 threats plus the shared supply-chain entry T-03-SC), extended by one unregistered exposure the audit found (T-03-48). Phase 3 was built by the software factory (jobs 028-051) plus gap-closure plan 03-27 (job 052). Audited against `main` at `43a9512` (ASVS L1, block_on: high) by gsd-security-auditor: `go test -count=1 ./...` green, about 70 named mitigation tests run with `-v` (all PASS, none skipped), `go mod tidy -diff` clean, `go.mod`/`go.sum` unchanged since `7fb7d2f`.
> T-03-48 (registered at audit) and T-03-28 were fixed by factory job 053 (developer decision 2026-12-05) and re-verified the same day.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Planning text → factory jobs | Requirement, roadmap and `--after` wording becomes autonomous job instructions | Instructions about order and what may be committed |
| Blinx sandbox captures → committed testdata | Real-looking customer data must be scrubbed before commit | Names, emails, URLs, identifiers |
| Caller ids → URL path segments | Customer, associated-person and KYC-link ids from integrators' users or webhooks, on scoped and top-level GET/PUT/DELETE routes | Untrusted path text |
| Caller filters → query string | `email`, `customer_id`, `redirect_uri` travel in the URL | PII in query strings |
| Integrator → SDK params | Identity documents and numbers, selfies, places of birth, owner/signer PII, business and KYB answers; validated before any request | High-sensitivity PII |
| Integrator → update body | A full-schema body would overwrite stored KYC/KYB data | Partial updates only |
| Bridge responses → SDK types | Customer, KYCLink and Link carry PII and bearer-like ToS/KYC URLs; status values and list items change without notice | PII, bearer-like URLs |
| SDK values → integrator logs and errors | Params, customers, persons, links, ValidationErrors and list pages get printed or logged | Must show ids and statuses only |
| SDK → live Bridge host | A simulate call must never reach production | Sandbox-only operations |
| Sandbox tests and helpers → Bridge sandbox | Create real state with the developer's key; Bridge-issued ids become path segments | Developer API key, sandbox state |
| Test output → CI and local logs | `go test -v` must show ids and statuses only | Test logs |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-03-01 | Tampering | REQUIREMENTS/ROADMAP Phase 3 queue | medium | mitigate | `--after` waits at ROADMAP.md:157; git ancestry confirms FND-17/18/19 merges precede CUS-08 and FND-20 precedes APR-02 | closed |
| T-03-02 | Tampering | `shared.KYCStatus.IsTerminal` | low | mitigate | `default: return false` (shared/kycstatus.go:63-70); TestKYCStatusIsTerminal | closed |
| T-03-03 | Tampering | `request.PathSegment` | high | mitigate | Refuses literal `/` and `%2f` any case (internal/request/request.go:23-25); TestPathSegment, TestPathSegmentRefusalSendsNothing | closed |
| T-03-04 | Information disclosure | Scrub tool and leak scan | critical | mitigate | Identifier guard and message-name replacement (scrub.go:30-39,121-122,138-166); leak patterns (fixtures_leak_test.go:56-57); TestScrubOnboardingEnums, TestScrubMessageNames, TestLeakScanDetects, TestFixtureLeakScan | closed |
| T-03-05 | Information disclosure | `leakAllowances` | medium | mitigate | 8 spec-only entries, each with a reason, scoped by (file, pattern); blank reason fails TestFixtureLeakScan | closed |
| T-03-06 | Information disclosure | IdentifyingInformation, Document, PlaceOfBirth | high | mitigate | Value-receiver Format/String/LogValue (shared/identity_redact.go:18-64); TestRedactIdentityTypes | closed |
| T-03-07 | Tampering | Identity validation | low | mitigate | ValidationError prints field and fixed message only (shared/errors.go:157-159); TestIdentityValidate | closed |
| T-03-08 | Elevation of privilege | SimulateKYCApproval on a live client | high | mitigate | Refused before I/O, fail-closed segment check (internal/transport/policy.go:41-43,75-86); TestSimulateKYCApprovalLiveClient (0 HTTP calls) | closed |
| T-03-09 | Tampering | ApprovedCustomer writes | medium | mitigate | Client(t) then RequireWrite(t) before approvedOnce.Do (internal/sandboxtest/approved.go:59-61); TestRequireWrite_SkipsWithoutWriteFlag | closed |
| T-03-10 | Information disclosure | Simulate result, helper logs | low | mitigate | customers/simulate.go:60-91; TestRedactSimulateKYCApprovalResult; approved.go:69 logs id only | closed |
| T-03-11 | Information disclosure | Customer, CreateIndividualParams | high | mitigate | customers/redact.go:21-84; TestRedactCustomer, TestRedactCreateIndividualParams (list pages: see T-03-48) | closed |
| T-03-12 | Tampering | Customer type on the wire | medium | mitigate | Sealed CreateParams via unexported createBody (customers.go:26-33); SDK writes `type`; TestCreateIndividualSendsOnlySetFields, TestCreateBusiness | closed |
| T-03-13 | Repudiation | Duplicate customers on retry | medium | mitigate | One POST with caller's key, no retry loop (customers.go:42-55); TestCreateIndividual | closed |
| T-03-14 | Information disclosure | AssociatedPerson, CreateParams | high | mitigate | associatedpersons/redact.go:19-78; TestRedactPerson, TestRedactCreateParams | closed |
| T-03-15 | Tampering | Attestation flags | medium | mitigate | Plain `bool` without omitempty (associatedpersons/params.go:58-64); TestCreatePersonSendsFalseFlags | closed |
| T-03-16 | Information disclosure | KYCLink URLs, name, email | high | mitigate | kyclinks/redact.go:19-56; TestRedactLink (list pages: see T-03-48) | closed |
| T-03-17 | Information disclosure | kyclinks CreateParams, RejectionReason | medium | mitigate | kyclinks/redact.go:58-99; TestRedactCreateParams, TestRedactRejectionReason | closed |
| T-03-18 | Information disclosure | Customer observed fields | high | mitigate | customers/observed.go:86-133; TestRedactCustomerObservedFields | closed |
| T-03-19 | Denial of service | Requirement leaves | medium | mitigate | `json.RawMessage` leaves (customers/requirements.go:12-21, customer.go:110); TestGet | closed |
| T-03-20 | Information disclosure | Customers email filter in the query | medium | mitigate | Transport errors stripped of query (internal/transport/send.go:86,143-152); TestSend_TransportError; no logging in the SDK | closed |
| T-03-21 | Denial of service | `customers.All` | low | mitigate | Short-page and stalled-cursor stop (internal/pagination/pagination.go:51-58); TestAll | closed |
| T-03-22 | Tampering | `Customers.Delete` path | medium | mitigate | customers/delete.go:21-26; TestDeleteRefusals with assertNoRequests | closed |
| T-03-23 | Information disclosure | `customers.Link` URL | high | mitigate | customers/links.go:71-91; TestRedactLink; sandbox tests log urlPresence only | closed |
| T-03-24 | Tampering | `Status.IsTerminal` | low | mitigate | `default` false (customers/status.go:60-67); TestStatusIsTerminal | closed |
| T-03-25 | Information disclosure | LivenessSelfie and questionnaire fields | high | mitigate | customers/selfie.go:24-38; TestRedactIndividualQuestionnaireFields, TestRedactLivenessSelfie | closed |
| T-03-26 | Information disclosure | CreateBusinessParams, BusinessAssociatedPerson | high | mitigate | customers/redact_business.go:17-50; TestRedactCreateBusinessParams | closed |
| T-03-27 | Tampering | Owners' attestation flags | medium | mitigate | Plain `bool` (customers/business_person.go:52-58); TestCreateBusiness exact body | closed |
| T-03-28 | Information disclosure | Listed AssociatedPerson items | medium | mitigate | Items redact and sandbox_list_test.go:30 logs ids/count only; the page `List` returns now has a value-receiver `LogValue` (shared/page.go:37-51, job 053, merge 9dd05e8), so slog JSON logs each item through its own LogValue. TestRedactPerson checks a value and pointer page with no slog-json exemption | closed |
| T-03-29 | Tampering | Get/GetByID paths | medium | mitigate | PathSegment on each id (associatedpersons/get.go:20-29,46-51); TestGetRefusals | closed |
| T-03-30 | Tampering | associatedpersons UpdateParams body | medium | mitigate | All tags omitempty/omitzero; TestUpdate exact body, TestUpdateEmpty `{}` | closed |
| T-03-31 | Information disclosure | associatedpersons UpdateParams formatting | high | mitigate | associatedpersons/update_params.go:202-215; TestRedactUpdateParams | closed |
| T-03-32 | Tampering | Delete/DeleteByID paths | medium | mitigate | associatedpersons/delete.go:27-36,59-64; TestDeleteRefusals | closed |
| T-03-33 | Information disclosure | KYCLink read by Get | medium | mitigate | Returns redacted `*KYCLink`; sandbox logs ids/statuses only | closed |
| T-03-34 | Information disclosure | kyclinks email filter | medium | mitigate | Same query-stripping transport path; TestSend_TransportError | closed |
| T-03-35 | Denial of service | `kyclinks.All` cursor | low | mitigate | Pages by CustomerID per CD-44 (kyclinks/list.go:77); stall detection; TestAll | closed |
| T-03-36 | Information disclosure | GetKYCLink URL | high | mitigate | Returns redacted `customers.Link`; sandbox logs urlPresence only | closed |
| T-03-37 | Tampering | `redirect_uri` encoding | medium | mitigate | `url.Values` query (customers/kyc_link.go:50-53); TestGetKYCLink exact RawQuery | closed |
| T-03-38 | Tampering | Customer Update body | high | mitigate | `updateBody` sends set fields only (customers/update.go:46-61); TestUpdateIndividual, TestUpdateBusiness, TestUpdateEmpty | closed |
| T-03-39 | Information disclosure | Customer Update params formatting | high | mitigate | customers/redact_update.go:17-50; TestRedactUpdateParams | closed |
| T-03-40 | Information disclosure | KYB fields, RegulatedActivity | high | mitigate | customers/business_kyb.go:47-61; TestRedactBusinessKYBFields | closed |
| T-03-41 | Tampering | Union merge of append-only files | low | mitigate | .gitattributes:4-5; CD-32..CD-45 each once; one CHANGELOG line per requirement | closed |
| T-03-42 | Information disclosure | Customer ValidationError text | medium | mitigate | Constant messages, Field holds wire path only; TestValidateIndividual | closed |
| T-03-43 | Tampering | Malformed params reaching Bridge | low | mitigate | Nil refusal and Validate before Post, nil-receiver guards; TestValidateIndividual with assertNoRequests | closed |
| T-03-44 | Tampering | Sandbox create without write consent | low | mitigate | RequireWrite before Create (customers/sandbox_create_test.go:13-14) | closed |
| T-03-45 | Tampering | `assertSandboxPersonFlags` path | low | mitigate | Reads via `associatedpersons.Service.Get` (customers/sandbox_business_test.go:92-96) | closed |
| T-03-46 | Information disclosure | Sandbox logging of the associated person | low | mitigate | Logs `person.ID` only (customers/sandbox_business_test.go:98) | closed |
| T-03-47 | Elevation of privilege | Sandbox run reaching a live account | low | accept | Sandbox-host client, sk-test prefix check, gate flags from env only (sandboxtest.go:48,55,66; TestLoad_NeverSetsGateFlags) | closed (accepted, AR-03-02) |
| T-03-48 | Information disclosure | `shared.Page[T]` list pages (customers, associatedpersons, kyclinks `List`) | medium | mitigate | **Registered at audit (F-1).** Fixed by job 053 (merge 9dd05e8): `Page[T].LogValue` (shared/page.go:37-51) logs `count` and each item via its own LogValue, `[REDACTED]` for items without one; never calls json.Marshal or RawJSON. TestRedactPage plus page checks in TestRedactCustomer, TestRedactPerson, TestRedactLink (no slog-json exemption; they fail with `page leaks under [slog-json]` when the fix is reverted). AGENTS.md Redaction rule added | closed |
| T-03-SC | Tampering | npm/pip/cargo installs | high | accept | No new dependencies; `go mod tidy -diff` clean | closed (accepted, AR-03-01) |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-03-01 | T-03-SC | No new dependencies in Phase 3; `go.mod` and `go.sum` unchanged since `7fb7d2f`, `go mod tidy -diff` clean | plan-time disposition (all 27 plans) | 2026-12-05 |
| AR-03-02 | T-03-47 | Sandbox tests use the developer's key behind a sandbox-host client, the sk-test prefix check and env-only gate flags (related to Phase 1 AR-6: the guard only tells sk-test apart from everything else) | plan-time disposition (03-27-PLAN) | 2026-12-05 |
| AR-3 (existing) | All Phase 3 redaction threats | slog's JSON handler encodes a caller-owned container without LogValue through `json.Marshal`. Does not cover SDK-owned `shared.Page` (T-03-48) | massi (Phase 1 UAT 26; Phase 3 UAT 25) | 2026-12-05 |

---

## Residuals (informational, non-blocking)

- IN-01 (on T-03-03, Phase 1 R1): `%2e%2e` reaches the wire as `%252e%252e`; matters only if an edge server decodes twice.
- IN-05 (on T-03-04, Phase 1 R5): scrubber and leak scan miss inner-capital, all-caps, lowercase names and initials; committed fixtures are clean today.
- WR-01 (near T-03-38): updates never send `type`, so wrong-kind params aren't caught locally; no CD row records the choice (03-REVIEW.md).
- Test-only raw paths: `customers/sandbox_delete_test.go:39` concatenates a Bridge-issued id; `internal/sandboxtest/approved.go:86` uses `url.PathEscape` instead of `request.PathSegment`. `checkPath` still refuses dot segments in both.
- `internal/transport/send.go:73-75`: the `NewRequestWithContext` error does not go through `withoutQuery`; unreachable with today's inputs.

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-05 | 49 | 47 | 2 (non-blocking) | /gsd-secure-phase (gsd-security-auditor, L1; T-03-48 registered at audit) |
| 2026-12-05 | 49 | 49 | 0 | /gsd-secure-phase re-run (orchestrator, L1; T-03-28 and T-03-48 closed by job 053, merge 9dd05e8) |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-05

## Security Audit 2026-12-05

| Metric | Count |
|---|---|
| Threats found | 49 |
| Closed | 49 |
| Open | 0 |
