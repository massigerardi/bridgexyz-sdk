# Phase 4: Accounts - Pattern Map

**Mapped:** 2026-12-05
**Files analyzed:** ~60 new/modified (grouped below by role)
**Analogs found:** all groups have a tracked Phase 1-3 analog; 2 sub-patterns (variant `UnmarshalJSON`, bare-array decode) are partial matches only

All analog paths below are git-tracked (`git ls-files` checked). Module path: `github.com/massigerardi/bridge-sdk`.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `{externalaccounts,wallets,virtualaccounts}/paths.go` | config | — | `associatedpersons/paths.go` | exact |
| `externalaccounts/params.go` (CreateParams iface, Create) + `params_<type>.go` (9 structs + Validate) | model + service | request-response (POST keyed) | `customers/customers.go` (iface + Create), `customers/params_individual.go`/`validate_individual.go`, `associatedpersons/params.go` | exact |
| `virtualaccounts/params.go`, `update_params.go`, `fee.go` | model | request-response | `associatedpersons/params.go`, `associatedpersons/update_params.go` | exact |
| `externalaccounts/update_params.go` | model (all-optional) | request-response (PUT) | `associatedpersons/update_params.go` | exact |
| `externalaccounts/account.go`, `account_details.go`, `verification.go` | model (response, open enums) | transform (decode) | `kyclinks/link.go` + `kyclinks/status.go` | role-match (custom `UnmarshalJSON` has no analog) |
| `wallets/wallet.go`, `virtualaccounts/account.go`, `instructions.go`, `event.go`, `wallets/history.go` types | model | transform | `kyclinks/link.go`, `kyclinks/status.go` | role-match |
| `*/create.go` | service method | POST keyed | `customers/customers.go` L34-54 | exact |
| `*/get.go` (incl. `GetByID`) | service method | GET | `kyclinks/get.go`, `associatedpersons/get.go` | exact |
| `*/list.go` (`List`/`All`, `ListAcrossCustomers`/`AllAcrossCustomers`), `wallets/history.go`, `virtualaccounts/history.go`, `history_all.go` | service method | paginated GET | `kyclinks/list.go` | exact |
| `*/update.go` | service method | PUT keyless | `associatedpersons/update.go` | exact |
| `externalaccounts/delete.go` | service method | DELETE | `customers/delete.go` | exact |
| `externalaccounts/actions.go`, `virtualaccounts/actions.go` (Deactivate/Reactivate) | service method | POST bodiless keyed | `customers/simulate.go` L46-56 (`PostBodiless`) | exact |
| `externalaccounts/verify.go` | service method | POST keyless | `customers/simulate.go` shape + `transport.PostKeyless` (`internal/transport/verbs.go`) | role-match |
| `wallets/simulate.go`, `virtualaccounts/simulate.go` | service method + result type | POST keyed, sandbox-only | `customers/simulate.go` | exact |
| `wallets/totalbalances.go` | service method | GET bare array | `shared/page.go` L57-78 (per-element Raw) | partial |
| `*/redact*.go` | utility (fmt/slog) | — | `kyclinks/redact.go` | exact |
| `*/helpers_test.go` | test | — | `kyclinks/helpers_test.go` | exact |
| `*/{create,get,list,update,...}_test.go` | test (offline) | — | `kyclinks/list_test.go`, `associatedpersons/*_test.go` | exact |
| `*/redact_test.go` | test | — | `kyclinks/redact_test.go` | exact |
| `*/sandbox_*_test.go`, `sandbox_helpers_test.go` | test (sandbox) | — | `kyclinks/sandbox_list_test.go`, `associatedpersons/sandbox_helpers_test.go` | exact |
| `internal/sandboxtest/funded.go` (`FundedWallet`) | test helper | raw transport, sync.Once | `internal/sandboxtest/approved.go` | exact |
| `internal/sandboxtest/funded_test.go`, `funded_sandbox_test.go` | test | — | `internal/sandboxtest/approved_test.go`, `approved_sandbox_test.go` | exact |
| `internal/sandboxtest/approved.go` (MODIFY: add `residential_address`) | test helper | — | itself L35-42, L78 | self |
| `internal/cmd/scrubfixtures/scrub.go` (MODIFY: kept keys) + `scrub_accounts_test.go` | utility | transform | `scrub.go` L20-41, `scrub_onboarding_test.go` | exact |
| `shared/enums.go` (`ChainMonad`), `shared/rails.go` (`PaymentRailRTP`, `PaymentRailPrefunded`), new `shared/receipt.go` (`Receipt`, `DeveloperRejection`) | model | — | `shared/enums.go`, `shared/rails.go` | exact |
| `fixtures_leak_test.go` (MODIFY: allowances) | test (root guard) | — | itself L24-36 | self |
| `testdata/{spec,sandbox}/{externalaccounts,wallets,virtualaccounts}/*.json` | fixture | — | `testdata/spec/kyclinks/`, `testdata/sandbox/kyclinks/` | exact |
| `docs/CONTRACT-DECISIONS.md`, `docs/SCHEMA-MAP.md`, `CHANGELOG.md` (append) | docs | — | CD-43..45 rows; SCHEMA-MAP EA-1.. rows (already present); CHANGELOG `### Added` bullets | exact |

