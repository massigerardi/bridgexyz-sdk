# AGENTS.md

Guidance for humans and agents working in this repository, including the
software-factory agents (spec-writer, builder, reviewers, approver) that run in
job worktrees. `CLAUDE.md` is private and gitignored. This file is the tracked
source of truth.

Some helpers named below land with later Phase 1 requirements. The names here
are binding: the job that implements a helper uses the name given here.

## What this is

The Bridge Go SDK: module `github.com/massigerardi/bridgexyz-sdk`, package
`bridge`, an open-source client library for the Bridge API (bridge.xyz). Its
core value is that every call works against the real sandbox
`https://api.sandbox.bridge.xyz/v0`: auth, idempotency, paths and request and
response shapes match what Bridge actually accepts and returns.

It is a library: no server, no UI, no ports to open. The UI and UX review lenses
judge public API consistency (naming grammar, godoc formatting, examples),
godoc clarity and developer ergonomics (API shape, error messages, whether the
examples run as documented). `reviewer-ui` passes when nothing visual applies.

- Plan: `.planning/PROJECT.md`, `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md`
- Research: `.planning/research/`
- Spec: the vendored Bridge OpenAPI spec `spec/bridge-openapi.json`, pinned by
  fetch date and SHA-256 in `spec/README.md`
- Schema map: `docs/SCHEMA-MAP.md`, with the operations table (every in-scope
  operation and its Go package and method) and the shared-types table. Its
  header documents the table grammar
- Contract decisions: `docs/CONTRACT-DECISIONS.md`, the log of
  spec-versus-sandbox disagreements and the SDK behaviour chosen for each, with
  stable `CD-n` ids
- Blinx parity: `docs/BLINX-PARITY.md`, mapping each Blinx facade method to
  its Go SDK method with the semantic differences. Update it when a Go method
  that a facade row names is renamed
- Contributor guide: `CONTRIBUTING.md`, with the sandbox test bootstrap
- Coverage table: `README.md`, one row per `docs/SCHEMA-MAP.md` operation

## Setup

- Go 1.26 or later (the module declares `go 1.26`).
- `go mod download`.
- golangci-lint v2.15, installed as a binary, never as a `go.mod` tool
  dependency:
  `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`.
- For sandbox runs, copy `.env.test.example` to `.env.test` and set
  `BRIDGE_API_KEY`. Never commit `.env.test`.

## Validation commands

```bash
go build ./...
go vet ./...
go test ./...                 # offline: no credentials, no network
go test -race -count=1 ./...
GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./...   # Go 1.26 floor check
golangci-lint run ./...
go mod tidy -diff
```

`.github/workflows/ci.yml` runs build, vet, offline `go test -race`,
golangci-lint, govulncheck and the example build on Go 1.26 and 1.27 for every
push and pull request.

Sandbox (opt-in, hits `https://api.sandbox.bridge.xyz/v0`):

```bash
BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox ./...
BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...   # also state-changing tests
```

Sandbox examples (read-only, one per service, run from the module root; they
read `BRIDGE_API_KEY` from the environment or `.env.test` and need no gate
flag):

```bash
go run ./examples/<group>                                  # e.g. go run ./examples/exchangerates
go run ./examples/associatedpersons -customer <business customer id>
```

Spec drift check, manual only and never run in CI (D-13):
`go run ./internal/cmd/specdrift`.

## Architecture rules

