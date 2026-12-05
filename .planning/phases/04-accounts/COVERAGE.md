# API Coverage — Bridge API (Phase 4: Accounts)

> Full coverage by default. Opt-outs are explicit, reasoned decisions.
> Scope: every operation of the vendored spec `spec/bridge-openapi.json` tagged `External Accounts`, `Bridge Wallets` or `Virtual Accounts`, the two undocumented sandbox `simulate_deposit` routes, and the request/response properties of those operations. The authoritative per-operation map is `docs/SCHEMA-MAP.md` (rows EA-1..EA-9, WA-1..WA-8, VA-1..VA-10); the Go method names below are the ones those rows already carry. Requirement ids come from `.planning/REQUIREMENTS.md` after plan 04-01. Every OPT-OUT stays reachable through `Client.Do` (FND-15).

| capability | decision | reason |
|---|---|---|
| POST /customers/{customerID}/external_accounts (`us`, `iban`, `swift`) | INTEGRATE | EXT-01 (`ExternalAccounts.Create` with `USParams`, `IBANParams`, `SWIFTParams`; SDK writes `account_type` and `currency`) |
| POST /customers/{customerID}/external_accounts (`clabe`, `pix` key, `pix` BR code, `gb`, `bre_b`, `co_bank_transfer`) | INTEGRATE | EXT-01 (`CLABEParams`, `PixKeyParams`, `PixBRCodeParams`, `GBParams`, `BreBParams`, `COBankTransferParams`) |
| US external account top-level `account_number` / `routing_number` (deprecated) | OPT-OUT | D-03: only the nested `account.*` object is sendable, so no deprecated surface ships; reachable via Client.Do |
| GET /customers/{customerID}/external_accounts/{externalAccountID} | INTEGRATE | EXT-02 (`ExternalAccounts.Get`, per-type detail pointers, `active`, `deactivation_reason`) |
| GET /customers/{customerID}/external_accounts | INTEGRATE | EXT-03 (`ExternalAccounts.List` / `All`) |
| GET /external_accounts | INTEGRATE | EXT-03 (`ExternalAccounts.ListAcrossCustomers` / `AllAcrossCustomers`) |
| PUT /customers/{customerID}/external_accounts/{externalAccountID} | INTEGRATE | EXT-04 (`ExternalAccounts.Update`, partial `UpdateParams`: address and US account) |
| DELETE /customers/{customerID}/external_accounts/{externalAccountID} | INTEGRATE | EXT-05 (`ExternalAccounts.Delete`) |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/deactivate | INTEGRATE | EXT-06 (`ExternalAccounts.Deactivate`, bodiless keyed) |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/reactivate | INTEGRATE | EXT-06 (`ExternalAccounts.Reactivate`, bodiless keyed) |
| POST /customers/{customerID}/external_accounts/{externalAccountID}/verify | INTEGRATE | EXT-07 (`ExternalAccounts.Verify`, keyless and bodiless by construction, 409 → `IsConflict`, `AccountVerification`) |
| POST /customers/{customerID}/wallets | INTEGRATE | WAL-01 (`Wallets.Create` with exactly `{chain}`) |
| GET /customers/{customerID}/wallets/{bridgeWalletID} | INTEGRATE | WAL-02 (`Wallets.Get`, balances as `Amount`) |
| GET /wallets/{bridgeWalletID} | INTEGRATE | WAL-02 (`Wallets.GetByID`) |
| GET /customers/{customerID}/wallets | INTEGRATE | WAL-03 (`Wallets.List` / `All`) |
| GET /wallets | INTEGRATE | WAL-03 (`Wallets.ListAcrossCustomers` / `AllAcrossCustomers`) |
| GET /wallets/total_balances | INTEGRATE | WAL-04 (`Wallets.GetTotalBalances`, bare JSON array) |
| GET /wallets/{bridgeWalletID}/history | INTEGRATE | WAL-05 (`Wallets.ListHistory` / `AllHistory`, `starting_time` / `ending_time` window combinable with cursors) |
| POST /customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit (undocumented) | INTEGRATE | WAL-06 (`Wallets.SimulateDeposit`, sandbox only; `sandboxtest.FundedWallet` for Phase 5) |
| POST /customers/{customerID}/virtual_accounts | INTEGRATE | VAC-01 (`VirtualAccounts.Create`: source currency, destination, `developer_fee_percent`, `fee_config`; deposit instructions for all six currency variants) |
| `travel_rule_data` on POST /customers/{customerID}/virtual_accounts | OPT-OUT | User decision (04-RESEARCH Open Question 4): out of Phase 4; travel rule data is V2-06; send it with Client.Do |
| GET /customers/{customerID}/virtual_accounts/{virtualAccountID} | INTEGRATE | VAC-02 (`VirtualAccounts.Get`) |
| GET /customers/{customerID}/virtual_accounts | INTEGRATE | VAC-03 (`VirtualAccounts.List` / `All`, `status` filter) |
| GET /virtual_accounts | INTEGRATE | VAC-03 (`VirtualAccounts.ListAcrossCustomers` / `AllAcrossCustomers`, `status` filter) |
| PUT /customers/{customerID}/virtual_accounts/{virtualAccountID} | INTEGRATE | VAC-04 (`VirtualAccounts.Update`: destination, `developer_fee_percent`, `fee_config`) |
| POST /customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate | INTEGRATE | VAC-05 (`VirtualAccounts.Deactivate`, bodiless keyed) |
| POST /customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate | INTEGRATE | VAC-05 (`VirtualAccounts.Reactivate`, bodiless keyed) |
| GET /customers/{customerID}/virtual_accounts/{virtualAccountID}/history | INTEGRATE | VAC-06 (`VirtualAccounts.ListHistory` / `AllHistory`, `deposit_id`, `deposit_ids[]`, `tx_hash`, `event_type`) |
| GET /virtual_accounts/history | INTEGRATE | VAC-07 (`VirtualAccounts.ListHistoryAcrossCustomers` / `AllHistoryAcrossCustomers`, at most one cursor or time filter) |
| `created_after_ms` / `created_before_ms` on GET /virtual_accounts/history | OPT-OUT | Not in the spec; only named by a sandbox 400 message (04-RESEARCH Pitfall 8). Unmodelled until documented; reachable via Client.Do |
| POST /customers/{customerID}/virtual_accounts/{virtualAccountID}/simulate_deposit (undocumented) | INTEGRATE | VAC-08 (`VirtualAccounts.SimulateDeposit`, sandbox only, `{success, message}`) |
| Virtual account status and event type semantics (`IsKnown`) | INTEGRATE | VAC-09 (`shared.VirtualAccountActivationStatus`, `virtualaccounts.EventType`) |
| `BridgeWalletChain` `monad`, `VirtualAccountEventPaymentRails` `rtp`, `prefunded` destination rail | INTEGRATE | FND-23 (`shared.ChainMonad`, `shared.PaymentRailRTP`, `shared.PaymentRailPrefunded`) |
| `Receipt`, `DeveloperRejectionDetails`, `TransferRailReference` (shared with Phase 5 transfers) | INTEGRATE | FND-23 (`shared.Receipt`, `shared.DeveloperRejection`, `shared.TransferRailReference`) |
| Sandbox fitness: address-bearing approved customer, account-fixture scrub rules | INTEGRATE | FND-21 (`sandboxtest.ApprovedCustomer` residential address), FND-22 (scrub kept keys, leak-scan name fields) |
| POST /customers/{customerID}/plaid_link_requests, POST /plaid_exchange_public_token/{link_token} | OPT-OUT | Plaid-tagged, not External Accounts; deferred to v2 (V2-05); reachable via Client.Do |
| `/dev_fee_configs` and developer fee configuration resources | OPT-OUT | Separate resource group deferred to v2 (V2-04); only the virtual account's own `fee_config` property is integrated (VAC-01, VAC-04) |
