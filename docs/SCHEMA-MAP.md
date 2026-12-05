# Schema map

This file maps every in-scope Bridge operation to its place in the SDK. It is
the single source of in-scope operations: `internal/schemamap.Parse` reads the
operations table for the SDK's tests and for the spec drift tool
(`go run ./internal/cmd/specdrift`, D-13, D-15). The spec it refers to is the
vendored `spec/bridge-openapi.json`, pinned in `spec/README.md`.

A job updates its row when a method name changes.

## Table grammar

The operations table is machine-parsed. Keep this format stable.

- The table sits between two marker lines, `<!-- schemamap:operations:begin -->`
  and `<!-- schemamap:operations:end -->`, each on a line of its own. Nothing
  but the table goes between them: one header row, one `|---|` separator row,
  then one row per operation.
- The columns, in this order, are
  `Row | Requirement | Method | Path | Spec component | Go package | Go method | Blinx | Spec status`.
- **Row** is the inventory id from `.planning/research/FEATURES.md` §1 and
  matches `^[A-Z]+-[0-9]+[a-z]?$`. Row ids are unique.
- **Requirement** is the v1 requirement id in `.planning/REQUIREMENTS.md`.
- **Method** is one of `GET`, `POST`, `PUT`, `DELETE`.
- **Path** is the spec's exact template text in backticks, starting with `/`
  and without the `/v0` prefix, so that `paths[Path][lower(Method)]` resolves
  in the vendored spec. Method plus Path is unique, except for a `pseudo` row.
- **Spec component** is `<request schema> → <response schema>`, using the
  spec's component names. `Name` is a `$ref` to `#/components/schemas/Name`.
  `[]Name` is an inline array of it. `oneOf(A, B)` and `allOf(A, inline)` are
  inline combinations. `inline` is an inline schema, and
  `inline (data: []Name)` an inline list envelope whose `data` holds `Name`
  items. `—` means no body. An `undocumented` row holds `—` alone.
- **Go package** is one of the 12 service packages. **Go method** is the
  `Service` method. `List / All` names a cursor list: the page method and its
  `All` iterator.
- **Blinx** is the Blinx facade method the operation backs, or `—`.
- **Spec status** is one of:
  - `documented`: the operation is in the vendored spec.
  - `undocumented`: absent from the spec by design (the sandbox
    `simulate_deposit` routes). The drift tool skips it.
  - `pseudo`: the transfer dry run, which shares `POST /transfers` with the
    real create.
- No cell contains `|`. An empty cell holds `—`.

## Operations

