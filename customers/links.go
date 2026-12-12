package customers

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// pathTosLinks is the ToS link segment after pathCustomers.
	pathTosLinks = "tos_links"
	// pathTosAcceptanceLink is the ToS acceptance link segment after a
	// customer id.
	pathTosAcceptanceLink = "tos_acceptance_link"
)

// redactedLink is the text every formatter of Link shows.
const redactedLink = "customers.Link{URL: [REDACTED]}"

// Link is a Bridge-hosted page URL, such as a terms of service page. It
// decodes Bridge's flat {url} answer (CD-38).
//
// The URL works like a bearer token, so String, GoString, Format and
// LogValue never print it. RawJSON returns the unredacted response; do not
// log it.
type Link struct {
	shared.Raw
	// URL is the hosted page address. It is never printed.
	URL string `json:"url"`
}

// CreateTosLink creates a terms of service link for a customer that does not
// exist yet. It sends a bodiless POST with key as its Idempotency-Key and
// returns the link. Bridge answers 201, and any 2xx is success (CD-9).
//
// The answer was a flat {url}, observed in sandbox on 2026-12-05, although the
// spec example wraps it in data; Link decodes the flat shape (CD-38).
func (s *Service) CreateTosLink(ctx context.Context, key shared.IdempotencyKey) (*Link, error) {
	var link Link
	if err := s.client.PostBodiless(ctx, request.Path(pathCustomers, pathTosLinks), key, &link); err != nil {
		return nil, err
	}
	return &link, nil
}

// GetTosAcceptanceLink returns the terms of service acceptance link of the
// existing customer customerID, for example to have the customer accept a new
// terms of service version. It sends a GET with no query and no
// Idempotency-Key.
//
// A blank customerID, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request.
func (s *Service) GetTosAcceptanceLink(ctx context.Context, customerID string) (*Link, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var link Link
	if err := s.client.Get(ctx, request.Path(pathCustomers, segment, pathTosAcceptanceLink), nil, &link); err != nil {
		return nil, err
	}
	return &link, nil
}

// String returns customers.Link{URL: [REDACTED]}. It never shows the URL or
// the raw bytes.
func (l Link) String() string {
	return redactedLink
}

// GoString returns String, so %#v never shows the URL or the raw bytes.
func (l Link) GoString() string {
	return l.String()
}

// Format writes String for every verb and flag, so no verb can show the URL
// or the raw bytes.
func (l Link) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, l.String())
}

// LogValue returns [REDACTED]. It never shows the URL or the raw bytes.
func (l Link) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
