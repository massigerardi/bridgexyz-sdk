package transfers

import (
	"context"

	"github.com/massigerardi/bridge-sdk/shared"
)

// dryRunBody is the body of DryRun: the Create body with "dry_run":true as
// its last key.
type dryRunBody struct {
	CreateParams
	DryRun bool `json:"dry_run"`
}

// DryRunResult is Bridge's answer to a valid dry run, the spec schema
// TransferRouteResponse. It is its own small type, not a Transfer: it has no
// id, and "valid" is not a TransferState (CD-75).
//
// It carries no credential or PII. RawJSON returns the unredacted response;
// do not log it.
type DryRunResult struct {
	shared.Raw
	// State reports whether the transfer route is valid.
	State DryRunState `json:"state"`
	// Notes are Bridge's remarks on the route, observed in sandbox on
	// 2026-11-01 as empty for a valid route.
	Notes []string `json:"notes"`
}

// DryRunState is the outcome of a dry run. It is an open set: an unknown
// value decodes without error and IsKnown reports false.
type DryRunState string

// The dry-run states of the spec schema TransferRouteResponse.
const (
	// DryRunStateValid means Bridge would accept the transfer.
	DryRunStateValid DryRunState = "valid"
	// DryRunStateInvalid means Bridge would refuse the transfer. It is in the
	// spec but has not been observed: an invalid route was observed in
	// sandbox on 2026-10-27 to answer an error status instead (CD-75).
	DryRunStateInvalid DryRunState = "invalid"
)

// IsKnown reports whether s is one of the DryRunState constants.
func (s DryRunState) IsKnown() bool {
	switch s {
	case DryRunStateValid, DryRunStateInvalid:
		return true
	}
	return false
}

// DryRun asks Bridge whether it would accept params as a transfer, without
// creating one. It sends one POST to /transfers with key as its
// Idempotency-Key, unchanged, and a copy of params with "dry_run":true as the
// body. The caller's params are never changed, so the same value can then go
// to Create.
//
// The dry-run key must differ from the key of the real Create for the same
// transfer. A dry run sent after a create with the same key has not been
// tested in the sandbox and could replay the real transfer. Only the other
// order has been seen: a create that reused a dry-run key was observed in
// sandbox on 2026-10-27 to create a real transfer, because Bridge does not
// store dry runs under their key. The SDK cannot enforce distinct keys across calls
// (CD-75).
//
// Params that fail Validate return *shared.ValidationError, and a blank key
// returns shared.ErrIdempotencyKeyRequired, before any request. An invalid
// route returns the same error as Create, a *shared.APIError, not a result.
// A valid route was observed in sandbox on 2026-11-01 to answer 200
// {"state":"valid","notes":[]}; the spec documents 201, and any 2xx is
// success (CD-9, CD-75).
func (s *Service) DryRun(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*DryRunResult, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var result DryRunResult
	if err := s.client.Post(ctx, pathTransfers, key, dryRunBody{CreateParams: params, DryRun: true}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
