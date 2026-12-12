package externalaccounts

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// MatchLevel is how well the account owner name matched the holder the
// receiving bank knows, in an iban or gb name check. It is an open set:
// unknown values decode unchanged and are never normalized, and IsKnown
// reports whether the SDK names the value. Values come from the match_level
// of the spec schema AccountVerification's iban and gb variants.
type MatchLevel string

// Match levels the SDK names.
const (
	// MatchLevelPending is a check that has not completed yet.
	MatchLevelPending MatchLevel = "pending"
	// MatchLevelMatch is a name that matched the holder.
	MatchLevelMatch MatchLevel = "match"
	// MatchLevelCloseMatch is a name close to the holder's.
	MatchLevelCloseMatch MatchLevel = "close_match"
	// MatchLevelNoMatch is a name that did not match the holder.
	MatchLevelNoMatch MatchLevel = "no_match"
	// MatchLevelError is a check the receiving bank could not complete.
	MatchLevelError MatchLevel = "error"
)

// IsKnown reports whether l is one of the MatchLevel constants.
func (l MatchLevel) IsKnown() bool {
	switch l {
	case MatchLevelPending, MatchLevelMatch, MatchLevelCloseMatch, MatchLevelNoMatch, MatchLevelError:
		return true
	default:
		return false
	}
}

// AccountVerification is the state of an account name check, the spec schema
// AccountVerification: a oneOf of one object per account type, of which
// Bridge sets the one matching the account's type. The others stay nil.
//
// An AccountVerification carries PII. String, GoString, Format and LogValue
// print only the constant externalaccounts.AccountVerification{[REDACTED]}.
type AccountVerification struct {
	// IBAN is the result of the check on an "iban" account.
	IBAN *NameMatch `json:"iban,omitempty"`
	// GB is the result of the check on a "gb" account.
	GB *NameMatch `json:"gb,omitempty"`
	// Pix is the result of the check on a "pix" account.
	Pix *ProviderMatch `json:"pix,omitempty"`
	// CLABE is the result of the check on a "clabe" account.
	CLABE *ProviderMatch `json:"clabe,omitempty"`
	// BreB is the result of the check on a "bre_b" account.
	BreB *ProviderMatch `json:"bre_b,omitempty"`
	// COBankTransfer is the result of the check on a "co_bank_transfer"
	// account.
	COBankTransfer *ProviderMatch `json:"co_bank_transfer,omitempty"`
	// RequestedAt is when the check was requested.
	RequestedAt shared.Timestamp `json:"requested_at"`
	// CompletedAt is when the check completed. It is zero while the check
	// runs.
	CompletedAt shared.Timestamp `json:"completed_at"`
}

// NameMatch is the result of a name check on an iban or gb account.
//
// String, GoString, Format and LogValue show only MatchLevel, never the
// validated owner name or the reason code.
type NameMatch struct {
	// MatchLevel is how well the owner name matched.
	MatchLevel MatchLevel `json:"match_level"`
	// ReasonCode is the receiving bank's reason for the result. It is never
	// printed.
	ReasonCode string `json:"reason_code"`
	// ValidatedAccountOwnerName is the holder name the receiving bank knows.
	// It is never printed.
	ValidatedAccountOwnerName string `json:"validated_account_owner_name"`
}

// ProviderMatch is the result of a name check on a pix, clabe, bre_b or
// co_bank_transfer account.
//
// String, GoString, Format and LogValue show only Matched, never the
// validated owner name or the reason code.
type ProviderMatch struct {
	// Matched reports whether the owner name matched. It is nil while the
	// check runs.
	Matched *bool `json:"matched"`
	// ReasonCode is the provider's reason for the result. It is never
	// printed.
	ReasonCode string `json:"reason_code"`
	// ValidatedAccountOwnerName is the holder name the provider knows. It is
	// never printed.
	ValidatedAccountOwnerName string `json:"validated_account_owner_name"`
}

// redactedAccountVerification is what fmt and slog print for an
// AccountVerification.
const redactedAccountVerification = "externalaccounts.AccountVerification{[REDACTED]}"

// String returns externalaccounts.AccountVerification{[REDACTED]}.
func (v AccountVerification) String() string {
	return redactedAccountVerification
}

// GoString returns externalaccounts.AccountVerification{[REDACTED]}.
func (v AccountVerification) GoString() string {
	return redactedAccountVerification
}

// Format writes externalaccounts.AccountVerification{[REDACTED]} for every
// verb and flag.
func (v AccountVerification) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedAccountVerification)
}

// LogValue returns externalaccounts.AccountVerification{[REDACTED]} so slog
// never prints its fields.
func (v AccountVerification) LogValue() slog.Value {
	return slog.StringValue(redactedAccountVerification)
}

// String returns externalaccounts.NameMatch{MatchLevel: ...}. It never shows
// the validated owner name or the reason code.
func (m NameMatch) String() string {
	return "externalaccounts.NameMatch{MatchLevel: " + string(m.MatchLevel) + "}"
}

// GoString returns String, so %#v never shows the validated owner name or the
// reason code.
func (m NameMatch) GoString() string {
	return m.String()
}

// Format writes String for every verb and flag, so no verb can show the
// validated owner name or the reason code.
func (m NameMatch) Format(state fmt.State, _ rune) {
	writeRedacted(state, m.String())
}

// LogValue returns a slog group of match_level. It never shows the validated
// owner name or the reason code.
func (m NameMatch) LogValue() slog.Value {
	return slog.GroupValue(slog.String("match_level", string(m.MatchLevel)))
}

// String returns externalaccounts.ProviderMatch{Matched: ...}, with true,
// false or <nil>. It never shows the validated owner name or the reason code.
func (m ProviderMatch) String() string {
	matched := "<nil>"
	if m.Matched != nil {
		matched = strconv.FormatBool(*m.Matched)
	}
	return "externalaccounts.ProviderMatch{Matched: " + matched + "}"
}

// GoString returns String, so %#v never shows the validated owner name or the
// reason code.
func (m ProviderMatch) GoString() string {
	return m.String()
}

// Format writes String for every verb and flag, so no verb can show the
// validated owner name or the reason code.
func (m ProviderMatch) Format(state fmt.State, _ rune) {
	writeRedacted(state, m.String())
}

// LogValue returns a slog group of matched, which is null while the check
// runs. It never shows the validated owner name or the reason code.
func (m ProviderMatch) LogValue() slog.Value {
	if m.Matched == nil {
		return slog.GroupValue(slog.Any("matched", nil))
	}
	return slog.GroupValue(slog.Bool("matched", *m.Matched))
}
