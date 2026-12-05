package shared

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt prints for the receipt types, which never show their contents.
const (
	redactedReceipt            = "shared.Receipt{" + redacted + "}"
	redactedReceiptFee         = "shared.ReceiptFee{" + redacted + "}"
	redactedReceiptBankDetails = "shared.ReceiptBankDetails{" + redacted + "}"
)

// String returns shared.Receipt{[REDACTED]}.
func (r Receipt) String() string {
	return redactedReceipt
}

// GoString returns shared.Receipt{[REDACTED]}.
func (r Receipt) GoString() string {
	return redactedReceipt
}

// Format writes shared.Receipt{[REDACTED]} for every verb and flag, so no
// verb can show an amount, a hash, the URL or a bank detail.
func (r Receipt) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedReceipt)
}

// LogValue returns [REDACTED] so slog never prints the receipt.
func (r Receipt) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// String returns shared.ReceiptFee{[REDACTED]}.
func (f ReceiptFee) String() string {
	return redactedReceiptFee
}

// GoString returns shared.ReceiptFee{[REDACTED]}.
func (f ReceiptFee) GoString() string {
	return redactedReceiptFee
}

// Format writes shared.ReceiptFee{[REDACTED]} for every verb and flag.
func (f ReceiptFee) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedReceiptFee)
}

// LogValue returns [REDACTED] so slog never prints the fee.
func (f ReceiptFee) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// String returns shared.ReceiptBankDetails{[REDACTED]}.
func (d ReceiptBankDetails) String() string {
	return redactedReceiptBankDetails
}

// GoString returns shared.ReceiptBankDetails{[REDACTED]}.
func (d ReceiptBankDetails) GoString() string {
	return redactedReceiptBankDetails
}

// Format writes shared.ReceiptBankDetails{[REDACTED]} for every verb and
// flag.
func (d ReceiptBankDetails) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedReceiptBankDetails)
}

// LogValue returns [REDACTED] so slog never prints the bank details.
func (d ReceiptBankDetails) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// String returns shared.TransferRailReference{ReferenceType: ...}. It never
// shows the reference id.
func (r TransferRailReference) String() string {
	return "shared.TransferRailReference{ReferenceType: " + string(r.ReferenceType) + "}"
}

// GoString returns String, so %#v never shows the reference id.
func (r TransferRailReference) GoString() string {
	return r.String()
}

// Format writes String for every verb and flag, so no verb can show the
// reference id.
func (r TransferRailReference) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, r.String())
}

// LogValue returns a slog group of reference_type. It never shows the
// reference id.
func (r TransferRailReference) LogValue() slog.Value {
	return slog.GroupValue(slog.String("reference_type", string(r.ReferenceType)))
}

// String returns shared.DeveloperRejection{TransferID: ...}. It never shows
// the reference.
func (d DeveloperRejection) String() string {
	return "shared.DeveloperRejection{TransferID: " + d.TransferID + "}"
}

// GoString returns String, so %#v never shows the reference.
func (d DeveloperRejection) GoString() string {
	return d.String()
}

// Format writes String for every verb and flag, so no verb can show the
// reference.
func (d DeveloperRejection) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, d.String())
}

// LogValue returns a slog group of transfer_id. It never shows the reference.
func (d DeveloperRejection) LogValue() slog.Value {
	return slog.GroupValue(slog.String("transfer_id", d.TransferID))
}