## Pattern Assignments

### `*/paths.go` (config)
**Analog:** `associatedpersons/paths.go` (whole file, 13 lines)
```go
const (
	// pathCustomers is the base path of every customer-scoped associated
	// person route.
	pathCustomers = "/customers"
	// pathAssociatedPersons is the associated persons segment after a
	// customer id.
	pathAssociatedPersons = "associated_persons"
	// pathAssociatedPersonsRoot is the base path of the top-level associated
	// person routes, addressed by the person's id alone.
	pathAssociatedPersonsRoot = "/associated_persons"
)
```
Phase 4: `pathCustomers`, `pathExternalAccounts = "external_accounts"`, `pathExternalAccountsRoot = "/external_accounts"`, `pathDeactivate`, `pathReactivate`, `pathVerify`; wallets add `pathWalletsRoot`, `pathTotalBalances`, `pathHistory`, `pathSimulateDeposit = "simulate_deposit"`; virtualaccounts likewise.

### `externalaccounts/params.go` + `create.go` (sealed params, POST keyed)
**Analog:** `customers/customers.go` L22-54
```go
type CreateParams interface {
	// Validate returns a *shared.ValidationError for the first malformed
	// field, and nil otherwise. It runs before any request.
	Validate() error
	// createBody returns the wire body: the params plus their "type".
	createBody() any
}

func (s *Service) Create(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*Customer, error) {
	if params == nil {
		return nil, &shared.ValidationError{Field: "params", Message: "is required"}
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var customer Customer
	if err := s.client.Post(ctx, pathCustomers, key, params.createBody(), &customer); err != nil {
		return nil, err
	}
	return &customer, nil
}
```
Phase 4 changes: signature `Create(ctx, customerID string, params CreateParams, key)`; `request.PathSegment("customer_id", customerID)` after the nil/Validate checks; `createBody()` per struct writes both `account_type` and `currency` (RESEARCH Pattern 1, embedding `*IBANParams` in an anonymous struct). Godoc must keep "any 2xx is success (CD-9)" and "SDK never generates a key and never retries".

**Validate pattern** (`associatedpersons/params.go` L107-132): nil-receiver check returning `&shared.ValidationError{Field: "params", Message: messageRequired}`, then table of `{field, value}` required strings, then nested checks (`validateAddress("...", addr)`). Use the RESEARCH "Required Fields per Type" table, never spec `required` (Pitfall 1).

### `*/update_params.go` (all-optional PUT body)
**Analog:** `associatedpersons/update_params.go` L12-50
```go
const redactedUpdateParams = "associatedpersons.UpdateParams{" + redacted + "}"

type UpdateParams struct {
	// FirstName is the person's first name. Nil omits it; a blank value is
	// refused.
	FirstName *string `json:"first_name,omitempty"`
	...
	ResidentialAddress *shared.Address `json:"residential_address,omitempty"`
```
Pointer + `omitempty` for every field; `*shared.Amount` + `omitempty` for money (never `omitzero`); godoc says "Set a field with new(value)". For VA update: refuse `developer_fee_percent` and `fee_config` both set.

### `*/get.go` (GET, one or two ids)
**Analog:** `kyclinks/get.go` L16-26
```go
func (s *Service) Get(ctx context.Context, kycLinkID string) (*KYCLink, error) {
	segment, err := request.PathSegment("kyc_link_id", kycLinkID)
	if err != nil {
		return nil, err
	}
	var link KYCLink
	if err := s.client.Get(ctx, request.Path(pathKYCLinks, segment), nil, &link); err != nil {
		return nil, err
	}
	return &link, nil
}
```
Two-id form: chain two `PathSegment` calls as in `associatedpersons/update.go` L23-31. `GetByID` uses the root path (like `UpdateByID`, L46-52).