- One package per Bridge docs group, plus `shared`, `internal/*` and the
  inbound `webhook` packages:

  | Package | Holds |
  |---|---|
  | root `bridge` | `Client`, `New`, the options and `Client.Do`. Wiring only. |
  | `shared` | Value types, errors and enums every service uses (`Amount`, `Timestamp`, `Date`, `Nullable[T]`, `Page[T]`, `CursorParams`, `ErrCursorStalled`, `Raw`, `IdempotencyKey`, `Address`, `IdentifyingInformation`, `Document`, `PlaceOfBirth`, `Receipt`, `TransferRailReference`, `DeveloperRejection`, `IsCountryCode`, `APIError`, `ValidationError`, `UnreadableResponseError`, and the cross-service open enums such as `Currency`, `PaymentRail`, `Chain` and `Endorsement`) |
  | `customers`, `associatedpersons`, `kyclinks`, `externalaccounts`, `wallets`, `virtualaccounts`, `transfers`, `liquidationaddresses`, `staticmemos`, `prefundedaccounts`, `exchangerates`, `webhooks` | The 12 services, one `Service` each with its own params, response types and paths. `webhooks` is the webhook management service (endpoints, events, logs) |
  | `webhook` | Inbound webhook verification and event decoding. It sends no request and has no network access |
  | `webhook/webhooktest` | Signing helpers for integrators' webhook handler tests |
  | `internal/transport` | The HTTP client and its one choke point, `transport.Send` |
  | `internal/request` | `PathSegment`, `Path` and the query helpers built on `url.Values` |
  | `internal/pagination` | `All` and `Fail`, the cursor iterators behind every `All` method |
  | `internal/testkit` | Test helpers more than one package needs: `Root`, `Path`, `RedactionOutputs`, `ContainsSecret` |
  | `internal/fakeserver` | The offline fake Bridge server for tests |
  | `internal/sandboxtest` | Gates and values for opt-in sandbox tests |
  | `internal/dotenv` | The `.env.test` loader |
  | `internal/schemamap` | Reads `docs/SCHEMA-MAP.md` for the drift check |
  | `internal/cmd/scrubfixtures` | The fixture scrub tool (D-09) |
  | `internal/cmd/specdrift` | The manual spec drift check (D-13) |
  | `examples/...` | One read-only sandbox example per service, `examples/<group>/main.go` |

- Import direction: root → services → internal → shared; webhook → shared only; services never import each other

  Enforced by `TestImportDirection` in `imports_test.go`, whose layout table
  lists exactly what each package may import:

  | Package | May import (module packages) |
  |---|---|
  | root `bridge` | any, except `webhook` and `webhook/webhooktest` |
  | `shared` | none |
  | `internal/transport`, `internal/request`, `internal/pagination`, `internal/testkit` | `shared` |
  | `internal/dotenv`, `internal/schemamap`, `internal/cmd/scrubfixtures` | none |
  | `internal/fakeserver` | `internal/testkit` |
  | `internal/sandboxtest` | `shared`, `internal/transport`, `internal/dotenv`, `internal/testkit` |
  | `internal/cmd/specdrift` | `internal/schemamap` |
  | the 12 services | `shared`, `internal/transport`, `internal/request`, `internal/pagination` |
  | `webhook` | `shared` |
  | `webhook/webhooktest` | `webhook`, `shared` |
  | `examples/...` | root, `shared`, the 12 services, `internal/dotenv` |

  `_test.go` files are exempt, so tests in any package may also import
  `internal/testkit`, `internal/fakeserver` and `internal/sandboxtest`. A
  package missing from the layout fails the test. Adding a package means adding
  a row to both tables.
- Every request goes through one choke point, `transport.Send`. Its policy runs
  before any network call, in this order: path check, method allowlist, body
  rules, `simulate_` refusal on a live client, idempotency. The path check also
  refuses a segment that unescapes to a control character.
- `Client.Do` is the escape hatch for unwrapped endpoints. It refuses `#`,
  splits at the first `?`, parses the query with `url.ParseQuery` and
  delegates everything else to `transport.Send`. It adds no check of its own
  (CD-24).
- The transport verbs are `Get`, `Post`, `PostBodiless`, `PostKeyless`, `Put`
  and `Delete`. A POST needs a caller-supplied `shared.IdempotencyKey`; the SDK
  never generates one. The only keyless POST is
  `/customers/{id}/external_accounts/{id}/verify` (`PostKeyless`). Keyed POSTs
  without a body use `PostBodiless`. GET, PUT and DELETE never carry a key.
- No base URL exists anywhere: the host comes from the sandbox flag. No
  retries. Redirects are refused. Responses are capped at 10 MiB.
  `Content-Type: application/json` goes on every request. `New` refuses a
  blank key (`ErrAPIKeyRequired`), and refuses an `sk-test` key without
  `WithSandbox` or a non-`sk-test` key with it (`ErrKeyHostMismatch`), before
  any I/O.
- Every caller-supplied path segment goes through `request.PathSegment`, which
  refuses a blank id, `.`, `..` and any id containing `/`, literally or
  percent-encoded, with a `*shared.ValidationError` before any request. Paths
  are joined with `request.Path` (never `JoinPath`). Queries are built from
  `url.Values` through the `internal/request` helpers.
- `bridge.go` and its 12 `Client` fields are pre-wired (FND-14), so service
  jobs never edit `bridge.go`. A service job touches only `<service>/`,
  `testdata/{spec,sandbox}/<service>/`, its `CHANGELOG.md` line and appended
  `docs/CONTRACT-DECISIONS.md` rows. A service that needs a new `shared` type
  gets a separately queued requirement.
