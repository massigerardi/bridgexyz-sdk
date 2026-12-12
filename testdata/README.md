# Test fixtures

Literal JSON fixtures that `internal/fakeserver` serves to offline tests. A
route names its fixture by a path relative to this folder.

## Folders

- `spec/<group>/<operation>.json`: verbatim examples from the vendored Bridge
  OpenAPI spec `spec/bridge-openapi.json`.
- `sandbox/<group>/<operation>.json`: Blinx sandbox captures, scrubbed with the
  tool below. Ported only when a job needs them.
- `errors/<status>_<case>.json`: error bodies, decoded into `*shared.APIError`
  by `TestErrorFixtures` in `internal/transport`.
- `webhook/`: inbound webhook signature vectors, read directly by the webhook
  tests and not served by the fake server. Their bytes are signed, so
  `.gitattributes` marks them `-text` and they are never reformatted.

Fixtures are response bodies only. The status and response headers such as
`X-Request-Id` and `Retry-After` go on the test's `fakeserver.Route`.

### Webhook vectors

The vectors were signed with a throwaway key, `webhook/test_key.pem`. The
private key is never committed: `.gitignore` lists it. Its public half is
committed as `webhook/test_key.pub.pem`, and `TestOpenSSLVector` and the
negative-vector tests verify through it, so they run in every checkout. The
private key was made in a temporary directory outside the repository with

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out <tmp>/key.pem
```

(OpenSSL 3, which writes PKCS#8 `BEGIN PRIVATE KEY`; the macOS
`/usr/bin/openssl` is LibreSSL and writes another format). The key file is
this preamble line followed by the PEM block:

```text
Throwaway TEST key for bridge-sdk webhook signature tests only. Generated with OpenSSL 3. Never use it for anything else.
```

`webhook/openssl_vector.json` holds the header OpenSSL signed for
`webhook/openssl_body.json` (trailing newline included) with that key:

```bash
t=1767225600000
{ printf '%s.' "$t"; cat testdata/webhook/openssl_body.json; } \
  | openssl dgst -sha256 -binary \
  | openssl dgst -sha256 -sign <tmp>/key.pem \
  | openssl base64 -A
