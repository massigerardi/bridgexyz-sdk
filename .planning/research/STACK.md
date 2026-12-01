# Stack Research

**Domain:** Open-source Go API client SDK for the Bridge (bridge.xyz) stablecoin API: customers/KYC, virtual accounts, external accounts, wallets, transfers, liquidation addresses, webhooks
**Researched:** 2026-12-01
**Confidence:** HIGH overall. Toolchain behaviour, JSON encoding, the webhook signature scheme and lint config were verified by running code on go1.27.3 **and** go1.26.11 locally. Library and action versions were read from proxy.golang.org, go.dev and the GitHub releases API today.

> **Baseline.** This reuses the sibling `yellowcard-sdk` STACK research (2026-11-28) and re-verifies it. Every version it lists is still current as of 2026-12-01 (see Version Compatibility). The sibling research assumed a **Go 1.27 floor**. The sibling project then moved to **1.26** (its `go.mod` says `go 1.26`), and this project starts at 1.26. Several of the sibling's 1.27-only recommendations therefore **do not apply here**. They are marked **DELTA** below, along with the places where Bridge's wire format differs from YellowCard's.

> **Confidence method.** The GSD `classify-confidence` seam rates `webfetch`/`websearch` as LOW. A claim is marked **HIGH** only if it was also checked against a primary source: code executed on the local toolchains, `go doc`/`$GOROOT/api/go1.*.txt`, proxy.golang.org, the GitHub releases API, Bridge's OpenAPI spec, or Blinx's sandbox-verified source. A claim backed only by documentation prose is MEDIUM or LOW.

