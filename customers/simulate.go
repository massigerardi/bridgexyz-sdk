package customers

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// SimulateKYCApprovalResult is the sandbox KYC approval's answer. It is its
// own small type, not a Customer (CD-5).
//
// KYCStatus was "active", observed in sandbox on 2026-12-05, which is not a
// shared.KYCStatus value, so KYCStatus.IsKnown() is false (CD-33). Callers
// read the customer's status for the outcome: only "active" means approved.
//
// String, GoString, Format and LogValue show only CustomerID, KYCStatus and
// Success. RawJSON returns the unredacted response; do not log it.
type SimulateKYCApprovalResult struct {
	shared.Raw
	// Success reports whether Bridge accepted the simulated approval.
	Success bool `json:"success"`
	// CustomerID is the id of the customer the approval applies to.
	CustomerID string `json:"customer_id"`
	// KYCStatus is the status Bridge reports for the approval, observed in
	// sandbox on 2026-10-27 as "active" (CD-33).
	KYCStatus shared.KYCStatus `json:"kyc_status"`
	// Message is Bridge's free-text description of the approval. It is never
	// printed.
	Message string `json:"message"`
}

// SimulateKYCApproval approves customerID's KYC on the sandbox host. It sends a
// bodiless POST with key as its Idempotency-Key and returns Bridge's
// approval result, not the customer.
//
// The method is sandbox only: a live client refuses it with
// shared.ErrSandboxOnly before any request (CD-26). Approval was observed in
// sandbox on 2026-10-27 to land within about half a second; read the
// customer back for its status. A blank customerID, ".", ".." or an id
// containing "/" returns *shared.ValidationError before any request.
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

// String returns customers.SimulateKYCApprovalResult{CustomerID: ...,
// KYCStatus: ..., Success: ...}. It never shows Message or the raw bytes.
func (r SimulateKYCApprovalResult) String() string {
	return "customers.SimulateKYCApprovalResult{CustomerID: " + r.CustomerID +
		", KYCStatus: " + string(r.KYCStatus) +
		", Success: " + strconv.FormatBool(r.Success) + "}"
}

// GoString returns String, so %#v never shows Message or the raw bytes.
func (r SimulateKYCApprovalResult) GoString() string {
	return r.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show Message or the raw bytes.
func (r SimulateKYCApprovalResult) Format(state fmt.State, verb rune) {
	text := r.String()
	if verb == 'v' && state.Flag('#') {
		text = r.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of customer_id, kyc_status and success. It
// never shows Message or the raw bytes.
func (r SimulateKYCApprovalResult) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("customer_id", r.CustomerID),
		slog.String("kyc_status", string(r.KYCStatus)),
		slog.Bool("success", r.Success),
	)
}