```

The 344-character output goes after `v0=` in `header`, and `t` is written as a
JSON number. The public half was derived with

```bash
openssl pkey -in <tmp>/key.pem -pubout -out testdata/webhook/test_key.pub.pem
```

The temporary key directory is deleted afterwards. If the key is lost, generate
a new one, re-sign the vector and derive the public half with the three
commands.

`webhook/webhooktest` is checked against the openssl vector twice.
`TestSignatureEncodedMessage` recovers the encoded message from the vector's
signature through `test_key.pub.pem` and compares it with the one recovered
from a `webhooktest.Signature` header, so it runs in every checkout.
`TestSignatureOpenSSLBytes` compares the header with the vector byte for byte;
it needs the gitignored `test_key.pem` and skips without it.

`webhook/golden.json` is the proof that the double hash matches a real Bridge
delivery. It holds only the signature header, the inner digest
`SHA256(t + "." + body)` as lowercase hex and the endpoint public key, plus a
provenance note. The body is withheld because it carries account identifiers
(D-01). A one-time program outside the repository extracted it from the Blinx
capture and was then deleted.

## Scrubbing captures (D-09)

Every ported Blinx capture is re-scrubbed by the committed allowlist tool,
which writes only `response.body`:

```bash
go run ./internal/cmd/scrubfixtures -in <capture> -out <file>
```

It keeps amounts, currencies, rails, chains, states, statuses, types, codes,
timestamps and other allowlisted values, keeps the words of `message` strings
with inner emails, ids and long digit runs replaced, and turns every other
string into a placeholder (`X<n>`, or `bridge_<key>_X<n>` for ids). Onboarding
enum and requirement names (ToS status, capability states, requirement lists
and an endorsement's `name`) are kept only when they are lowercase identifiers
such as `sanctions_screen`; any other string under those keys becomes a
placeholder. Account enums (`account_type`, `account_owner_type`,
`checking_or_savings`, `deactivation_reason`, `match_level` and
`document_type`) are likewise kept only as lowercase identifiers, values under
keys ending in `_percent` are kept, and `country` is kept only as an upper-case
ISO 3166-1 alpha-3 code such as `DEU`. Capitalized words inside a `message`
are replaced unless they start a sentence, so a name that starts a sentence
survives. Scrubbed files are never edited by hand: fix the rule in the tool
and run it again.

In the commands below, `$BLINX` is the root of a Blinx checkout.

## Leak scan (D-11)

`TestFixtureLeakScan` in `fixtures_leak_test.go` runs in `go test ./...` and
walks this folder, skipping only this README and the gitignored private
signing key `webhook/test_key.pem` (a test fails if `.gitignore` stops listing
it). It fails on emails (except the `example.invalid` and `example.com`
domains), `sk-` or `sk_` tokens, PEM private keys (any
`-----BEGIN ... PRIVATE KEY-----` line), UUIDs, `0x` wallet addresses, JSON
strings of 6 to 17 digits and, under `sandbox/`
and `errors/`, unscrubbed Bridge-style ids, personal names in name fields
(`first_name`, `full_name`, `business_legal_name` and the like, and the
account owner, holder, beneficiary, sender, originator and recipient name
fields such as `account_owner_name` and `bank_beneficiary_name`) and
capitalized words inside a `message` after a lowercase letter, comma,
semicolon or colon. An exception needs an entry in the test's
`leakAllowances` list with a non-empty reason. The allowlist is exact: an
allowance that matches no finding is stale and fails the test, so remove it
when its fixture is rescrubbed, renamed or deleted.

## Provenance

Source is one of `sandbox`, `spec`, `docs-derived`, `schema-derived` or
`generated` (a key or signature made by the recorded command).

| Fixture | Source | Origin | Captured |
|---|---|---|---|
| `errors/400_invalid_parameters_key_object.json` | sandbox | Blinx `q06-mxn-100-505.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q06-mxn-100-505.json -out testdata/errors/400_invalid_parameters_key_object.json` | 2026-10-27 |
| `errors/400_invalid_parameters_key_string.json` | schema-derived | Hand-written from the spec's `Error` schema, which types `source.key` as a comma-separated string (CD-21) | n/a |
| `errors/401_not_allowed.json` | sandbox | Blinx `s00-unauthorized.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s00-unauthorized.json -out testdata/errors/401_not_allowed.json` | 2026-10-27 |
| `errors/403_developer_limits_exceeded.json` | docs-derived | Hand-written from Bridge's docs on `developer_limits_exceeded` (CD-21) | n/a |
| `errors/404_not_found.json` | sandbox | Blinx `q10-dry-run-invalid-account.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q10-dry-run-invalid-account.json -out testdata/errors/404_not_found.json` | 2026-10-27 |
| `errors/409_resource_state_conflict.json` | spec | Verbatim example value of `components.responses.ResourceStateConflictError` in `spec/bridge-openapi.json` | n/a |
| `errors/422_bad_idempotency_key.json` | sandbox | Blinx `q05-c-changed-body.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q05-c-changed-body.json -out testdata/errors/422_bad_idempotency_key.json` | 2026-10-27 |
| `errors/429_rate_limited.json` | docs-derived | Blinx `seed-429-rate-limited.json`, a docs seed (CD-21): `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/seed-429-rate-limited.json -out testdata/errors/429_rate_limited.json` | n/a |
| `errors/500_unexpected.json` | spec | Verbatim example value of `components.responses.UnexpectedError` in `spec/bridge-openapi.json` | n/a |
| `errors/500_empty.json` | schema-derived | Hand-written empty object (CD-21) | n/a |
| `sandbox/exchangerates/get_usd_mxn.json` | sandbox | Blinx `s00-exchange-rates.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s00-exchange-rates.json -out testdata/sandbox/exchangerates/get_usd_mxn.json` | 2026-10-27 |
| `spec/exchangerates/get.json` | spec | Assembled from the per-property examples of the 200 schema of `paths./exchange_rates.get` in `spec/bridge-openapi.json` | n/a |
| `webhook/openssl_body.json` | schema-derived | Synthetic `WebhookEvent` envelope written from `components.schemas.WebhookEvent` in `spec/bridge-openapi.json` | n/a |
| `webhook/golden.json` | sandbox | Blinx `q01-webhook-golden.json`, digest only: header, inner digest and endpoint public key extracted by a one-time program that is not committed; the body is withheld because it carries account identifiers (D-01) | 2026-10-27 |
| `webhook/openssl_vector.json` | generated | OpenSSL 3 signing pipeline in [Webhook vectors](#webhook-vectors) | n/a |
| `webhook/test_key.pub.pem` | generated | `openssl pkey -in <tmp>/key.pem -pubout` in [Webhook vectors](#webhook-vectors) | n/a |
| `sandbox/customers/get_approved.json` | sandbox | Blinx `q08-customer-after.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q08-customer-after.json -out testdata/sandbox/customers/get_approved.json`. A business customer standing in for the get body after approval, because `sandboxtest.ApprovedCustomer` reads only `id` and `status` | 2026-10-27 |
| `sandbox/customers/get_not_started.json` | sandbox | Blinx `q13-customer-before.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q13-customer-before.json -out testdata/sandbox/customers/get_not_started.json`. A business customer standing in for the create and get bodies before approval, because `sandboxtest.ApprovedCustomer` reads only `id` and `status` | 2026-10-27 |
| `sandbox/customers/simulate_kyc_approval.json` | sandbox | Blinx `q08-simulate-kyc-approval.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q08-simulate-kyc-approval.json -out testdata/sandbox/customers/simulate_kyc_approval.json` | 2026-10-27 |
| `sandbox/kyclinks/create.json` | sandbox | Blinx `q13-kyc-link-create.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q13-kyc-link-create.json -out testdata/sandbox/kyclinks/create.json` | 2026-10-27 |
| `spec/customers/create_individual.json` | spec | Verbatim example value of `components.examples.SuccessfulCustomerResponse` in `spec/bridge-openapi.json`, the 201 example `IndividualCustomerCreated` of `POST /customers` | n/a |
| `sandbox/associatedpersons/create.json` | sandbox | Blinx `p03-person-create.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p03-person-create.json -out testdata/sandbox/associatedpersons/create.json`. All three attestation flags `true` | 2026-10-30 |
| `sandbox/associatedpersons/create_no_attestations.json` | sandbox | Blinx `p03-person-create-no-attestations.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p03-person-create-no-attestations.json -out testdata/sandbox/associatedpersons/create_no_attestations.json`. Control and signer flags omitted from the request and returned as `null` | 2026-10-30 |
| `sandbox/kyclinks/get.json` | sandbox | Blinx `q13-kyc-link-get.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/q13-kyc-link-get.json -out testdata/sandbox/kyclinks/get.json` | 2026-10-27 |
| `sandbox/customers/list.json` | sandbox | Blinx `p01-customer-list.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p01-customer-list.json -out testdata/sandbox/customers/list.json`. `GET /customers?limit=100` answering 6 customers | 2026-10-30 |
| `spec/customers/list_empty.json` | spec | Verbatim example value `NoCustomersFound` of the 200 response of `paths./customers.get` in `spec/bridge-openapi.json` | n/a |
| `sandbox/customers/get_after_approval.json` | sandbox | Blinx `p04-customer-after-approval.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p04-customer-after-approval.json -out testdata/sandbox/customers/get_after_approval.json`. A business customer read after approval, whose `requirements.complete` mixes strings and `{associated_person, items}` objects; it has no `tos_link` | 2026-10-30 |
| `spec/customers/get_rejected.json` | spec | Verbatim example value of `components.examples.RejectedCustomerResponse` in `spec/bridge-openapi.json`, a 200 example of `GET /customers/{customerID}` | n/a |
| `sandbox/customers/create_tos_link.json` | sandbox | Blinx `p01-tos-link-create.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p01-tos-link-create.json -out testdata/sandbox/customers/create_tos_link.json`. The flat 201 `{url}` of the bodiless keyed `POST /customers/tos_links` | 2026-10-30 |
| `sandbox/customers/get_tos_acceptance_link.json` | sandbox | Blinx `p05-tos-acceptance-link.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p05-tos-acceptance-link.json -out testdata/sandbox/customers/get_tos_acceptance_link.json`. The flat 200 `{url}` of `GET /customers/{id}/tos_acceptance_link` | 2026-10-30 |
| `spec/customers/delete.json` | spec | Verbatim example value of `components.examples.SuccessfulCustomerResponse` in `spec/bridge-openapi.json`, the 200 example `DeletedCustomerResponse` of `DELETE /customers/{customerID}` | n/a |
| `spec/customers/get_kyc_link.json` | spec | Verbatim example value `KycLink` of the 200 response of `paths./customers/{customerID}/kyc_link.get` in `spec/bridge-openapi.json` | n/a |
| `sandbox/associatedpersons/list.json` | sandbox | Blinx `p03-person-list.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p03-person-list.json -out testdata/sandbox/associatedpersons/list.json`. The `{count, data}` 200 of `GET /customers/{id}/associated_persons`, two persons in Bridge's order | 2026-10-30 |
| `spec/associatedpersons/list_empty.json` | spec | Verbatim example value `NoAssociatedPersonsFound` of the 200 response of `paths./customers/{customerID}/associated_persons.get` in `spec/bridge-openapi.json` | n/a |
| `sandbox/customers/create_business.json` | sandbox | Blinx `p01-create-customer.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p01-create-customer.json -out testdata/sandbox/customers/create_business.json`. The 201 `not_started` body of a bare business create, with `associated_persons: []` | 2026-10-30 |
| `spec/associatedpersons/get.json` | spec | Verbatim example value of `components.examples.SuccessfulAssociatedPersonResponse` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/associated_persons/{associatedPersonID}` and `GET /associated_persons/{associatedPersonID}` | n/a |
| `spec/associatedpersons/update.json` | spec | Verbatim example value `SuccessfulAssociatedPersonResponse` of the 200 response of `paths./customers/{customerID}/associated_persons/{associatedPersonID}.put` in `spec/bridge-openapi.json` | n/a |
| `sandbox/customers/update_address.json` | sandbox | Blinx `s04-customer-address.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s04-customer-address.json -out testdata/sandbox/customers/update_address.json`. The 200 body of a business customer PUT that set only its registered and physical addresses, sent without `type` | 2026-10-27 |
| `sandbox/customers/update_business.json` | sandbox | Blinx `p03-update-business.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p03-update-business.json -out testdata/sandbox/customers/update_business.json`. The 200 body of a business customer PUT that set its legal name, email, phone, business type, website, addresses and identifying information, sent without `type` | 2026-10-30 |
| `spec/associatedpersons/delete.json` | spec | Verbatim example value `SuccessfulAssociatedPersonResponse` of the 200 response of `paths./customers/{customerID}/associated_persons/{associatedPersonID}.delete` in `spec/bridge-openapi.json` | n/a |
| `spec/kyclinks/list.json` | spec | Verbatim example value `KycLinksGetResponse` of the 200 response of `paths./kyc_links.get` in `spec/bridge-openapi.json` | n/a |
| `sandbox/externalaccounts/create_iban.json` | sandbox | Blinx `s05-ea-iban.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-iban.json -out testdata/sandbox/externalaccounts/create_iban.json`. The 201 body of an `iban`/`eur` create owned by a business, with `iban.last_4` and `account_owner_country` | 2026-10-27 |
| `sandbox/externalaccounts/create_clabe.json` | sandbox | Blinx `s05-ea-clabe.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-clabe.json -out testdata/sandbox/externalaccounts/create_clabe.json`. The 201 body of a `clabe`/`mxn` create owned by a business, with `clabe.last_4` | 2026-10-27 |
| `sandbox/externalaccounts/create_pix_key.json` | sandbox | Blinx `s05-ea-pix.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-pix.json -out testdata/sandbox/externalaccounts/create_pix_key.json`. The 201 body of a `pix`/`brl` create from a Pix key, with `pix_key.account_preview` | 2026-10-27 |
| `sandbox/externalaccounts/create_gb.json` | sandbox | Blinx `s05-ea-gb.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-gb.json -out testdata/sandbox/externalaccounts/create_gb.json`. The 201 body of a `gb`/`gbp` create owned by a business, with `account.last_4` and `account.sort_code` | 2026-10-27 |
| `sandbox/externalaccounts/create_bre_b.json` | sandbox | Blinx `s05-ea-bre-b.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-bre-b.json -out testdata/sandbox/externalaccounts/create_bre_b.json`. The 201 body of a `bre_b`/`cop` create owned by a business, with `account.last_4` and no address | 2026-10-27 |
| `spec/externalaccounts/create_us.json` | spec | Verbatim example value of `components.examples.SuccessfulExternalAccountResponse` in `spec/bridge-openapi.json`, the 201 example ACH of `POST /customers/{customerID}/external_accounts` | n/a |
| `spec/externalaccounts/create_br_code.json` | spec | Verbatim example value of `components.examples.SuccessfulBrCodeExternalAccountResponse` in `spec/bridge-openapi.json`, the 201 example Pix_BrCode of `POST /customers/{customerID}/external_accounts` | n/a |
| `spec/externalaccounts/create_co_bank_transfer.json` | spec | Verbatim example value of `components.examples.SuccessfulCoBankTransferExternalAccountResponse` in `spec/bridge-openapi.json`, the 201 example CO_Bank_Transfer of `POST /customers/{customerID}/external_accounts` | n/a |
| `spec/externalaccounts/create_swift.json` | schema-derived | Built by hand from `components.schemas.ExternalAccountResponse` (variant `ExternalAccountSwift`), because the spec has no SWIFT response example and no Blinx capture exists: `account_type` `swift`, `currency` `usd`, a business owner, a `SwiftBankAccount` `account` with `last_4`, `bic` and `country`, placeholder ids `ea_X1` and `cus_X1`, and no 6 to 17 digit strings | n/a |
| `sandbox/wallets/create_base.json` | sandbox | Blinx `p06-wallet-create.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p06-wallet-create.json -out testdata/sandbox/wallets/create_base.json`. The 201 body of a `base` wallet create, with `customer_id`, `name` null, `tags` `[]` and three zero balances (eurc, usdb, usdc) | 2026-10-30 |
| `spec/wallets/create.json` | spec | Verbatim example value of `components.examples.SuccessfulBridgeWalletCreateResponse` in `spec/bridge-openapi.json`, the 201 example SuccessfulLiquidationAddressCreateResponse of `POST /customers/{customerID}/wallets` | n/a |
| `sandbox/externalaccounts/list.json` | sandbox | Blinx `s05-ea-list.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/s05-ea-list.json -out testdata/sandbox/externalaccounts/list.json`. The `{count, data}` 200 of `GET /customers/{id}/external_accounts`, six accounts (`iban`, `bre_b`, `pix`, `gb`, `clabe`, `us`) newest first | 2026-10-27 |
| `spec/externalaccounts/list_empty.json` | spec | Verbatim example value `NoExternalAccountsFound` of the 200 response of `paths./customers/{customerID}/external_accounts.get` in `spec/bridge-openapi.json` | n/a |
| `sandbox/wallets/simulate_deposit.json` | sandbox | Blinx `e59-simulate-deposit.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/e59-simulate-deposit.json -out testdata/sandbox/wallets/simulate_deposit.json`. The 200 body of `POST /customers/{id}/wallets/{id}/simulate_deposit` after a `{"amount":"25.0","currency":"usdc"}` request: the `ethereum` wallet itself with five balances (eurc, pyusd, usdb, usdc, usdt), usdc credited to `25.0` | 2026-11-03 |
| `sandbox/wallets/list.json` | sandbox | Blinx `p06-wallet-list.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p06-wallet-list.json -out testdata/sandbox/wallets/list.json`. The `{count, data}` 200 of `GET /customers/{id}/wallets` holding one `base` wallet with three zero balances (eurc, usdb, usdc) | 2026-10-30 |
| `spec/wallets/get.json` | spec | Verbatim example value of `components.examples.SuccessfulBridgeWalletGetResponse` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/wallets/{bridgeWalletID}` and `GET /wallets/{bridgeWalletID}` | n/a |
| `spec/externalaccounts/verify_iban_pending.json` | spec | Verbatim example value `PendingIbanVerification` of the 200 response of `paths./customers/{customerID}/external_accounts/{externalAccountID}/verify.post` in `spec/bridge-openapi.json` | n/a |
| `spec/externalaccounts/verify_gb_pending.json` | spec | Verbatim example value `PendingGbVerification` of the 200 response of `paths./customers/{customerID}/external_accounts/{externalAccountID}/verify.post` in `spec/bridge-openapi.json` | n/a |
| `spec/wallets/total_balances.json` | spec | Verbatim example value of `components.examples.SuccessfulTotalBalancesResponse` in `spec/bridge-openapi.json`, the 200 example of `GET /wallets/total_balances`: a bare array of one usdb on solana total | n/a |
| `spec/wallets/total_balances_empty.json` | schema-derived | Hand-written empty array `[]` for the `{type: array, items: BridgeWalletTotalBalance}` 200 of `GET /wallets/total_balances`, which has no empty example | n/a |
| `spec/wallets/total_balances_two_chains.json` | schema-derived | Built by hand from `components.schemas.BridgeWalletTotalBalance`, because the spec has one example only and no Blinx capture exists: usdc on `base` (`1.50`) and usdc on `ethereum` (`2`), both with `contract_address` null, so the same currency appears on two chains | n/a |
| `spec/wallets/list.json` | spec | Verbatim example value of `components.examples.SuccessfulBridgeWalletListResponse` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/wallets` and `GET /wallets`: one `solana` wallet `bw_123` with no `customer_id` and no `balances` | n/a |
| `spec/wallets/list_empty.json` | schema-derived | Hand-written `{"count":0,"data":[]}` from `components.schemas.BridgeWalletsList`, because the spec has no empty wallet-list example | n/a |
| `sandbox/wallets/history.json` | sandbox | Blinx `p60-wallet-history.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-wallet-history.json -out testdata/sandbox/wallets/history.json`. The `{count, data}` 200 of `GET /wallets/{id}/history?starting_time=...` holding two `direct_deposit` usdc events on `ethereum`, newest first, with no `payment_route` | 2026-11-09 |
| `sandbox/wallets/history_page.json` | sandbox | Blinx `p60-wallet-history-two-filters.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-wallet-history-two-filters.json -out testdata/sandbox/wallets/history_page.json`. The 200 of `GET /wallets/{id}/history` with `starting_time`, `limit=1` and `starting_after` set to the first event's id: the next older `direct_deposit` event only | 2026-11-09 |
| `spec/wallets/history_deposit_drain.json` | spec | Verbatim example value of `components.examples.DepositDrainBridgeWalletEvent` in `spec/bridge-openapi.json`, a 200 example of `GET /wallets/{bridgeWalletID}/history`: one `deposit` event with an `ach` source and a `drain` payment route carrying `customer_id`, `drain_id` and `liquidation_address_id` | n/a |
| `sandbox/virtualaccounts/create_usd.json` | sandbox | Blinx `p60-va-create-usd.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-create-usd.json -out testdata/sandbox/virtualaccounts/create_usd.json`. The 201 body of a `usd` to `usdc` on `ethereum` create into a Bridge wallet: `status` `activated`, `developer_fee_percent` `0.0`, US deposit instructions with the deprecated `payment_rail` and `payment_rails` `["ach_push","fednow","wire"]`, and a `destination` echoing `address` without `bridge_wallet_id` | 2026-11-09 |
| `sandbox/virtualaccounts/create_eur.json` | sandbox | Blinx `p60-va-create-eur-eurc.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-create-eur-eurc.json -out testdata/sandbox/virtualaccounts/create_eur.json`. The 201 body of an `eur` to `eurc` on `ethereum` create: EU deposit instructions with `iban`, `bic`, `account_holder_name` and `payment_rails` `["sepa"]` | 2026-11-09 |
| `spec/virtualaccounts/create_mx.json` | spec | Verbatim example value `mx` of the 200 response of `paths./customers/{customerID}/virtual_accounts.post` in `spec/bridge-openapi.json`: MX deposit instructions with `clabe` and `payment_rails` `["spei"]` | n/a |
| `spec/virtualaccounts/create_gb.json` | spec | Verbatim example value `gb` of the 200 response of `paths./customers/{customerID}/virtual_accounts.post` in `spec/bridge-openapi.json`: GB deposit instructions with `account_number`, `sort_code` and no `destination`. Its digit strings and uuid id are covered by the `fixtures_leak_test.go` allowances for this file | n/a |
| `spec/virtualaccounts/create_co.json` | spec | Verbatim example value `co` of the 200 response of `paths./customers/{customerID}/virtual_accounts.post` in `spec/bridge-openapi.json`: CO deposit instructions with `bre_b_key` and `payment_rails` `["bre_b"]` | n/a |
| `spec/virtualaccounts/create_br.json` | schema-derived | Built by hand from `components.schemas.VirtualAccountResponse` (variant `VirtualAccountSourceDepositInstructionsBr`), because the spec has no BRL example: `currency` `brl`, `payment_rails` `["pix"]`, placeholder `br_code` `X1` and `account_holder_name` `X2`, and the spec examples' id and `0xdeadbeef` destination | n/a |
| `sandbox/virtualaccounts/get.json` | sandbox | Blinx `p60-va-get.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-get.json -out testdata/sandbox/virtualaccounts/get.json`. The 200 body of a get of the `usd` to `usdc` on `ethereum` account: `status` `activated`, `developer_fee_percent` `0.0`, US deposit instructions with the deprecated `payment_rail` and `payment_rails` `["ach_push","fednow","wire"]`, and a `destination` echoing `address` without `bridge_wallet_id` | 2026-11-09 |
| `sandbox/virtualaccounts/list.json` | sandbox | Blinx `p60-va-list.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-list.json -out testdata/sandbox/virtualaccounts/list.json`. The `{count, data}` 200 of `GET /customers/{id}/virtual_accounts`: count 3, three `activated` accounts newest first (eur to eurc on `base`, eur to eurc on `ethereum`, usd to usdc on `ethereum`), plus the undocumented top-level `pagination_token` `null` as captured | 2026-11-09 |
| `spec/virtualaccounts/list_empty.json` | schema-derived | Hand-written `{"count":0,"data":[]}` from the `{count, data}` 200 of `GET /customers/{customerID}/virtual_accounts` and `GET /virtual_accounts`, because neither list route has a response example | n/a |
| `sandbox/virtualaccounts/deactivate.json` | sandbox | Blinx `p60-va-deactivate.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-deactivate.json -out testdata/sandbox/virtualaccounts/deactivate.json`. The 200 body of a deactivate of the `usd` to `usdc` on `ethereum` account: `status` `deactivated`, `developer_fee_percent` `0.0`, US deposit instructions with the deprecated `payment_rail` and `payment_rails` `["ach_push","fednow","wire"]`, and a `destination` echoing `address` without `bridge_wallet_id` | 2026-11-09 |
| `sandbox/virtualaccounts/reactivate.json` | sandbox | Blinx `p60-va-reactivate.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-reactivate.json -out testdata/sandbox/virtualaccounts/reactivate.json`. The 200 body of a reactivate of the same account: `status` `activated`, otherwise the same fields as `deactivate.json` | 2026-11-09 |
| `sandbox/virtualaccounts/simulate_deposit.json` | sandbox | Blinx `p60-va-simulate-usd.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-simulate-usd.json -out testdata/sandbox/virtualaccounts/simulate_deposit.json`. The 200 body of `POST /customers/{id}/virtual_accounts/{id}/simulate_deposit` after a `{"currency":"usd","amount":"25.00"}` request: `success` `true` plus a message, with no deposit id | 2026-11-09 |
| `sandbox/virtualaccounts/history.json` | sandbox | Blinx `p60-va-history.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-history.json -out testdata/sandbox/virtualaccounts/history.json`. The tool's keep rules miss amount keys without the `_amount` suffix and `destination_payment_rail`, so it wrote placeholders the SDK cannot decode as amounts. The captured values were then restored: `gas_fee`, and the receipts' `developer_fee`, `exchange_fee` and `gas_fee`, to `0.0`, and `destination_payment_rail` to `ethereum`. The `{count, data}` 200 of `GET /customers/{id}/virtual_accounts/{id}/history`: count 6, newest first, from two `usd` wire deposits of `25.0`, each with `payment_processed`, `payment_submitted` (both with `receipt` and `destination_tx_hash`) and `funds_received` (no receipt) | 2026-11-09 |
| `spec/virtualaccounts/history.json` | spec | Verbatim example value of `components.examples.VirtualAccountHistoryExample` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/virtual_accounts/{virtualAccountID}/history`: four events (`payment_submitted`, `funds_received`, `payment_processed` with a `spei` source, and `refund` with `refund` details) | n/a |
| `sandbox/virtualaccounts/history_across.json` | sandbox | Blinx `p60-va-history-all.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p60-va-history-all.json -out testdata/sandbox/virtualaccounts/history_across.json`. As for `sandbox/virtualaccounts/history.json`, the tool's keep rules miss amount keys without the `_amount` suffix and `destination_payment_rail`, so it wrote placeholders the SDK cannot decode as amounts. The captured values were then restored: `gas_fee`, and the receipts' `developer_fee`, `exchange_fee` and `gas_fee`, to `0.0`, and `destination_payment_rail` to `ethereum`. The `{count, data}` 200 of `GET /virtual_accounts/history?updated_after_ms=...&limit=100`: count 6, newest first, from two `usd` wire deposits of `25.0`, each with `payment_submitted`, `payment_processed` (both with `receipt` and `destination_tx_hash`) and `funds_received` (no receipt) | 2026-11-09 |
| `spec/staticmemos/create.json` | schema-derived | Built by hand from `components.schemas.StaticMemoResponse`, because the create operation has no full response example and no Blinx capture exists: the spec examples' id, `developer_fee_percent` `0.1`, a `created_at` time, `source_deposit_instructions` from the `StaticMemoSourceDepositInstructions` example (`payment_rails` `["ach_push","wire"]`, `deposit_message` `EXAMPLE_MEMO_MESSAGE`) with placeholder `bank_account_number` `X1` and `bank_routing_number` `X2` instead of its digit strings, and the `StaticMemoDestination` example `usdc` on `polygon` to `0xdeadbeef` | n/a |
| `sandbox/transfers/create.json` | sandbox | Blinx `p59-create.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p59-create.json -out testdata/sandbox/transfers/create.json`. As for `sandbox/virtualaccounts/history.json`, the tool's keep rules miss amount keys without the `_amount` suffix, so it wrote placeholders the SDK cannot decode as amounts. The captured values were then restored: the top-level `developer_fee`, and the receipt's `developer_fee`, `exchange_fee` and `gas_fee`, to `0.0`. The 201 body of `POST /transfers` for `1.23` usdc from a `bridge_wallet` source to a `base` `to_address`: `state` `in_review`, `currency` `usd`, the source echoed with `from_address`, a receipt with every `*_currency` field and no `source_deposit_instructions` | 2026-11-01 |
| `spec/transfers/create_ach_offramp.json` | schema-derived | Example value of `components.examples.AchOfframpTransferResponse` in `spec/bridge-openapi.json`, a 201 example of `POST /transfers`: an `ethereum` usdc source to an `ach` usd `external_account_id` destination in `awaiting_funds`, with crypto `source_deposit_instructions`. Every uuid and `0x` address was replaced with an `X<n>` placeholder (the receipt `url` keeps its text, with only its uuids replaced); everything else is verbatim | n/a |
| `spec/transfers/create_wire_onramp.json` | schema-derived | Example value of `components.examples.WireOnrampTransferResponse` in `spec/bridge-openapi.json`, a 201 example of `POST /transfers`: a `wire` usd source with `"external_account_id": null` to an `ethereum` usdc `to_address` in `awaiting_funds`, with fiat `source_deposit_instructions` (`deposit_message` and bank details). Every uuid, the `0x` address and the 9- and 10-digit `bank_routing_number` and `bank_account_number` were replaced with `X<n>` placeholders (the receipt `url` keeps its text, with only its uuids replaced); everything else is verbatim | n/a |
| `spec/liquidationaddresses/create.json` | spec | Verbatim example value of `components.examples.SuccessfulLiquidationAddressCreateResponse` in `spec/bridge-openapi.json`, a 201 example of `POST /customers/{customerID}/liquidation_addresses`: a `usdc` on `ethereum` address to an external account, `state` `active`, with no destination rail or currency. Its wallet address is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/liquidationaddresses/create_sepa.json` | spec | Verbatim example value of `components.examples.SuccessfulSepaLiquidationAddressCreateResponse` in `spec/bridge-openapi.json`, a 201 example of `POST /customers/{customerID}/liquidation_addresses`: `destination_payment_rail` `sepa`, `destination_currency` `eur` and `destination_sepa_reference`. Its wallet address is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/liquidationaddresses/create_multichain.json` | spec | Verbatim example value of `components.examples.SuccessfulMultiChainLiquidationAddressCreateResponse` in `spec/bridge-openapi.json`, a 201 example of `POST /customers/{customerID}/liquidation_addresses`: chain `evm`, currency `all_supported` and `supported_currencies` for `ethereum`, `polygon` and `base`. Its wallet address is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/liquidationaddresses/create_swift.json` | schema-derived | Hand-written from the spec schema `LiquidationAddress`, because no spec example covers the SWIFT, fee and return fields: `destination_payment_rail` `swift`, `destination_swift_reference`, `destination_charge_bearer` `our`, `destination_swift_details` with all three keys, `custom_developer_fee_percent` `0.5`, `global_developer_fee_percent` `{"percent":"0.2"}`, `return_address` `null` and `return_memo`. Ids are the spec examples' placeholders and the address is `0xdeadbeef` | n/a |
| `sandbox/transfers/get.json` | sandbox | Blinx `p59-get-terminal.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p59-get-terminal.json -out testdata/sandbox/transfers/get.json`. As for `sandbox/transfers/create.json`, the tool's keep rules miss amount keys without the `_amount` suffix, so it wrote placeholders the SDK cannot decode as amounts. The captured values were then restored: the top-level `developer_fee`, and the receipt's `developer_fee`, `exchange_fee` and `gas_fee`, to `0.0`. The 200 body of `GET /transfers/{transferID}` for the `1.23` usdc `bridge_wallet` to `base` transfer of P59, read after it settled: `state` `payment_processed`, a receipt with `url` and `destination_tx_hash`, and no `source_deposit_instructions` | 2026-11-01 |
| `spec/transfers/get_unknown_state.json` | generated | Hand-written minimal `TransferResponse` body with `"state": "sdk_unnamed_state"`, a state the spec does not name, so the test can check that an unknown state decodes without error and `IsKnown()` is false | n/a |
| `sandbox/transfers/dry_run.json` | sandbox | Blinx `p59-dry-run.json`: `go run ./internal/cmd/scrubfixtures -in $BLINX/service/test/fixtures/bridge/p59-dry-run.json -out testdata/sandbox/transfers/dry_run.json`. The 200 body of a `POST /transfers` dry run for `1.23` usdc from a `bridge_wallet` source to a `base` `to_address`: `state` `valid`, empty `notes` and no `id`. Nothing needed scrubbing | 2026-11-01 |
| `spec/transfers/dry_run_valid.json` | spec | Verbatim example value of `components.examples.ValidTransferRouteResponse` in `spec/bridge-openapi.json`, the `TransferRouteResponse` example of `POST /transfers` with `dry_run: true`: `state` `valid` and one note | n/a |
| `spec/transfers/list.json` | schema-derived | Example value `TransfersFound` of `GET /transfers` 200 in `spec/bridge-openapi.json`: `count` 2, a `funds_received` `ach` usd to `ethereum` usdc transfer with a receipt `destination_tx_hash` of `0xdeadbeef`, and an `awaiting_funds` `ethereum` usdc to `ach` usd transfer with crypto `source_deposit_instructions`. Every uuid and `0x` address was replaced with an `X<n>` placeholder, the same value always taking the same placeholder (the receipt `url` keeps its text, with only its uuids replaced; the short tx hash `0xdeadbeef` is not an address and is kept); everything else is verbatim | n/a |
| `spec/liquidationaddresses/get.json` | spec | Verbatim example value of `components.examples.SuccessfulLiquidationAddressGetResponse` in `spec/bridge-openapi.json`, a 200 example of `GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}`: a `usdc` on `ethereum` address to an external account with `destination_payment_rail` `wire`, `destination_currency` `usd`, `destination_wire_message` and `supported_currencies` `{ethereum: [usdc]}`, `state` `active`. Its wallet address is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/liquidationaddresses/list.json` | schema-derived | Built from the example value of `components.examples.SuccessfulGetAllLiquidationAddressResponse` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/liquidation_addresses` and `GET /liquidation_addresses`. The example is malformed: its `data` is a JSON-schema-like object (`{"type":"array","minItems":0,"items":{...}}`), not an array, so the fixture keeps `"count": 1` and wraps the `items` object as a one-element `data` array: a `usdc` on `ethereum` address `la_123` to an external account, `state` `active`, with `supported_currencies`. Every field is verbatim except `address`, which is `0xdeadbeef` | n/a |
| `spec/liquidationaddresses/get_balances.json` | spec | Verbatim example value of `components.examples.SuccessfulLiquidationAddressBalanceResponse` in `spec/bridge-openapi.json`, the 200 example of the deprecated `GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/balances`: a bare object with `active_balance` `0` and `pending_balance` `100.25`. The sandbox refuses the route with 401 `not_allowed`, so no capture exists (CD-90) | n/a |
| `spec/liquidationaddresses/list_drains_crypto.json` | spec | Verbatim example value of `components.examples.SuccessfulLiquidationAddressDrainsToCryptoResponse` in `spec/bridge-openapi.json`, a 200 example of `GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains`: `count` 1, a `usdc` drain `la_123` of `100.25` in `funds_received` to `ethereum` `usdt` with `to_address`, `destination_tx_hash` and a receipt with `outgoing_amount` `100.05`. Its tx hash, address and receipt URL ids are covered by the `fixtures_leak_test.go` allowances for this file | n/a |
| `spec/liquidationaddresses/list_drains_fiat.json` | spec | Verbatim example value of `components.examples.SuccessfulLiquidationAddressDrainsToFiatResponse` in `spec/bridge-openapi.json`, a 200 example of `GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains`: `count` 1, a `usdc` drain to a `wire` `usd` destination with `external_account_id`, `wire_message` and `imad`, and a receipt. Its tx hash, IMAD and receipt URL ids are covered by the `fixtures_leak_test.go` allowances for this file | n/a |
| `spec/liquidationaddresses/list_drains_returned.json` | spec | Verbatim example value of `components.examples.ReturnedLiquidationAddressDrainsResponse` in `spec/bridge-openapi.json`, a 200 example of `GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains`: `count` 1, a `refunded` drain `la_789` to a `wire` `usd` destination with `refund_tx_hash` and `return_details.risk_rejection_reason` `Exceeds Counterparty Limits`, and no receipt. Its tx hash is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/staticmemos/list.json` | schema-derived | Hand-written `{"count": 1, "data": [...]}` from the `{count, data}` 200 of `GET /customers/{customerID}/static_memos` and `GET /static_memos`, because neither list route has a response example: `data` holds the one memo of `spec/staticmemos/create.json`, values unchanged, so it has no `customer_id` or `status` | n/a |
| `spec/staticmemos/list_empty.json` | schema-derived | Hand-written `{"count":0,"data":[]}` from the `{count, data}` 200 of `GET /customers/{customerID}/static_memos` and `GET /static_memos`, because neither list route has a response example | n/a |
| `spec/liquidationaddresses/execute_drain.json` | schema-derived | Built from the example value of `components.examples.SuccessfulLiquidationAddressDrainsToCryptoResponse` in `spec/bridge-openapi.json` (the source of `spec/liquidationaddresses/list_drains_crypto.json`), because `POST /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute` has no 200 example: its one drain object, unwrapped from `data`. Every field is verbatim except `deposit_tx_hash` and `destination.to_address`, which are `0xdeadbeef`, and the two all-zero uuids in `receipt.url`, which are `X1` and `X2` | n/a |
| `spec/liquidationaddresses/get_unknown_state.json` | generated | Hand-written minimal `LiquidationAddress` body with `"state": "sdk_unnamed_state"`, a state the spec does not name, so the test can check that an unknown address state decodes without error and `IsKnown()` is false | n/a |
| `spec/liquidationaddresses/list_drains_unknown_state.json` | generated | Hand-written `{"count": 1, "data": [...]}` with one minimal `Drain` whose `"state"` is `"sdk_unnamed_state"`, a state the spec does not name, so the test can check that an unknown drain state decodes without error and `IsKnown()` and `IsTerminal()` are false | n/a |
| `spec/staticmemos/history.json` | spec | Verbatim example value of `components.examples.StaticMemoHistoryExample` in `spec/bridge-openapi.json`, the 200 example of `GET /customers/{customerID}/static_memos/{staticMemoID}/history` and `GET /static_memos/history`: `count` 4, four events of memo `sm_123` (`payment_submitted` and `funds_received` with an `ach_push` source, then the same pair with a `wire` source), each with `source_deposit_instructions.deposit_message`. Its wire routing number is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/prefundedaccounts/list.json` | spec | Verbatim example value `PrefundedAccountsFound` of the 200 response of `paths./prefunded_accounts.get` in `spec/bridge-openapi.json`: one `usd` account named `my_account` with `available_balance` `134.12` and the `created_at` and `updated_at` the schema omits. Its uuid id is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/prefundedaccounts/list_empty.json` | spec | Verbatim example value `NoPrefundedAccountsFound` of the 200 response of `paths./prefunded_accounts.get` in `spec/bridge-openapi.json` | n/a |
| `spec/prefundedaccounts/get.json` | spec | Verbatim example value `SuccessfulPrefundedAccountResponse` of the 200 response of `paths./prefunded_accounts/{prefundedAccountID}.get` in `spec/bridge-openapi.json`: one `usd` account named `my_account` with `available_balance` `134.12` and the `created_at` and `updated_at` the schema omits. Its uuid id is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/prefundedaccounts/history.json` | spec | Verbatim example value `SuccessfulPrefundedAccountHistoryResponse` of the 200 response of `paths./prefunded_accounts/{prefundedAccountID}/history.get` in `spec/bridge-openapi.json`: `count` 1 and one `funding` event of `usd` account `my_account` with `amount` `500.00` and `available_balance` `1300.31`. Its uuid id is covered by the `fixtures_leak_test.go` allowance for this file | n/a |
| `spec/prefundedaccounts/history_refunded_transfer.json` | schema-derived | Hand-written `{"count": 2, "data": [...]}` from `components.schemas.PrefundedAccountHistory` in `spec/bridge-openapi.json`, because the route's only example is a `funding` event: one `refunded transfer` event carrying `withdrawal_id`, then one event of the unnamed type `refunded_transfer` carrying `deposit_id`, so the test can check the spaced enum value and an unknown spelling | n/a |
| `spec/webhooks/create.json` | spec | Verbatim example value of `components.examples.SuccessfulWebhookCreateResponse` in `spec/bridge-openapi.json`, the 201 example of `POST /webhooks`: endpoint `wep_123`, `status` `disabled`, a fake `public_key` holding literal `\n` escapes that does not parse, and eight `event_categories`, two of which (`liquidation_address`, `virtual_account`) are not in `WebhookEventCategory` (CD-99) | n/a |
| `spec/webhooks/create_parseable_key.json` | generated | Hand-written `Webhook` body (`wep_123`, `https://example.com/hooks`, `disabled`, categories `transfer` and `customer`) whose `public_key` is the contents of `testdata/webhook/test_key.pub.pem` with its newlines encoded as JSON `\n`, so the test can pass a real key to `webhook.ParsePublicKey` | n/a |
| `spec/webhooks/list.json` | spec | Verbatim example value `WebhooksFound` of the 200 response of `paths./webhooks.get` in `spec/bridge-openapi.json`: endpoints `wep_123` and `wep_456`, both `active` on `https://my_endpoint.xyz/hooks`, with fake `public_key` values holding literal `\n` escapes and no `event_categories` key | n/a |
| `spec/webhooks/list_empty.json` | spec | Verbatim example value `NoWebhooksFound` of the 200 response of `paths./webhooks.get` in `spec/bridge-openapi.json` | n/a |
| `spec/webhooks/update.json` | spec | Verbatim example value of `components.examples.SuccessfulWebhookUpdateResponse` in `spec/bridge-openapi.json`, the 200 example of `PUT /webhooks/{webhookID}`: endpoint `wep_123` on `https://my_updated_endpoint.xyz/hooks`, `status` `active`, a fake `public_key` holding literal `\n` escapes, and the same eight `event_categories` as the create example, two of which (`liquidation_address`, `virtual_account`) are not in `WebhookEventCategory` (CD-99) | n/a |
| `spec/webhooks/delete.json` | spec | Verbatim example value of `components.examples.SuccessfulWebhookDeleteResponse` in `spec/bridge-openapi.json`, the 200 example of `DELETE /webhooks/{webhookID}`: endpoint `wep_123` on `https://my_deleted_endpoint.xyz/hooks`, `status` `deleted`, a fake `public_key` holding literal `\n` escapes, and no `event_categories` key | n/a |
| `spec/webhooks/upcoming_events.json` | spec | Verbatim example value `WebhookEventsFound` of the 200 response of `paths./webhooks/{webhookID}/events.get` in `spec/bridge-openapi.json`: one `transfer.deleted` event `wh_tmneA3b1rTv1q4gkvmPU53n` with `event_sequence` 1, `event_object_status` null and no `count` key. Its uuids and `0x` address are covered by the `fixtures_leak_test.go` allowances for this file | n/a |
| `spec/webhooks/upcoming_events_empty.json` | spec | Verbatim example value `NoWebhooksFound` of the 200 response of `paths./webhooks/{webhookID}/events.get` in `spec/bridge-openapi.json` | n/a |
| `spec/webhooks/logs.json` | spec | Verbatim example value `WebhookEventsFound` of the 200 response of `paths./webhooks/{webhookID}/logs.get` in `spec/bridge-openapi.json`: `count` 2 and deliveries of `wh_event_id_123` and `wh_event_id_456`, each `status` 200 with `response_body` `{"message":"OK"}` | n/a |
| `spec/webhooks/logs_empty.json` | spec | Verbatim example value `NoWebhookEventsFound` of the 200 response of `paths./webhooks/{webhookID}/logs.get` in `spec/bridge-openapi.json`, `{"data": []}` with no `count` although the schema requires it | n/a |
| `spec/webhooks/send.json` | spec | Verbatim example value of `components.examples.WebhookEventSendSuccessResponse` in `spec/bridge-openapi.json`, the 200 example of `POST /webhooks/{webhookID}/send`: `{message}` only (CD-104) | n/a |