### `*/update.go` (PUT keyless)
**Analog:** `associatedpersons/update.go` L22-65 — public method escapes ids, delegates to private `put(ctx, path, params)`:
```go
func (s *Service) put(ctx context.Context, path string, params *UpdateParams) (*AssociatedPerson, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Put(ctx, path, params, &person); err != nil {
		return nil, err
	}
	return &person, nil
}
```

### `externalaccounts/delete.go`
**Analog:** `customers/delete.go` L20-30 (`s.client.Delete(ctx, path, &out)`, no key). Godoc pattern "Behaviour observed in sandbox on <date>: ..." (L17-19) — fill after the EXT-05 sandbox run (A4).

### `*/actions.go` (Deactivate/Reactivate) and `*/simulate.go`
**Analog:** `customers/simulate.go` L14-56 + redaction L58-90
```go
func (s *Service) SimulateKYCApproval(ctx context.Context, customerID string, key shared.IdempotencyKey) (*SimulateKYCApprovalResult, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var result SimulateKYCApprovalResult
	if err := s.client.PostBodiless(ctx, request.Path(pathCustomers, segment, pathSimulateKYCApproval), key, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
```
- Deactivate/Reactivate: identical shape with `PostBodiless`, returning `*ExternalAccount` / `*VirtualAccount`.
- `SimulateDeposit`: use `s.client.Post(ctx, path, key, body, &out)` with a `SimulateDepositParams{Amount shared.Amount; Currency shared.Currency}`. Wallets return `*Wallet` (CD-2); VAs return a small `SimulateDepositResult{shared.Raw; Success bool; Message string}` modelled on `SimulateKYCApprovalResult` (Message never printed). Godoc: "sandbox only: a live client refuses it with shared.ErrSandboxOnly before any request (CD-26)". Do NOT re-check sandbox in the service.

### `externalaccounts/verify.go` (POST keyless)
Same shape as above but no key parameter: `s.client.PostKeyless(ctx, request.Path(pathCustomers, customer, pathExternalAccounts, account, pathVerify), &out)` (RESEARCH Code Examples). Returns `*ExternalAccount` (Pitfall 6); godoc: 409 → `shared.IsConflict(err)`.

### `*/list.go`, history lists (paginated GET + All)
**Analog:** `kyclinks/list.go` L19-78
```go
func (s *Service) List(ctx context.Context, params ListParams) (*shared.Page[KYCLink], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "customer_id", params.CustomerID)
	request.SetString(query, "email", params.Email)
	var page shared.Page[KYCLink]
	if err := s.client.Get(ctx, pathKYCLinks, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[KYCLink, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[KYCLink](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[KYCLink](&shared.ValidationError{Field: "starting_after", Message: "is set by All; use List to page manually"})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[KYCLink](&shared.ValidationError{Field: "ending_before", Message: "is set by All; use List to page manually"})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[KYCLink], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.List(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(link KYCLink) string { return link.CustomerID })
}
```
Phase 4 deltas: `idOf` returns `item.ID` (not CustomerID — CD-44 was KYC-link specific); customer-scoped `List(ctx, customerID, params)` escapes the id first. `wallets.AllHistory` keeps `StartingTime`/`EndingTime`; `virtualaccounts.AllHistoryAcrossCustomers` adds `pagination.Fail` when `UpdatedAfter`/`UpdatedBefore` set; `deposit_ids[]` via `request.AddStrings`; ms filters via `request.SetMillis`. Param structs embed `shared.CursorParams`.

### Response models (`account.go`, `wallet.go`, `event.go`, etc.)
**Analog:** `kyclinks/link.go` L5-40 (top-level type embeds `shared.Raw`, godoc lists printed fields and "RawJSON returns the unredacted response; do not log it") and `kyclinks/status.go` (open enum):
```go
type TosStatus string

const (
	TosStatusPending TosStatus = "pending"
	TosStatusApproved TosStatus = "approved"
)

func (s TosStatus) IsKnown() bool {
	switch s {
	case TosStatusPending, TosStatusApproved:
		return true
	default:
		return false
	}
}
```
Enum godoc must say "open set: unknown values decode unchanged ... Values come from the spec schema X". Nested detail structs (`USAccount`, `DepositInstructions`, `Balance`) do NOT embed Raw. `ExternalAccount.UnmarshalJSON` — no codebase analog; use RESEARCH Pattern 2 (alias type, `json.RawMessage` for `account`, never call `AttachRawJSON` inside). `PaymentRails` array-or-string decode — RESEARCH Pattern 5.