<!-- schemamap:operations:begin -->
| Row | Requirement | Method | Path | Spec component | Go package | Go method | Blinx | Spec status |
|---|---|---|---|---|---|---|---|---|
| FX-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |
| CU-1 | CUS-01 | POST | `/customers` | oneOf(CreateIndividualCustomerPayload, CreateBusinessCustomerPayload) → Customer | customers | Create | customers.create | documented |
| CU-2 | CUS-03 | GET | `/customers` | — → inline (data: []Customer) | customers | List / All | customers.list | documented |
| CU-3 | CUS-02 | GET | `/customers/{customerID}` | — → Customer | customers | Get | customers.get | documented |
| CU-4 | CUS-04 | PUT | `/customers/{customerID}` | oneOf(UpdateIndividualCustomerPayload, UpdateBusinessCustomerPayload) → Customer | customers | Update | customers.update | documented |
| CU-5 | CUS-05 | DELETE | `/customers/{customerID}` | — → Customer | customers | Delete | — | documented |
| CU-6 | CUS-06 | POST | `/customers/tos_links` | — → inline | customers | CreateTosLink | customers.createTosLink | documented |
| CU-7 | CUS-06 | GET | `/customers/{customerID}/tos_acceptance_link` | — → inline | customers | GetTosAcceptanceLink | customers.tosAcceptanceLink | documented |
| CU-8 | CUS-07 | GET | `/customers/{customerID}/kyc_link` | — → inline | customers | GetKYCLink | — | documented |
| CU-9 | CUS-08 | POST | `/customers/{customerID}/simulate_kyc_approval` | — → SimulateKycApprovalResponse | customers | SimulateKYCApproval | customers.simulateKycApproval | documented |
| AP-1 | APR-01 | GET | `/customers/{customerID}/associated_persons` | — → inline (data: []AssociatedPersonResponse) | associatedpersons | List | associatedPersons.list | documented |
| AP-2 | APR-02 | POST | `/customers/{customerID}/associated_persons` | AssociatedPerson → AssociatedPersonResponse | associatedpersons | Create | associatedPersons.create | documented |
| AP-3 | APR-03 | GET | `/customers/{customerID}/associated_persons/{associatedPersonID}` | — → AssociatedPersonResponse | associatedpersons | Get | — | documented |
| AP-4 | APR-04 | PUT | `/customers/{customerID}/associated_persons/{associatedPersonID}` | AssociatedPerson → AssociatedPersonResponse | associatedpersons | Update | associatedPersons.update | documented |
| AP-5 | APR-05 | DELETE | `/customers/{customerID}/associated_persons/{associatedPersonID}` | — → AssociatedPersonResponse | associatedpersons | Delete | — | documented |
| AP-6 | APR-03 | GET | `/associated_persons/{associatedPersonID}` | — → AssociatedPersonResponse | associatedpersons | GetByID | — | documented |
| AP-7 | APR-04 | PUT | `/associated_persons/{associatedPersonID}` | AssociatedPerson → AssociatedPersonResponse | associatedpersons | UpdateByID | — | documented |
| AP-8 | APR-05 | DELETE | `/associated_persons/{associatedPersonID}` | — → AssociatedPersonResponse | associatedpersons | DeleteByID | — | documented |
| KL-1 | KYC-01 | POST | `/kyc_links` | CreateKycLinks → IndividualKycLinkResponse | kyclinks | Create | kycLinks.create | documented |
| KL-2 | KYC-03 | GET | `/kyc_links` | — → inline (data: []IndividualKycLinkResponse) | kyclinks | List / All | — | documented |
| KL-3 | KYC-02 | GET | `/kyc_links/{kycLinkID}` | — → IndividualKycLinkResponse | kyclinks | Get | kycLinks.get | documented |
| EA-1 | EXT-01 | POST | `/customers/{customerID}/external_accounts` | CreateExternalAccountInput → ExternalAccountResponse | externalaccounts | Create | externalAccounts.create | documented |
| EA-2 | EXT-03 | GET | `/customers/{customerID}/external_accounts` | — → inline (data: []ExternalAccountResponse) | externalaccounts | List / All | externalAccounts.list | documented |
| EA-3 | EXT-03 | GET | `/external_accounts` | — → inline (data: []ExternalAccountResponse) | externalaccounts | ListAcrossCustomers / AllAcrossCustomers | — | documented |
| EA-4 | EXT-02 | GET | `/customers/{customerID}/external_accounts/{externalAccountID}` | — → ExternalAccountResponse | externalaccounts | Get | externalAccounts.get | documented |
| EA-5 | EXT-04 | PUT | `/customers/{customerID}/external_accounts/{externalAccountID}` | UpdateExternalAccountInput → ExternalAccountResponse | externalaccounts | Update | — | documented |
| EA-6 | EXT-05 | DELETE | `/customers/{customerID}/external_accounts/{externalAccountID}` | — → ExternalAccountResponse | externalaccounts | Delete | — | documented |
| EA-7 | EXT-06 | POST | `/customers/{customerID}/external_accounts/{externalAccountID}/deactivate` | — → ExternalAccountResponse | externalaccounts | Deactivate | — | documented |
| EA-8 | EXT-06 | POST | `/customers/{customerID}/external_accounts/{externalAccountID}/reactivate` | — → ExternalAccountResponse | externalaccounts | Reactivate | — | documented |
| EA-9 | EXT-07 | POST | `/customers/{customerID}/external_accounts/{externalAccountID}/verify` | — → inline | externalaccounts | Verify | externalAccounts.verify | documented |
| WA-1 | WAL-01 | POST | `/customers/{customerID}/wallets` | CreateBridgeWallet → CreateBridgeWalletResponse | wallets | Create | wallets.create | documented |
| WA-2 | WAL-03 | GET | `/customers/{customerID}/wallets` | — → BridgeWalletsList | wallets | List / All | wallets.list | documented |
| WA-3 | WAL-03 | GET | `/wallets` | — → BridgeWalletsList | wallets | ListAcrossCustomers / AllAcrossCustomers | — | documented |
| WA-4 | WAL-02 | GET | `/customers/{customerID}/wallets/{bridgeWalletID}` | — → BridgeWalletWithBalances | wallets | Get | wallets.get | documented |
| WA-5 | WAL-02 | GET | `/wallets/{bridgeWalletID}` | — → BridgeWalletWithBalances | wallets | GetByID | — | documented |
| WA-6 | WAL-04 | GET | `/wallets/total_balances` | — → []BridgeWalletTotalBalance | wallets | GetTotalBalances | — | documented |
| WA-7 | WAL-05 | GET | `/wallets/{bridgeWalletID}/history` | — → inline (data: []BridgeWalletEventResponse) | wallets | ListHistory / AllHistory | wallets.history | documented |
| WA-8 | WAL-06 | POST | `/customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit` | — | wallets | SimulateDeposit | wallets.simulateDeposit | undocumented |
| VA-1 | VAC-01 | POST | `/customers/{customerID}/virtual_accounts` | CreateVirtualAccount → VirtualAccountResponse | virtualaccounts | Create | virtualAccounts.create | documented |
| VA-2 | VAC-03 | GET | `/customers/{customerID}/virtual_accounts` | — → inline (data: []VirtualAccountResponse) | virtualaccounts | List / All | virtualAccounts.list | documented |
| VA-3 | VAC-03 | GET | `/virtual_accounts` | — → inline (data: []VirtualAccountResponse) | virtualaccounts | ListAcrossCustomers / AllAcrossCustomers | — | documented |
| VA-4 | VAC-02 | GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}` | — → VirtualAccountResponse | virtualaccounts | Get | virtualAccounts.get | documented |
| VA-5 | VAC-04 | PUT | `/customers/{customerID}/virtual_accounts/{virtualAccountID}` | UpdateVirtualAccount → VirtualAccountResponse | virtualaccounts | Update | — | documented |
| VA-6 | VAC-05 | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate` | — → allOf(VirtualAccountResponse, inline) | virtualaccounts | Deactivate | virtualAccounts.deactivate | documented |
| VA-7 | VAC-05 | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate` | — → VirtualAccountResponse | virtualaccounts | Reactivate | virtualAccounts.reactivate | documented |
| VA-8 | VAC-06 | GET | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/history` | — → inline (data: []VirtualAccountEvent) | virtualaccounts | ListHistory / AllHistory | virtualAccounts.history | documented |
| VA-9 | VAC-07 | GET | `/virtual_accounts/history` | — → inline (data: []VirtualAccountEvent) | virtualaccounts | ListHistoryAcrossCustomers / AllHistoryAcrossCustomers | virtualAccounts.historyAll | documented |
| VA-10 | VAC-08 | POST | `/customers/{customerID}/virtual_accounts/{virtualAccountID}/simulate_deposit` | — | virtualaccounts | SimulateDeposit | virtualAccounts.simulateDeposit | undocumented |
| TR-1 | TRF-04 | GET | `/transfers` | — → inline (data: []TransferResponse) | transfers | List / All | transfers.list | documented |
| TR-2 | TRF-01 | POST | `/transfers` | TransferRequest → oneOf(TransferResponse, TransferRouteResponse) | transfers | Create | transfers.create | documented |
| TR-2d | TRF-02 | POST | `/transfers` | TransferRequest → oneOf(TransferResponse, TransferRouteResponse) | transfers | DryRun | transfers.dryRun | pseudo |
| TR-3 | TRF-03 | GET | `/transfers/{transferID}` | — → TransferResponse | transfers | Get | transfers.get | documented |
| TR-4 | TRF-06 | PUT | `/transfers/{transferID}` | TransferUpdateRequest → TransferResponse | transfers | Update | — | documented |
| TR-5 | TRF-07 | DELETE | `/transfers/{transferID}` | — → — | transfers | Delete | transfers.delete | documented |
| TR-6 | TRF-08 | POST | `/transfers/{transferID}/execute` | — → TransferResponse | transfers | Execute | — | documented |
| TR-7 | TRF-09 | GET | `/transfers/pending` | — → inline (data: []TransferResponse) | transfers | ListPending / AllPending | — | documented |
| CU-10 | TRF-05 | GET | `/customers/{customerID}/transfers` | — → inline (data: []TransferResponse) | transfers | ListForCustomer / AllForCustomer | — | documented |
| LA-1 | LIQ-01 | POST | `/customers/{customerID}/liquidation_addresses` | CreateLiquidationAddress → CreateLiquidationAddressResponse | liquidationaddresses | Create | — | documented |
| LA-2 | LIQ-03 | GET | `/customers/{customerID}/liquidation_addresses` | — → inline (data: []LiquidationAddress) | liquidationaddresses | List / All | — | documented |
| LA-3 | LIQ-03 | GET | `/liquidation_addresses` | — → inline (data: []LiquidationAddress) | liquidationaddresses | ListAcrossCustomers / AllAcrossCustomers | — | documented |
| LA-4 | LIQ-02 | GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}` | — → LiquidationAddress | liquidationaddresses | Get | — | documented |
| LA-5 | LIQ-04 | PUT | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}` | UpdateLiquidationAddress → LiquidationAddress | liquidationaddresses | Update | — | documented |
| LA-6 | LIQ-05 | GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/balances` | — → inline (data: Balance) | liquidationaddresses | GetBalances | — | documented |
| LA-7 | LIQ-06 | GET | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains` | — → inline (data: Drain) | liquidationaddresses | ListDrains / AllDrains | — | documented |
| LA-8 | LIQ-07 | GET | `/liquidation_addresses/drains` | — → inline (data: []Drain) | liquidationaddresses | ListDrainsAcrossCustomers / AllDrainsAcrossCustomers | — | documented |
| LA-9 | LIQ-07 | GET | `/liquidation_addresses/drains/pending` | — → inline (data: []Drain) | liquidationaddresses | ListPendingDrains / AllPendingDrains | — | documented |
| LA-10 | LIQ-08 | POST | `/customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute` | — → Drain | liquidationaddresses | ExecuteDrain | — | documented |
| SM-1 | MEM-01 | POST | `/customers/{customerID}/static_memos` | CreateStaticMemo → StaticMemoResponse | staticmemos | Create | — | documented |
| SM-2 | MEM-03 | GET | `/customers/{customerID}/static_memos` | — → inline (data: []StaticMemoResponse) | staticmemos | List / All | — | documented |
| SM-3 | MEM-03 | GET | `/static_memos` | — → inline (data: []StaticMemoResponse) | staticmemos | ListAcrossCustomers / AllAcrossCustomers | — | documented |
| SM-4 | MEM-02 | GET | `/customers/{customerID}/static_memos/{staticMemoID}` | — → StaticMemoResponse | staticmemos | Get | — | documented |
| SM-5 | MEM-04 | PUT | `/customers/{customerID}/static_memos/{staticMemoID}` | UpdateStaticMemo → StaticMemoResponse | staticmemos | Update | — | documented |
| SM-6 | MEM-05 | GET | `/customers/{customerID}/static_memos/{staticMemoID}/history` | — → inline (data: []StaticMemoEvent) | staticmemos | ListHistory / AllHistory | — | documented |
| SM-7 | MEM-05 | GET | `/static_memos/history` | — → inline (data: []StaticMemoEvent) | staticmemos | ListHistoryAcrossCustomers / AllHistoryAcrossCustomers | — | documented |
| PA-1 | PFA-01 | GET | `/prefunded_accounts` | — → inline (data: []PrefundedAccount) | prefundedaccounts | List | — | documented |
| PA-2 | PFA-02 | GET | `/prefunded_accounts/{prefundedAccountID}` | — → PrefundedAccount | prefundedaccounts | Get | — | documented |
| PA-3 | PFA-03 | GET | `/prefunded_accounts/{prefundedAccountID}/history` | — → PrefundedAccountHistory | prefundedaccounts | ListHistory / AllHistory | — | documented |
| WH-1 | WHM-01 | POST | `/webhooks` | CreateWebhook → Webhook | webhooks | Create | webhooks.create | documented |
| WH-2 | WHM-02 | GET | `/webhooks` | — → inline (data: []Webhook) | webhooks | List | webhooks.list | documented |
| WH-3 | WHM-03 | PUT | `/webhooks/{webhookID}` | PutWebhookPayload → Webhook | webhooks | Update | webhooks.update | documented |
| WH-4 | WHM-04 | DELETE | `/webhooks/{webhookID}` | — → Webhook | webhooks | Delete | webhooks.delete | documented |
| WH-5 | WHM-05 | GET | `/webhooks/{webhookID}/events` | — → inline (data: []WebhookEvent) | webhooks | ListUpcomingEvents | — | documented |
| WH-6 | WHM-05 | GET | `/webhooks/{webhookID}/logs` | — → inline (data: []WebhookEventDeliveryLog) | webhooks | ListLogs | webhooks.logs | documented |
| WH-7 | WHM-06 | POST | `/webhooks/{webhookID}/send` | SendWebhookPayload → inline | webhooks | Send | webhooks.send | documented |
| WH-8 | WHM-07 | GET | `/webhook_events` | — → inline (data: []WebhookEvent) | webhooks | ListEvents / AllEvents | — | documented |
<!-- schemamap:operations:end -->

