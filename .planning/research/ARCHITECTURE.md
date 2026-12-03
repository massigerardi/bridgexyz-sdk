# Architecture Research

**Domain:** Open-source Go client SDK for the Bridge (bridge.xyz) stablecoin REST API. Header-auth (`Api-Key`), caller-owned idempotency, cursor lists, RSA-signed webhooks. v0.x covers about 95 operations across 12 documentation groups.
**Researched:** 2026-12-01
**Confidence:** HIGH overall for structure. The design ports decisions already proven in two places: the sibling `yellowcard-sdk` (Go, same author, same factory) and Blinx's production Bridge TypeScript client. Several Bridge wire facts are **HIGH because they come from Blinx's live sandbox captures** (`blinx/service/test/fixtures/bridge/*.json`, 160 files). Items still unverified are tagged inline.

> Confidence note: the `classify-confidence` seam returns LOW/MEDIUM for `websearch`/`webfetch`. Claims here rest mostly on local primary evidence: the vendored OpenAPI (`.planning/research/bridge-openapi.json`), Blinx source with its sandbox-verified comments, Blinx sandbox capture files, and the sibling SDK's shipped code. Web sources only corroborate.

---

## Verdict: what the SDK adopts

| Question | Decision | Evidence |
|----------|----------|----------|
| Single package or sub-packages? | **Sub-packages, one per documentation group, exactly like the sibling as shipped**: root `bridge` (wiring only), `shared`, `internal/...`, plus 12 service packages and a `webhook` package. | The sibling's own research recommended a flat package. It then **shipped the opposite** (yellowcard `CHANGELOG.md`: "The SDK is split into one package per docs section"). The reasons apply even more to Bridge: parallel factory jobs edit separate directories, nouns repeat across groups (History, Event, Balance, Deposit, Drain), and the 300-line file rule holds. |
| Where are the guards enforced? | **One choke point**: `internal/transport.(*Client).Send(ctx, Request, out)`. It owns the key/host guard (built at construction), the POST idempotency rule, the keyless allowlist, the sandbox-only route rule, path checks, redirect refusal, the size cap and error decoding. Services and `Client.Do` both go through it. | Blinx `client.ts`: "`send` enforces both directions … for prepared and hand-built requests alike, before any network". |
| Base URL | Chosen **only** by `WithSandbox()`, between two constants. No `WithBaseURL`, **not even internally**: `internal/transport.New` takes `sandbox bool`, not a URL. Tests reach `httptest` through a host-rewriting `http.RoundTripper` passed via `WithHTTPClient`. | PROJECT.md decision. Blinx "Tests inject `fetch` instead". |
| Idempotency key | A named type `shared.IdempotencyKey`, passed as a **required positional parameter, last**, on every keyed POST method. Keyless POSTs (`externalaccounts.Verify`) have **no key parameter at all**. GET, PUT and DELETE methods have none either. | Blinx facade signatures: key last, PUT/DELETE take none, so a misuse cannot be expressed. The named type turns a swapped `(customerID, vaID, key)` into a compile error. |
| Pagination | `List…` returns one `*shared.Page[T]`. `All…` returns `iter.Seq2[T, error]`, built on one generic `internal/pagination.All`. | Sandbox: `count` is the **page** size, there is no `has_more`, and a cursor cannot be combined with time filters (see Pattern 5). |
| Webhooks | Inbound: package `webhook` (verify, `Event`, `Handler`, generic `DecodeObject[T]`), with **no import of any service package**. Test signing: `webhook/webhooktest`. Management CRUD: service package `webhooks`. | stripe-go precedent (`webhook` vs endpoint management). Blinx `signature.ts`: double SHA-256, multiple `v0`, multiple keys. |
| Simulate endpoints | Methods on their own services (`customers.SimulateKYCApproval`, `wallets.SimulateDeposit`, `virtualaccounts.SimulateDeposit`). The **transport refuses any `simulate_*` path on a live client**, so `Client.Do` cannot bypass the rule. | Blinx checks this per method (a second layer). Go moves it into the choke point. |
| Errors | `*shared.APIError` holds status, code, message, `source.location`, `source.key` names, `x-request-id`, Retry-After, method and path. `Error()` prints **no** provider message and **no** body. Pre-flight refusals are sentinel errors. | Blinx `errors.ts`: the fixed message never carries provider text. The `x-request-id` header is present on every sandbox capture (HIGH). |

---

## Standard Architecture

### System Overview

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Caller                                                                       │
│  c, err := bridge.New(key, bridge.WithSandbox())                             │
│  t, err := c.Transfers.Create(ctx, transfers.CreateParams{…}, key)          │
│  for cu, err := range c.Customers.All(ctx, customers.ListParams{}) { … }    │
│  http.Handle("/bridge", verifier.Handler(onEvent))       // package webhook  │
└───────────────┬──────────────────────────────────────────────┬───────────────┘
                │ outbound                                      │ inbound (no Client)
┌───────────────▼──────────────────────────────────┐ ┌──────────▼───────────────┐
│ ROOT  bridge  (bridge.go, options.go, redact.go) │ │ webhook                   │
│  Client{12 service fields} · New · Do(RawRequest)│ │  ParsePublicKey           │
│  WithSandbox · WithHTTPClient                    │ │  Verifier.Verify          │
├──────────────────────────────────────────────────┤ │  Verifier.ConstructEvent  │
│ SERVICE PACKAGES (only layer that knows paths)   │ │  Verifier.Handler         │
│  customers  associatedpersons  kyclinks          │ │  Event · DecodeObject[T]  │
│  externalaccounts  wallets  virtualaccounts      │ │ webhook/webhooktest       │
│  transfers  liquidationaddresses  staticmemos    │ │  GenerateKey · Signature  │
│  prefundedaccounts  exchangerates  webhooks      │ │  NewRequest               │
├───────────────┬───────────────────┬──────────────┤ └──────────┬───────────────┘
│ internal/     │ internal/         │ internal/    │            │
│ request       │ pagination        │ transport    │            │
│ PathSegment   │ All[T] → Seq2     │ Send (choke) │            │
│ Path, Query   │                   │ Get/Post/…   │            │
├───────────────┴───────────────────┴──────┬───────┤            │
│ shared  (leaf, imports nothing internal)  │◄──────────────────┘
│  APIError · ValidationError · sentinels · Is*        (Timestamp, errors)
│  Amount · Timestamp · IdempotencyKey · Page[T]
│  cross-service enums (Currency, PaymentRail, …) · Address
└───────────────────────────────────────────────────────────────────────────────
                │
     *http.Client (copied; CheckRedirect = refuse; default 30s timeout)
                │
   https://api.sandbox.bridge.xyz/v0   |   https://api.bridge.xyz/v0
