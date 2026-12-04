# API Coverage — Bridge API (Phase 3: Onboarding)

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Scope: every operation of the vendored spec `spec/bridge-openapi.json` tagged `Customers`, `Associated Persons` or `KYC Links`, the ToS link routes, and the `Sandbox`-tagged `simulate_kyc_approval`. The authoritative per-operation map is `docs/SCHEMA-MAP.md` (rows CU-1..CU-9, AP-1..AP-8, KL-1..KL-3). Requirement ids come from `.planning/REQUIREMENTS.md` after plan 03-01. Every OPT-OUT stays reachable through `Client.Do` (FND-15).

| capability | decision | reason |
|---|---|---|
| POST /customers (individual) | INTEGRATE | CUS-01 (`Customers.Create` with `CreateIndividualParams`), CUS-10 (remaining individual fields) |
| POST /customers (business) | INTEGRATE | CUS-11 (`CreateBusinessParams`, associated persons), CUS-12 (remaining business fields) |
| GET /customers/{customerID} | INTEGRATE | CUS-02 (`Customers.Get`, full `Customer` decode) |
| GET /customers | INTEGRATE | CUS-03 (`Customers.List` / `All`, `email` filter) |
| PUT /customers/{customerID} | INTEGRATE | CUS-04 (`Customers.Update`, partial, `middle_name` null clear) |
| DELETE /customers/{customerID} | INTEGRATE | CUS-05 (`Customers.Delete`) |
| POST /customers/tos_links | INTEGRATE | CUS-06 (`Customers.CreateTosLink`, bodiless keyed) |
| GET /customers/{customerID}/tos_acceptance_link | INTEGRATE | CUS-06 (`Customers.GetTosAcceptanceLink`) |
| GET /customers/{customerID}/kyc_link | INTEGRATE | CUS-07 (`Customers.GetKYCLink` with `endorsement`, `redirect_uri`, `dedicated`) |
| POST /customers/{customerID}/simulate_kyc_approval | INTEGRATE | CUS-08 (`Customers.SimulateKYCApproval`, sandbox only; `sandboxtest.ApprovedCustomer`) |
| Customer and KYC status semantics (`IsKnown`, `IsTerminal`) | INTEGRATE | CUS-09 (`customers.Status`), FND-17 (`shared.KYCStatus`) |
| GET /customers/{customerID}/associated_persons | INTEGRATE | APR-01 (`AssociatedPersons.List`, `{data}` without cursor) |
| POST /customers/{customerID}/associated_persons | INTEGRATE | APR-02 (`AssociatedPersons.Create`, `false` flags always sent) |
| GET /customers/{customerID}/associated_persons/{associatedPersonID} | INTEGRATE | APR-03 (`AssociatedPersons.Get`) |
| GET /associated_persons/{associatedPersonID} | INTEGRATE | APR-03 (`AssociatedPersons.GetByID`) |
| PUT /customers/{customerID}/associated_persons/{associatedPersonID} | INTEGRATE | APR-04 (`AssociatedPersons.Update`, partial) |
| PUT /associated_persons/{associatedPersonID} | INTEGRATE | APR-04 (`AssociatedPersons.UpdateByID`, partial) |
| DELETE /customers/{customerID}/associated_persons/{associatedPersonID} | INTEGRATE | APR-05 (`AssociatedPersons.Delete`) |
| DELETE /associated_persons/{associatedPersonID} | INTEGRATE | APR-05 (`AssociatedPersons.DeleteByID`) |
| POST /kyc_links | INTEGRATE | KYC-01 (`KYCLinks.Create`) |
| GET /kyc_links/{kycLinkID} | INTEGRATE | KYC-02 (`KYCLinks.Get`) |
| GET /kyc_links | INTEGRATE | KYC-03 (`KYCLinks.List` / `All`, `customer_id` and `email` filters) |
| Shared identity inputs (identifying information, documents, place of birth) | INTEGRATE | FND-20 (`shared.IdentifyingInformation`, `shared.Document`, `shared.PlaceOfBirth`) |
| GET /customers/{customerID}/transfers | OPT-OUT | Customers-tagged but a Transfers resource: phase 5 (TRF-05, `transfers.ListForCustomer`); reachable now via Client.Do |
| GET /customers/{customerID}/transfers/static_templates | OPT-OUT | Customers-tagged; deferred to v2 (V2-01 static templates); reachable via Client.Do |
| GET /rfis, GET /rfis/{rfiID}, POST /rfis/{rfiID}/responses | OPT-OUT | RFIs are a separate resource group, deferred to v2 (V2-06); reachable via Client.Do |
