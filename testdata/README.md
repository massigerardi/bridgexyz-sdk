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

Fixtures are response bodies only. The status and response headers such as
`X-Request-Id` and `Retry-After` go on the test's `fakeserver.Route`.

## Scrubbing captures (D-09)

Every ported Blinx capture is re-scrubbed by the committed allowlist tool,
which writes only `response.body`:

```bash
go run ./internal/cmd/scrubfixtures -in <capture> -out <file>
```

It keeps amounts, currencies, rails, chains, states, statuses, types, codes,
timestamps and other allowlisted values, keeps the words of `message` strings
with inner emails, ids and long digit runs replaced, and turns every other
string into a placeholder (`X<n>`, or `bridge_<key>_X<n>` for ids). Scrubbed
files are never edited by hand: fix the rule in the tool and run it again.

In the commands below, `$BLINX` is the root of a Blinx checkout.

## Leak scan (D-11)

`TestFixtureLeakScan` in `fixtures_leak_test.go` runs in `go test ./...` and
walks this folder, skipping only this README. It fails on emails (except the
`example.invalid` and `example.com` domains), `sk-` or `sk_` tokens, UUIDs,
`0x` wallet addresses, JSON strings of 6 to 17 digits and, under `sandbox/`
and `errors/`, unscrubbed Bridge-style ids. An exception needs an entry in the
test's `leakAllowances` list with a non-empty reason.

## Provenance

Source is one of `sandbox`, `spec`, `docs-derived` or `schema-derived`.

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