```

### Component Responsibilities

| Component | Owns | Must NOT | Imports |
|-----------|------|----------|---------|
| **Root `bridge`** | `Client` with 12 service fields, `New(apiKey, opts...) (*Client, error)`, `WithSandbox`, `WithHTTPClient`, `Client.Do(ctx, RawRequest, out)`, re-exported host constants, redacting `String`/`GoString`/`LogValue` | Know an API path. Offer any base-URL option. Hold state that changes after `New`. | `internal/transport`, every service package, `shared` |
| **`shared`** | `APIError`, `ValidationError`, sentinel errors (`ErrAPIKeyRequired`, `ErrKeyHostMismatch`, `ErrIdempotencyKeyRequired`, `ErrIdempotencyKeyNotAllowed`, `ErrSandboxOnly`, `ErrResponseTooLarge`), `Is*` predicates, `UnreadableResponseError`, `Amount`, `Timestamp`, `IdempotencyKey`, `Page[T]`, **pre-seeded** cross-service enums and `Address` | Import any package of this module | stdlib + decimal lib only |
| **`internal/transport`** | Host constants and selection, key/host guard, `Request` struct, `Send` (single choke point), verb helpers, the route-policy tables (keyless POST and sandbox-only), headers, redirect refusal, response cap, `APIError` building | Know resource types. Retry. Log. Accept a URL. | `shared` |
| **`internal/request`** | `PathSegment(field, id)` (refuses blank, whitespace-only, `.` and `..`, then `url.PathEscape`), `Path(segments...)`, query helpers (`SetIfNotEmpty`, `SetInt`, `SetMillis`) | Build full URLs | `shared` |
| **`internal/pagination`** | `All[T](ctx, limit, fetch, idOf) iter.Seq2[T, error]`, stalled-cursor detection | Know any path or filter | `shared` |
| **Service packages (12)** | Exact path constants, `Service` + `NewService(*transport.Client)`, `XxxParams` with `Validate()` and `values()`, response types, status enums with `IsTerminal()`, PII redaction on their own types | Do HTTP directly. Import another service package (except documented, one-way cases). Edit `shared` or root after Phase 1 (see build order). | `shared`, `internal/{transport,request,pagination}` |
| **`webhook`** | `X-Webhook-Signature` parsing, double-SHA-256 RSA PKCS#1 v1.5 verification over several keys and several `v0` values, tolerance window, `Event` envelope, `DecodeObject[T]`, `http.Handler` with `MaxBytesReader` | Require a `*bridge.Client`. Import service packages. Fail on unknown categories. Print `event_object`. | `shared` |
| **`webhook/webhooktest`** | Throwaway RSA key generation, header signing (`t=<ms>,v0=<b64>`), signed `*http.Request` builder, for integrators' tests and ours | Be imported by non-test code in this module | `webhook`, stdlib |
| **`internal/fakeserver`** | `httptest` server, host-rewriting `RoundTripper`, a route table keyed `METHOD /v0/escaped/path`, an **independent** check of the header rules on every request, verbatim fixtures, request recording | Use SDK structs to build responses. Offer a bypass. | `internal/testkit`, `internal/transport` (to build a client) |
| **`internal/sandboxtest`** | Env gate (`BRIDGE_SANDBOX=1`, writes `BRIDGE_SANDBOX_WRITE=1`), `.env.test` loading, `Transport(t)`, `IdempotencyKey(t)`, `UniqueEmail(t)`, `ApprovedCustomer(t)` (raw transport calls) | Import service packages (import cycles) | `internal/{dotenv,testkit,transport}` |
| **`internal/testkit`, `internal/dotenv`** | Module-root path resolution, the redaction-output helper (copied from the sibling), the `.env` parser | | stdlib |

**Dependency direction (strict, no cycles):**
`root → services → {internal/transport, internal/request, internal/pagination} → shared`; `webhook → shared`; `webhooktest → webhook`. `shared` is the only leaf that every package may import. Test helpers sit beside the graph and never import service packages or root.

---

## Recommended Project Structure

```
bridge-sdk/                         # module github.com/massigerardi/bridge-sdk
├── bridge.go                       # package bridge: Client (12 fields), New, Do, RawRequest, host consts
├── options.go                      # Option, WithSandbox, WithHTTPClient (copied; nil refused)
├── redact.go                       # Client String/GoString/LogValue
├── doc.go                          # package overview, idempotency + sandbox guidance
│
├── shared/
│   ├── errors.go                   # APIError, ValidationError, sentinels, Is* predicates
│   ├── recovery.go                 # UnreadableResponseError (2xx/5xx unreadable = may have landed)
│   ├── amount.go                   # Amount (decimal wrapper, JSON string in/out)
│   ├── timestamp.go                # Timestamp (RFC 3339 / ISO-8601 tolerant; ms ints accepted)
│   ├── idempotency.go              # type IdempotencyKey string; Valid()
│   ├── page.go                     # Page[T]{Count, Data}
│   ├── enums.go                    # Currency, PaymentRail, Chain… (pre-seeded from the spec)
│   └── address.go                  # Address (customers, associated persons, external accounts)
│
├── internal/
│   ├── transport/
│   │   ├── client.go               # New(apiKey, sandbox, *http.Client) (*Client, error); Send
│   │   ├── policy.go               # keylessPostPaths, sandboxOnly rule, checkPath, checkPolicy
│   │   ├── verbs.go                # Get, Post, PostKeyless, Put, Delete → Send
│   │   ├── apierror.go             # decode {code,message,source}, x-request-id, Retry-After
│   │   └── redact.go
│   ├── request/                    # PathSegment, Path, query helpers
│   ├── pagination/                 # All[T]
│   ├── fakeserver/                 # offline server + rewriting RoundTripper + rule checker
│   ├── sandboxtest/                # env gate, Transport(t), ApprovedCustomer(t), keys/emails
│   ├── testkit/                    # Path(t,...), RedactionOutputs
│   └── dotenv/
│
├── customers/                      # CRUD, list/All, ToS links, kyc_link, SimulateKYCApproval
├── associatedpersons/
├── kyclinks/
├── externalaccounts/               # incl. keyless Verify, deactivate/reactivate, global list
├── wallets/                        # incl. total balances, history, SimulateDeposit (undocumented)
├── virtualaccounts/                # incl. history (per account + global), SimulateDeposit (undocumented)
├── transfers/                      # Create, DryRun, Get, List/All, ListForCustomer, Update, Cancel, Execute, Pending
├── liquidationaddresses/           # incl. balances, drains (list, global, pending, execute)
├── staticmemos/
├── prefundedaccounts/
├── exchangerates/
├── webhooks/                       # management: create/list/update/delete/logs/events/Send, global events
│
├── webhook/                        # inbound verification (no network)
│   └── webhooktest/                # signing helpers for tests
│
├── testdata/
│   ├── spec/<group>/<operation>.json        # verbatim spec examples
│   ├── sandbox/<group>/<operation>.json     # scrubbed sandbox captures (seeded from Blinx)
│   ├── errors/<status>_<case>.json
│   └── webhook/golden.json                  # minimal proof of a real Bridge delivery: header, inner digest, public PEM (body withheld, Phase 2 D-01)
│
├── examples/<group>/main.go        # one per service, sandbox only
├── .env.test.example               # BRIDGE_API_KEY=sk-test-…
├── AGENTS.md  README.md  CHANGELOG.md  CONTRIBUTING.md  LICENSE
└── go.mod                          # go 1.26; require <decimal lib>
```

### Structure Rationale

- **Sub-packages, mirroring the sibling as shipped.** The sibling's research argued for a flat package, but its shipped code split into packages. For Bridge the case is stronger. (a) The factory runs **one requirement per job in parallel worktrees**, and separate directories mean separate files, so merges do not conflict. (b) Twelve groups repeat nouns: `wallets.HistoryEvent`, `virtualaccounts.HistoryEvent`, `staticmemos.HistoryEvent`, `liquidationaddresses.Drain`. Flat would force `WalletHistoryEvent`-style prefixes on every one of about 200 types. (c) Godoc for one group stays readable. The cost: users import `bridge` plus the group package for params types, and the transport has to live in `internal/`. The sibling already pays that cost and it works. (HIGH: observed in shipped sibling code.)
- **Package names.** Plural, lowercase, joined, mirroring the docs groups and the sibling: `associatedpersons`, `kyclinks`, `externalaccounts`, `virtualaccounts`, `liquidationaddresses`, `staticmemos`, `prefundedaccounts`, `exchangerates`. Long names are acceptable because callers rarely type them more than once per file.
- **`webhook` vs `webhooks`.** Inbound verification is a different product from endpoint management. It is used by receiver processes that may hold no API key and never touch the network. The singular/plural near-collision follows the stripe-go precedent (`webhook` vs endpoint management). Both package docs must cross-reference each other in the first sentence. Rejected alternative: `webhooks/verify` (callers would write `verify.Handler`, which says nothing).
- **The `testdata/sandbox/` seed comes from Blinx.** Blinx holds 160 scrubbed sandbox captures with ids already replaced (`bridge_cus_X1`, `bridge_trf_X3`). Porting the relevant ones gives offline tests real wire shapes on day one. They are better than spec examples, which PROJECT.md says are sometimes wrong.
- **Pre-seeded `shared` and pre-wired root.** These rules exist for the factory, not for Go's sake. See Build Order.

---

## Architectural Patterns

### Pattern 1: One choke point with a route-policy table

**What:** Every request, whether a service method or `Client.Do`, becomes a `transport.Request` and passes through `Send`. `Send` validates the request against policy **before building any `*http.Request`**. Verb helpers exist only to make service code short and to make misuse hard to write.

```go
// internal/transport
type Request struct {
	Method         string                // GET POST PUT DELETE
	Path           string                // escaped, starts with "/", no "/v0", no query
	Query          url.Values
	Body           any                   // nil = no body
	IdempotencyKey shared.IdempotencyKey // POST only
}