- Top-level response types (the resource a method returns and each
  `Page[T].Data` item) embed `shared.Raw`. Nested structs do not (D-01, D-02,
  CD-23).
- Money is `shared.Amount`, a JSON string. Optional amounts are `*Amount` with
  `omitempty`, never `omitzero`. Times are `shared.Timestamp`, dates
  `shared.Date`, clearable fields `shared.Nullable[T]` tagged `omitzero` and
  built with `shared.Null[T]()` or `shared.Some(v)`, lists
  `shared.Page[T]{Count, Data}` with no `HasMore`. Enums are open string types:
  unknown values decode without error.
- Cursor lists: a service's list params embed `shared.CursorParams`. `List`
  calls `Validate` and builds the query with `request.SetCursorParams`. `All`
  returns `pagination.Fail` when the params are invalid, or set a cursor or a
  filter Bridge forbids alongside a cursor (CD-25). Otherwise it returns
  `pagination.All` with a `fetch` that copies the params and overwrites their
  `CursorParams` with the one it receives.
- Local refusals return `*shared.ValidationError` (or a documented sentinel)
  before any I/O. A status ≥ 300 returns `*shared.APIError` (CD-15). A 2xx or
  5xx body that cannot be read or decoded returns
  `*shared.UnreadableResponseError`.
- No new runtime dependency beyond `shopspring/decimal` without a recorded
  decision in `.planning/PROJECT.md`.

## Naming grammar

- Each service type is `Service`, built by `NewService`.
- Path constants are unexported `path<Thing>` (`pathExchangeRates`).
- Method signatures are `(ctx, path IDs…, params, key)`, in the order Blinx
  uses.
- Verbs: `Create`, `Get`, `List`, `All`, `Update`, `Delete`. `All` exists only
  for cursor lists and returns an `iter.Seq2` built on `pagination.All`.
- `ListForCustomer` / `AllForCustomer` when a primary global list also has a
  per-customer route (transfers).
- `ListAcrossCustomers` / `AllAcrossCustomers` for the global list of a
  customer-scoped resource.
- The customer-scoped route takes the plain verb. The route addressed by the
  resource id alone takes the `ByID` suffix (`GetByID`, `UpdateByID`,
  `DeleteByID`).
- Params are `<Action>Params` for the package's main resource
  (`transfers.CreateParams`) and `<Resource><Action>Params` for secondary
  resources (`liquidationaddresses.DrainListParams`). This is a recorded
  departure from the Definition of Done's `<Resource><Action>Params` wording,
  made to avoid stuttering names such as `transfers.TransferCreateParams`
  (CD-29).
- Enum constants are prefixed with their type and use Go initialisms
  (`CurrencyUSD`, `PaymentRailACHPush`). Every enum type has `IsKnown()`.
- Go initialisms: `ID`, `URL`, `API`, `KYC`.
- No package name repeated in a type name.

## Code style

- Files under 300 lines. A function does one thing.
- Names say what a variable contains or what a function does. No
  abbreviations except Go initialisms.
- No commented-out code. Handle every error explicitly.
- Imports grouped stdlib, external, internal (goimports local prefix
  `github.com/massigerardi/bridgexyz-sdk`).
- Godoc on every exported identifier, exported struct fields and interface
  methods included (embedded fields are exempt). Enforced by
  `TestExportedIdentifiersHaveGodoc` in `godoc_test.go`.
- Use `new(expr)` instead of pointer helpers such as `String()` or `Ptr()`.
- Compare decimals with `Equal`, never `==` or `reflect.DeepEqual`.
- Error messages start with `bridge:` and never echo API keys, request or
  response bodies, Bridge's error messages or URLs with a query.

## Testing rules

1. Offline tests use `internal/fakeserver` with literal JSON fixtures. They
   assert method, path, query and body bytes exactly, and assert
   `Idempotency-Key` present or absent.
