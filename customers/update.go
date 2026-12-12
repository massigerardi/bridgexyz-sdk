package customers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// UpdateParams is the body of a customer update. It is implemented only by
// *UpdateIndividualParams and *UpdateBusinessParams. The body never carries
// "type": a customer's type cannot change.
type UpdateParams interface {
	// Validate returns a *shared.ValidationError for the first malformed
	// field, and nil otherwise. It runs before any request.
	Validate() error
	// updateBody returns the wire body: the params alone, without "type".
	updateBody() any
}

// UpdateIndividualParams is the body of an individual customer update. It has
// the same fields as CreateIndividualParams; every field is optional and
// unset fields are never sent. Set MiddleName to shared.Null[string]() to
// clear the middle name.
//
// The params carry PII: every fmt verb prints
// customers.UpdateIndividualParams{[REDACTED]} and slog prints [REDACTED].
type UpdateIndividualParams CreateIndividualParams

// UpdateBusinessParams is the body of a business customer update. It has the
// same fields as CreateBusinessParams; every field is optional and unset
// fields are never sent. Bridge does not update associated persons through
// this route: manage them with the associatedpersons service.
//
// The params carry PII: every fmt verb prints
// customers.UpdateBusinessParams{[REDACTED]} and slog prints [REDACTED].
type UpdateBusinessParams CreateBusinessParams

// Validate returns a *shared.ValidationError for the first malformed field,
// with the same checks and field paths as CreateIndividualParams.Validate. A
// nil p is refused as "params".
func (p *UpdateIndividualParams) Validate() error {
	return (*CreateIndividualParams)(p).Validate()
}

// updateBody returns p as the create params, which marshal without "type".
func (p *UpdateIndividualParams) updateBody() any {
	return (*CreateIndividualParams)(p)
}

// Validate returns a *shared.ValidationError for the first malformed field,
// with the same checks and field paths as CreateBusinessParams.Validate. A nil
// p is refused as "params".
func (p *UpdateBusinessParams) Validate() error {
	return (*CreateBusinessParams)(p).Validate()
}

// updateBody returns p as the create params, which marshal without "type".
func (p *UpdateBusinessParams) updateBody() any {
	return (*CreateBusinessParams)(p)
}

// Update updates the customer customerID with params and returns it. It sends
// one PUT with no Idempotency-Key. Only the fields set are sent and "type"
// never is. The SDK never diffs against the stored customer, so the call can
// be repeated with the same params. It never modifies params.
//
// A blank customerID, ".", ".." or an id containing "/", a nil params, or
// params that fail Validate return *shared.ValidationError before any
// request. Any 2xx is success (CD-9); a status of 300 or more returns
// *shared.APIError.
func (s *Service) Update(ctx context.Context, customerID string, params UpdateParams) (*Customer, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if params == nil {
		return nil, &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var customer Customer
	if err := s.client.Put(ctx, request.Path(pathCustomers, segment), params.updateBody(), &customer); err != nil {
		return nil, err
	}
	return &customer, nil
}