### `wallets/totalbalances.go` (bare array)
**Partial analog:** `shared/page.go` L61-78 — decode `[]json.RawMessage`, `json.Unmarshal` each element, `shared.AttachRawJSON(&item, element)`, append. Do not use `shared.Page` (Pitfall 9).

### `*/redact*.go`
**Analog:** `kyclinks/redact.go`
- Safe-field types (L19-55): value-receiver `String` concatenating allow-listed fields, `GoString` returns `String()`, `Format` writes `GoString` for `%#v` else `String`, `_, _ = io.WriteString(state, text)` with the comment "fmt.State offers no way to report a write error from Format.", `LogValue` = `slog.GroupValue(slog.String(...)...)`.
- Fully redacted types (params, update params, deposit instructions, balances) (L57-77): constant `redactedX = "pkg.X{[REDACTED]}"` returned by all four methods; `Format(state fmt.State, _ rune)`.
- D-08: every Page item type (`ExternalAccount`, `Wallet`, wallet `Event`, `VirtualAccount`, VA `Event`) needs `LogValue`.

### Offline tests
**Analog:** `kyclinks/helpers_test.go` L19-89 — copy `newService` (fakeserver + `transport.New(fakeserver.APIKey, true, server.HTTPClient())`), `onlyRequest`, `assertRoute`, `assertIdempotencyKey` (empty want = header absent; use for verify/PUT/GET/DELETE), `assertJSONBody` (decode both to `any`, `reflect.DeepEqual`). Package `<svc>_test`.
**Analog:** `kyclinks/list_test.go` L18-90 — route constants `"GET /kyc_links"`, `fakeserver.Route{Status: 200, Fixture: "spec/..."}`, fixture decoded without SDK types, `TestListFixtureMatchesSpec` comparing fixture to `spec.Components.Examples[...]` via `testkit.Path(t, "spec", "bridge-openapi.json")`.
**Analog:** `kyclinks/redact_test.go` L14-95 — `assertRedacted(value, pointer, zero, nested, sentinels...)` with `*-SENTINEL` strings, `shared.AttachRawJSON(&x, {"unmodelled":"RAW-SENTINEL"})`, then a `shared.Page[T]` leak check, `assertLogKeys` for exact slog key order.

### Sandbox tests
**Analog:** `kyclinks/sandbox_list_test.go` L17-85: `client := sandboxtest.Client(t)`, `sandboxtest.RequireWrite(t)`, bounded re-read constants (`listAttempts = 5`, `listDelay = 500ms`) for lag, `queryRecorder` RoundTripper + `transport.New(sandboxtest.APIKey(t), true, &http.Client{...})` to prove All's second-page `starting_after`; `t.Logf` only ids/statuses. Use `sandboxtest.ApprovedCustomer(t)` for the customer. VA destination wallet via raw `client.Post` (RESEARCH "Sandbox: raw wallet for a VA destination") — never import `wallets` from `virtualaccounts`.

### `internal/sandboxtest/funded.go` (`FundedWallet`)
**Analog:** `internal/sandboxtest/approved.go` L16-127
```go
var (
	approvedOnce sync.Once
	approvedID   string
	approvedErr  error //nolint:errname // the cached first-attempt result, not a sentinel
)

func ApprovedCustomer(t *testing.T) string {
	t.Helper()
	client := Client(t)
	RequireWrite(t)
	approvedOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		approvedID, approvedErr = approve(ctx, client, UniqueEmail(t), IdempotencyKey(t), IdempotencyKey(t), approvalAttempts, approvalDelay)
	})
	if approvedErr != nil {
		t.Fatalf("sandbox test: approved customer: %v", approvedErr)
	}
	...
}
```
Copy: package-level `fundedOnce`/`fundedWallet`/`fundedErr`; a pure, fake-testable `fund(ctx, client, customerID, createKey, simulateKey, attempts, delay)`; tiny local wire structs (`customerStatus` style); `"/customers/" + url.PathEscape(id)` paths; errors `fmt.Errorf("bridge: sandbox funded wallet: <step>: %w", err)`; reuse `wait(ctx, delay)` (L118-127) for the bounded poll (D-14, ~60 s). Import set must stay `shared`, `internal/transport` (enforced by `imports_test.go` L67).
**Test analog:** `internal/sandboxtest/approved_test.go` L16-40 (route constants, exact body const, fixtures from `testdata/sandbox/...`) and `approved_sandbox_test.go` (call twice, assert same id).