var keylessPostPaths = []*regexp.Regexp{
	// Bridge answers 422 when a key is set here, 200 without (Blinx sandbox, G57-02).
	// Segment class is Bridge's id alphabet only: an id holding %2F or %3F can never match.
	regexp.MustCompile(`^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$`),
}

func (c *Client) checkPolicy(r Request) error {
	if err := checkPath(r.Path); err != nil { // "/" prefix; no ?, #, \, empty, ".", ".." segment
		return err
	}
	if !c.sandbox && hasSimulateSegment(r.Path) { // any segment starting "simulate_"
		return shared.ErrSandboxOnly
	}
	switch {
	case r.Method != http.MethodPost:
		if r.IdempotencyKey != "" {
			return shared.ErrIdempotencyKeyNotAllowed
		}
	case matchesAny(keylessPostPaths, r.Path):
		if r.IdempotencyKey != "" {
			return shared.ErrIdempotencyKeyNotAllowed
		}
		if r.Body != nil {
			return errKeylessPostBody
		}
	case !r.IdempotencyKey.Valid(): // non-blank after TrimSpace
		return shared.ErrIdempotencyKeyRequired
	}
	return nil
}

// Verbs: the type system carries the rule for service code.
func (c *Client) Post(ctx context.Context, path string, key shared.IdempotencyKey, body, out any) error
func (c *Client) PostKeyless(ctx context.Context, path string, out any) error // no key, no body
func (c *Client) Put(ctx context.Context, path string, body, out any) error   // no key param
func (c *Client) Delete(ctx context.Context, path string, out any) error      // no key param
```

**When to use:** Always. Adding a keyless entry needs sandbox evidence plus a test in the same change (Blinx rule).
**Trade-offs:** Policy is checked twice for service calls (by the type system and by `Send`). The cost is negligible, and it means `Do` gets exactly the same protection. The `simulate_` segment rule fails closed: a real id starting with `simulate_` would be refused on live, which is acceptable because Bridge ids never look like that.

**Open item (MEDIUM):** the vendored spec declares **no** `Idempotency-Key` on `POST /webhooks/{id}/send`. Blinx sends one, but that is unit-tested only, with no sandbox capture. The webhooks phase must probe it. If Bridge refuses a key there, add it to `keylessPostPaths`. The same doubt applies to other spec POSTs without the parameter (`/rfis/{id}/responses`, `/api_keys`, `/plaid_exchange_public_token/...`), but they are out of scope. Until verified, `Do` will require a key on them, which fails closed.

### Pattern 2: Key/host guard at construction, host fixed by a bool

**What:** `transport.New(apiKey string, sandbox bool, hc *http.Client) (*Client, error)`. A blank key returns `ErrAPIKeyRequired`. `sandbox != strings.HasPrefix(apiKey, "sk-test")` returns `ErrKeyHostMismatch`. Neither error echoes the key or its prefix. The `*http.Client` is copied and `CheckRedirect` returns `http.ErrUseLastResponse`, because a followed redirect would re-send `Api-Key` to whatever host `Location` names (Blinx sets `redirect: 'error'` for the same reason). Root `New` only maps options onto this call. `sandboxtest.Transport(t)` calls it with `sandbox=true`, so **a live key accidentally placed in `.env.test` fails the test run before any network**.

**Testing without a base-URL override:** `fakeserver.New(t, routes)` returns an `*http.Client` whose `RoundTripper` (1) asserts that `req.URL.Host` is the expected Bridge host and the path starts with `/v0/`, (2) clones the request (the RoundTripper contract forbids mutating it), and (3) rewrites the clone's scheme and host to the `httptest` server. Tests then call `bridge.New("sk-test-fake", bridge.WithSandbox(), bridge.WithHTTPClient(fake))`. Production code has no path that accepts a host. This is the Go equivalent of Blinx injecting `fetch`.

**Trade-offs:** The live key prefix is unverified, so the guard is asymmetric: it only knows `sk-test`. A future live-prefix check is a one-line addition once Bridge confirms the prefix. (MEDIUM: from a Blinx comment.)

### Pattern 3: Marshal once, read once, typed errors that keep evidence but never print it

**What:** `Send` marshals `Body` once into `[]byte`. It sends `http.NoBody` when the body is nil, `Accept: application/json`, `Content-Type: application/json`, `Api-Key`, `User-Agent: bridge-sdk-go/<version>`, and `Idempotency-Key` only for POST. It reads the response with `io.LimitReader(body, max+1)` (10 MiB) and returns `ErrResponseTooLarge` instead of truncating. On a non-2xx status it builds `*shared.APIError`:

```go
type APIError struct {
	StatusCode  int           // from HTTP, never the body
	Code        string        // Bridge "code", e.g. invalid_parameters, developer_limits_exceeded
	Message     string        // Bridge "message"; may echo submitted data, so it is kept out of Error()
	Location    string        // source.location (body, path, query)
	Fields      []string      // sorted names from source.key (object or string); reasons dropped
	RequestID   string        // x-request-id (on every sandbox capture: HIGH)
	RetryAfter  time.Duration // parsed delta-seconds or HTTP-date; 0 if absent
	Method, Path string
	RawBody     []byte        // capped; never printed
}
func (e *APIError) Error() string // "bridge: POST /transfers: HTTP 400 invalid_parameters (request <id>)"
```

Predicates: `IsUnauthorized`, `IsForbidden`, `IsNotFound`, `IsConflict` (409: an in-flight idempotent replay, a verify already running, a DELETE after `awaiting_funds`), `IsRateLimited`, `IsValidation` (400/422), and `IsDeveloperLimitsExceeded` (403 with code `developer_limits_exceeded`, which is **not** a credentials problem, so document that it must be checked before `IsForbidden`). A 2xx or 5xx whose body cannot be read or decoded returns `*shared.UnreadableResponseError` (the sibling pattern): the write may have landed, so **resend with the same idempotency key**.

**Trade-offs:** Blinx always sent `Content-Type: application/json`, including on bodiless POSTs, and the sandbox accepted it. Copy that sandbox-proven behaviour rather than "only when there is a body" (MEDIUM: omitting it is untested). Blinx's separate read and write timeout budgets are **not** ported: callers use `ctx` deadlines and `WithHTTPClient`. Two timeout options would be speculative configurability.

### Pattern 4: Services are thin, path-owning and validated before I/O

```go
// transfers/transfers.go
const pathTransfers = "/transfers"

