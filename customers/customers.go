// Package customers covers the Customers group of the Bridge API. Integrators
// reach it through bridge.Client.Customers.
package customers

import (
	"context"

	"github.com/massigerardi/bridge-sdk/internal/transport"
	"github.com/massigerardi/bridge-sdk/shared"
)

// Service covers the Customers group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Customers service that sends every request through
// client. It is called by bridge.New; integrators use Client.Customers
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// CreateParams is the body of a customer create. It is implemented only by
// *CreateIndividualParams (and later *CreateBusinessParams). The SDK writes
// the body's "type" itself from the params type, so a caller cannot send a
// type that differs from the params.
type CreateParams interface {
	// Validate returns a *shared.ValidationError for the first malformed
	// field, and nil otherwise. It runs before any request.
	Validate() error
	// createBody returns the wire body: the params plus their "type".
	createBody() any
}

// Create creates a customer from params and returns it. It sends one POST
// with key as its Idempotency-Key, writes "type" from the params type, sends
// only the fields set and never modifies params.
//
// A nil params, or params that fail Validate, return *shared.ValidationError
// before any request. Bridge answers 201; any 2xx is success (CD-9). The SDK
// never generates a key and never retries: retry a failed or interrupted
// create with the same key and byte-identical params.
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
