# Feature Research

**Domain:** Go client SDK for the Bridge (bridge.xyz) stablecoin orchestration API (`/v0`)
**Researched:** 2026-12-01
**Confidence:** HIGH for the endpoint inventory (read directly from Bridge's official OpenAPI spec, downloaded today). MEDIUM for SDK-level feature norms (stripe-go README plus the npm registry). LOW for the community-SDK survey (web search; the GSD classify seam rates it LOW).

---

## 0. Spec provenance (record this in the repo when vendoring)

| Item | Value |
|------|-------|
| Public spec URL | `https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json` (linked from `https://apidocs.bridge.xyz/llms.txt` under "OpenAPI Specs → latest"). `apidocs.bridge.xyz/openapi.json` returns 404 |
| Fetched | 2026-12-01 13:12 UTC |
| `Last-Modified` | Tue, 01 Dec 2026 00:04:18 GMT (S3 `Cache-Control: max-age=300`, so Bridge republishes often) |
| `ETag` | `"766c6d09b028d85cfe383636db91b42b"` |
| S3 version id | `qkJSTYO0Fc70kuuPJXgdDZANggBFAA8X` |
| SHA-256 | `a5a7e14bc2d1d79e8bca1690b6254059c8d660d7c71d6c8c9cbaed3aa4eb6b50` (938,187 bytes) |
| OpenAPI / info | `openapi: 3.0.2`, `info.title: "Bridge API"`, `info.version: "1"`. The version field never changes, so it cannot identify a revision. Pin by date and SHA-256 |
| Servers / auth | `https://api.bridge.xyz/v0`. Security scheme `ApiKey` = header `Api-Key`. The spec does not list the sandbox host |
| Saved to | `.planning/research/bridge-openapi.json` (byte-identical to the download) |
| Local Blinx copy | `blinx/service/docs/bridge/openapi.json`, SHA-256 `811a03ce…e0470`, same `info`, same 106 paths / 144 operations |

### Diff: public `latest.json` vs Blinx copy

The two specs have the same path and operation set. Nothing was added, removed or renamed among the 144 operations. All changes are in schemas and descriptions.

| Change | In-scope impact |
|--------|-----------------|
| **New SWIFT external account**: `CreateExternalAccountSwiftInput`, `ExternalAccountSwift`, `SwiftBankAccount`, `SwiftBeneficiaryDetails` added to the `CreateExternalAccountInput` / `ExternalAccount` oneOf (`account_type: "swift"`, requires `account`, `account_owner_name`, `account_owner_type`, `account_type`, `currency`) | External Accounts create/get must model a 9th variant |
| **SWIFT payout instructions**: `destination_swift_details` and `destination_charge_bearer` (`our`/`sha`/`ben`) on `CreateLiquidationAddress`, `UpdateLiquidationAddress` (nullable, `null` resets), `LiquidationAddress`. `swift_details` on `TransferDestination` | Liquidation Address and Transfer request types |
| **SWIFT gpi tracking**: `swift_tracking` (read-only, `SwiftTracking*` schemas) on `TransferResponse` and `Drain`. `charge_bearer` and `swift_details` on `DrainDestination` | Response types |
| **Developer rejection**: `developer_rejection {transfer_id, reference}` (read-only, `DeveloperRejectionDetails`, `TransferRailReference[Type]`) on `TransferResponse`, `VirtualAccountEvent`, `StaticMemoEvent` | Response types |
| **Virtual account events**: `type` moved to a shared `VirtualAccountEventType` enum and gained **`funds_below_threshold`**. New fields `accrued_funds_amount`, `combined_from[]`, `combined_subtotal_amount`. `VirtualAccountEventPaymentRails` gained **`rtp`** | VA history types and enum. The `event_type` query-filter enum still lacks `funds_scheduled` and `funds_below_threshold` |
| `TransferResponse.source.payment_received_rail` is now `oneOf[TransferSourcePaymentRail, "rtp"]` | Transfer response type |
| `UpdateLiquidationAddressDestination` can now change `payment_rail` for a USD bank LA (`ach`/`ach_same_day`/`fednow`/`wire`) | LA update type |
| `UpdateIndividualCustomerPayload.middle_name` is now `nullable` (send `null` to clear it). Omitting a field and sending `null` now mean different things | Customer update type needs tri-state fields (omit / null / value) for this field |
| `GET /exchange_rates`: `from`/`to` enums gained **`ngn`** (USD <> NGN) | Currency constants |
| `PUT /transfers/{id}` description: `return_instructions` can still be updated after `funds_received`, until processing starts | Godoc on Transfers.Update |
| Wording-only changes: FedNow → "FedNow or RTP", HTTPS-only `redirect_url` for `co_bank_transfer`, `document_number` digits rule | Godoc only |

**Conclusion:** the Blinx copy is about one release behind. It is a safe *path* reference but not a safe *type* reference. Vendor `latest.json` (pinned by SHA-256) as the contract.

---

## 1. In-scope endpoint inventory

Conventions used in all tables:
- **Idem**: `REQ` = spec declares `Idempotency-Key` header `required: true` (shared parameter `IdempotencyKeyParameter`). `KEYLESS` = the spec declares no key, and the sandbox refuses one (422, Blinx G57-02). `—` = GET/PUT/DELETE. Bridge docs: "Do not include an Idempotency-Key with GET, PUT, PATCH, or DELETE".
- **Page**: `CURSOR` = `limit` (int, min 1, max 100, **default 10**), `starting_after`, `ending_before` (item ids, newest→oldest, mutually exclusive). Envelope is `{count, data[]}`, and the stop condition is an empty `data`. **There is no `has_more` field.** `ENV` = `{data[]}` envelope with no cursor params. `ARRAY` = bare JSON array. `ONE` = single object.
- **Blinx**: ✅ = called by the Blinx facade (`remote-client/index.ts`). The facade method name is given.
- **Scope**: `P` = listed in PROJECT.md Active. `GAP` = in the spec, in an in-scope group, but not named in PROJECT.md. A requirements decision is needed (recommendation given).
- `{c}`=`customerID`, `{e}`=`externalAccountID`, `{w}`=`bridgeWalletID`, `{va}`=`virtualAccountID`, `{la}`=`liquidationAddressID`, `{sm}`=`staticMemoID`, `{t}`=`transferID`, `{wh}`=`webhookID`, `{pa}`=`prefundedAccountID`, `{ap}`=`associatedPersonID`.

### 1.1 Customers (11 ops: 10 P, including CU-10 per-customer transfers, and 1 GAP)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response / status enum | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|-------------------------------|-------|-------|
| CU-1 | `POST /customers` | body oneOf discriminated by `type`: `individual` (`CreateIndividualCustomerPayload`) or `business` (`CreateBusinessCustomerPayload`). The spec says "No fields are strictly required" apart from `type` | `client_reference_id`, `email`, `endorsements[]` (`base,cards,cop,faster_payments,pix,pix_onramp,pix_offramp,sepa,spei`; default base+sepa), `signed_agreement_id`, `residential_address`/`registered_address`, `identifying_information[]`, `documents[]`, `associated_persons[]` (business), ~30 KYB questionnaire fields | REQ | — | **201** `Customer`. `status`: `active, awaiting_questionnaire, awaiting_ubo, deposits_restricted, incomplete, not_started, offboarded, paused, rejected, under_review` | ✅ `customers.create` (business minimal shape) | P |
| CU-2 | `GET /customers` | — | `email` filter + CURSOR | — | CURSOR | 200 `{count,data:[Customer]}` | ✅ `customers.list` | P |
| CU-3 | `GET /customers/{c}` | path | — | — | — | 200 `Customer` | ✅ `customers.get` | P |
| CU-4 | `PUT /customers/{c}` | body oneOf `UpdateIndividualCustomerPayload` / `UpdateBusinessCustomerPayload` (all optional, "any subset") | `middle_name` nullable (null = remove) | — | — | 200 `Customer` | ✅ `customers.update` | P |
| CU-5 | `DELETE /customers/{c}` | path | — | — | — | 200 `Customer` | — | P |
| CU-6 | `POST /customers/tos_links` | **no body** | — | REQ | — | **201** `{url}` (redirect later carries `signed_agreement_id`) | ✅ `customers.createTosLink` | P |
| CU-7 | `GET /customers/{c}/tos_acceptance_link` | path | — | — | — | 200 `{url}` | ✅ `customers.tosAcceptanceLink` | P |
| CU-8 | `GET /customers/{c}/kyc_link` | path | query `endorsement` (`sepa,spei,cards`), `redirect_uri`, `dedicated` (bool) | — | — | 200 `{url}` | — | P |
| CU-9 | `POST /customers/{c}/simulate_kyc_approval` **(sandbox only)** | path, no body | — | REQ | — | 200 `SimulateKycApprovalResponse {success, customer_id, kyc_status, message}`. **Not a Customer**: Blinx types it `BridgeCustomer`, which is wrong per the spec | ✅ `customers.simulateKycApproval` | P |
| CU-10 | `GET /customers/{c}/transfers` | path | `tx_hash`, `updated_after_ms`, `updated_before_ms`, `state` (filter enum, see TR-1) + CURSOR | — | CURSOR | 200 `{count,data:[TransferResponse]}` | — | P (listed under Transfers: "list per-customer") |
| CU-11 | `GET /customers/{c}/transfers/static_templates` | path | CURSOR | — | CURSOR | 200 `{count,data:[TransferResponse]}` | — | **GAP**: defer (static templates are a separate feature, see TR-8) |

### 1.2 Associated Persons (5 customer-scoped P + 3 top-level GAP)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| AP-1 | `GET /customers/{c}/associated_persons` | path | — | — | **ENV** (no cursor) | 200 `{data:[AssociatedPersonResponse]}` | ✅ `associatedPersons.list` | P |
| AP-2 | `POST /customers/{c}/associated_persons` | `first_name, last_name, email, birth_date, residential_address, identifying_information[], has_ownership, has_control, is_signer` | `title` (needed when has_control), `ownership_percentage`, `is_director`, `phone`, `middle_name`, `nationality`/`nationalities`, `relationship_established_at`, `attested_ownership_structure_at`, `documents`, `transliterated_*`, `verified_*_at` | REQ | — | **201** `AssociatedPersonResponse` | ✅ `associatedPersons.create` | P |
| AP-3 | `GET /customers/{c}/associated_persons/{ap}` | path | — | — | — | 200 | — | P |
| AP-4 | `PUT /customers/{c}/associated_persons/{ap}` | The spec reuses the full `AssociatedPerson` schema (same 9 required fields). **Blinx sends a partial subset and the sandbox accepts it.** The SDK type should allow partial updates | — | — | — | 200 | ✅ `associatedPersons.update` | P |
| AP-5 | `DELETE /customers/{c}/associated_persons/{ap}` | path | — | — | — | 200 `AssociatedPersonResponse` | — | P |
| AP-6 | `GET /associated_persons/{ap}` | path | — | — | — | 200 | — | **GAP**: the doc group "Associated Persons" is exactly these three top-level routes. Recommend including them (LOW cost, they reuse AP types) |
| AP-7 | `PUT /associated_persons/{ap}` | as AP-4 | — | — | — | 200 | — | GAP (as AP-6) |
| AP-8 | `DELETE /associated_persons/{ap}` | path | — | — | — | 200 | — | GAP (as AP-6) |

### 1.3 KYC Links (3)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response / status enums | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|-------------------------------|-------|-------|
| KL-1 | `POST /kyc_links` | `email`, `type` (`individual`,`business`) | `full_name`, `endorsements[]` (EndorsementType), `redirect_uri`, `transliterated_{first,middle,last}_name`, `transliterated_business_legal_name` | REQ | — | **200** (not 201) `KycLink {id, customer_id, email, full_name, type, kyc_link, tos_link, kyc_status, tos_status, rejection_reasons, created_at}`. `kyc_status`: `not_started, incomplete, awaiting_questionnaire, awaiting_ubo, under_review, approved, rejected, paused, offboarded, deposits_restricted`. `tos_status`: `pending, approved` | ✅ `kycLinks.create` | P |
| KL-2 | `GET /kyc_links` | — | `customer_id`, `email` + CURSOR | — | CURSOR | 200 `{count,data:[KycLink]}` | — | P |
| KL-3 | `GET /kyc_links/{kycLinkID}` | path | — | — | — | 200 `KycLink` | ✅ `kycLinks.get` | P |

### 1.4 External Accounts (9)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| EA-1 | `POST /customers/{c}/external_accounts` | oneOf by `account_type`. **us**: `account{account_number,routing_number,checking_or_savings}`, `account_owner_name`, `account_type`, `address`, `currency`. **iban**: `iban{…}`, `account_owner_name`, `account_type`, `currency`. **swift** (new): `account`, `account_owner_name`, `account_owner_type`, `account_type`, `currency`. **clabe**: `clabe`. **pix** (`pix_key`) or **pix** (`br_code`). **gb** (FPS): `account`. **bre_b**: `account`. **co_bank_transfer**: `account`. All need `account_owner_name`, `account_type`, `currency` | `bank_name`, `address`, `account_owner_type` (`individual`/`business`), `first_name`/`last_name`/`business_name`, `account_owner_country`, `beneficiary_details` (swift) | REQ | — | **201** `ExternalAccount` (required: `id, customer_id, created_at, updated_at, account_owner_name, currency, account_type, active`). Status is the bool `active` plus `deactivation_reason` (`plaid_item_error, deactivated_due_to_bounceback, deleted_by_developer, requested_by_developer, invalid_account_number, invalid_bank_validation, rejected_by_bank_provider`) | ✅ `externalAccounts.create` | P |
| EA-2 | `GET /customers/{c}/external_accounts` | path | CURSOR | — | CURSOR | 200 `{count,data}` | ✅ `externalAccounts.list` (no query) | P |
| EA-3 | `GET /external_accounts` | — | CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| EA-4 | `GET /customers/{c}/external_accounts/{e}` | path | — | — | — | 200 `ExternalAccount` | ✅ `externalAccounts.get` | P |
| EA-5 | `PUT /customers/{c}/external_accounts/{e}` | body (all optional) | `account`, `address` | — | — | 200 | — | P |
| EA-6 | `DELETE /customers/{c}/external_accounts/{e}` | path | — | — | — | 200 `ExternalAccount` | — | P |
| EA-7 | `POST /customers/{c}/external_accounts/{e}/deactivate` | path, no body | — | REQ | — | 200 `ExternalAccount` | — | P |
| EA-8 | `POST /customers/{c}/external_accounts/{e}/reactivate` | path, no body | — | REQ | — | 200 `ExternalAccount` | — | P |
| EA-9 | `POST /customers/{c}/external_accounts/{e}/verify` | path, no body | — | **KEYLESS** (the spec lists no key parameter; the sandbox returns 422 if one is sent) | — | 200 `{account_type (iban,gb,pix,clabe,bre_b,co_bank_transfer), account_verification}`. **409** while a check is running | ✅ `externalAccounts.verify` | P |

### 1.5 Wallets (Bridge Wallets) (7 documented + 1 undocumented)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response / enums | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|-------------------------|-------|-------|
| WA-1 | `POST /customers/{c}/wallets` | `chain` (`arbitrum, base, ethereum, linea, monad, optimism, polygon, solana, stellar, tempo, tron, xdc`) | — | REQ | — | **201** `BridgeWallet {id, chain, address, initiation_required, created_at, updated_at}` | ✅ `wallets.create` | P |
| WA-2 | `GET /customers/{c}/wallets` | path | CURSOR | — | CURSOR | 200 `{count,data:[BridgeWallet]}` (no balances) | ✅ `wallets.list` | P |
| WA-3 | `GET /wallets` | — | CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| WA-4 | `GET /customers/{c}/wallets/{w}` | path | — | — | — | 200 `BridgeWalletWithBalances` (`balances[]{balance (decimal string), currency, chain, contract_address}`) | ✅ `wallets.get` | P |
| WA-5 | `GET /wallets/{w}` | path | — | — | — | 200 `BridgeWalletWithBalances` | — | P (implied by "get"). Include it: it is the only get when you hold just a wallet id |
| WA-6 | `GET /wallets/total_balances` | — | — | — | **ARRAY** | 200 `[{balance, currency, chain}]` (a bare array, not an envelope) | — | P |
| WA-7 | `GET /wallets/{w}/history` | path | `starting_time`, `ending_time` (ISO 8601) + CURSOR | — | CURSOR | 200 `{count,data:[WalletEvent]}`. `type`: `deposit, direct_deposit, withdrawal, return, undeliverable, card_spend, card_refund` | ✅ `wallets.history` | P |
| WA-8 | `POST /customers/{c}/wallets/{w}/simulate_deposit` **(sandbox only, UNDOCUMENTED)** | `{amount (decimal string), currency}` | — | REQ | — | 200 wallet with balances (Blinx probe P13) | ✅ `wallets.simulateDeposit` | P (flag in godoc) |

### 1.6 Virtual Accounts (9 documented + 1 undocumented)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response / enums | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|-------------------------|-------|-------|
| VA-1 | `POST /customers/{c}/virtual_accounts` | `source{currency: usd,eur,mxn,brl,cop,gbp}`, `destination{currency: usdb,usdc,usdt,usdl_linea,pyusd,eurc; payment_rail: chain}` | destination `address` / `bridge_wallet_id` / `prefunded_account_id` / `blockchain_memo`. `developer_fee_percent` (decimal string), `fee_config`, `travel_rule_data` | REQ | — | **200** `VirtualAccount`. `status`: `activated, deactivated` | ✅ `virtualAccounts.create` | P |
| VA-2 | `GET /customers/{c}/virtual_accounts` | path | `status` + CURSOR | — | CURSOR | 200 `{count,data}` | ✅ `virtualAccounts.list` | P |
| VA-3 | `GET /virtual_accounts` | — | `status` + CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| VA-4 | `GET /customers/{c}/virtual_accounts/{va}` | path | — | — | — | 200 | ✅ `virtualAccounts.get` | P |
| VA-5 | `PUT /customers/{c}/virtual_accounts/{va}` | body (all optional) | `destination`, `developer_fee_percent`, `fee_config` | — | — | 200 | — | P |
| VA-6 | `POST /customers/{c}/virtual_accounts/{va}/deactivate` | path, no body | — | REQ | — | 200 `VirtualAccount` (status `deactivated`) | ✅ `virtualAccounts.deactivate` | P |
| VA-7 | `POST /customers/{c}/virtual_accounts/{va}/reactivate` | path, no body | — | REQ | — | 200 `VirtualAccount` | ✅ `virtualAccounts.reactivate` | P |
| VA-8 | `GET /customers/{c}/virtual_accounts/{va}/history` | path | `deposit_id`, `deposit_ids[]` (array query), `tx_hash`, `event_type` + CURSOR | — | CURSOR | 200 `{count,data:[VirtualAccountEvent]}`. `type`: `funds_scheduled, funds_received, funds_below_threshold, payment_submitted, payment_processed, in_review, refund, refund_in_flight, refund_failed, microdeposit, account_update, deactivation, activation` | ✅ `virtualAccounts.history` | P |
| VA-9 | `GET /virtual_accounts/history` | — | as VA-8 plus `updated_after_ms`, `updated_before_ms` | — | CURSOR | 200 `{count,data}` | ✅ `virtualAccounts.historyAll` | P |
| VA-10 | `POST /customers/{c}/virtual_accounts/{va}/simulate_deposit` **(sandbox only, UNDOCUMENTED)** | `{currency, amount}` | — | REQ | — | 200 (shape unverified; Blinx returns `unknown`) | ✅ `virtualAccounts.simulateDeposit` | P (flag in godoc) |

### 1.7 Transfers (8 Transfers-tag ops + CU-10 + dry run)

Transfer `state` enums **disagree across sources**. Model `TransferState` as an open string type with constants for the union:
- Response enum (`TransferResponse.state`, 11): `awaiting_funds, in_review, funds_received, payment_submitted, payment_processed, canceled, undeliverable, returned, refund_in_flight, refund_failed, refunded`
- Filter enum (`TransferStateParameter`, 15): all 11 above plus `kyc_required, kyc_in_review, developer_kyb_required, error`
- Docs "Transfer states" page adds `missing_return_policy`. Webhook examples add `payment_validated`, `underfunded`, `pending`. Blinx already uses `pending`, `underfunded`, `missing_return_policy`

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| TR-1 | `GET /transfers` | — | `tx_hash`, `updated_after_ms`, `updated_before_ms`, `template_id`, `state` + CURSOR | — | CURSOR | 200 `{count,data:[TransferResponse]}` | ✅ `transfers.list` | P |
| TR-2 | `POST /transfers` | `on_behalf_of`, `source{currency, payment_rail}`, `destination{currency, payment_rail}` | `amount` (decimal string), `client_reference_id`, `developer_fee`, `developer_fee_percent`, `features{flexible_amount, static_template, allow_any_from_address}`, `return_instructions`, `travel_rule_data`, `initiation`, source `bridge_wallet_id`/`external_account_id`/`from_address`, destination `to_address`/`external_account_id`/`bridge_wallet_id`/`wire_message`/`*_reference`/`swift_details`/`charge_bearer`/`blockchain_memo` | REQ | — | **201** oneOf `TransferResponse` or `TransferRouteResponse` (the latter only for dry run) | ✅ `transfers.create` | P |
| TR-2d | `POST /transfers` with `dry_run: true` (**dry run**) | as TR-2 | — | REQ, **must differ from the real create's key** | — | 201 `TransferRouteResponse {state: valid\|invalid, notes[]}` | ✅ `transfers.dryRun` | P |
| TR-3 | `GET /transfers/{t}` | path | — | — | — | 200 `TransferResponse` | ✅ `transfers.get` | P |
| TR-4 | `PUT /transfers/{t}` | body (all optional) | `amount`, `developer_fee`, `developer_fee_percent`, `return_instructions` | — | — | **201** (sic) `TransferResponse`. Only in `awaiting_funds`, except `return_instructions` | — | P |
| TR-5 | `DELETE /transfers/{t}` (cancel) | path | — | — | — | 200 **with no documented body**. The SDK must tolerate an empty body (Blinx: `BridgeTransfer \| undefined`). Only from `awaiting_funds` → `canceled` | ✅ `transfers.delete` | P |
| TR-6 | `POST /transfers/{t}/execute` | path, no body | — | REQ | — | 200 `TransferResponse` (executes a pending USDT trade) | — | P |
| TR-7 | `GET /transfers/pending` | — | CURSOR | — | CURSOR | 200 `{count,data:[TransferResponse]}` (transfers with pending USDT trades) | — | P |
| TR-8 | `GET /transfers/static_templates` | — | CURSOR | — | CURSOR | 200 `{count,data}` | — | **GAP**: defer together with CU-11. Static templates are created via `features.static_template` on TR-2, so listing them is a separate feature. Reachable via `Client.Do` |
| (CU-10) | `GET /customers/{c}/transfers` | see Customers table | | | | | — | P |

### 1.8 Liquidation Addresses (10)

LA `state` is an untyped string documented as `"active"` or `"deactivated"`. Drain `state`: `awaiting_funds, in_review, funds_received, payment_submitted, payment_processed, canceled, error, undeliverable, returned, refund_in_flight, refund_failed, refunded`.

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| LA-1 | `POST /customers/{c}/liquidation_addresses` | `chain` (`arbitrum, avalanche_c_chain, base, celo, ethereum, linea, optimism, polygon, solana, stellar, tempo, tron, xdc, evm`), `currency` (`usdb, usdc, usdt, usdl_linea, pyusd, eurc, all_supported`) | `external_account_id` / `bridge_wallet_id` / `prefunded_account_id` / `destination_address`, `destination_payment_rail`, `destination_currency`, `destination_{wire_message,sepa_reference,spei_reference,ach_reference,swift_reference,reference,blockchain_memo}`, `destination_swift_details`, `destination_charge_bearer`, `custom_developer_fee_percent`, `return_address`, `return_instructions`, `travel_rule_data` | REQ | — | **201** `LiquidationAddress` | — | P |
| LA-2 | `GET /customers/{c}/liquidation_addresses` | path | CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| LA-3 | `GET /liquidation_addresses` | — | CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| LA-4 | `GET /customers/{c}/liquidation_addresses/{la}` | path | — | — | — | 200 | — | P |
| LA-5 | `PUT /customers/{c}/liquidation_addresses/{la}` | body (all optional) | `destination{currency, payment_rail}`, `external_account_id`, `custom_developer_fee_percent`, `destination_*` references, `destination_swift_details`/`destination_charge_bearer` (nullable = reset), `return_address`, `return_instructions` | — | — | 200 | — | P |
| LA-6 | `GET /customers/{c}/liquidation_addresses/{la}/balances` **(deprecated)** | path | — | — | ENV (schema malformed) | 200 `{data: Balance}` per the spec, which is likely a list in practice | — | P. Mark `// Deprecated:` in godoc |
| LA-7 | `GET /customers/{c}/liquidation_addresses/{la}/drains` | path | `tx_hash`, `drain_id`, `updated_after_ms`, `updated_before_ms` + CURSOR | — | CURSOR | 200. The spec schema `{data: Drain}` is **malformed** (missing array). Treat it as `{count?, data:[Drain]}`. Sandbox must confirm | — | P |
| LA-8 | `GET /liquidation_addresses/drains` | — | as LA-7 | — | CURSOR | 200 `{count,data:[Drain]}` | — | P |
| LA-9 | `GET /liquidation_addresses/drains/pending` | — | `updated_after_ms`, `updated_before_ms` + CURSOR | — | CURSOR | 200 `{count,data:[Drain]}` | — | P |
| LA-10 | `POST /customers/{c}/liquidation_addresses/{la}/drains/{drainID}/execute` | path, no body | — | REQ | — | 200 `Drain` | — | P |

(10 rows. LA-6 is deprecated.)

### 1.9 Static Memos (6 + 1 GAP)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| SM-1 | `POST /customers/{c}/static_memos` | `source{currency: usd}`, `destination{currency, payment_rail, address}` | `source.payment_rail`, `destination.bridge_wallet_id`/`blockchain_memo`, `developer_fee_percent` | REQ | — | **200** `StaticMemo {id, developer_fee_percent, source_deposit_instructions, destination, created_at}` (no status field in the spec) | — | P |
| SM-2 | `GET /customers/{c}/static_memos` | path | `status` (`activated`,`deactivated`) + CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| SM-3 | `GET /static_memos` | — | `status` + CURSOR | — | CURSOR | 200 `{count,data}` | — | P |
| SM-4 | `GET /customers/{c}/static_memos/{sm}` | path | — | — | — | 200 | — | P |
| SM-5 | `PUT /customers/{c}/static_memos/{sm}` | body (all optional) | `destination`, `developer_fee_percent` | — | — | 200 | — | P |
| SM-6 | `GET /customers/{c}/static_memos/{sm}/history` | path | `deposit_id`, `deposit_ids[]`, `tx_hash`, `event_type` + CURSOR | — | CURSOR | 200 `{count,data:[StaticMemoEvent]}`. `type`: `funds_received, payment_submitted, payment_processed, in_review, refunded, refund_in_flight, refund_failed, account_update` | — | P |
| SM-7 | `GET /static_memos/history` | — | as SM-6 | — | CURSOR | 200 `{count,data}` | — | **GAP**: include it. It mirrors VA-9 and PROJECT already includes "global" lists for every other group |

There is no deactivate or delete endpoint for static memos.

### 1.10 Prefunded Accounts (3)

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| PA-1 | `GET /prefunded_accounts` | — | — | — | **ENV** (no cursor) | 200 `{data:[PrefundedAccount {id, available_balance, currency: usd, name}]}` | — | P |
| PA-2 | `GET /prefunded_accounts/{pa}` | path | — | — | — | 200 `PrefundedAccount` | — | P |
| PA-3 | `GET /prefunded_accounts/{pa}/history` | path | CURSOR | — | CURSOR (params declared) | The spec's 200 schema is a **single** `PrefundedAccountHistory` object, which is almost certainly a `{count,data:[…]}` list in practice. `type`: `funding`, `refunded transfer` (contains a space). Needs sandbox verification | — | P |

### 1.11 Exchange Rates (1)

| # | Method + path | Required request | Idem | Success response | Blinx | Scope |
|---|---------------|------------------|------|------------------|-------|-------|
| FX-1 | `GET /exchange_rates?from=&to=` | `from`, `to` (`brl, cop, eur, gbp, mxn, ngn, usd, usdt`; only USD<>X pairs supported) | — | 200 `{midmarket_rate, buy_rate, sell_rate (decimal strings), updated_at}`. Indicative only, refreshed about every 30 s, no quote lock | ✅ `exchangeRates.get` | P |

Note: Blinx builds this query with its *path* escaper `seg()`. The Go SDK should use `url.Values`.

### 1.12 Webhooks: management (8)

Webhook `status`: `active, disabled, deleted` (PUT accepts only `active`, `disabled`). New endpoints start **disabled**. At most **5** endpoints can be active or disabled at once. The URL can change only while the endpoint is disabled. **In the sandbox, endpoints can be created but no events are delivered.**

| # | Method + path | Required request | Notable optional | Idem | Page | Success response | Blinx | Scope |
|---|---------------|------------------|------------------|------|------|------------------|-------|-------|
| WH-1 | `POST /webhooks` | `url` (https), `event_epoch` (`webhook_creation`, `beginning_of_time`) | `event_categories[]` (`customer, kyc_link, liquidation_address.drain, static_memo.activity, transfer, virtual_account.activity, bridge_wallet.activity, card_account, card_transaction, card_withdrawal, posted_card_account_transaction, external_account, rfi`) | REQ | — | **201** `Webhook {id, url, status, public_key (PEM), event_categories}` | ✅ `webhooks.create` | P |
| WH-2 | `GET /webhooks` | — | — | — | **ENV** | 200 `{data:[Webhook]}` | ✅ `webhooks.list` | P |
| WH-3 | `PUT /webhooks/{wh}` | body (all optional) | `url`, `status`, `event_categories` | — | — | 200 `Webhook` | ✅ `webhooks.update` | P |
| WH-4 | `DELETE /webhooks/{wh}` | path | — | — | — | 200 `Webhook` (status `deleted`) | ✅ `webhooks.delete` | P |
| WH-5 | `GET /webhooks/{wh}/events` | path | — | — | **ENV** | 200 `{data:[WebhookEvent]}`: the next 10 upcoming events | — | P |
| WH-6 | `GET /webhooks/{wh}/logs` | path | — | — | ENV with `count` | 200 `{count,data:[{event_id, status, response_body, created_at}]}` (most recent deliveries) | ✅ `webhooks.logs` | P |
| WH-7 | `POST /webhooks/{wh}/send` | the spec marks body `{event_id}` optional, but it is required in practice | — | REQ | — | 200 `{message}` | ✅ `webhooks.send` | P |
| WH-8 | `GET /webhook_events` | — | `category` (filter enum differs from the subscription enum: it adds `liquidation_address`, `virtual_account`, `shift4_base_deposit`, `indexed_deposit` and omits `rfi`) + CURSOR | — | CURSOR | 200 `{count,data:[WebhookEvent]}`. Ascending by `event_sequence`, last 90 days only. Note the order is **opposite** to every other list | — | P |

There is **no `GET /webhooks/{id}`** in the spec. The community `@idh/bridge-sdk` invents one, so do not add it.

### 1.13 Webhooks: incoming (SDK-side, no endpoint)

| Item | Spec / docs fact |
|------|------------------|
| Header | `X-Webhook-Signature: t=<unix ms>,v0=<base64>` (Blinx accepts several `v0` values) |
| Algorithm | RSA PKCS#1 v1.5 over **SHA256(SHA256("<t>." + raw body))**. The Bridge docs now state this explicitly: "Go's `rsa.VerifyPKCS1v15` does not hash its input at all, so it needs the Step 2 digest hashed a *second* time before verifying." |
| Key | Per-endpoint PEM `public_key` from WH-1/WH-2. Rotation means holding a current and a next key (Blinx `loadBridgeWebhookPublicKeys`) |
| Replay | Bridge advises rejecting events older than "a few minutes, e.g. 10 minutes" with a 400. Each retry carries a fresh `t`. Bridge retries with backoff for up to 2 days |
| Envelope | `WebhookEvent {api_version ("v0"), event_id (use as dedupe key), event_sequence, event_developer_id, event_category, event_type, event_object_id, event_object_status, event_object (full resource), event_object_changes ({field: [old,new]}), event_created_at}` |
| **event_type mismatch** | The spec enum says `created, updated, updated.status_transitioned, deleted, canceled`. Real payloads in the docs are **`<category>.<mutation>`**, e.g. `transfer.updated.status_transitioned`, `liquidation_address.drain.created`. Parse by stripping the `event_category + "."` prefix, and never with a closed enum |
| Typed `event_object` by category | `transfer`→Transfer. `customer`→Customer. `kyc_link`→KycLink. `external_account` (docs typo `external_acccount`)→ExternalAccount. `liquidation_address.drain`→Drain. `virtual_account.activity`→VirtualAccountEvent. `static_memo.activity`→StaticMemoEvent. `bridge_wallet.activity`→WalletEvent. `card_*`/`rfi`→raw JSON (out of scope) |

### 1.14 Blinx cross-check

Every Blinx facade method maps to an inventory row:

| Blinx facade group | Methods | Inventory rows |
|--------------------|---------|----------------|
| customers (7) | get, list, simulateKycApproval, create, update, tosAcceptanceLink, createTosLink | CU-3, CU-2, CU-9, CU-1, CU-4, CU-7, CU-6 |
| kycLinks (2) | create, get | KL-1, KL-3 |
| externalAccounts (4) | create, list, get, verify | EA-1, EA-2, EA-4, EA-9 |
| associatedPersons (3) | list, create, update | AP-1, AP-2, AP-4 |
| wallets (5) | create, list, get, simulateDeposit, history | WA-1, WA-2, WA-4, WA-8 (undocumented), WA-7 |
| virtualAccounts (8) | create, list, get, deactivate, reactivate, history, historyAll, simulateDeposit | VA-1, VA-2, VA-4, VA-6, VA-7, VA-8, VA-9, VA-10 (undocumented) |
| transfers (5) | create, dryRun, get, list, delete | TR-2, TR-2d, TR-3, TR-1, TR-5 |
| webhooks (6) | create, update, list, logs, send, delete | WH-1, WH-3, WH-2, WH-6, WH-7, WH-4 |
| exchangeRates (1) | get | FX-1 |

That is 41 methods over 40 distinct endpoints (dry run shares `POST /transfers`). 38 endpoints are in the public spec and 2 (`simulate_deposit` ×2) are not. **Nothing Blinx uses is missing from PROJECT.md scope.**

**Totals:** 81 in-scope (P) rows, including the 2 undocumented simulate endpoints and the dry-run pseudo-op, plus 6 GAP rows (CU-11, TR-8, AP-6/7/8, SM-7). Recommendation: **include AP-6/7/8 and SM-7, defer CU-11 and TR-8** (static templates).

---

## 2. Feature Landscape (SDK-level)

### Table Stakes (Users Expect These)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| `bridge.New(apiKey, opts...)` with `WithSandbox()`, `WithHTTPClient()`, `WithUserAgent()`-style options | Every Go API client (stripe-go `stripe.NewClient`, sibling yellowcard-sdk) | LOW | No global state. stripe-go's legacy global `stripe.Key` is the anti-pattern |
| `Api-Key` auth plus sandbox/live host selection | API contract | LOW | Hosts: `https://api.sandbox.bridge.xyz/v0`, `https://api.bridge.xyz/v0` |
| Every call takes `context.Context` first | Go idiom for cancellation and deadlines | LOW | Callers rely on it in place of SDK retries |
| One method per endpoint, grouped by service (`client.Customers.Create`, …) for all §1 rows | Coverage is the product | MEDIUM (volume) | 81 methods (85 with the recommended GAPs). Services mirror doc groups (PROJECT constraint) |
| Typed request/response structs with Bridge's snake_case JSON tags | Type safety is the reason to use an SDK over `net/http` | HIGH (volume plus the oneOf variants) | Decoding must tolerate unknown fields and new enum values, because Bridge ships schema changes daily (see §0 diff) |
| Optional fields that can be omitted / null / set where the API needs it | PUT semantics ("any subset"). `middle_name` and LA `destination_swift_details` treat `null` as reset | MEDIUM | Pointer + `omitempty` for most fields. A small `Nullable[T]` only where the spec says `nullable` |
| Decimal amounts as strings (`Amount` type backed by a decimal library) | Money must not be a float. Bridge sends `"10.95"` | LOW | Marshal as a JSON string. Accept a JSON number when decoding, to be defensive |
| Idempotency-Key on every POST, required as a parameter | Bridge requires it on all POSTs (24 h window; a changed body under the same key is an error; reuse after 24 h is a 422) | LOW | Method signature `Create(ctx, params, idempotencyKey string)` or a field on the params struct. Refuse a blank key before any network call |
| Keyless allowlist for `verify` | The sandbox returns 422 if a key is sent | LOW | Hard-coded single path pattern |
| Cursor list params (`Limit`, `StartingAfter`, `EndingBefore`) and a `List[T]{Count, Data}` envelope | Every list endpoint | LOW | No `HasMore`: Bridge has none. Stop on an empty `data` |
| Typed errors: `*APIError{StatusCode, Code, Message, Source{Location, Key}}`, plus `*ValidationError` for client-side refusals | Callers branch on 4xx/409/422 | MEDIUM | Blinx saw `source.key` come back as an object (field→reason) and idempotency errors shaped `{error, message}` with no `code`. Decode all three shapes. Keep the raw body, truncated |
| Webhook signature verification `webhook.Verify(header, rawBody, keys, now, tolerance)` | Every payments SDK has one (stripe-go `ConstructEvent`). Bridge requires it | MEDIUM | The double-SHA256 trap is the main risk. Test it against a real captured delivery from Blinx |
| Typed status constants (`TransferState`, `KYCStatus`, `CustomerStatus`, `DrainState`, `VirtualAccountStatus`, `WebhookStatus`, event types) | Callers switch on states | LOW | Open string types (`type TransferState string`) so unknown values still decode |
| Sandbox simulate helpers (`SimulateKYCApproval`, wallet/VA `SimulateDeposit`) | Without them, end-to-end sandbox flows are impossible | LOW | Refuse synchronously on a live client. Godoc flags the undocumented ones |
| godoc on every exported symbol plus a runnable example per service | Open-source quality bar (PROJECT) | MEDIUM | Examples compile (`Example*` funcs) and need no credentials |
| No secrets in `%v`, errors or logs | Security constraint. Customer PII (tax ids, DOB, IBAN) flows through these types | MEDIUM | `String()`/`GoString()`/`Format` redaction on credential and PII-bearing types |

### Differentiators (Competitive Advantage)

There is no official Bridge SDK in any language, and no Go one at all. The bar is "hand-rolled `net/http`" and an unreliable community TypeScript SDK. The differentiators below follow from the Core Value: calls that actually work against the sandbox.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **Sandbox-verified behaviour baked in** (keyless verify, dry-run key separation, empty-body DELETE, 200-vs-201 tolerance, double-hash signatures, partial associated-person PUT) | This is what Blinx paid to learn. No other SDK encodes it | MEDIUM | Each quirk gets a regression test plus an opt-in sandbox test |
| **Opt-in sandbox integration test for every endpoint** (read and write gated separately via `.env.test`) | Proves the Core Value. The README coverage table can then say "verified" per endpoint | HIGH | Webhook delivery cannot be tested in the sandbox (Bridge sends no events there). Use `send` + `logs` only for the management surface, and the signed-fixture helper for incoming |
| **Key/host guard** (`sk-test` key ↔ sandbox host, refused before any network) | Prevents test keys hitting live and live keys hitting sandbox | LOW | The live prefix is unverified. `bridgerton` (Tempo's CLI) routes `sk-live-*` to production (LOW confidence). Guard only on "is `sk-test`" vs "is not" |
| **Dry run as a separate method with its own required key** (`Transfers.DryRun`) | Makes a dry-run/real key collision impossible to write by accident | LOW | Returns `TransferRoute{State: valid\|invalid, Notes}`, not a Transfer |
| **`iter.Seq2[T, error]` auto-pagination** (`client.Customers.ListAll(ctx, params)`) | Matches stripe-go v82.1+, which returns `iter.Seq2` from list methods. Idiomatic `for v, err := range` | MEDIUM | Generic helper over `CURSOR` lists only. Advance with `starting_after = last.id`. Honour `ctx`. Do not offer it on `ENV`/`ARRAY` lists. `/webhook_events` is ascending; the same cursor rule still applies |
| **Verifying `http.Handler`** (`webhook.NewHandler(keys, func(ctx, Event) error)`) | Drop-in receiver: reads the body under a size limit, verifies, checks staleness, answers 400 (stale or bad) / 200 / 500 | MEDIUM | Must read the raw body before any JSON decoding. Return 400 for stale events per Bridge's advice |
| **Typed event parsing** (`Event.Category`, a normalised `Event.Mutation`, `Event.Object()` decoded to Transfer / Customer / KycLink / Drain / VA event / StaticMemo event / Wallet event / ExternalAccount) | Saves every integrator from writing a category switch, and handles the `<category>.<mutation>` format the spec gets wrong | MEDIUM | Unknown category → raw JSON. `event_object_changes` stays as `map[string][2]json.RawMessage` |
| **Webhook test helpers** (`webhooktest.NewKey()`, `webhooktest.Sign(key, body, t)` → header) | stripe-go has `GenerateTestSignedPayload`. Callers can unit-test their handler without Bridge | LOW | Throwaway RSA-2048 key, same double-hash |
| **Public-key rotation** (verify against a list: current, next) | Rotating keys without downtime. Blinx already does it | LOW | Variadic keys |
| **`IsTerminal()` / `IsKnown()` on status types** | Callers stop polling correctly. Unknown states are flagged instead of silently mishandled | LOW | Transfer terminal set: `payment_processed, canceled, refunded, error, undeliverable, refund_failed` (`returned`, `missing_return_policy` and `in_review` are not terminal). Bridge's docs treat `error` as needing action, so decide explicitly whether it counts as terminal and document it |
| **`Client.Do` escape hatch** (method, path, query, body, idempotency key, out) that still enforces the host guard, idempotency rules and path validation | Reach `lists/*`, `api_keys/whoami`, static templates and new endpoints without forking. stripe-go has `rawrequest.Client.RawRequest` | LOW | Same transport as typed calls |
| **Path-segment validation** (refuse blank, `.`, `..`, then `url.PathEscape`) | Prevents id-driven path rewriting (Blinx WR-03) | LOW | Error message echoes no id |
| **Response body size limit** | Defends against an unbounded body | LOW | `io.LimitReader` plus a typed error when exceeded |
| **Rail-specific constructors for external accounts** (e.g. `bridge.USBankAccount{…}`, `bridge.IBANAccount{…}`, `bridge.SWIFTAccount{…}`) | The 9-way oneOf is the most error-prone request in the API | MEDIUM | Sealed interface `ExternalAccountInput` with one struct per `account_type`. The response is a single struct with optional nested rail objects (Blinx shape) |
| **Vendored spec plus a drift check** (`make spec-diff`, which fetches `latest.json` and diffs paths and in-scope schemas against the vendored copy) | Bridge republishes the spec daily (`Last-Modified` today), and the Blinx copy already drifted on 23 schemas. A cheap early warning | LOW | A script, not a runtime feature. Optional CI cron, never blocking |
| **Raw JSON retained on responses** (e.g. `resp.RawJSON()` or an `Extra` field) | Fields Bridge adds before the SDK models them stay reachable. Blinx used index signatures for the same reason | LOW–MEDIUM | stripe-go exposes `LastResponse.RawJSON`. Keep it simple: one unexported raw buffer per response struct with an accessor, or skip it if `Client.Do` is enough |

### Anti-Features (Commonly Requested, Often Problematic)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|-----------------|-------------|
| Automatic retries (stripe-go defaults to 2; `@idh/bridge-sdk` retries 429/5xx) | "Resilience" | A transport retry cannot know whether a money-moving write landed. Paired with auto keys it hides double-sends. PROJECT forbids it | Caller retries with the **same** idempotency key. Document a retry recipe in the README |
| Auto-generated idempotency keys (stripe-go "always added") | Convenience | A random key per call makes a caller's retry a *new* request. Blinx paid for this lesson | Required caller-supplied key. Optionally an exported deterministic helper `bridge.IdempotencyKey(op, ids...)` (Blinx `bridgeIdempotencyKey`) |
| Base-URL override (`@idh/bridge-sdk` `baseUrl`, yellowcard `WithBaseURL`) | Testing against mocks | Bypasses the key/host guard | Tests inject `*http.Client` with a custom `RoundTripper` |
| Full OpenAPI code generation (oapi-codegen, Speakeasy-style) | "Free" coverage | This spec has malformed list schemas (LA drains, LA balances, prefunded history), enums contradicted by real payloads (event_type, transfer state), undeclared keyless behaviour, status codes that vary (200/201) and 90+ customer KYB fields. Generated types would be wrong where it matters, and fixing them means editing generated code | Hand-written types guided by the vendored spec. Use the spec only for tests and the drift check |
| Closed enums that fail decoding on unknown values | "Type safety" | Bridge adds states without notice (`funds_below_threshold`, `rtp`, `ngn` all arrived in one release). A closed enum breaks production on the next deploy | Open string types plus constants plus `IsKnown()` |
| Inventing a `HasMore` / `has_more` field, or `webhooks.Get` (as `@idh/bridge-sdk` does) | Familiar from Stripe | Does not exist in Bridge's API | Empty-`data` stop condition. No Get for webhooks |
| Expandable fields (`AddExpand`) | stripe-go parity | Bridge has no `expand` parameter. Objects are returned in full | None needed |
| Built-in rate limiting, caching, request logging, telemetry | Production polish | Out of scope per PROJECT. Logging risks PII leaks. Telemetry (on by default in stripe-go) is unwelcome in a third-party SDK | `WithHTTPClient` lets callers add middleware |
| Multi-step "flow" helpers (OnboardBusiness, OnrampToWallet) | Faster integration | Encodes product policy (endorsements, ToS reliance) that differs per integrator. Hard to keep correct | Runnable examples per service showing the flows |
| A local mock server (stripe-mock-like) | Offline tests | Large maintenance cost. The behaviours that matter are only observable in the sandbox | `httptest` fixtures from sandbox captures plus opt-in sandbox tests |
| Cards, Plaid, dev fees, rewards, RFIs, travel rule, crypto return policies, batch settlement, fiat payout config, funds requests, lists, api_keys | "Complete coverage" | Not used by Blinx. Explicitly deferred in PROJECT | `Client.Do` |
| Polling helpers (`WaitForTransferState`) | Convenience | Hides time and cost, and conflicts with webhook-first guidance | `IsTerminal()` plus caller-owned loops, or webhooks |

---

## 3. Feature Dependencies

```
Foundations: transport + New/options + auth + host/key guard + path-segment validation
    ├──requires──> Typed errors (APIError / ValidationError)
    ├──requires──> Body size limit, redaction
    └──requires──> Idempotency rule enforcement (required on POST, KEYLESS allowlist, none on GET/PUT/DELETE)
                       └──used by──> every POST endpoint and Client.Do

Shared types: Amount (decimal), Timestamp (tolerant), List[T]{Count,Data}, ListParams, open enums
    └──required by──> every service

Customers ──> Associated Persons, KYC Links (customer id), External Accounts, Wallets,
              Virtual Accounts, Liquidation Addresses, Static Memos, Transfers (on_behalf_of)
External Accounts ──> Liquidation Addresses (external_account_id), Transfers (destination)
Wallets ──> Virtual Accounts / Static Memos / Liquidation Addresses (bridge_wallet_id), Transfers (source)
Prefunded Accounts ──> VA / LA destination (prefunded_account_id)
Customers.SimulateKYCApproval ──enables──> sandbox tests for everything that needs an approved customer
Wallets.SimulateDeposit / VirtualAccounts.SimulateDeposit ──enable──> sandbox tests for Transfers, history endpoints

iter.Seq2 auto-pagination ──requires──> List[T] + ListParams (cursor lists only)
Client.Do ──requires──> Foundations transport (must reuse it; no second code path)
Status helpers (IsTerminal) ──requires──> open enum types

Webhook verification (pure function) ──required by──> verifying http.Handler
Webhook test helpers (signing) ──required by──> handler tests (and is the only way to test incoming webhooks; sandbox sends none)
Typed event parsing ──requires──> response types for Transfer, Customer, KycLink, ExternalAccount, Drain, VA event, StaticMemo event, Wallet event
Webhooks management ──provides──> public_key PEM ──feeds──> verification key loading

Sandbox integration tests ──require──> each endpoint + simulate helpers + .env.test gating
```

### Dependency Notes

- **Every service requires Foundations and the shared types.** Build the transport, errors, idempotency, `Amount`, `List[T]` and the open-enum pattern first. Requirement jobs for services depend on them explicitly.
- **Typed event parsing requires the resource types.** Build it after the Transfers, Customers, KYC Links, External Accounts, Liquidation Addresses (Drain), Virtual Accounts (event), Static Memos (event) and Wallets (event) response types exist. Signature verification and the handler do not depend on them and can be built early.
- **Sandbox integration tests need the simulate helpers**, because most write flows need an approved customer and funded wallets. Put `SimulateKYCApproval` and `SimulateDeposit` in the earliest service phase.
- **The dry run conflicts with a shared idempotency key.** `DryRun` and `Create` must take separate keys. A test asserts the dry-run body carries `dry_run: true` and that the methods are distinct.
- **`Client.Do` conflicts with a base-URL override.** It must route through the same guarded transport.
- **Iterator and non-cursor lists:** `ListAll` exists only for CURSOR rows. AP-1, PA-1, WH-2, WH-5 and WH-6 return a plain `List[T]`.

---

## 4. MVP Definition

### Launch With (v0.1.0)

- [ ] Foundations: client, options, auth, host/key guard, typed errors, idempotency enforcement, path validation, body limit, redaction, `Amount`, `Timestamp`, `List[T]`
- [ ] Customers CU-1..CU-10 (with CU-9 simulate). Associated Persons AP-1..AP-5 (+AP-6..8 if accepted). KYC Links KL-1..KL-3
- [ ] External Accounts EA-1..EA-9 (9 rail variants, keyless verify)
- [ ] Wallets WA-1..WA-8. Virtual Accounts VA-1..VA-10
- [ ] Transfers TR-1..TR-7 + TR-2d + CU-10
- [ ] Liquidation Addresses LA-1..LA-10. Static Memos SM-1..SM-6 (+SM-7). Prefunded Accounts PA-1..PA-3. Exchange Rates FX-1
- [ ] Webhooks management WH-1..WH-8. Incoming: verify, handler, typed events, test helpers, key rotation
- [ ] `iter.Seq2` ListAll, `Client.Do`, status enums with `IsTerminal()`
- [ ] Opt-in sandbox tests for every endpoint. CI, examples, godoc, README coverage table, CHANGELOG, CONTRIBUTING

### Add After Validation (v0.x)

- [ ] Static templates (CU-11, TR-8): when a consumer uses `features.static_template`
- [ ] `make spec-diff` cron in CI: once the vendored spec is pinned
- [ ] Raw JSON accessor on responses: if users hit unmodelled fields often enough that `Client.Do` is not enough
- [ ] `lists/countries`, `lists/occupation_codes`, `api_keys/whoami`: on request

### Future Consideration (post v0.x)

- [ ] Cards, Plaid, developer fees, rewards, RFIs, travel rule, crypto return policies, batch settlements, fiat payout configuration, funds requests: separate product lines (PROJECT Out of Scope)
- [ ] v1.0.0 stability promise: after the remaining sections ship

---

## 5. Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Foundations (transport, guard, errors, idempotency, path validation) | HIGH | MEDIUM | P1 |
| Shared types (Amount, Timestamp, List[T], open enums) | HIGH | LOW | P1 |
| Blinx-used endpoints (40) | HIGH | MEDIUM | P1 |
| Remaining P-scope endpoints (~40) | MEDIUM | MEDIUM | P1 (PROJECT scope) |
| External account rail variants (9) | HIGH | MEDIUM | P1 |
| Webhook verify + test helpers | HIGH | LOW | P1 |
| Verifying `http.Handler` + typed events | HIGH | MEDIUM | P1 |
| Sandbox integration tests per endpoint | HIGH | HIGH | P1 (Core Value) |
| `iter.Seq2` ListAll | MEDIUM | LOW | P1 (PROJECT Extras) |
| `Client.Do` | MEDIUM | LOW | P1 (PROJECT Extras) |
| Status helpers `IsTerminal()` | MEDIUM | LOW | P1 (PROJECT Extras) |
| GAP: AP-6..8 top-level associated persons, SM-7 global memo history | LOW | LOW | P2 (recommend include) |
| Spec drift script | MEDIUM | LOW | P2 |
| Raw JSON accessor | LOW | LOW | P3 |
| Static templates (CU-11, TR-8) | LOW | LOW | P3 |

---

## 6. Competitor / Prior-Art Feature Analysis

| Feature | stripe-go (v82.1+, latest v87) | `@idh/bridge-sdk` (npm, TS, v1.0.1, 2025-12-17, community) | `bridgerton` (npm v0.7.0, Tempo, CLI + MCP) | Blinx TS facade (private) | **Our approach** |
|---------|------------------|------------------------------|-------------------------------|----------------------|------------------|
| Client construction | `stripe.NewClient(key)`, backends injectable | `new BridgeSDK({apiKey, baseUrl, retryConfig})` | Config file / env var | `new BridgeClient(key, {sandbox})` | `bridge.New(key, opts...)`, no base URL |
| Env selection | Key-based | `baseUrl` | **Key prefix: `sk-test-*` → sandbox, `sk-live-*` → prod** | Option + key/host guard | Option + guard (refuse on mismatch) |
| Pagination | `iter.Seq2` from list methods | Returns `has_more` (does not exist in Bridge's API) | CLI flags | Single page | Single page + `iter.Seq2` ListAll |
| Idempotency | Auto-added keys + auto retries | Optional `{idempotencyKey}` | Unknown | Required per POST, keyless allowlist | Required per POST, keyless allowlist, separate dry-run key |
| Retries | Default 2 network retries | Default 3 on 429/5xx | Unknown | None | **None** (documented recipe) |
| Webhook verification | `ConstructEvent` + `GenerateTestSignedPayload` | None | None | Double-hash verify, key rotation, staleness | Verify + handler + typed events + signer test helper + rotation |
| Escape hatch | `rawrequest.Client.RawRequest` | None | n/a | `http.get/post` | `Client.Do` (guarded) |
| Errors | Typed `*stripe.Error` | `BridgeNotFoundError`, `BridgeValidationError`, `BridgeRateLimitError`… | n/a | `BridgeApiError` with parsed envelope | `*APIError` (3 envelope shapes) + `*ValidationError` |
| Expand | `AddExpand` | n/a | n/a | n/a | Not applicable to Bridge |
| Accuracy vs real API | High | **Low**: documents `webhooks.get`, `enabled_events`, `wallets.drain`, transfers without `on_behalf_of` | Unknown | Sandbox-verified | Sandbox-verified per endpoint |
| Coverage | Full | Customers, EA, transfers, wallets, LA, webhooks, KYC (partial) | Broad CLI incl. static templates | 9 groups, 40 endpoints | 12 groups, 81 to 85 operations |

**Takeaway:** stripe-go sets the ergonomic bar (iterators, verified webhook helpers, raw escape hatch). We match it on those and deliberately diverge on retries and auto-idempotency, because Bridge moves money with no "safe retry" semantics beyond caller-owned keys. The Bridge ecosystem has no credible typed client, so correctness against the sandbox is the differentiator.

---

## 7. Spec quirks the requirements must encode

These are recorded here so each one becomes an explicit acceptance criterion. PITFALLS.md should expand on them.

1. **Success codes vary.** Creates return 201 (customers, AP, EA, wallets, LA, transfers, webhooks, tos_links), but 200 for KYC links, virtual accounts and static memos. `PUT /transfers` returns 201. Accept any 2xx.
2. **Empty-body success:** `DELETE /transfers/{id}` documents no body.
3. **Malformed list schemas:** LA drains (LA-7), LA balances (LA-6), prefunded history (PA-3). Model these as lists and confirm in the sandbox.
4. **Non-cursor lists:** AP-1, PA-1, WH-2, WH-5, WH-6. **Bare array:** WA-6. **Ascending order:** WH-8.
5. **Enum drift:** transfer state (3 different sources), `event_type` format, VA event filter vs response enums, webhook category filter vs subscription enums. All of them must be open types.
6. **Keyless verify plus 409 on repeat.** Undocumented sandbox `simulate_deposit` ×2.
7. **Simulate KYC approval response** is `{success, customer_id, kyc_status, message}`, not a Customer.
8. **Associated-person PUT:** the spec requires the full object, the sandbox accepts a partial one. Make every field optional on the update type.
9. **Webhooks:** created disabled, max 5, URL changeable only while disabled, **no event delivery in the sandbox**.
10. **Idempotency semantics:** 24 h window, a body mismatch under the same key is an error, reuse after 24 h is a 422. The Bridge idempotency doc's example uses `/v1/customers`, which is a doc bug (the API is `/v0`).
11. `limit` defaults to **10** (max 100). `ListAll` should send `limit=100` explicitly.

---

## Sources

- Bridge OpenAPI spec (official, HIGH): https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json, linked from https://apidocs.bridge.xyz/llms.txt
- Bridge docs (official, HIGH): webhook signature https://apidocs.bridge.xyz/platform/additional-information/webhooks/signature.md. Event structure https://apidocs.bridge.xyz/platform/additional-information/webhooks/structure.md. Webhooks overview https://apidocs.bridge.xyz/platform/additional-information/webhooks/overview.md. Idempotency https://apidocs.bridge.xyz/api-reference/introduction/idempotence.md. Pagination https://apidocs.bridge.xyz/api-reference/pagination.md. Transfer states https://apidocs.bridge.xyz/platform/orchestration/transfers/transfer-states.md
- Local Blinx reference (HIGH, sandbox-verified comments): `/Users/massi/Projects/blinx/service/src/services/transfers/bridge/remote-client/index.ts`, `types.ts`, `client.ts`, `../webhooks/signature.ts`. `/Users/massi/Projects/blinx/service/docs/bridge/openapi.json`
- stripe-go README (MEDIUM): https://github.com/stripe/stripe-go. pkg.go.dev webhook package: https://pkg.go.dev/github.com/stripe/stripe-go/v82/webhook. v82.1.0 release notes (iter.Seq2): https://newreleases.io/project/github/stripe/stripe-go/release/v82.1.0
- Community SDKs (LOW–MEDIUM; npm registry metadata read directly): `@idh/bridge-sdk` https://registry.npmjs.org/@idh%2Fbridge-sdk. `bridgerton` https://registry.npmjs.org/bridgerton (repo github.com/tempoxyz/bridgerton). PHP `lsparagino/bridgesdk` (https://packagist.org/packages/lsparagino/bridgesdk) was referenced in search results but its metadata could not be retrieved. No official Bridge SDK found on npm, PyPI or pkg.go.dev (web search, LOW)
- Sibling conventions: `/Users/massi/Projects/ambulando/yellowcard-sdk` (options, client `Do`, sandbox gating, redaction)

---
*Feature research for: Go client SDK for the Bridge stablecoin API*
*Researched: 2026-12-01*