type Service struct{ client *transport.Client }

func NewService(client *transport.Client) *Service { return &Service{client: client} }

// Create posts a transfer. key must be deterministic for the business operation,
// and different from any key used for DryRun of the same transfer.
func (s *Service) Create(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*Transfer, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var out Transfer
	if err := s.client.Post(ctx, pathTransfers, key, params.body(false), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DryRun is POST /transfers with dry_run: true. Use a key distinct from Create's.
func (s *Service) DryRun(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*DryRunResult, error)

func (s *Service) Get(ctx context.Context, transferID string) (*Transfer, error) {
	id, err := request.PathSegment("transferID", transferID)
	if err != nil {
		return nil, err
	}
	var out Transfer
	return &out, s.client.Get(ctx, request.Path(pathTransfers, id), nil, &out)
}
```

**Rules:** Signatures are `(ctx, path IDs…, params, key)`, the same order as Blinx, so the port is mechanical. `DryRun` never mutates the caller's params: it builds a new body with `dry_run: true`. The SDK **cannot** enforce "dry-run key ≠ create key" across stateless calls, so godoc states the rule loudly and the example derives the keys from different op names. Validation covers only spec-required fields, enum membership and documented mutual exclusions (Pattern 5), never business rules.

### Pattern 5: Cursor iterators that respect Bridge's actual list semantics

Sandbox-verified facts (Blinx captures `p59-transfers-list-*.json`, HIGH):
1. Response is `{count, data}`, and **`count` is the number of items in this page** (`limit=2` gives `count=2`). There is no `has_more` and no total.
2. **`starting_after` cannot be combined with `updated_after_ms`** (or `ending_before`, `updated_before_ms`, `created_after_ms`, `created_before_ms`). The sandbox answers 400 `invalid_parameters`: "Cannot set more than one in starting_after, ending_before, updated_after_ms, …".
3. Some lists are `{data}` only and take no cursor (webhooks, associated persons, prefunded accounts). They get `List` without `All`.

```go
// internal/pagination
func All[T any](
	ctx context.Context,
	limit int, // sent explicitly; the stop rule depends on it
	fetch func(ctx context.Context, startingAfter string) (*shared.Page[T], error),
	idOf func(T) string,
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		cursor := ""
		for {
			page, err := fetch(ctx, cursor)
			if err != nil {
				yield(zero, err)
				return
			}
			for _, item := range page.Data {
				if !yield(item, nil) {
					return // caller broke out: never fetch again
				}
			}
			if len(page.Data) < limit {
				return
			}
			next := idOf(page.Data[len(page.Data)-1])
			if next == "" || next == cursor {
				yield(zero, errCursorStalled)
				return
			}
			cursor = next
		}
	}
}
```

**Service surface:** `List(ctx, …, ListParams) (*shared.Page[T], error)` and `All(ctx, …, ListParams) iter.Seq2[T, error]`. Variants take a suffix: `ListForCustomer`/`AllForCustomer` (transfers), and `ListAcrossCustomers`/`AllAcrossCustomers` for the global lists of customer-scoped resources. Record this grammar in `AGENTS.md`. `All` sends `limit` as `params.Limit`, or 100 (Bridge's max) when unset, and refuses params that set any of the mutually exclusive cursor or time filters. It yields a single `*ValidationError` and stops, because it must own `starting_after`. `ListParams.Validate()` rejects more than one of the exclusive set before I/O for every list that documents those filters.

**Unverified (flag for the phase):** whether the exclusion rule applies to every list or only to transfers (drains, VA history and wallet history also take time filters). Also unverified: the cursor field for history endpoints, whose spec lists no query params although Blinx sends `limit` and `starting_after` on wallet history.

### Pattern 6: Webhook verification as a pure, client-free package

Facts (HIGH: Blinx sandbox capture `q01-webhook-golden.json` plus `signature.ts`, corroborated by third-party guides): header `X-Webhook-Signature: t=<unix ms>,v0=<base64>`. Several `v0` values may appear. The signature is **RSA PKCS#1 v1.5 with SHA-256 over SHA-256(`"<t>." + raw body`)**, so the signed input is hashed twice. Each webhook endpoint has its own PEM `public_key` (in the create/update response). PEMs may arrive with literal `\n` escapes.

```go
package webhook

const SignatureHeader = "X-Webhook-Signature"
const DefaultTolerance = 10 * time.Minute // Blinx production default (600000 ms)

var (
	ErrMalformedHeader = errors.New("bridge webhook: malformed signature header")
	ErrStaleTimestamp  = errors.New("bridge webhook: timestamp outside tolerance")
	ErrBadSignature    = errors.New("bridge webhook: signature does not verify")
)

func ParsePublicKey(pemText string) (*rsa.PublicKey, error) // as given, then with literal \n unescaped

type Verifier struct {
	keys      []*rsa.PublicKey // current + next during rotation; all endpoints
	tolerance time.Duration
	now       func() time.Time // unexported; package tests set it
}
func NewVerifier(keys []*rsa.PublicKey, opts ...Option) (*Verifier, error) // zero keys: error (fail closed)
func WithTolerance(d time.Duration) Option

func (v *Verifier) Verify(header string, body []byte) error {
	// 1 parse t, v0s (split on the FIRST "=" only: base64 padding)
	// 2 |now - t| > tolerance → ErrStaleTimestamp (both directions)
	// 3 inner := sha256("<t>." + body); outer := sha256(inner)
	//   any key × any v0: rsa.VerifyPKCS1v15(key, crypto.SHA256, outer[:], sig) == nil → ok
}
func (v *Verifier) ConstructEvent(header string, body []byte) (*Event, error) // Verify, then decode
func (v *Verifier) Handler(fn func(context.Context, *Event) error) http.Handler

type Event struct {
	APIVersion, ID, DeveloperID string
	Sequence                    int64
	Category                    Category // open-set: "customer", "transfer", "virtual_account.activity", …
	Type                        string   // "transfer.created"
	ObjectID, ObjectStatus      string
	CreatedAt                   shared.Timestamp
	Object, ObjectChanges       json.RawMessage // PII: never printed
}
func DecodeObject[T any](e *Event) (T, error) // webhook.DecodeObject[transfers.Transfer](ev)
```

**Handler status mapping** (ported from Blinx's middleware): non-POST gives 405. Body over 1 MiB (`http.MaxBytesReader`) gives 413. Malformed header or bad signature gives 401. A stale timestamp gives **400**, so Bridge retries with a fresh timestamp. An unparseable verified envelope gives 400. If `fn` returns an error the handler answers **500** so Bridge redelivers. Otherwise it answers 200. The handler never deduplicates. Godoc tells integrators to deduplicate on `event_id` and, as Blinx does, to **treat the payload as a hint and re-read the object** through the API.

**`DecodeObject[T]` instead of typed accessors.** This keeps `webhook` free of service imports, so it can be built in parallel with Phase 1's tail, and it removes any forward dependency on transfer, customer or VA types.

**webhooktest:**
```go
func GenerateKey(t testing.TB) (*rsa.PrivateKey, string /* public PEM */) // 2048-bit, cached per process
func Signature(key *rsa.PrivateKey, at time.Time, body []byte) string     // "t=<ms>,v0=<b64>"
func NewRequest(t testing.TB, key *rsa.PrivateKey, body []byte) *http.Request
```

**Symmetry trap:** if `Signature` and `Verify` share a wrong construction, round-trip tests pass anyway. The package therefore **must** be tested against `testdata/webhook/golden.json`, the minimal proof of a real Bridge delivery (header, inner digest and public PEM; the body is withheld per Phase 2 D-01), and against an openssl-generated vector:
`printf '%s' "$t.$body" | openssl dgst -sha256 -binary | openssl dgst -sha256 -sign key.pem | base64`.

### Pattern 7: Redaction by type, tested by formatter

Port the sibling's approach. The credentials live behind an unexported pointer in `transport.Client`. `Client`, `transport.Client`, and **every PII-bearing request and response type** implement `String()`, `GoString()` and `slog.LogValuer` on value receivers, printing only id, status and type. PII-bearing types include customer, associated person, external account (account and routing numbers), KYC link (email), the params that create them, `APIError` (RawBody and Message), and `webhook.Event` (Object and ObjectChanges). `testkit.RedactionOutputs` plus a sentinel value asserts that nothing leaks through `%v`, `%+v`, `%#v`, `%s`, slog text or slog JSON. Params types are the commonly forgotten half: `customers.CreateParams` carries SSNs and dates of birth.

### Pattern 8: `Client.Do` as a guarded escape hatch

```go
type RawRequest struct {
	Method         string
	Path           string     // escaped, relative to /v0, e.g. "/lists/countries"
	Query          url.Values
	Body           any
	IdempotencyKey shared.IdempotencyKey
}
func (c *Client) Do(ctx context.Context, req RawRequest, out any) error // → transport.Send
```
`Do` gets every guard automatically: fixed host, key/host match, POST key required unless the path is allowlisted, no key on GET/PUT/DELETE, `simulate_*` refused on live, path checks (no `?`/`#`/`\`/dot or empty segments, so `//evil.host` cannot become scheme-relative), the size cap, no redirects, and typed errors. `out` may be `*json.RawMessage`. A struct parameter avoids a seven-argument signature and can grow fields without breaking callers.

---

## Data Flow

### Outbound request

```
caller ─ c.Wallets.SimulateDeposit(ctx, cusID, walID, p, key)
           │ request.PathSegment ×2 ── blank/dot ──► *ValidationError (no I/O)
           │ p.Validate()            ── bad ───────► *ValidationError (no I/O)
           ▼
   transport.Post(ctx, "/customers/c/wallets/w/simulate_deposit", key, body, &out)
           ▼
   transport.Send ── checkPolicy ── live + simulate_ ──► ErrSandboxOnly
           │                     ── POST, blank key ─► ErrIdempotencyKeyRequired
           │ json.Marshal once → []byte
           │ http.NewRequestWithContext(base+path?query)  base = const by sandbox bool
           │ headers: Api-Key, Idempotency-Key (POST), Accept, Content-Type, User-Agent
           ▼
   copied *http.Client (no redirects) ──► api.sandbox.bridge.xyz/v0
           ▼
   LimitReader(10 MiB) → raw
     ├─ 2xx  → json.Unmarshal(out)  ── fail ──► UnreadableResponseError (may have landed)
     └─ ≥300 → APIError{status, code, source, x-request-id, Retry-After, RawBody}
           ▼
   (*wallets.WalletWithBalances, nil) ──► caller
```

### Iterator flow

```
for t, err := range c.Transfers.All(ctx, p)
  p.Validate (exclusive filters) ─ fail ─► yield(zero, *ValidationError); stop
  page 1: GET /transfers?limit=100           → yield each
  len(data) == 100 → cursor = last.ID
  page 2: GET /transfers?limit=100&starting_after=<id> → yield each
  len(data) < 100 → stop  |  error → yield(zero, err); stop  |  caller break → stop, no fetch
```

### Inbound webhook flow

```
Bridge ─ POST /your/path (X-Webhook-Signature, raw JSON) ─► Verifier.Handler
  method != POST → 405 · MaxBytesReader(1 MiB) → 413
  Verify(header, raw) → malformed/bad 401 · stale 400
  decode envelope → bad 400
  fn(ctx, ev) → err 500 (Bridge redelivers) · ok 200
  integrator: dedupe on ev.ID; re-read ev.ObjectID via c.Transfers.Get / c.Customers.Get
```

### State Management

None after `New`. `Client`, `transport.Client` and `Verifier` are immutable and safe for concurrent use. There is no package-level mutable state, no global decimal flags, and no caches. Blinx's memoised key parsing is replaced by parsing once in `NewVerifier`.

### Key Data Flows (runtime dependencies that shape sandbox tests)

1. **Customer → everything customer-scoped.** Wallets, external accounts, virtual accounts, associated persons, liquidation addresses, static memos and per-customer transfers all need a sandbox customer, and most need one that is **KYC-approved** (`simulate_kyc_approval`) with ToS accepted.
2. **Wallet + `simulate_deposit` → transfers.** The Blinx-proven sandbox money path is: create wallet, simulate a deposit, create a transfer from the wallet (P59 captures).
3. **External account → transfers (off-ramp) and liquidation addresses (destination).**
4. **Webhook endpoint `public_key` → `webhook.Verifier`.** This is the management-to-verification link. The `webhooks` example prints the endpoint id only. Callers feed the PEM to `webhook.ParsePublicKey`.

---

## Suggested Build Order (factory: one requirement per job)

```
PHASE 1  FOUNDATIONS  (mostly sequential; the gate for everything)
  1a  Repo skeleton, go.mod, AGENTS.md (naming grammar, import rules, test rules),
      vendored spec, schema map + gap report (op → component → Go type → package)
  1b  shared/errors + recovery         ┐
  1c  shared/amount, timestamp,        ├ parallel after 1a
      idempotency, page                │
  1d  internal/request                 ┘
  1e  shared/enums + address  (needs 1c; pre-seed ALL cross-service enums from 1a's map)
  1f  internal/transport  (needs 1b,1c,1d): guard, policy, Send, verbs, APIError, redaction
  1g  root bridge: New, options, Do, redaction, AND all 12 Client fields wired to
      stub packages (Service + NewService, no methods)              (needs 1f)
  1h  internal/fakeserver, testkit, dotenv, sandboxtest              (needs 1f)
  1i  internal/pagination                                            (needs 1c, 1h)
  1j  exchangerates.Get end to end + sandbox smoke   ► GATE: a real sandbox GET passes
                                                                     (needs 1g, 1h)
PHASE 2  INBOUND WEBHOOKS  (needs only 1b, 1c: may start alongside 1f–1j)
  2a  webhook.ParsePublicKey + Verify + golden KAT + openssl vector
  2b  Event + ConstructEvent + DecodeObject[T]
  2c  Verifier.Handler
  2d  webhook/webhooktest
PHASE 3  ONBOARDING
  3a  customers: create/get/update/delete/list/All, ToS links, kyc_link,
      SimulateKYCApproval + sandboxtest.ApprovedCustomer(t)   ► GATE for 3b+ sandbox tests
  3b  associatedpersons ∥ 3c kyclinks
PHASE 4  ACCOUNTS  (parallel; each needs 3a for sandbox tests)
  4a  externalaccounts (incl. keyless Verify + 409 handling)
  4b  wallets (incl. undocumented SimulateDeposit, total balances, history)
  4c  virtualaccounts (incl. undocumented SimulateDeposit, history ×2)
PHASE 5  MONEY MOVEMENT
  5a  transfers (Create, DryRun, Get, List/All, ListForCustomer, Update, Cancel,
      Execute, Pending, State.IsTerminal)               (sandbox needs 4b; off-ramp 4a)
  5b  liquidationaddresses + drains ∥ 5c staticmemos ∥ 5d prefundedaccounts
PHASE 6  WEBHOOK MANAGEMENT
  6a  webhooks CRUD, logs, events, global events, Send (probe the key rule: Pattern 1)
PHASE 7  RELEASE
  CI (vet, -race, staticcheck, govulncheck, build examples), README coverage table,
  godoc pass, CHANGELOG, CONTRIBUTING, version const, v0.1.0 tag
```

**What must exist before per-resource services can be built in parallel:** 1a through 1i in full. That means: the naming grammar in `AGENTS.md`; `shared` complete, **including every cross-service enum and `Address`**; `internal/transport` with the full policy; `internal/request`; `internal/pagination`; the fakeserver and sandboxtest harness; and the root `Client` **already wired with all 12 stub services**. After the 1j gate, every service job touches only `<service>/`, `testdata/{spec,sandbox}/<service>/`, `examples/<service>/` and one `CHANGELOG.md` line.

**Why this order:**
- **The transport is the single point of failure.** Auth, the key rule and the host guard must be proven by a real sandbox call (1j) before anything builds on them. `exchangerates` is the right smoke endpoint: GET only, no customer needed, one tiny type.
- **Pre-seeding and pre-wiring are factory-driven.** Parallel jobs that each add a `Client` field in `bridge.go`, or an enum in `shared/enums.go`, conflict on every merge. Doing both once in Phase 1 turns 12 parallel jobs into conflict-free ones. A service that later needs a new shared type gets a small, separately queued `shared` requirement, not an inline edit.
- **Webhook verification is decoupled.** It is pure and depends only on `shared`, so it fills idle factory capacity during Phase 1's sequential tail.
- **Customers first among services**, because almost every other sandbox test needs an approved customer. `sandboxtest.ApprovedCustomer(t)` uses raw `transport` calls, not the `customers` package, to avoid import cycles in white-box tests (the sibling hit the same constraint with `payouttest`).
- **Transfers after wallets**, because the proven sandbox money path is wallet `simulate_deposit` followed by a transfer.

**Explicit cross-requirement dependencies:**
`1a → {1b,1c,1d}`; `1c → 1e`; `{1b,1c,1d} → 1f → {1g,1h}`; `{1c,1h} → 1i`; `{1g,1h} → 1j`; `1j → every service`; `{1b,1c} → 2a → 2b → 2c`, and `2a → 2d`; `3a → {3b,3c,4a,4b,4c,5b,5c}` (sandbox tests); `4b → 5a` (sandbox); `4a → 5a off-ramp, 5b` (sandbox); `1i → every List/All requirement`.

---

## Scaling Considerations

For an SDK, scale means API surface and the number of contributors (agents), not traffic.

| Scale | Architecture adjustments |
|-------|--------------------------|
| v0.x: ~95 ops, 12 groups | As described. No code generation. |
| Full spec: 144 ops (cards, fees, developer, rewards, RFIs, travel rule, funds requests, plaid) | New sibling packages (`cardaccounts/`, `devfees/`, `rewards/`, `rfis/`), each with a new `Client` field. Each new group gets a small "wire stub" job first, then its endpoint jobs. Note that `/rewards/{currency}/history` uses a `cursor` param, so `pagination.All` gains a second cursor style only when that ships. |
| Many contributors | Add a `go test` check that every `Client` field has a service, every service has an example, and the README coverage table matches the schema map. |

### Scaling Priorities

1. **First to break: naming consistency** across parallel agents (List/All variants, `Params` names, enum prefixes). Mitigate with the grammar in `AGENTS.md` and a reviewer-lens checklist item.
2. **Second: fixture drift** against the live sandbox. Mitigate with sandbox tests that log unknown fields (decode a second time with `DisallowUnknownFields` and `t.Log` the difference, without failing), and by refreshing `testdata/sandbox/` from captures.

---

## Anti-Patterns

### Anti-Pattern 1: A base URL anywhere, "just for tests"
**What people do:** Add `WithBaseURL`, or an internal `transport.New(baseURL)` for the fake server (the sibling does the latter).
**Why it's wrong:** Any URL path defeats the key/host guard. One misuse sends a live key to an arbitrary host.
**Do this instead:** Use a `sandbox bool` plus a host-rewriting `RoundTripper` in tests that also **asserts** the original host.

### Anti-Pattern 2: Keyless or sandbox-only decided by the service
**What people do:** A `Keyless: true` flag on the request, or a `simulate` check inside `wallets.SimulateDeposit` only.
**Why it's wrong:** `Client.Do` and future services bypass it.
**Do this instead:** Put path-pattern policy tables in the transport, checked in `Send`.

### Anti-Pattern 3: Optional or generated idempotency keys
**What people do:** Put `IdempotencyKey string` with `omitempty` in params, or default to `uuid.New()`.
**Why it's wrong:** A replay after a lost response then executes twice. Blinx paid for learning this.
**Do this instead:** Make the key a required positional parameter of a named type, refused when blank, never generated. Godoc shows deterministic derivation (op name plus entity ids).

### Anti-Pattern 4: Shared dry-run and create keys
**What people do:** Reuse the transfer's key for `DryRun`.
**Why it's wrong:** The real create replays the dry-run response and creates nothing.
**Do this instead:** Use a separate `DryRun` method with godoc and an example using a distinct op in key derivation.

### Anti-Pattern 5: Iterators that trust `count` or mix cursors with time filters
**What people do:** Stop when `seen == count`, or forward `updated_after_ms` together with `starting_after`.
**Why it's wrong:** `count` is the page size, so the iterator stops after one page. The mixed query is a sandbox-proven 400.
**Do this instead:** Stop on `len(data) < limit`, send `limit` explicitly, refuse exclusive filters in `All`, and detect a stalled cursor.

### Anti-Pattern 6: Verifying webhooks over the raw string, a re-serialised body, or only symmetric tests
**What people do:** `rsa.VerifyPKCS1v15(key, SHA256, sha256("t."+body))` (single hash), or hash `json.Marshal(parsed)`.
**Why it's wrong:** It fails every real delivery, while tests that sign with the same helper stay green.
**Do this instead:** Hash twice over the raw bytes, and test against the captured Bridge golden delivery plus an openssl vector.

### Anti-Pattern 7: `webhook` importing service packages
**Why it's wrong:** It creates a forward dependency (webhooks would wait on transfers and customers) and a receiver binary pulls in the whole SDK.
**Do this instead:** Use `DecodeObject[T]`.

### Anti-Pattern 8: Printing provider text or bodies in `Error()`
**Why it's wrong:** Bridge messages can echo submitted fields, and error strings end up in logs.
**Do this instead:** `Error()` prints method, path, status, code and request id. `Message`, `Fields` and `RawBody` remain fields, and are redacted in `LogValue`.

### Anti-Pattern 9: Following redirects, retrying, logging, caching
**Why it's wrong:** A redirect re-sends `Api-Key` to another host. A retry cannot know whether a write landed.
**Do this instead:** Refuse redirects. Return typed errors (`IsRateLimited` with `RetryAfter`, `UnreadableResponseError`), and let callers retry with the same key.

### Anti-Pattern 10: Parallel jobs editing hotspots
**What people do:** Each service job appends its `Client` field, enum or test-helper route.
**Why it's wrong:** It causes merge conflicts on every job and a serialised factory.
**Do this instead:** Pre-wire the root, pre-seed `shared`, and use a data-driven fakeserver (routes live in each test, not in the server).

---

## Integration Points

### External Services

| Service | Integration pattern | Notes |
|---------|---------------------|-------|
| Bridge API sandbox `https://api.sandbox.bridge.xyz/v0` | `transport.Send`, `Api-Key` header | Keys start `sk-test` (HIGH). An idempotent replay returns the original status and body (201 replay captured, HIGH). `x-request-id` is on every response (HIGH). `simulate_deposit` on wallets and VAs is undocumented but works (Blinx P13/P59/P60). |
| Bridge API live `https://api.bridge.xyz/v0` | Same | Key prefix unverified. Never exercised by tests or examples. |
| Bridge webhooks (inbound) | `webhook.Verifier` | Per-endpoint RSA public key. 10-minute tolerance default. Redelivery happens on a non-2xx answer. Integrators must dedupe on `event_id`. |
| Decimal library | Wrapped by `shared.Amount` | Bridge sends decimal strings. Never touch library globals. The STACK researcher picks the library. |

### Internal Boundaries

| Boundary | Communication | Notes |
|----------|---------------|-------|
| Root ↔ services | Root builds one `*transport.Client` and passes it to each `NewService` | Services are stateless |
| Services ↔ transport | Verb helpers with escaped paths, `url.Values`, the typed key | Services escape. The transport never re-escapes, but always re-checks policy. |
| Root `Do` ↔ transport | `RawRequest` → `transport.Request` → `Send` | Same guards as services |
| Services ↔ pagination | `pagination.All(ctx, limit, fetchClosure, idOf)` | Pagination never sees paths |
| `webhook` ↔ rest of the SDK | Imports `shared` only | Usable without a `Client` or an API key |
| Tests ↔ library | White-box unit tests use `fakeserver`. Sandbox tests use `sandboxtest.Transport(t)` (service packages) or root `New` (root package) | Helpers never import service packages or root |

---

## Sources

- Sibling SDK as shipped: `/Users/massi/Projects/ambulando/yellowcard-sdk` (`yellowcard.go`, `options.go`, `internal/transport/client.go`, `internal/request`, `internal/sandboxtest`, `internal/fakeserver`, `shared/errors.go`, `AGENTS.md`, `CHANGELOG.md` noting the split into sub-packages). HIGH.
- Sibling research: `yellowcard-sdk/.planning/research/ARCHITECTURE.md` (flat-package recommendation, later reversed in code). HIGH as a record.
- Blinx transport and facade: `blinx/service/src/services/transfers/bridge/remote-client/{client.ts,index.ts,idempotency.ts,errors.ts}`. These cover the host/key guard, the keyless allowlist regex, redirect refusal, `seg()` dot-segment refusal, key ops (dry-run ≠ create), the error envelope `{code,message,source{location,key}}`, `x-request-id`, Retry-After and `developer_limits_exceeded`. HIGH (production code with sandbox-verified comments).
- Blinx webhooks: `webhooks/signature.ts`, `middlewares/verifyBridgeSignature.ts`, `controllers/webhooks/bridgeController.ts`, `config.ts` (600000 ms default tolerance; 401/400/503 mapping; envelope allowlist). HIGH.
- Blinx sandbox captures: `blinx/service/test/fixtures/bridge/p59-transfers-list-*.json` (count = page size; cursor plus time-filter 400; `x-request-id`), `p59-replay.json` and `p60-va-create-replay.json` (replay 201), `q01-webhook-golden.json` (real signed delivery with PEM). HIGH.
- Vendored Bridge OpenAPI: `.planning/research/bridge-openapi.json` (144 ops; `Api-Key` security scheme; `IdempotencyKeyParameter` required on most POSTs but absent on `/webhooks/{id}/send` and `/external_accounts/{e}/verify`; `LimitParameter` 1–100, default 10; list schemas `{count,data}` or `{data}`; `WebhookEvent` and `Error` schemas). HIGH for shape, with the sandbox as the final word.
- Bridge docs, webhook signature verification: https://apidocs.bridge.xyz/docs/webhook-event-signature-verification (header format, RSA public key). MEDIUM via websearch.
- Hookdeck, Bridge webhooks guide (per-endpoint PEM, "deliberate pre-hash", reject events older than about 10 minutes): https://hookdeck.com/webhooks/platforms/guide-to-bridge-webhooks-features-and-best-practices. MEDIUM, corroborates Blinx.
- stripe-go v85.0.0 release note (List returns a struct with `.All(ctx)` yielding `iter.Seq2`, the Go `All` naming convention): https://newreleases.io/project/github/stripe/stripe-go/release/v85.0.0. MEDIUM.
- Go `iter` package (Seq2, `All` naming convention): https://pkg.go.dev/iter. HIGH.

---
*Architecture research for: Go SDK for the Bridge (bridge.xyz) stablecoin API, v0.x milestone*
*Researched: 2026-12-01*