---

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended | Confidence |
|------------|---------|---------|-----------------|------------|
| Go | `go 1.26` directive in `go.mod`. CI runs on **1.26.x** (currently go1.26.11) and **1.27.x** (currently go1.27.4) | Language and toolchain floor | Matches the project decision. 1.26 is supported upstream until Go 1.28 ships (about Feb 2027). Everything this SDK needs is available at 1.26: `iter.Seq2` (1.23), `T.Context()` (1.24), `crypto/rand.Text()` (1.24), `testing/synctest` GA (1.25), `errors.AsType` (1.26), `new(expr)` (1.26), `testing/cryptotest` (1.26). Do **not** add a `toolchain` line. It does nothing for consumers of a library. | HIGH |
| `github.com/shopspring/decimal` | **v1.6.0** (2026-10-18) | Money amounts and rates | Arbitrary precision, so any decimal string Bridge sends round-trips without loss, including 18-decimal token amounts on liquidation drains or wallet history. Immutable value type whose zero value is 0. MIT licence, **zero transitive deps**, `go 1.10` floor. It is the de facto Go decimal type, so integrators probably already have it. v1.5/v1.6 (Oct 2026) fixed a decode DoS (`MaxDecodeExponent`) and data races, and added CI on 1.26/1.27. This is the same choice as the sibling, so the two SDKs share one `Amount` idiom. | HIGH |
| `encoding/json` (v1 API) | stdlib | Wire encoding | Import `encoding/json` only. On a 1.27 toolchain it runs on the v2 engine automatically. On 1.26 it is the classic engine. Custom `MarshalJSON`/`UnmarshalJSON` behave identically on both (verified). The v1 API ignores unknown fields, which is the forward-compatible behaviour an SDK needs as Bridge adds response fields. | HIGH |
| `crypto/rsa` + `crypto/sha256` + `crypto/x509` + `encoding/pem` + `encoding/base64` | stdlib | Incoming webhook verification (RSA-SHA256, PKCS#1 v1.5) | **DELTA vs sibling (HMAC).** Bridge signs with a per-endpoint RSA key. `rsa.VerifyPKCS1v15` does it with no third-party crypto. In 1.26, PKCS#1 v1.5 *encryption* was deprecated. PKCS#1 v1.5 *signatures* are not deprecated (checked in `api/go1.26.txt`). | HIGH |
| `iter` (`iter.Seq2[T, error]`) | stdlib (1.23) | Auto-pagination | **DELTA vs sibling.** Almost every Bridge list endpoint uses cursors (`limit`/`starting_after`/`ending_before`), so iterators apply broadly here. See Pattern 5. | HIGH |

### Supporting Libraries (all stdlib; nothing else enters `go.mod`)

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `errors.AsType[E]` | 1.26 | Typed error matching | `IsNotFound(err)` etc. via `errors.AsType[*APIError](err)`. Wrapped errors match. |
| `crypto/rand.Text()` | 1.24 | Unique idempotency keys **in tests and examples only** | Returns 26 random base32 characters. **DELTA:** the sibling research suggested stdlib `uuid`, which is **1.27-only** and fails to compile on the 1.26 CI row (verified). The SDK itself never generates keys (PROJECT.md rule). |
| `testing/synctest` | 1.25 GA | Deterministic webhook staleness tests | Inside `synctest.Test` the clock starts at 2000-01-01T00:00:00Z, so the `t=` freshness window can be tested without a clock seam in the public API. Use `synctest.Wait`. **Do not use `synctest.Sleep`, which is 1.27-only.** |
| `testing/cryptotest.SetGlobalRandom` | 1.26 | Deterministic RSA keys within one Go version | Optional. **Caveat (verified):** the same seed yields *different* keys on 1.26.11 and 1.27.3, so it cannot back byte-exact golden signatures across the CI matrix. Commit a test key instead (Pattern 3). |
| `net/http/httptest` (`NewServer`, `NewRecorder`) | stdlib | Offline contract tests | **DELTA:** `httptest.NewTestServer` is 1.27-only. Do not use it. |
| `net/http` `MaxBytesReader` / `io.LimitReader` | stdlib | Webhook body cap / response body cap | Read at most `max+1` bytes and return an error when the limit is exceeded. |
| `log/slog` `LogValuer` + `fmt.Formatter`/`GoStringer` | stdlib | Redaction of API keys and PII | Implement `String`, `GoString`, `Format` and `LogValue` on credential- and PII-bearing types (same as the sibling's `redact.go`). |

### Development Tools

| Tool | Version | Purpose | Notes | Confidence |
|------|---------|---------|-------|------------|
| golangci-lint | **v2.15.0** (2026-10-16) | Lint and format | v2 config (`version: "2"`). The config below passed `golangci-lint config verify` with v2.15.0 locally. Install as a **binary**, never as a `go.mod` `tool` dep. | HIGH |
| `golangci/golangci-lint-action` | **v9** (v9.3.0) | CI lint | Needs `actions/setup-go` first. Pin `version: v2.15`. | HIGH |
| govulncheck | `golang.org/x/vuln` **v1.10.0** (2026-11-17) | Stdlib and dependency CVE scan | Run `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...` in each matrix row (`pkg@version` ignores the module's `go.mod`, so it adds no requires). Alternative: `golang/govulncheck-action@v1` (v1.1.0). | HIGH |
| `actions/checkout` | **v7** (v7.0.1) | CI | | HIGH |
| `actions/setup-go` | **v7** (v7.1.0, 2026-11-17) | CI | `go-version: ${{ matrix.go }}`, `check-latest: true` so stdlib CVE fixes land. | HIGH |
| `go vet` (includes `stdversion`) | stdlib | Floor guard | **Verified:** on a 1.27 toolchain, `go build` silently accepts a 1.27-only symbol in a `go 1.26` module, but `go vet` reports `uuid.New requires go1.27 or later (module is go1.26)`. The vet step plus the 1.26 matrix row together keep the floor honest. | HIGH |
| `go mod tidy -diff` | stdlib | CI tidy check | Exits non-zero when `go.mod`/`go.sum` need changes. | HIGH |
| Dependabot | GitHub-native | `gomod` + `github-actions`, weekly | The only low-effort way to keep action majors current. | HIGH |
| `gh release create` | GitHub CLI | Release notes from the CHANGELOG | No goreleaser: a library ships no binaries. | HIGH |

---

## Key Patterns (prescriptive)

### 1. Money: an SDK-owned `Amount` that marshals as a **JSON string** (DELTA vs sibling)

Bridge's OpenAPI spec types every amount, balance and rate as `type: string` (`amount` 24 times, `balance` 5, `subtotal_amount`, `exchange_fee_amount`, `developer_fee_amount`, `buy_rate`/`sell_rate`/`midmarket_rate`, …). YellowCard used JSON numbers, so **the sibling's `Amount.MarshalJSON` (bare number) must not be copied verbatim.**

```go
// Amount is an exact decimal amount. It encodes as a JSON string.
type Amount struct{ decimal.Decimal }

func (a Amount) MarshalJSON() ([]byte, error) {
	return strconv.AppendQuote(nil, a.StringFixed(max(0, -a.Exponent()))), nil
}
// UnmarshalJSON: accept "12.34", 12.34 and null (→ zero); reject "" and garbage;
// bound the exponent (reuse the sibling's maxAmountExponent guard).
```

- **Why a wrapper even though shopspring already quotes by default:** `decimal.MarshalJSONWithoutQuotes` is a process-wide global. If an integrator sets it, every bare `decimal.Decimal` field turns into a JSON number (verified: `{"d":10.5}`), while the wrapper stays `"10.5"`. The SDK's wire format must not depend on integrator globals.
- **Keep the caller's scale (`StringFixed(-exp)`), don't normalize (MEDIUM).** Verified: `String()` turns `"1.50"` into `"1.5"` and `"-0.10"` into `"-0.1"`. `StringFixed(max(0,-exp))` keeps `"1.50"`, expands `"1e3"` to `"1000"` and never emits exponent notation. Echoing exactly what Bridge sent keeps golden-fixture round-trips byte-identical. Whether Bridge accepts more than 2 fiat decimals on create is **unverified**. A sandbox test should check it.
- **Empty string `""` is a decode error.** shopspring rejects it (verified). If the sandbox shows Bridge sending `""` for absent amounts, decode it to zero and record a contract decision. Don't guess in advance.
- **Never use `omitzero` on `Amount`.** The promoted `IsZero()` drops a genuine `"0"` (verified again here). Optional amounts are `*Amount` + `omitempty`. golangci `modernize` would suggest `omitzero`, so disable that analyzer.
- **Tests:** compare with `.Equal()`, never `==`/`reflect.DeepEqual` (internal `*big.Int` + exponent).

### 2. Timestamps: RFC 3339 strings, not milliseconds (DELTA vs sibling)

The spec has `created_at`/`updated_at` as `string, format: date-time` in 22 and 14 places, a bare string in 3, and an **integer in 1**. Milliseconds appear in query filters (`updated_after_ms`, `updated_before_ms`) and in the webhook header `t=`.

- A tolerant `Timestamp struct{ time.Time }`: decode RFC 3339 / RFC 3339 Nano strings, integer ms (and a numeric string), `null` → zero. **Encode as RFC 3339 Nano in UTC** (the sibling encodes ms).
- Query params that take ms are typed `time.Time` in params structs and formatted with `strconv.FormatInt(t.UnixMilli(), 10)`.
- Don't assert on JSON error *strings* in tests. Error text differs between the 1.26 and 1.27 engines.

### 3. Webhook signature verification (DELTA vs sibling: RSA, double hash)

**Scheme (HIGH, three independent sources agree):** header `X-Webhook-Signature: t=<ms>,v0=<base64>`. Bridge's own docs state that the signature covers `SHA256(SHA256("<t>." + raw body))` and that *"Go's `rsa.VerifyPKCS1v15` does not hash its input at all, so it needs the Step 2 digest hashed a second time."* Blinx's sandbox-verified `signature.ts` agrees. An executed check on 1.26.11 and 1.27.3 agrees too: a Node `crypto.sign('sha256', digest)` signature verified in Go with the double hash, and failed with a single hash.

```go
inner := sha256.Sum256(append([]byte(t+"."), rawBody...))
outer := sha256.Sum256(inner[:])
err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, outer[:], sig)
```

- **Header parsing:** split on `,`, then on the **first** `=` only (base64 padding contains `=`). Allow **several `v0`** values. Require `t` to be all digits. Decode with `base64.StdEncoding.Strict()` (Bridge says "strict base64 decoding").
- **Freshness:** reject if `|now − t| > tolerance`, with a 10-minute default (Bridge's own suggestion). Bridge re-stamps `t` on every retry, so a stale `t` really is a replay.
- **Keys:** the per-endpoint `public_key` arrives on the Webhook object as **SPKI PEM** (`-----BEGIN PUBLIC KEY-----`), so parse it with `pem.Decode` + `x509.ParsePKIXPublicKey` and require `*rsa.PublicKey`. Also accept literal `\n` escapes, as Blinx does for keys stored in env vars (MEDIUM). Accept **multiple keys** (current plus next) for rotation, and fail closed when none parses.
- **Verify raw bytes before any JSON decode.** The `http.Handler` wraps the body in `http.MaxBytesReader` (1 MiB), verifies, then decodes the typed event. It answers 400 on a stale or bad signature, as Bridge asks.
- **Test helpers for integrators** (exported, for example `bridgetest.SignWebhook(key *rsa.PrivateKey, t time.Time, body []byte) string`) generate a fresh 2048-bit key with `rsa.GenerateKey(rand.Reader, 2048)`. Since 1.26 the reader argument is ignored, and keys under 1024 bits are refused.
- **The SDK's own golden tests** use a **committed throwaway test key** (`testdata/webhook/test_key.pem`, with a header comment saying it is a test key) plus, ideally, **one captured real sandbox delivery** (header, raw body, endpoint public key) as the cross-check fixture. Seeded keygen is not stable across Go versions (verified), so it can't be used here.
- **No constant-time compare needed.** RSA verification has no secret on the verifier side. `VerifyPKCS1v15` is the comparison.

### 4. Offline tests without a base-URL override

PROJECT.md forbids a base-URL option. Tests inject `*http.Client` (`WithHTTPClient`) whose `Transport` is a test `RoundTripper`:

- **Preferred: in-memory.** `roundTripFunc` that calls `handler.ServeHTTP(httptest.NewRecorder(), req)` and returns `rec.Result()`. No sockets. It works inside `synctest` bubbles, and the request URL keeps the **real** sandbox host, so the key/host guard is exercised on every test.
- Alternative: `httptest.NewServer`, plus a transport that rewrites `req.URL.Scheme/Host` to the server's address after the guard has run.
- **Golden fixtures:** `testdata/spec/*.json` is extracted from the vendored OpenAPI examples. `testdata/sandbox/*.json` holds redacted sandbox captures. Compare request bodies by decoding both sides to `any` and using `reflect.DeepEqual`, which needs no go-cmp. Add an `-update` flag to regenerate. Never compare decimals inside decoded structs with `DeepEqual`.
- **net/http replay rule (HIGH, read from `net/http/request.go` `isReplayable`):** the stdlib transport re-sends a POST on a dead keep-alive connection **only if it carries `Idempotency-Key`** and has a re-readable body (`GetBody`, set automatically for `bytes.Reader`). That matches the SDK's semantics. The keyless `verify` POST is never auto-replayed. Document this next to "no retry loop in the SDK".

### 5. Pagination: page method plus `All` iterator (DELTA: applies broadly)

From the spec: list responses are `{"count": <items in this page>, "data": [...]}`. `count` is the **page** count, not a total, and there is **no `has_more`**. `limit` is 1–100 (default 10). Cursors are object ids. Paginated: customers, KYC links, external accounts, wallets (and history), virtual accounts (and history), transfers (and pending), liquidation addresses and drains, static memos (and history), prefunded account history, webhook events. **Not paginated** (no iterator): associated persons, prefunded accounts list, webhooks list, webhook events/logs per endpoint, liquidation address balances.

- `List(ctx, params) (*List[T], error)` returns one page, so callers keep `count` and can page manually. `All(ctx, params) iter.Seq2[T, error]` fetches lazily, sets `starting_after` to the last item's `id`, stops when `len(data) < limit` or `data` is empty, yields the first error once and then stops, and respects `ctx`. This follows stripe-go v85's 2026 revert away from bare-iterator `List` returns (from the sibling research, HIGH).
- **Verify in the sandbox (LOW until checked):** that history endpoints (wallet, virtual account, static memo, prefunded) take an item's `id` as their cursor. Some history items may lack a top-level `id` or use an event id.

### 6. Opt-in sandbox tests (same as sibling, with Bridge names)

- Env-var gating, **no build tags**: `BRIDGE_SANDBOX=1` for reads and additionally `BRIDGE_SANDBOX_WRITE=1` for writes, with `BRIDGE_API_KEY` from the env or from `.env.test`. Otherwise `t.Skip`. Tests are always compiled, vetted and linted.
- Run with `BRIDGE_SANDBOX=1 go test -count=1 -run Sandbox ./...`. **`-count=1` is mandatory**: the test cache can't see remote state.
- Reuse the sibling's ~25-line stdlib `.env.test` loader (`internal/dotenv`). Env vars already set win. Commit `.env.test.example` and gitignore `.env*`.
- Keep sandbox tests serial: shared balances, plus undocumented rate limits.
- Separate `sandbox.yml` workflow on `workflow_dispatch` + nightly `schedule` with repository secrets. **Never** on `pull_request`/`pull_request_target`.

### 7. Go-version feature table (1.26 floor)

| Feature | Release | Use? |
|---------|---------|------|
| `iter.Seq2`, range-over-func | 1.23 | **Yes** (Pattern 5) |
| `T.Context()`, `omitzero` tag, `crypto/rand.Text` | 1.24 | `T.Context()` yes. `rand.Text` in tests/examples. `omitzero` only on struct-typed optionals such as `Timestamp`, **never `Amount`** |
| `testing/synctest` GA | 1.25 | **Yes** (webhook staleness) |
| `errors.AsType`, `new(expr)`, `testing/cryptotest` | 1.26 | **Yes**. `new("x")` replaces `bridge.String()`/`Ptr()` helpers |
| stdlib `uuid`, `httptest.NewTestServer`, `synctest.Sleep`, `encoding/json/v2` GA | 1.27 | **No.** They break the 1.26 CI row. `encoding/json/v2` on 1.26 builds only with `GOEXPERIMENT=jsonv2` (verified) |
| `go fix` modernizers | 1.26 | Run once early, then let golangci `modernize` keep code current |

---

## Installation

```bash
go mod init github.com/massigerardi/bridge-sdk
go mod edit -go=1.26
go get github.com/shopspring/decimal@v1.6.0
go mod tidy

# Dev tooling: binaries only, never go.mod tool deps
brew install golangci-lint                                   # or pin v2.15.0
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

Resulting `go.mod`:

```
module github.com/massigerardi/bridge-sdk

go 1.26

require github.com/shopspring/decimal v1.6.0
```

### `.golangci.yml` (v2; verified with `golangci-lint config verify` on v2.15.0)

```yaml
version: "2"
run:
  timeout: 5m
linters:
  default: standard            # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    - bodyclose
    - noctx
    - errorlint
    - errname
    - gosec
    - musttag
    - usestdlibvars
    - modernize
    - godoclint
    - revive
    - misspell
    - unconvert
    - unparam
    - nolintlint
    - perfsprint
    - exhaustive               # IsTerminal() switches over status enums
    - forbidigo                # bans below
  settings:
    govet:
      enable-all: true
      disable: [fieldalignment, shadow]
    errcheck:
      check-type-assertions: true
    godoclint:
      default: basic
      enable: [require-doc]
    modernize:
      disable: [omitzero]      # would silently drop zero Amounts
    exhaustive:
      default-signifies-exhaustive: true   # open-set enums keep a default branch
    forbidigo:
      forbid:
        - pattern: ^http\.DefaultClient$
        - pattern: ^decimal\.MarshalJSONWithoutQuotes$
        - pattern: ^decimal\.DivisionPrecision$
    revive:
      rules:
        - name: exported
        - name: package-comments
  exclusions:
    presets: [std-error-handling, common-false-positives]   # not "comments": it hides missing godoc
    rules:
      - path: _test\.go
        linters: [gosec, noctx, bodyclose, godoclint, unparam]
      - path: ^examples/
        linters: [godoclint]
formatters:
  enable: [gofmt, goimports]
  settings:
    goimports:
      local-prefixes: [github.com/massigerardi/bridge-sdk]
```

The `forbidigo` rules fired on a deliberate `decimal.MarshalJSONWithoutQuotes` assignment in the local check. They are a mechanical guard that factory review agents can rely on.

### CI (`.github/workflows/ci.yml`)

```yaml
on: { push: { branches: [main] }, pull_request: {} }
permissions: { contents: read }
jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      fail-fast: false
      matrix: { go: ['1.26.x', '1.27.x'] }
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version: '${{ matrix.go }}', check-latest: true }
      - run: go mod tidy -diff
      - run: go vet ./...                      # includes stdversion: catches 1.27-only APIs
      - run: go test -race -shuffle=on -count=1 -coverprofile=cover.out ./...
      - run: go build ./examples/...
      - run: go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with: { go-version: '1.27.x' }
      - uses: golangci/golangci-lint-action@v9
        with: { version: v2.15 }
```

- **DELTA vs sibling research:** that research said "no 1.26 row" because it assumed a 1.27 floor. Here the 1.26 row is the main floor guard. When Go 1.28 ships (about Feb 2027), move the matrix to `['1.27.x','1.28.x']` and raise the floor to 1.27 in a recorded decision. That also unlocks stdlib `uuid` and `NewTestServer`.
- Single OS (ubuntu). The SDK is pure Go with no cgo and no file paths in the library.
- Under `GOTOOLCHAIN=auto`, a 1.26 runner meeting a `go 1.26` module does not switch toolchains, so the row tests what it claims to (HIGH, checked locally with go1.26.11).

### Release and versioning (same as sibling)

1. Keep `CHANGELOG.md` in Keep a Changelog 1.1.0 format. Each factory job adds its line under `[Unreleased]` in the same PR.
2. Release: move `[Unreleased]` to `## [0.1.0] - YYYY-MM-DD`, then `git tag -a v0.1.0 -m v0.1.0` and push the tag (only when the user asks).
3. Warm the proxy: `GOPROXY=proxy.golang.org go list -m github.com/massigerardi/bridge-sdk@v0.1.0`. pkg.go.dev needs a detectable LICENSE file (MIT, as in the sibling).
4. `gh release create v0.1.0 --notes-file <section>`.
5. A bad tag gets `retract v0.x.y` in `go.mod` plus a fix tag. **Never move or delete a pushed tag.** The proxy and sumdb cache it forever.
6. Stay in v0.x. Breaking changes are allowed freely, so no `/v2` path suffix is needed.
7. **Naming check:** the GitHub repo **must be named `bridge-sdk`** under `massigerardi` to match the module path. The local directory (`bridgexyz-sdk`) doesn't matter, but a mismatched repo name makes `go get` fail. Package `bridge` differs from the last path element (`bridge-sdk`). That is legal and common (go-github does it), and the README's import example should show it.

---

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|-------------------------|
| shopspring/decimal v1.6.0 | govalues/decimal v0.1.36 | Never here. Capped at 19 significant digits, pre-1.0, no release since Jan 2025. |
| shopspring/decimal | quagmt/udecimal v1.13.0 (2026-11-22) | Never here. Fast and maintained, but 19 decimal places max, with silent truncation. A pass-through SDK must be lossless. |
| shopspring/decimal | cockroachdb/apd/v3 v3.2.3 | Only if you need GDA contexts and rounding traps. Its mutable API is awkward as a field type, and its `go.mod` drags `lib/pq` into consumers' graphs. |
| shopspring/decimal | Plain `string` for amounts | It's tempting because Bridge already sends strings. But callers would then parse and validate money themselves, and `"1,000.00"` would pass the type system. `Amount` keeps exactness and validation, and gives the same type as the sibling SDK. |
| `Amount` (string-encoded) | Bare `decimal.Decimal` fields | Only if you accept that an integrator's `MarshalJSONWithoutQuotes = true` silently changes the request format. Don't. |
| Go 1.26 floor | 1.27 floor | When 1.28 ships, or if stdlib `uuid`/`NewTestServer` become important. Until then 1.26 maximises reach (sibling decision, same rationale). |
| Env-var gating | `//go:build sandbox` | Only if sandbox tests ever need heavy test-only deps. They don't. |
| Hand-written Keep a Changelog | release-please-action v5 | Once there are several maintainers and strict Conventional Commits. |
| gofmt + goimports | gofumpt | If maintainers accept that contributors must run `golangci-lint fmt`, not `go fmt`. |
| Exported verifier funcs + optional `http.Handler` | Handler only | Never handler only. Integrators on other routers (chi, echo, gin) need `VerifySignature(header string, raw []byte, now time.Time, keys...)` as a pure function. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| Stdlib `uuid`, `httptest.NewTestServer`, `synctest.Sleep`, `encoding/json/v2` | **1.27-only**. They break the 1.26 CI row (`go build` on 1.27 does not catch it, `go vet` does) | `crypto/rand.Text`, `httptest.NewServer`/in-memory RoundTripper, `synctest.Wait`, `encoding/json` |
| Copying the sibling's number-encoding `Amount.MarshalJSON` | Bridge's spec types amounts as **strings** | String-encoding `Amount` (Pattern 1) |
| Single SHA-256 before `rsa.VerifyPKCS1v15` | Fails every real Bridge delivery (verified) | Double hash: `sha256(sha256("<t>."+raw))` |
| HMAC / `hmac.Equal` for webhooks (sibling pattern) | Bridge uses RSA public keys, not shared secrets | `rsa.VerifyPKCS1v15` against the endpoint's public key(s) |
| Lenient base64 (`StdEncoding` without `Strict()`) or `RawStdEncoding` | Bridge specifies strict decoding. Lenient decoders accept non-canonical padding bits | `base64.StdEncoding.Strict()` |
| `strings.Split(part, "=")` on the signature header | Breaks on base64 `=` padding | `strings.Cut(part, "=")` |
| Seeded keygen for golden signatures | Different keys on 1.26 vs 1.27 for the same seed (verified) | Committed test key PEM + captured sandbox delivery |
| Setting `decimal.MarshalJSONWithoutQuotes` or any decimal global | Process-wide, and a data race at runtime | `Amount` wrapper. `forbidigo` enforces this |
| `float64` for money or rates | Loses precision | `Amount` |
| `omitzero` on `Amount` | Drops genuine zero amounts | `*Amount` + `omitempty` |
| A public base-URL option | Bypasses the key/host guard (project rule) | `WithHTTPClient` + test RoundTripper |
| `http.DefaultClient` | No timeout, and it is shared global state | `&http.Client{Timeout: 30 * time.Second}` default; never follow redirects (sibling practice) |
| testify, gomock, go-cmp, godotenv | Test-only requires still land in `go.mod` and consumers' module graphs. godotenv is stagnant (v1.5.1, 2023) | stdlib `testing`, `reflect.DeepEqual` on decoded `any`, the sibling's 25-line dotenv loader |
| `go get -tool` for golangci-lint/govulncheck | Hundreds of requires join consumers' MVS | Binaries, or `go run pkg@version` |
| goreleaser | Ships binaries. A library has none | Annotated tag + proxy warm-up + `gh release` |
| Sandbox tests on `pull_request(_target)` | Fork PRs get no secrets, and `_target` runs untrusted code with secrets | `workflow_dispatch` + `schedule` |

## Stack Patterns by Variant

**If the sandbox shows Bridge sending `""` or `null` for an amount:**
- Decode `""` to zero (or to a nil `*Amount`) and record a contract decision, because one bad field must not fail a whole list decode.

**If Bridge rejects amounts with more than 2 decimals on fiat rails:**
- Keep `Amount` lossless. Add no rounding in the SDK. Surface Bridge's 4xx as `*APIError`. Rounding is a business decision for the caller.

**If a history endpoint's cursor is not the item `id`:**
- Give that endpoint its own `cursor func(T) string` in the internal pager. Keep the public `All` signature unchanged.

**If webhook public keys come back without PEM armour or as PKCS#1 (`BEGIN RSA PUBLIC KEY`):**
- Fall back to `x509.ParsePKCS1PublicKey`. Keep the "first parseable RSA key wins, fail closed" rule.

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| shopspring/decimal v1.6.0 (still `@latest` on 2026-12-01) | Go ≥1.10; verified on 1.26.11 and 1.27.3 | Default `MarshalJSON` quotes (good for Bridge), but don't rely on it. Use the wrapper. |
| golangci-lint v2.15.0 (still latest) | Go 1.27 since v2.13.0; analyses `go 1.26` modules fine | The prebuilt binary is built with go1.27.x. |
| golangci-lint-action v9.3.0 | golangci-lint ≥ v2.1.0 | Needs `setup-go` first. |
| setup-go v7.1.0, checkout v7.0.1, govulncheck-action v1.1.0, codecov-action v7.1.1, upload-artifact v7.0.2 | GitHub-hosted ubuntu | All current per the GitHub releases API, 2026-12-01. |
| x/vuln v1.10.0 | Any matrix Go | Run per row. It reports stdlib CVEs of that toolchain. |
| `encoding/json` 1.26 vs 1.27 | v1 `MarshalJSON`/`UnmarshalJSON` | Identical `Amount` behaviour verified on both. Error **text** differs, so don't assert on it. |
| `go 1.26` module | Consumers on Go ≤1.25 | They auto-download 1.26 (`GOTOOLCHAIN=auto`) or fail under `local`. State this in the README. |
| `crypto/rsa` (1.26+) | 2048-bit Bridge keys | Keys under 1024 bits are refused (1.24+). `GenerateKey` ignores its reader from 1.26. |

## Sources

- **Local execution, go1.27.3 and go1.26.11 (HIGH):** `Amount` string round-trip, immunity to the global flag, `String` vs `StringFixed` scale, `omitzero` dropping zero, `""` rejection; Node-signed, Go-verified RSA double hash vs single hash; `go vet` stdversion catching `uuid.New` in a go1.26 module; `encoding/json/v2` excluded on 1.26 without `GOEXPERIMENT=jsonv2`; `cryptotest.SetGlobalRandom` determinism differing across versions; `golangci-lint config verify` and `run` with v2.15.0.
- **`$GOROOT/api/go1.24–1.27.txt` (HIGH):** version of every stdlib symbol cited (`rand.Text` 1.24, `synctest.Test` 1.25, `errors.AsType`/`cryptotest` 1.26, PKCS#1 v1.5 encryption deprecations 1.26, `uuid`/`NewTestServer`/`synctest.Sleep`/json options 1.27). `go doc crypto/rsa.GenerateKey|VerifyPKCS1v15`. `net/http/request.go` `isReplayable`.
- **proxy.golang.org `@latest` (HIGH):** shopspring/decimal v1.6.0 (2026-10-18), golangci-lint/v2 v2.15.0 (2026-10-16), x/vuln v1.10.0 (2026-11-17), govalues v0.1.36 (2025-01-18), udecimal v1.13.0 (2026-11-22), apd/v3 v3.2.3.
- **go.dev/dl `?mode=json` (HIGH):** go1.27.4 and go1.26.11 are the current stable releases.
- **GitHub releases API (HIGH):** checkout v7.0.1, setup-go v7.1.0, golangci-lint-action v9.3.0, govulncheck-action v1.1.0, codecov-action v7.1.1, upload-artifact v7.0.2.
- **Bridge docs, https://apidocs.bridge.xyz/platform/additional-information/webhooks/signature:** header format, double-hash warning naming Go's `rsa.VerifyPKCS1v15`, strict base64, 10-minute tolerance, retries re-stamp `t`. Seam tier LOW (webfetch). Cross-checked by local execution and Blinx, so **HIGH**.
- **Bridge OpenAPI spec (Blinx copy, "Bridge API 1"; HIGH for shape, re-check against the vendored current spec):** amount and rate fields are `string`; `created_at` is mostly `date-time`; list envelope `{count, data}`; `limit` 1–100, default 10; per-endpoint cursor params; webhook `public_key` is SPKI PEM.
- **Blinx `webhooks/signature.ts`, `remote-client/client.ts` (HIGH, sandbox-verified in production):** multiple `v0`, first-`=` split, literal-`\n` PEM fallback, fail-closed key loading, keyless `verify` POST.
- **Sibling `yellowcard-sdk`** `.planning/research/STACK.md` (2026-11-28), `go.mod`, `shared/amount.go`, `internal/{dotenv,fakeserver,sandboxtest}`, `.planning/PROJECT.md` (Go 1.26 floor decision): reused patterns. stripe-go v85 iterator lesson cited from there (HIGH there).
- Hookdeck's Bridge webhook guide (https://hookdeck.com/webhooks/platforms/guide-to-bridge-webhooks-features-and-best-practices): per-webhook key returned on create/update. **LOW**, consistent with the spec.
- Research-store caching (`gsd_run query research-store put`) was not populated this run. The digests live in this file.

---
*Stack research for: Go API client SDK (Bridge stablecoin API)*
*Researched: 2026-12-01*
