package externalaccounts

import (
	"fmt"
	"log/slog"
)

// What fmt and slog print for the nested inputs and the owner details.
const (
	redactedUSAccountInput             = "externalaccounts.USAccountInput{[REDACTED]}"
	redactedIBANInput                  = "externalaccounts.IBANInput{[REDACTED]}"
	redactedSWIFTAccountInput          = "externalaccounts.SWIFTAccountInput{[REDACTED]}"
	redactedSWIFTBeneficiaryInput      = "externalaccounts.SWIFTBeneficiaryInput{[REDACTED]}"
	redactedCLABEInput                 = "externalaccounts.CLABEInput{[REDACTED]}"
	redactedPixKeyInput                = "externalaccounts.PixKeyInput{[REDACTED]}"
	redactedBRCodeInput                = "externalaccounts.BRCodeInput{[REDACTED]}"
	redactedGBAccountInput             = "externalaccounts.GBAccountInput{[REDACTED]}"
	redactedBreBAccountInput           = "externalaccounts.BreBAccountInput{[REDACTED]}"
	redactedCOBankTransferAccountInput = "externalaccounts.COBankTransferAccountInput{[REDACTED]}"
	redactedOwnerDetails               = "externalaccounts.OwnerDetails{[REDACTED]}"
)

// String returns externalaccounts.USAccountInput{[REDACTED]}.
func (i USAccountInput) String() string {
	return redactedUSAccountInput
}

// GoString returns externalaccounts.USAccountInput{[REDACTED]}.
func (i USAccountInput) GoString() string {
	return redactedUSAccountInput
}

// Format writes externalaccounts.USAccountInput{[REDACTED]} for every verb and flag.
func (i USAccountInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedUSAccountInput)
}

// LogValue returns externalaccounts.USAccountInput{[REDACTED]} so slog never prints
// its fields.
func (i USAccountInput) LogValue() slog.Value {
	return slog.StringValue(redactedUSAccountInput)
}

// String returns externalaccounts.IBANInput{[REDACTED]}.
func (i IBANInput) String() string {
	return redactedIBANInput
}

// GoString returns externalaccounts.IBANInput{[REDACTED]}.
func (i IBANInput) GoString() string {
	return redactedIBANInput
}

// Format writes externalaccounts.IBANInput{[REDACTED]} for every verb and flag.
func (i IBANInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedIBANInput)
}

// LogValue returns externalaccounts.IBANInput{[REDACTED]} so slog never prints
// its fields.
func (i IBANInput) LogValue() slog.Value {
	return slog.StringValue(redactedIBANInput)
}

// String returns externalaccounts.SWIFTAccountInput{[REDACTED]}.
func (i SWIFTAccountInput) String() string {
	return redactedSWIFTAccountInput
}

// GoString returns externalaccounts.SWIFTAccountInput{[REDACTED]}.
func (i SWIFTAccountInput) GoString() string {
	return redactedSWIFTAccountInput
}

// Format writes externalaccounts.SWIFTAccountInput{[REDACTED]} for every verb and flag.
func (i SWIFTAccountInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedSWIFTAccountInput)
}

// LogValue returns externalaccounts.SWIFTAccountInput{[REDACTED]} so slog never prints
// its fields.
func (i SWIFTAccountInput) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTAccountInput)
}

// String returns externalaccounts.SWIFTBeneficiaryInput{[REDACTED]}.
func (i SWIFTBeneficiaryInput) String() string {
	return redactedSWIFTBeneficiaryInput
}

// GoString returns externalaccounts.SWIFTBeneficiaryInput{[REDACTED]}.
func (i SWIFTBeneficiaryInput) GoString() string {
	return redactedSWIFTBeneficiaryInput
}

// Format writes externalaccounts.SWIFTBeneficiaryInput{[REDACTED]} for every verb and flag.
func (i SWIFTBeneficiaryInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedSWIFTBeneficiaryInput)
}

// LogValue returns externalaccounts.SWIFTBeneficiaryInput{[REDACTED]} so slog never prints
// its fields.
func (i SWIFTBeneficiaryInput) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTBeneficiaryInput)
}

// String returns externalaccounts.CLABEInput{[REDACTED]}.
func (i CLABEInput) String() string {
	return redactedCLABEInput
}

// GoString returns externalaccounts.CLABEInput{[REDACTED]}.
func (i CLABEInput) GoString() string {
	return redactedCLABEInput
}

// Format writes externalaccounts.CLABEInput{[REDACTED]} for every verb and flag.
func (i CLABEInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCLABEInput)
}