### `internal/sandboxtest/approved.go` (MODIFY)
L35-42 body struct gains `ResidentialAddress *address` / L78 sets `{street_line_1: "1 Test Street", city: "San Francisco", subdivision: "CA", postal_code: "94105", country: "USA"}` (from `customers/sandbox_create_test.go` L22-28). Update `approveBody` const in `approved_test.go` L33 to match.

### `internal/cmd/scrubfixtures/scrub.go` (MODIFY)
L20-41: append to `keptIdentifierKeys` → `account_type`, `account_owner_type`, `checking_or_savings`, `deactivation_reason`, `match_level`, `document_type`, `country`; add `"_percent"` to `keptSuffixes` (or `developer_fee_percent`/`fee_percent` to `keptKeys`). One test per key, following `scrub_onboarding_test.go`.

### `shared/enums.go`, `shared/rails.go` (MODIFY)
Add `ChainMonad Chain = "monad"` alongside L67-91 and to its `IsKnown` switch; `PaymentRailRTP`, `PaymentRailPrefunded` in `rails.go` L15-67 + `IsKnown`; extend `shared/enums_test.go` tables. Optional `shared/receipt.go` for `Receipt`/`DeveloperRejection` (Open Question 2), with redaction per `shared/identity_redact.go`.

### `fixtures_leak_test.go` (MODIFY)
Append to `leakAllowances` (L27-36) in the existing form:
```go
{file: "spec/kyclinks/list.json", pattern: "email", reason: "verbatim spec example KycLinksGetResponse; its emails are documentation addresses, not real people"},
```
Only for spec examples with no scrubbed alternative (Pitfall 11).

## Shared Patterns

### Path ids
**Source:** `internal/request` (`PathSegment`, `Path`) — every id, before any I/O; field names `customer_id`, `external_account_id`, `wallet_id`, `virtual_account_id`.

### Errors
`*shared.ValidationError{Field, Message}` for local refusals; messages start `bridge:` in helpers; never echo bodies/keys. `Message: "is set by All; use List to page manually"` for cursor refusals.

### Verb choice (transport enforces policy)
GET `Get`; create/simulate `Post(key)`; deactivate/reactivate `PostBodiless(key)`; verify `PostKeyless`; update `Put` (no key); delete `Delete`.

### Godoc conventions
"It sends one <VERB> with/no Idempotency-Key", "A blank X, \".\", \"..\" or an id containing \"/\" returns *shared.ValidationError before any request", "Any 2xx is success (CD-9)", "observed in sandbox on <date>".

### Docs (append-only)
`docs/CONTRACT-DECISIONS.md` rows from CD-46 on, same table columns as CD-43..45; `docs/SCHEMA-MAP.md` EA/WA/VA rows exist (L72+) — update Go method column if names change and add type mappings; `CHANGELOG.md` `### Added` bullet ending `(REQ-ID).`

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `externalaccounts/account_details.go` (`ExternalAccount.UnmarshalJSON`) | model | transform | No variant-dispatching decoder exists yet; use RESEARCH Pattern 2 |
| `virtualaccounts/instructions.go` (`PaymentRails` array-or-string decode) | model | transform | No tolerant decoder exists; use RESEARCH Pattern 5 |
| wallet history ISO time query (`historyTimeLayout`) | service | GET | No ISO-time query helper in `internal/request`; use RESEARCH Code Example inline |

## Metadata
**Analog search scope:** `customers/`, `associatedpersons/`, `kyclinks/`, `internal/{sandboxtest,cmd/scrubfixtures,transport,request,pagination}/`, `shared/`, root guard tests, `docs/`, `CHANGELOG.md`
**Files scanned:** ~25
**Pattern extraction date:** 2026-12-05
