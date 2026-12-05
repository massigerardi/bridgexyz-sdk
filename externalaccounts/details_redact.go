package externalaccounts

import (
	"fmt"
	"log/slog"
)

// What fmt and slog print for the response details.
const (
	redactedUSAccount             = "externalaccounts.USAccount{[REDACTED]}"
	redactedIBANAccount           = "externalaccounts.IBANAccount{[REDACTED]}"
	redactedSWIFTAccount          = "externalaccounts.SWIFTAccount{[REDACTED]}"
	redactedSWIFTBeneficiary      = "externalaccounts.SWIFTBeneficiary{[REDACTED]}"
	redactedCLABEAccount          = "externalaccounts.CLABEAccount{[REDACTED]}"
	redactedPixKeyAccount         = "externalaccounts.PixKeyAccount{[REDACTED]}"
	redactedBRCodeAccount         = "externalaccounts.BRCodeAccount{[REDACTED]}"
	redactedGBAccount             = "externalaccounts.GBAccount{[REDACTED]}"
	redactedBreBAccount           = "externalaccounts.BreBAccount{[REDACTED]}"
	redactedCOBankTransferAccount = "externalaccounts.COBankTransferAccount{[REDACTED]}"
)

// String returns externalaccounts.USAccount{[REDACTED]}.
func (d USAccount) String() string {
	return redactedUSAccount
}

// GoString returns externalaccounts.USAccount{[REDACTED]}.
func (d USAccount) GoString() string {
	return redactedUSAccount
}

// Format writes externalaccounts.USAccount{[REDACTED]} for every verb and flag.
func (d USAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedUSAccount)
}

// LogValue returns externalaccounts.USAccount{[REDACTED]} so slog never prints
// its fields.
func (d USAccount) LogValue() slog.Value {
	return slog.StringValue(redactedUSAccount)
}

// String returns externalaccounts.IBANAccount{[REDACTED]}.
func (d IBANAccount) String() string {
	return redactedIBANAccount
}

// GoString returns externalaccounts.IBANAccount{[REDACTED]}.
func (d IBANAccount) GoString() string {
	return redactedIBANAccount
}

// Format writes externalaccounts.IBANAccount{[REDACTED]} for every verb and flag.
func (d IBANAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedIBANAccount)
}

// LogValue returns externalaccounts.IBANAccount{[REDACTED]} so slog never prints
// its fields.
func (d IBANAccount) LogValue() slog.Value {
	return slog.StringValue(redactedIBANAccount)
}

// String returns externalaccounts.SWIFTAccount{[REDACTED]}.
func (d SWIFTAccount) String() string {
	return redactedSWIFTAccount
}

// GoString returns externalaccounts.SWIFTAccount{[REDACTED]}.
func (d SWIFTAccount) GoString() string {
	return redactedSWIFTAccount
}

// Format writes externalaccounts.SWIFTAccount{[REDACTED]} for every verb and flag.
func (d SWIFTAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedSWIFTAccount)
}

// LogValue returns externalaccounts.SWIFTAccount{[REDACTED]} so slog never prints
// its fields.
func (d SWIFTAccount) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTAccount)
}

// String returns externalaccounts.SWIFTBeneficiary{[REDACTED]}.
func (d SWIFTBeneficiary) String() string {
	return redactedSWIFTBeneficiary
}

// GoString returns externalaccounts.SWIFTBeneficiary{[REDACTED]}.
func (d SWIFTBeneficiary) GoString() string {
	return redactedSWIFTBeneficiary
}

// Format writes externalaccounts.SWIFTBeneficiary{[REDACTED]} for every verb and flag.
func (d SWIFTBeneficiary) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedSWIFTBeneficiary)
}

// LogValue returns externalaccounts.SWIFTBeneficiary{[REDACTED]} so slog never prints
// its fields.
func (d SWIFTBeneficiary) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTBeneficiary)
}

// String returns externalaccounts.CLABEAccount{[REDACTED]}.
func (d CLABEAccount) String() string {
	return redactedCLABEAccount
}