// LogValue returns externalaccounts.CLABEInput{[REDACTED]} so slog never prints
// its fields.
func (i CLABEInput) LogValue() slog.Value {
	return slog.StringValue(redactedCLABEInput)
}

// String returns externalaccounts.PixKeyInput{[REDACTED]}.
func (i PixKeyInput) String() string {
	return redactedPixKeyInput
}

// GoString returns externalaccounts.PixKeyInput{[REDACTED]}.
func (i PixKeyInput) GoString() string {
	return redactedPixKeyInput
}

// Format writes externalaccounts.PixKeyInput{[REDACTED]} for every verb and flag.
func (i PixKeyInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedPixKeyInput)
}

// LogValue returns externalaccounts.PixKeyInput{[REDACTED]} so slog never prints
// its fields.
func (i PixKeyInput) LogValue() slog.Value {
	return slog.StringValue(redactedPixKeyInput)
}

// String returns externalaccounts.BRCodeInput{[REDACTED]}.
func (i BRCodeInput) String() string {
	return redactedBRCodeInput
}

// GoString returns externalaccounts.BRCodeInput{[REDACTED]}.
func (i BRCodeInput) GoString() string {
	return redactedBRCodeInput
}

// Format writes externalaccounts.BRCodeInput{[REDACTED]} for every verb and flag.
func (i BRCodeInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedBRCodeInput)
}

// LogValue returns externalaccounts.BRCodeInput{[REDACTED]} so slog never prints
// its fields.
func (i BRCodeInput) LogValue() slog.Value {
	return slog.StringValue(redactedBRCodeInput)
}

// String returns externalaccounts.GBAccountInput{[REDACTED]}.
func (i GBAccountInput) String() string {
	return redactedGBAccountInput
}

// GoString returns externalaccounts.GBAccountInput{[REDACTED]}.
func (i GBAccountInput) GoString() string {
	return redactedGBAccountInput
}

// Format writes externalaccounts.GBAccountInput{[REDACTED]} for every verb and flag.
func (i GBAccountInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedGBAccountInput)
}

// LogValue returns externalaccounts.GBAccountInput{[REDACTED]} so slog never prints
// its fields.
func (i GBAccountInput) LogValue() slog.Value {
	return slog.StringValue(redactedGBAccountInput)
}

// String returns externalaccounts.BreBAccountInput{[REDACTED]}.
func (i BreBAccountInput) String() string {
	return redactedBreBAccountInput
}

// GoString returns externalaccounts.BreBAccountInput{[REDACTED]}.
func (i BreBAccountInput) GoString() string {
	return redactedBreBAccountInput
}

// Format writes externalaccounts.BreBAccountInput{[REDACTED]} for every verb and flag.
func (i BreBAccountInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedBreBAccountInput)
}

// LogValue returns externalaccounts.BreBAccountInput{[REDACTED]} so slog never prints
// its fields.
func (i BreBAccountInput) LogValue() slog.Value {
	return slog.StringValue(redactedBreBAccountInput)
}

// String returns externalaccounts.COBankTransferAccountInput{[REDACTED]}.
func (i COBankTransferAccountInput) String() string {
	return redactedCOBankTransferAccountInput
}

// GoString returns externalaccounts.COBankTransferAccountInput{[REDACTED]}.
func (i COBankTransferAccountInput) GoString() string {
	return redactedCOBankTransferAccountInput
}

// Format writes externalaccounts.COBankTransferAccountInput{[REDACTED]} for every verb and flag.
func (i COBankTransferAccountInput) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCOBankTransferAccountInput)
}

// LogValue returns externalaccounts.COBankTransferAccountInput{[REDACTED]} so slog never prints
// its fields.
func (i COBankTransferAccountInput) LogValue() slog.Value {
	return slog.StringValue(redactedCOBankTransferAccountInput)
}

// String returns externalaccounts.OwnerDetails{[REDACTED]}.
func (o OwnerDetails) String() string {
	return redactedOwnerDetails
}

// GoString returns externalaccounts.OwnerDetails{[REDACTED]}.
func (o OwnerDetails) GoString() string {
	return redactedOwnerDetails
}

// Format writes externalaccounts.OwnerDetails{[REDACTED]} for every verb and flag.
func (o OwnerDetails) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedOwnerDetails)
}

// LogValue returns externalaccounts.OwnerDetails{[REDACTED]} so slog never prints
// its fields.
func (o OwnerDetails) LogValue() slog.Value {
	return slog.StringValue(redactedOwnerDetails)
}
