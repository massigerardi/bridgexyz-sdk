# API Coverage — Bridge API (Phase 1: Foundations)

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Phase 1 builds the guarded transport and the generic `Client.Do` (FND-15). Once Phase 1 merges, every endpoint below can be called. An opt-out here means only that the typed SDK method arrives in a later phase (or in v2). It never means the endpoint is unreachable. The authoritative per-operation map is `docs/SCHEMA-MAP.md` (SPEC-01). Phase numbers and requirement ids come from `.planning/ROADMAP.md` and `.planning/REQUIREMENTS.md`.

| capability | decision | reason |
|---|---|---|
| Api-Key auth, sk-test key/host guard, fixed hosts, no redirects, 10 MiB cap | INTEGRATE | FND-03 |
| Typed error envelope (APIError, predicates, sentinels) | INTEGRATE | FND-04 |
| Idempotency-Key policy (POST key, keyless verify, bodiless keyed POSTs) | INTEGRATE | FND-08 |
| simulate_* refusal on live | INTEGRATE | FND-09 |
| Cursor pagination (limit, starting_after, ending_before) and All iterators | INTEGRATE | FND-13 |
| Client.Do generic guarded call to any endpoint | INTEGRATE | FND-15 |
| Raw JSON of any decoded response | INTEGRATE | FND-16 |
| GET /exchange_rates | INTEGRATE | FX-01 (foundations gate, typed ExchangeRates.Get plus sandbox test) |
| Inbound webhook signature verification, events and handler | OPT-OUT | later phase 2 (WHK-01..WHK-07) |
| POST /customers | OPT-OUT | later phase 3 (CUS-01); reachable now via Client.Do |
| GET /customers/{customerID} | OPT-OUT | later phase 3 (CUS-02); reachable now via Client.Do |
| GET /customers | OPT-OUT | later phase 3 (CUS-03); reachable now via Client.Do |
| PUT /customers/{customerID} | OPT-OUT | later phase 3 (CUS-04); reachable now via Client.Do |
| DELETE /customers/{customerID} | OPT-OUT | later phase 3 (CUS-05); reachable now via Client.Do |
| POST /customers/tos_links | OPT-OUT | later phase 3 (CUS-06); reachable now via Client.Do |
| GET /customers/{customerID}/tos_acceptance_link | OPT-OUT | later phase 3 (CUS-06); reachable now via Client.Do |
| GET /customers/{customerID}/kyc_link | OPT-OUT | later phase 3 (CUS-07); reachable now via Client.Do |
| POST /customers/{customerID}/simulate_kyc_approval | OPT-OUT | later phase 3 (CUS-08); reachable now via Client.Do on a sandbox client |
| GET /customers/{customerID}/associated_persons | OPT-OUT | later phase 3 (APR-01); reachable now via Client.Do |
| POST /customers/{customerID}/associated_persons | OPT-OUT | later phase 3 (APR-02); reachable now via Client.Do |
| GET /customers/{customerID}/associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-03); reachable now via Client.Do |
| GET /associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-03); reachable now via Client.Do |
| PUT /customers/{customerID}/associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-04); reachable now via Client.Do |
| PUT /associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-04); reachable now via Client.Do |
| DELETE /customers/{customerID}/associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-05); reachable now via Client.Do |
| DELETE /associated_persons/{associatedPersonID} | OPT-OUT | later phase 3 (APR-05); reachable now via Client.Do |
| POST /kyc_links | OPT-OUT | later phase 3 (KYC-01); reachable now via Client.Do |
| GET /kyc_links/{kycLinkID} | OPT-OUT | later phase 3 (KYC-02); reachable now via Client.Do |
| GET /kyc_links | OPT-OUT | later phase 3 (KYC-03); reachable now via Client.Do |
| POST /customers/{customerID}/external_accounts | OPT-OUT | later phase 4 (EXT-01); reachable now via Client.Do |
| GET /customers/{customerID}/external_accounts/{externalAccountID} | OPT-OUT | later phase 4 (EXT-02); reachable now via Client.Do |
| GET /customers/{customerID}/external_accounts | OPT-OUT | later phase 4 (EXT-03); reachable now via Client.Do |
| GET /external_accounts | OPT-OUT | later phase 4 (EXT-03); reachable now via Client.Do |
| PUT /customers/{customerID}/external_accounts/{externalAccountID} | OPT-OUT | later phase 4 (EXT-04); reachable now via Client.Do |
| DELETE /customers/{customerID}/external_accounts/{externalAccountID} | OPT-OUT | later phase 4 (EXT-05); reachable now via Client.Do |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/deactivate | OPT-OUT | later phase 4 (EXT-06); reachable now via Client.Do |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/reactivate | OPT-OUT | later phase 4 (EXT-06); reachable now via Client.Do |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/verify | OPT-OUT | later phase 4 (EXT-07); reachable now via Client.Do (keyless allowlist already in the transport) |
| POST /customers/{customerID}/wallets | OPT-OUT | later phase 4 (WAL-01); reachable now via Client.Do |
| GET /customers/{customerID}/wallets/{bridgeWalletID} | OPT-OUT | later phase 4 (WAL-02); reachable now via Client.Do |
| GET /wallets/{bridgeWalletID} | OPT-OUT | later phase 4 (WAL-02); reachable now via Client.Do |
| GET /customers/{customerID}/wallets | OPT-OUT | later phase 4 (WAL-03); reachable now via Client.Do |
| GET /wallets | OPT-OUT | later phase 4 (WAL-03); reachable now via Client.Do |
| GET /wallets/total_balances | OPT-OUT | later phase 4 (WAL-04); reachable now via Client.Do |
| GET /wallets/{bridgeWalletID}/history | OPT-OUT | later phase 4 (WAL-05); reachable now via Client.Do |
| POST …/wallets/{bridgeWalletID}/simulate_deposit (undocumented) | OPT-OUT | later phase 4 (WAL-06); reachable now via Client.Do on a sandbox client |
| POST /customers/{customerID}/virtual_accounts | OPT-OUT | later phase 4 (VAC-01); reachable now via Client.Do |
| GET /customers/{customerID}/virtual_accounts/{virtualAccountID} | OPT-OUT | later phase 4 (VAC-02); reachable now via Client.Do |
| GET /customers/{customerID}/virtual_accounts | OPT-OUT | later phase 4 (VAC-03); reachable now via Client.Do |
| GET /virtual_accounts | OPT-OUT | later phase 4 (VAC-03); reachable now via Client.Do |
| PUT /customers/{customerID}/virtual_accounts/{virtualAccountID} | OPT-OUT | later phase 4 (VAC-04); reachable now via Client.Do |
| POST /customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate | OPT-OUT | later phase 4 (VAC-05); reachable now via Client.Do |
| POST /customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate | OPT-OUT | later phase 4 (VAC-05); reachable now via Client.Do |
| GET /customers/{customerID}/virtual_accounts/{virtualAccountID}/history | OPT-OUT | later phase 4 (VAC-06); reachable now via Client.Do |
| GET /virtual_accounts/history | OPT-OUT | later phase 4 (VAC-07); reachable now via Client.Do |
| POST …/virtual_accounts/{virtualAccountID}/simulate_deposit (undocumented) | OPT-OUT | later phase 4 (VAC-08); reachable now via Client.Do on a sandbox client |
| POST /transfers | OPT-OUT | later phase 5 (TRF-01); reachable now via Client.Do |
| POST /transfers with dry_run (DryRun) | OPT-OUT | later phase 5 (TRF-02); reachable now via Client.Do |
| GET /transfers/{transferID} | OPT-OUT | later phase 5 (TRF-03); reachable now via Client.Do |
| GET /transfers | OPT-OUT | later phase 5 (TRF-04); reachable now via Client.Do |
| GET /customers/{customerID}/transfers | OPT-OUT | later phase 5 (TRF-05); reachable now via Client.Do |
| PUT /transfers/{transferID} | OPT-OUT | later phase 5 (TRF-06); reachable now via Client.Do |
| DELETE /transfers/{transferID} | OPT-OUT | later phase 5 (TRF-07); reachable now via Client.Do |
| POST /transfers/{transferID}/execute | OPT-OUT | later phase 5 (TRF-08); reachable now via Client.Do |
| GET /transfers/pending | OPT-OUT | later phase 5 (TRF-09); reachable now via Client.Do |
| POST /customers/{customerID}/liquidation_addresses | OPT-OUT | later phase 5 (LIQ-01); reachable now via Client.Do |
| GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID} | OPT-OUT | later phase 5 (LIQ-02); reachable now via Client.Do |
| GET /customers/{customerID}/liquidation_addresses | OPT-OUT | later phase 5 (LIQ-03); reachable now via Client.Do |
| GET /liquidation_addresses | OPT-OUT | later phase 5 (LIQ-03); reachable now via Client.Do |
| PUT /customers/{customerID}/liquidation_addresses/{liquidationAddressID} | OPT-OUT | later phase 5 (LIQ-04); reachable now via Client.Do |
| GET …/liquidation_addresses/{liquidationAddressID}/balances | OPT-OUT | later phase 5 (LIQ-05, deprecated by Bridge); reachable now via Client.Do |
| GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains | OPT-OUT | later phase 5 (LIQ-06); reachable now via Client.Do |
| GET /liquidation_addresses/drains | OPT-OUT | later phase 5 (LIQ-07); reachable now via Client.Do |
| GET /liquidation_addresses/drains/pending | OPT-OUT | later phase 5 (LIQ-07); reachable now via Client.Do |
| POST …/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute | OPT-OUT | later phase 5 (LIQ-08); reachable now via Client.Do |
| POST /customers/{customerID}/static_memos | OPT-OUT | later phase 5 (MEM-01); reachable now via Client.Do |
| GET /customers/{customerID}/static_memos/{staticMemoID} | OPT-OUT | later phase 5 (MEM-02); reachable now via Client.Do |
| GET /customers/{customerID}/static_memos | OPT-OUT | later phase 5 (MEM-03); reachable now via Client.Do |
| GET /static_memos | OPT-OUT | later phase 5 (MEM-03); reachable now via Client.Do |
| PUT /customers/{customerID}/static_memos/{staticMemoID} | OPT-OUT | later phase 5 (MEM-04); reachable now via Client.Do |
| GET /customers/{customerID}/static_memos/{staticMemoID}/history | OPT-OUT | later phase 5 (MEM-05); reachable now via Client.Do |
| GET /static_memos/history | OPT-OUT | later phase 5 (MEM-05); reachable now via Client.Do |
| GET /prefunded_accounts | OPT-OUT | later phase 5 (PFA-01); reachable now via Client.Do |
| GET /prefunded_accounts/{prefundedAccountID} | OPT-OUT | later phase 5 (PFA-02); reachable now via Client.Do |
| GET /prefunded_accounts/{prefundedAccountID}/history | OPT-OUT | later phase 5 (PFA-03); reachable now via Client.Do |
| POST /webhooks | OPT-OUT | later phase 6 (WHM-01); reachable now via Client.Do |
| GET /webhooks | OPT-OUT | later phase 6 (WHM-02); reachable now via Client.Do |
| PUT /webhooks/{webhookID} | OPT-OUT | later phase 6 (WHM-03); reachable now via Client.Do |
| DELETE /webhooks/{webhookID} | OPT-OUT | later phase 6 (WHM-04); reachable now via Client.Do |
| GET /webhooks/{webhookID}/events | OPT-OUT | later phase 6 (WHM-05); reachable now via Client.Do |
| GET /webhooks/{webhookID}/logs | OPT-OUT | later phase 6 (WHM-05); reachable now via Client.Do |
| POST /webhooks/{webhookID}/send | OPT-OUT | later phase 6 (WHM-06, idempotency-key probe pending); reachable now via Client.Do |
| GET /webhook_events | OPT-OUT | later phase 6 (WHM-07); reachable now via Client.Do |
| GET static_templates (global and per customer) | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-01, GET /transfers/static_templates and the per-customer route); reachable via Client.Do |
| GET /lists/countries, GET /lists/occupation_codes, GET /api_keys/whoami | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-02); reachable via Client.Do |
| Cards (accounts, cardholders, authorizations, transactions, statements) | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-03, also withdrawals and mobile wallet provisioning) |
| Developer fees and fee configurations | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-04) |
| Plaid link requests and public-token exchange | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-05) |
| Rewards, RFIs, travel rule, crypto returns, settlements, payout config, funds | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-06) |
| Watermark-based paging for cursor/time-filter-exclusive lists | OPT-OUT | explicitly out of scope for v0.x: v2 (V2-07) |
