# Contributing

Thanks for helping with the Bridge Go SDK. This guide gets you from a fresh
clone to a green test run, offline and against the Bridge sandbox. The full
rules (package layout, naming grammar, import direction, redaction, fixtures)
live in [AGENTS.md](AGENTS.md), which is the source of truth; this file only
summarizes them.

## Prerequisites

- Go 1.26 or later (the module declares `go 1.26`).
- Download the dependencies:

  ```bash
  go mod download
  ```

- golangci-lint v2.15, installed as a binary, never as a `go.mod` tool
  dependency:

  ```bash
  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
  ```

## Offline validation

These are the commands from AGENTS.md "Validation commands". `go test ./...`
needs no credentials and no network: offline tests talk to an in-process fake
Bridge server.

```bash
go build ./...
go vet ./...
go test ./...                 # offline: no credentials, no network
go test -race -count=1 ./...
GOTOOLCHAIN=go1.26.11 go vet ./... && GOTOOLCHAIN=go1.26.11 go test ./...   # Go 1.26 floor check
golangci-lint run ./...
go mod tidy -diff
```

All of them must pass before you open a pull request. CI runs the same checks
on Go 1.26 and 1.27.

## Sandbox tests

Sandbox tests are opt-in and hit the real Bridge sandbox at
`https://api.sandbox.bridge.xyz/v0`. To run them:

1. Get a sandbox API key from the Bridge dashboard. Sandbox keys start with
   `sk-test`.
2. Create your local credentials file and set `BRIDGE_API_KEY` in it:

   ```bash
   cp .env.test.example .env.test
   ```

   Never commit `.env.test`; it is gitignored.
3. Run the read-only sandbox tests:

   ```bash
   BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox ./...
   ```

4. Run the state-changing sandbox tests as well:

   ```bash
   BRIDGE_SANDBOX=1 BRIDGE_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...
   ```

How the gates behave:

- Without `BRIDGE_SANDBOX=1` every sandbox test skips, so the default
  `go test ./...` stays offline.
- `BRIDGE_SANDBOX` and `BRIDGE_SANDBOX_WRITE` are read from the environment
  only, never from `.env.test`.
- `BRIDGE_API_KEY` comes from the environment or `.env.test`; the environment
  wins.
- Once `BRIDGE_SANDBOX=1` is set, a missing key or a key that does not start
  with `sk-test` fails the test instead of skipping it.
- Always pass `-count=1` (the test cache cannot see remote state) and run the
  sandbox tests serially.
- Write tests create real sandbox objects: a KYC-approved customer, a funded
  wallet and webhook endpoints. An account holds at most five webhook
  endpoints, so tests delete what they create.

New sandbox tests use the helpers in `internal/sandboxtest`:

- `sandboxtest.RequireWrite(t)` in every state-changing test.
- `sandboxtest.IdempotencyKey(t)` for idempotency keys.
- `sandboxtest.UniqueEmail(t)` for customer emails.
- `sandboxtest.ApprovedCustomer(t)` for a shared KYC-approved customer.
- `sandboxtest.FundedWallet(t)` for a shared wallet funded with `100.00` USDC.

Log only statuses and ids, never keys or personal data. See AGENTS.md
"Sandbox tests" for the full rules.

## Fixtures

- Offline tests use `internal/fakeserver` with literal JSON fixtures under
  `testdata/`. Never marshal an SDK type to build a fixture.
- Scrub every sandbox capture before committing it:

  ```bash
  go run ./internal/cmd/scrubfixtures -in <capture> -out <file>
  ```

- Every fixture gets a provenance row in `testdata/README.md`.
- `TestFixtureLeakScan` must pass; it fails on emails, keys, unscrubbed ids
  and other personal data in fixtures.

See AGENTS.md "Fake server and fixtures" and "Testing rules" for details.

## Changes

- Add one line per change at the end of `## [Unreleased]` in `CHANGELOG.md`.
  Append only; never rewrite an existing line.
- Record any disagreement between the OpenAPI spec and the sandbox in
  `docs/CONTRACT-DECISIONS.md` as a new row with the next free `CD-n` id.
- Never commit secrets (`.env.test`, API keys, private keys).
- Do not add AI-attribution trailers (such as `Co-Authored-By`) to commit
  messages.

## License

By contributing, you agree that your contributions are licensed under the MIT
license in [LICENSE](LICENSE).