2. Tests never marshal an SDK type to build a response or a fixture.
3. Never assert JSON error text: it differs between Go 1.26 and 1.27.
4. Every credential- or PII-bearing type gets a formatter test through
   `testkit.RedactionOutputs`, whose 9 outputs are `%v %+v %#v %s %q %x %d`,
   slog text and slog JSON. Each output is checked for each sentinel with
   `testkit.ContainsSecret`, which matches text, lowercase hex, decimal bytes
   and standard base64. See [Redaction](#redaction).
5. Tests resolve module-root files (`testdata/`, `.env.test`) with
   `testkit.Path(t, ...)`, never with a relative path.
6. Tests run offline by default. Network tests are sandbox tests (below).

## Redaction

How a type that carries a secret or PII plugs into the harness:

- A secret or PII never sits in a direct field of a struct reachable through
  a pointer field of a printable struct. Keep it behind its own pointer, as
  `transport.Client` keeps the API key in `credentials`.
- A PII-bearing type implements value-receiver `Format` (or `String` and
  `GoString`) and `LogValue`. It also implements `MarshalJSON` only when it is
  never wire-encoded (`APIError`, `IdempotencyKey`).
- A wire-encoded type that contains PII, such as a params or response struct
  holding an `Address`, an email or an account number, implements its own
  `LogValue`. slog's JSON handler encodes a value without `LogValue` through
  `json.Marshal`, which is the unredacted wire format.
- `shared.Page[T]` logs its count and each item through the item's own
  `LogValue`, and logs `[REDACTED]` for an item type without one, so a list
  item type that carries PII must implement value-receiver `LogValue`.
- Every such type gets a `TestRedact*` test that runs
  `testkit.RedactionOutputs` on its value, its pointer and a containing
  struct, and checks each sentinel with `testkit.ContainsSecret`.

Recorded decisions:

- Resource ids in paths (`cus_...`, `ea_...`) are not PII. They appear in
  error text, `APIError.Path` and transport errors. Queries never do:
  transport errors strip the query from every directly nested `*url.Error`.
- The caller's `http.Client` transport (`WithHTTPClient`) is trusted. It sees
  the `Api-Key` header, and its errors pass through with only the
  `*url.Error` query stripped.
- `RawJSON()` bytes are the unredacted response. Callers must not log them.

## Fake server and fixtures

```go
server := fakeserver.New(t, map[string]fakeserver.Route{"GET /exchange_rates": {Status: 200, Fixture: "sandbox/exchangerates/get_usd_mxn.json"}})
client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
```

- Route keys are the method, one space and the escaped path
  without the `/v0` prefix and without the query.
- The fake server's RoundTripper asserts https, host `api.sandbox.bridge.xyz`
  and the `/v0/` prefix, and never reaches the network.
- Its rules are independent of the transport: `Api-Key` equals
  `sk-test-fake`, the User-Agent starts with `bridge-sdk-go/`, `Content-Type`
  and `Accept` are `application/json` on every request, and `Idempotency-Key`
  is checked against the fake server's own keyless regex. `ExpectEmptyBody` is
  declared per route, never in a central table.
- Queries and bodies are asserted through `server.Recorded()`.
- Fixtures are response bodies only. The status and response headers
  (`X-Request-Id`, `Retry-After`) go on the `Route`.
- Fixture folders:
  - `testdata/spec/<group>/<operation>.json`: verbatim spec examples.
  - `testdata/sandbox/<group>/<operation>.json`: Blinx sandbox captures,
    ported only when a job needs them and always re-scrubbed with
    `go run ./internal/cmd/scrubfixtures -in <capture> -out <file>` (D-09).
  - `testdata/errors/<status>_<case>.json`: error bodies.
  - `testdata/webhook/`: signed webhook vectors, read directly by the webhook
    tests. `.gitattributes` marks them `-text`; never reformat them. The
    public key `test_key.pub.pem` is committed and the tests verify through
    it. The private signing key `test_key.pem` is gitignored and never
    committed.
- Every fixture has a provenance row in `testdata/README.md`: fixture, source
  (`sandbox`, `spec`, `docs-derived`, `schema-derived` or `generated`), origin
  file and capture date.
- `TestFixtureLeakScan` fails on emails, `sk-` or `sk_` keys, PEM private
  keys, UUIDs, unscrubbed Bridge ids, `0x` wallet addresses, 6 to 17 digit
  strings and personal names in name fields and messages (under `sandbox/` and
  `errors/`). An exception needs an allowlist entry with a reason (D-11). An
  allowance that matches no finding fails the scan.

## Sandbox tests

- `sandboxtest.APIKey(t)` or `sandboxtest.Client(t)` skip the test unless
  `BRIDGE_SANDBOX=1`; the skip message contains `set BRIDGE_SANDBOX=1`.
- `sandboxtest.RequireWrite(t)` also needs `BRIDGE_SANDBOX_WRITE=1`. Call it in
  every state-changing test.
- Idempotency keys come from `sandboxtest.IdempotencyKey(t)` and emails from
  `sandboxtest.UniqueEmail(t)`.
- `sandboxtest.ApprovedCustomer(t)` returns the id of a KYC-approved customer
  (status `active`) with a US residential address and only the `base`
  endorsement, created once per test binary and cached. It needs
  `BRIDGE_SANDBOX_WRITE=1`. Tests that change customer state create their own
  customer.
- `sandboxtest.FundedWallet(t)` returns a `sandboxtest.Wallet{CustomerID, ID}`:
  a `base` wallet on `ApprovedCustomer`'s customer funded with a simulated
  `100.00` `usdc` deposit, created once per test binary and cached, failure
  included (D-12). It needs `BRIDGE_SANDBOX_WRITE=1`. The helper polls only in
  test code; SDK methods never wait or retry (D-14). A test that must control a
  wallet's balance creates its own wallet.
- Credentials come from the environment or `.env.test`; the environment wins.
- With `BRIDGE_SANDBOX=1`, a missing or non-`sk-test` `BRIDGE_API_KEY` fails
  the test instead of skipping it. The gate flags are read from the
  environment only, never from `.env.test`.
- Gate with environment variables, never a build tag. Always run with
  `-count=1`: the test cache cannot see remote state. Run serially.
- Log only statuses and ids, never keys or PII.
- Godoc phrases sandbox observations as "observed in sandbox on <date>".

## Contract decisions and changelog

- `docs/CONTRACT-DECISIONS.md` is append-only, with stable ids `CD-n` that are
  never renumbered. A job appends rows with the next free id and cites ids in
  godoc.
- Its sandbox-verified values are `no`, `n/a (offline behaviour)` or
  `yes (YYYY-MM-DD, REQ-ID)`.
- `docs/SCHEMA-MAP.md` is the drift-scope source: a job updates its row when a
  method name changes.
- A job that adds or renames an endpoint method, or changes whether its
  sandbox test observes a 2xx, updates that endpoint's row in the `README.md`
  coverage table.
- Each requirement's job appends exactly one `CHANGELOG.md` line at the end of
  `## [Unreleased]` / `### Added`, ending with the requirement id in
  parentheses, for example `(FND-02)`.
- `.gitattributes` marks `CHANGELOG.md`, `docs/CONTRACT-DECISIONS.md` and
  `testdata/README.md` `merge=union`, so parallel jobs' appended lines and rows
  merge without conflict. Union merge keeps both sides of any clashing hunk, so
  a job only appends to these three files and never rewrites an existing line
  in them; a change to an existing line runs in a job that no other in-flight
  job overlaps on that file. There is no consolidation step.

## Definition of Done

An endpoint requirement is done when all of these hold (`.planning/REQUIREMENTS.md`):

1. The method and its types have godoc, and names follow this file's
   [Naming grammar](#naming-grammar).
2. An offline unit test decodes a literal JSON fixture (a verbatim spec example
   under `testdata/spec/` or a scrubbed sandbox capture under
   `testdata/sandbox/`) through the fake server. Method, path, query and
   request body bytes are asserted exactly, and the idempotency-key header is
   asserted present or absent per route. Tests never round-trip the SDK's own
   structs.
3. An opt-in sandbox test (`BRIDGE_SANDBOX=1`, plus `BRIDGE_SANDBOX_WRITE=1`
   when it changes state) passes locally against
   `https://api.sandbox.bridge.xyz/v0` with `.env.test` credentials. If the
   sandbox cannot exercise it, the reason is recorded in
   `docs/CONTRACT-DECISIONS.md`.
4. Any disagreement between the spec and the sandbox is recorded in
   `docs/CONTRACT-DECISIONS.md`, with the behaviour the SDK chose.
5. `go build ./...`, `go vet ./...`, `golangci-lint run` and `go test ./...`
   (offline) pass.
6. A `CHANGELOG.md` `[Unreleased]` entry is added.

## Git rules

- Branch from `main`. Planning lives in `.planning/` on `main`; factory job
  branches never edit `.planning/`.
- Never push unless asked. Pushing and tagging are human steps.
- **Never add `Co-Authored-By` or any AI-attribution trailer to commit
  messages.**
- Never commit `.env.test` or any secret. `.env*` is gitignored except
  `.env.test.example`.
