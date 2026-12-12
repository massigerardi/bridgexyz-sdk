// Package externalaccounts covers the External Accounts group of the Bridge
// API. Integrators reach it through bridge.Client.ExternalAccounts.
package externalaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// pathCustomers is the base path of every customer-scoped external
	// account route.
	pathCustomers = "/customers"
	// segmentExternalAccounts is the path segment after a customer id.
	segmentExternalAccounts = "external_accounts"
)

// Service covers the External Accounts group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the External Accounts service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.ExternalAccounts instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// CreateParams is the body of an external account create, one type per spec
// input. It is implemented only by *USParams, *IBANParams, *SWIFTParams,
// *CLABEParams, *PixKeyParams, *PixBRCodeParams, *GBParams, *BreBParams and
// *COBankTransferParams. The SDK writes the body's "account_type" and
// "currency" itself from the params type, so a caller cannot send a pair
// that differs from the params (CD-48).
type CreateParams interface {
	// Validate returns a *shared.ValidationError for the first missing or
	// malformed field, and nil otherwise. It runs before any request.
	Validate() error
	// createBody returns the wire body: the params plus their
	// "account_type" and "currency".
	createBody() any
}

// Create creates an external account for the customer customerID from params
// and returns it. It sends one POST with key as its Idempotency-Key, unchanged,
// writes "account_type" and "currency" from the params type, sends only the
// fields set and never modifies params.
//
// A blank or malformed customerID, a nil params, or params that fail Validate
// return *shared.ValidationError before any request. Bridge answers 201; any
// 2xx is success (CD-9). The SDK never generates a key and never retries:
// retry a failed or interrupted create with the same key and byte-identical
// params.
func (s *Service) Create(ctx context.Context, customerID string, params CreateParams, key shared.IdempotencyKey) (*ExternalAccount, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if params == nil {
		return nil, &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var account ExternalAccount
	path := request.Path(pathCustomers, escapedCustomerID, segmentExternalAccounts)
	if err := s.client.Post(ctx, path, key, params.createBody(), &account); err != nil {
		return nil, err
	}
	return &account, nil
}