## Shared types

Spec schemas that more than one SDK package uses, and the Go type each maps
to. SDK packages are computed through the operations table: the packages whose
operations reach the schema through their `$ref` closure. Go home is `shared`
when two or more SDK packages use the type, otherwise that single package. The
currency, chain, payment-rail, endorsement and address schemas are grouped
into one `shared` type each, whose constants are the union of the rows'
values. Go type cells are plain text.

<!-- schemamap:shared-types:begin -->
| Spec schema | Go type | Go home | SDK packages | Notes |
|---|---|---|---|---|
| GET /exchange_rates inline from, to enum | shared.Currency | shared | exchangerates | brl, cop, eur, gbp, mxn, ngn, usd, usdt |
| CryptoCurrency | shared.Currency | shared | liquidationaddresses, staticmemos, transfers, virtualaccounts | usdb, usdc, usdt, usdl_linea, pyusd, eurc |
| Currency | shared.Currency | shared | liquidationaddresses, staticmemos, virtualaccounts, wallets | ousd, path_usd, usdb, usdc, usdt, usdl_linea, usd, pyusd |
| FiatCurrency | shared.Currency | shared | prefundedaccounts, staticmemos | usd |
| EuroInclusiveCurrency | shared.Currency | shared | liquidationaddresses, transfers | brl, cop, eur, eurc, gbp, mxn, ousd, path_usd, pyusd, usd, usdb, usdc, usdt, usdl_linea |
| EuroInclusiveFiatCurrency | shared.Currency | shared | transfers, virtualaccounts | usd, eur, mxn, brl, cop, gbp |
| OfframpChain | shared.Chain | shared | staticmemos, transfers, virtualaccounts | arbitrum, avalanche_c_chain, base, celo, ethereum, linea, optimism, polygon, solana, stellar, tempo, tron, xdc |
| PaymentRail | shared.PaymentRail | shared | liquidationaddresses, staticmemos | ach, wire, ach_push, ach_same_day, arbitrum, avalanche_c_chain, base, bre_b, co_bank_transfer, celo, ethereum, optimism, pix, polygon, solana, spei, stellar, tempo |
| SepaSwiftInclusivePaymentRail | shared.PaymentRail | shared | liquidationaddresses, transfers | ach, wire, ach_push, ach_same_day, arbitrum, avalanche_c_chain, base, bre_b, co_bank_transfer, celo, ethereum, faster_payments, fiat_deposit_return, linea, optimism, pix, polygon, sepa, solana, spei, stellar, swift, tempo, tron, xdc |
| TransferSourcePaymentRail | shared.PaymentRail | shared | transfers | ach, wire, ach_push, ach_same_day, fednow, arbitrum, avalanche_c_chain, base, bre_b, co_bank_transfer, bridge_wallet, celo, ethereum, faster_payments, linea, optimism, pix, polygon, sepa, solana, spei, stellar, swift, tempo, tron, xdc |
| OnrampSourceDepositPaymentRail | shared.PaymentRail | shared | transfers | ach_push, bre_b, co_bank_transfer, faster_payments, fednow, pix, sepa, spei, swift, wire |
| SepaSwiftInclusiveOfframpPaymentRail | shared.PaymentRail | shared | transfers | ach, wire, ach_push, ach_same_day, fednow, arbitrum, avalanche_c_chain, base, bre_b, co_bank_transfer, celo, ethereum, fiat_deposit_return, linea, optimism, polygon, sepa, solana, spei, stellar, swift, tempo, tron, xdc |
| EndorsementType | shared.Endorsement | shared | customers, kyclinks | base, cards, cop, faster_payments, pix, pix_onramp, pix_offramp, sepa, spei |
| Address | shared.Address | shared | externalaccounts | Object: street_line_1, street_line_2, city, state, postal_code, country. See the spec schema |
| ExternalAccountAddress | shared.Address | shared | externalaccounts | Object: street_line_1, street_line_2, city, state, postal_code, country. See the spec schema |
| Address2025WinterRefresh | shared.Address | shared | associatedpersons, customers | Object: street_line_1, street_line_2, city, subdivision, postal_code, country. See the spec schema |
| TravelRuleAddress | shared.Address | shared | liquidationaddresses, transfers, virtualaccounts | Object: street_line_1, street_line_2, city, state, postal_code, country. See the spec schema |
| TransferState | transfers.TransferState | transfers | transfers | awaiting_funds, in_review, funds_received, payment_submitted, payment_processed, canceled, undeliverable, returned, refund_in_flight, refund_failed, refunded |
| ChargeBearer | shared.ChargeBearer | shared | liquidationaddresses, transfers, virtualaccounts | our, sha, ben |
| TravelRuleWalletType | shared.TravelRuleWalletType | shared | liquidationaddresses, transfers, virtualaccounts | hosted, external, self_custodied |
| PaymentScheme | shared.PaymentScheme | shared | transfers, virtualaccounts | sepa_credit, sepa_instant |
| TransferRailReferenceType | shared.TransferRailReferenceType | shared | staticmemos, transfers, virtualaccounts | trace_number, imad, end_to_end_id, transaction_reference |
| CoBankTransferDocumentType | shared.CoBankTransferDocumentType | shared | externalaccounts, transfers | cc, ce, nit, rut, pa, ppt, ti, rc, te, die, nd |
| VirtualAccountActivationStatus | shared.VirtualAccountActivationStatus | shared | staticmemos, virtualaccounts | activated, deactivated |
| KycStatus | shared.KYCStatus | shared | customers, kyclinks | not_started, incomplete, awaiting_questionnaire, awaiting_ubo, under_review, approved, rejected, paused, offboarded, deposits_restricted |
| IdentifyingInformation | shared.IdentifyingInformation | shared | associatedpersons, customers, liquidationaddresses, transfers, virtualaccounts | Object: type, issuing_country, number, description, expiration, image_front, image_back. See the spec schema |
| IndividualDocuments | shared.Document | shared | associatedpersons, customers | Object: purposes, file, description. See the spec schema |
| BusinessDocuments | shared.Document | shared | customers | Object: purposes, file, description. See the spec schema |
| PlaceOfBirthInput | shared.PlaceOfBirth | shared | associatedpersons, customers, liquidationaddresses, transfers, virtualaccounts | Object: country, city. See the spec schema |
| IdentifyingInformation inline type enum | shared.IdentificationType | shared | associatedpersons, customers, liquidationaddresses, transfers, virtualaccounts | drivers_license, matriculate_id, military_id, national_id, passport, permanent_residency_id, state_or_provincial_id, visa, abn, acn, ahv, ak, aom, arbn, avs, bc, bce, bin, bir, bp, brn, bsn, bvn, cc, cdi, cedula_juridica, cf, cif, cin, cipc, cn, cnp, cnpj, cpf, cpr, crc, crib, crn, cro, cui, cuil, curp, cuit, cvr, edrpou, ein, embg, emirates_id, en, fin, fn, gstin, gui, hetu, hkid, hn, ic, ico, id, id_broj, idno, idnp, idnr, if, iin, ik, inn, ird, itin, itr, iva, jmbg, kbo, kvk, matricule, mf, mn, ms, mst, nic, nicn, nie, nif, nin, nino, nip, nipc, nipt, nit, npwp, nric, nrn, nrt, ntn, nuit, nzbn, oib, orgnr, other, pan, partita_iva, pesel, pib, pin, pk, ppsn, qid, rc, regon, rfc, ricn, rif, rn, rnc, rnokpp, rp, rrn, rtn, ruc, rut, si, sin, siren, siret, spi, ssm, ssn, steuer_id, strn, tckn, tfn, tin, tpin, trn, ucn, uen, uic, uid, usc, ust_idnr, utr, vat, vkn, voen, y_tunnus |
| IndividualDocuments inline purposes enum | shared.DocumentPurpose | shared | associatedpersons, customers | proof_of_account_purpose, proof_of_address, proof_of_individual_name_change, proof_of_relationship, proof_of_source_of_funds, proof_of_source_of_wealth, proof_of_tax_identification, other |
| BusinessDocuments inline purposes enum | shared.DocumentPurpose | shared | customers | aml_comfort_letter, business_formation, directors_registry, e_signature_certificate, evidence_of_good_standing, flow_of_funds, marketing_materials, ownership_chart, ownership_information, proof_of_account_purpose, proof_of_address, proof_of_entity_name_change, proof_of_nature_of_business, proof_of_signatory_authority, proof_of_source_of_funds, proof_of_source_of_wealth, proof_of_tax_identification, shareholder_register, other |
| BridgeWalletChain | shared.Chain | shared | wallets | arbitrum, base, ethereum, linea, monad, optimism, polygon, solana, stellar, tempo, tron, xdc |
| VirtualAccountEventPaymentRails | shared.PaymentRail | shared | virtualaccounts | ach_push, bre_b, faster_payments, fednow, pix, rtp, sepa, spei, wire |
| VirtualAccountSourcePaymentRails | shared.PaymentRail | shared | virtualaccounts | ach_push, bre_b, faster_payments, pix, sepa, spei, wire |
| VirtualAccountDestination prefunded_account_id description | shared.PaymentRail | shared | virtualaccounts | prefunded |
| Receipt | shared.Receipt | shared | transfers, virtualaccounts | Object: initial_amount, developer_fee, exchange_fee, subtotal_amount, pre_conversion_subtotal_amount, converted_amount, remaining_prefunded_balance, gas_fee, final_amount, each with its *_currency, mid_market_rate, developer_exchange_fee, exchange_rate, source_tx_hash, destination_tx_hash, url, bank_details. See the spec schema |
| DeveloperRejectionDetails | shared.DeveloperRejection | shared | staticmemos, transfers, virtualaccounts | Object: transfer_id, reference. See the spec schema |
| TransferRailReference | shared.TransferRailReference | shared | staticmemos, transfers, virtualaccounts | Object: reference_id, reference_type. See the spec schema |
<!-- schemamap:shared-types:end -->