// GoString returns externalaccounts.CLABEAccount{[REDACTED]}.
func (d CLABEAccount) GoString() string {
	return redactedCLABEAccount
}

// Format writes externalaccounts.CLABEAccount{[REDACTED]} for every verb and flag.
func (d CLABEAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCLABEAccount)
}

// LogValue returns externalaccounts.CLABEAccount{[REDACTED]} so slog never prints
// its fields.
func (d CLABEAccount) LogValue() slog.Value {
	return slog.StringValue(redactedCLABEAccount)
}

// String returns externalaccounts.PixKeyAccount{[REDACTED]}.
func (d PixKeyAccount) String() string {
	return redactedPixKeyAccount
}

// GoString returns externalaccounts.PixKeyAccount{[REDACTED]}.
func (d PixKeyAccount) GoString() string {
	return redactedPixKeyAccount
}

// Format writes externalaccounts.PixKeyAccount{[REDACTED]} for every verb and flag.
func (d PixKeyAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedPixKeyAccount)
}

// LogValue returns externalaccounts.PixKeyAccount{[REDACTED]} so slog never prints
// its fields.
func (d PixKeyAccount) LogValue() slog.Value {
	return slog.StringValue(redactedPixKeyAccount)
}

// String returns externalaccounts.BRCodeAccount{[REDACTED]}.
func (d BRCodeAccount) String() string {
	return redactedBRCodeAccount
}

// GoString returns externalaccounts.BRCodeAccount{[REDACTED]}.
func (d BRCodeAccount) GoString() string {
	return redactedBRCodeAccount
}

// Format writes externalaccounts.BRCodeAccount{[REDACTED]} for every verb and flag.
func (d BRCodeAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedBRCodeAccount)
}

// LogValue returns externalaccounts.BRCodeAccount{[REDACTED]} so slog never prints
// its fields.
func (d BRCodeAccount) LogValue() slog.Value {
	return slog.StringValue(redactedBRCodeAccount)
}

// String returns externalaccounts.GBAccount{[REDACTED]}.
func (d GBAccount) String() string {
	return redactedGBAccount
}

// GoString returns externalaccounts.GBAccount{[REDACTED]}.
func (d GBAccount) GoString() string {
	return redactedGBAccount
}

// Format writes externalaccounts.GBAccount{[REDACTED]} for every verb and flag.
func (d GBAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedGBAccount)
}

// LogValue returns externalaccounts.GBAccount{[REDACTED]} so slog never prints
// its fields.
func (d GBAccount) LogValue() slog.Value {
	return slog.StringValue(redactedGBAccount)
}

// String returns externalaccounts.BreBAccount{[REDACTED]}.
func (d BreBAccount) String() string {
	return redactedBreBAccount
}

// GoString returns externalaccounts.BreBAccount{[REDACTED]}.
func (d BreBAccount) GoString() string {
	return redactedBreBAccount
}

// Format writes externalaccounts.BreBAccount{[REDACTED]} for every verb and flag.
func (d BreBAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedBreBAccount)
}

// LogValue returns externalaccounts.BreBAccount{[REDACTED]} so slog never prints
// its fields.
func (d BreBAccount) LogValue() slog.Value {
	return slog.StringValue(redactedBreBAccount)
}

// String returns externalaccounts.COBankTransferAccount{[REDACTED]}.
func (d COBankTransferAccount) String() string {
	return redactedCOBankTransferAccount
}

// GoString returns externalaccounts.COBankTransferAccount{[REDACTED]}.
func (d COBankTransferAccount) GoString() string {
	return redactedCOBankTransferAccount
}

// Format writes externalaccounts.COBankTransferAccount{[REDACTED]} for every verb and flag.
func (d COBankTransferAccount) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCOBankTransferAccount)
}

// LogValue returns externalaccounts.COBankTransferAccount{[REDACTED]} so slog never prints
// its fields.
func (d COBankTransferAccount) LogValue() slog.Value {
	return slog.StringValue(redactedCOBankTransferAccount)
}
