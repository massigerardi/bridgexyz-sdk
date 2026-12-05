package externalaccounts

import (
	"fmt"
	"log/slog"
)

// What fmt and slog print for the create params.
const (
	redactedUSParams             = "externalaccounts.USParams{[REDACTED]}"
	redactedIBANParams           = "externalaccounts.IBANParams{[REDACTED]}"
	redactedSWIFTParams          = "externalaccounts.SWIFTParams{[REDACTED]}"
	redactedCLABEParams          = "externalaccounts.CLABEParams{[REDACTED]}"
	redactedPixKeyParams         = "externalaccounts.PixKeyParams{[REDACTED]}"
	redactedPixBRCodeParams      = "externalaccounts.PixBRCodeParams{[REDACTED]}"
	redactedGBParams             = "externalaccounts.GBParams{[REDACTED]}"
	redactedBreBParams           = "externalaccounts.BreBParams{[REDACTED]}"
	redactedCOBankTransferParams = "externalaccounts.COBankTransferParams{[REDACTED]}"
)

// String returns externalaccounts.USParams{[REDACTED]}.
func (p USParams) String() string {
	return redactedUSParams
}

// GoString returns externalaccounts.USParams{[REDACTED]}.
func (p USParams) GoString() string {
	return redactedUSParams
}

// Format writes externalaccounts.USParams{[REDACTED]} for every verb and flag.
func (p USParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedUSParams)
}

// LogValue returns externalaccounts.USParams{[REDACTED]} so slog never prints
// its fields.
func (p USParams) LogValue() slog.Value {
	return slog.StringValue(redactedUSParams)
}

// String returns externalaccounts.IBANParams{[REDACTED]}.
func (p IBANParams) String() string {
	return redactedIBANParams
}

// GoString returns externalaccounts.IBANParams{[REDACTED]}.
func (p IBANParams) GoString() string {
	return redactedIBANParams
}

// Format writes externalaccounts.IBANParams{[REDACTED]} for every verb and flag.
func (p IBANParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedIBANParams)
}

// LogValue returns externalaccounts.IBANParams{[REDACTED]} so slog never prints
// its fields.
func (p IBANParams) LogValue() slog.Value {
	return slog.StringValue(redactedIBANParams)
}

// String returns externalaccounts.SWIFTParams{[REDACTED]}.
func (p SWIFTParams) String() string {
	return redactedSWIFTParams
}

// GoString returns externalaccounts.SWIFTParams{[REDACTED]}.
func (p SWIFTParams) GoString() string {
	return redactedSWIFTParams
}

// Format writes externalaccounts.SWIFTParams{[REDACTED]} for every verb and flag.
func (p SWIFTParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedSWIFTParams)
}

// LogValue returns externalaccounts.SWIFTParams{[REDACTED]} so slog never prints
// its fields.
func (p SWIFTParams) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTParams)
}

// String returns externalaccounts.CLABEParams{[REDACTED]}.
func (p CLABEParams) String() string {
	return redactedCLABEParams
}

// GoString returns externalaccounts.CLABEParams{[REDACTED]}.
func (p CLABEParams) GoString() string {
	return redactedCLABEParams
}

// Format writes externalaccounts.CLABEParams{[REDACTED]} for every verb and flag.
func (p CLABEParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCLABEParams)
}

// LogValue returns externalaccounts.CLABEParams{[REDACTED]} so slog never prints
// its fields.
func (p CLABEParams) LogValue() slog.Value {
	return slog.StringValue(redactedCLABEParams)
}

// String returns externalaccounts.PixKeyParams{[REDACTED]}.
func (p PixKeyParams) String() string {
	return redactedPixKeyParams
}

// GoString returns externalaccounts.PixKeyParams{[REDACTED]}.
func (p PixKeyParams) GoString() string {
	return redactedPixKeyParams
}

// Format writes externalaccounts.PixKeyParams{[REDACTED]} for every verb and flag.
func (p PixKeyParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedPixKeyParams)
}

// LogValue returns externalaccounts.PixKeyParams{[REDACTED]} so slog never prints
// its fields.
func (p PixKeyParams) LogValue() slog.Value {
	return slog.StringValue(redactedPixKeyParams)
}

// String returns externalaccounts.PixBRCodeParams{[REDACTED]}.
func (p PixBRCodeParams) String() string {
	return redactedPixBRCodeParams
}

// GoString returns externalaccounts.PixBRCodeParams{[REDACTED]}.
func (p PixBRCodeParams) GoString() string {
	return redactedPixBRCodeParams
}

// Format writes externalaccounts.PixBRCodeParams{[REDACTED]} for every verb and flag.
func (p PixBRCodeParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedPixBRCodeParams)
}

// LogValue returns externalaccounts.PixBRCodeParams{[REDACTED]} so slog never prints
// its fields.
func (p PixBRCodeParams) LogValue() slog.Value {
	return slog.StringValue(redactedPixBRCodeParams)
}

// String returns externalaccounts.GBParams{[REDACTED]}.
func (p GBParams) String() string {
	return redactedGBParams
}

// GoString returns externalaccounts.GBParams{[REDACTED]}.
func (p GBParams) GoString() string {
	return redactedGBParams
}

// Format writes externalaccounts.GBParams{[REDACTED]} for every verb and flag.
func (p GBParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedGBParams)
}

// LogValue returns externalaccounts.GBParams{[REDACTED]} so slog never prints
// its fields.
func (p GBParams) LogValue() slog.Value {
	return slog.StringValue(redactedGBParams)
}

// String returns externalaccounts.BreBParams{[REDACTED]}.
func (p BreBParams) String() string {
	return redactedBreBParams
}

// GoString returns externalaccounts.BreBParams{[REDACTED]}.
func (p BreBParams) GoString() string {
	return redactedBreBParams
}

// Format writes externalaccounts.BreBParams{[REDACTED]} for every verb and flag.
func (p BreBParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedBreBParams)
}

// LogValue returns externalaccounts.BreBParams{[REDACTED]} so slog never prints
// its fields.
func (p BreBParams) LogValue() slog.Value {
	return slog.StringValue(redactedBreBParams)
}

// String returns externalaccounts.COBankTransferParams{[REDACTED]}.
func (p COBankTransferParams) String() string {
	return redactedCOBankTransferParams
}

// GoString returns externalaccounts.COBankTransferParams{[REDACTED]}.
func (p COBankTransferParams) GoString() string {
	return redactedCOBankTransferParams
}

// Format writes externalaccounts.COBankTransferParams{[REDACTED]} for every verb and flag.
func (p COBankTransferParams) Format(state fmt.State, _ rune) {
	writeRedacted(state, redactedCOBankTransferParams)
}

// LogValue returns externalaccounts.COBankTransferParams{[REDACTED]} so slog never prints
// its fields.
func (p COBankTransferParams) LogValue() slog.Value {
	return slog.StringValue(redactedCOBankTransferParams)
}
