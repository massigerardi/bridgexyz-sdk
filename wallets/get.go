package wallets

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// pathWalletByID is the base of GET /wallets/{walletID}.
const pathWalletByID = "/wallets"

// Get reads the wallet walletID of the customer customerID through
// GET /customers/{customerID}/wallets/{walletID}. It sends a GET with no
// query, no body and no Idempotency-Key.
//
// The returned wallet's Balances are live. Each balance decodes as a
// lossless shared.Amount that keeps Bridge's scale, so "25.0" stays "25.0"
// (CD-56), and never prints. Its RawJSON() holds the unredacted response,
// including the balances; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// wallet_id.
func (s *Service) Get(ctx context.Context, customerID, walletID string) (*Wallet, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	walletSegment, err := request.PathSegment("wallet_id", walletID)
	if err != nil {
		return nil, err
	}
	var wallet Wallet
	if err := s.client.Get(ctx, request.Path(pathCustomers, customerSegment, segmentWallets, walletSegment), nil, &wallet); err != nil {
		return nil, err
	}
	return &wallet, nil
}

// GetByID reads the wallet walletID through the top-level route
// GET /wallets/{walletID}, without its customer's id. It sends a GET with no
// query, no body and no Idempotency-Key, and returns the same Wallet as Get.
//
// The returned wallet's Balances are live. Each balance decodes as a
// lossless shared.Amount that keeps Bridge's scale (CD-56), and never prints.
// Its RawJSON() holds the unredacted response, including the balances; do
// not log it.
//
// A blank walletID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for wallet_id before any request.
func (s *Service) GetByID(ctx context.Context, walletID string) (*Wallet, error) {
	segment, err := request.PathSegment("wallet_id", walletID)
	if err != nil {
		return nil, err
	}
	var wallet Wallet
	if err := s.client.Get(ctx, request.Path(pathWalletByID, segment), nil, &wallet); err != nil {
		return nil, err
	}
	return &wallet, nil
}
