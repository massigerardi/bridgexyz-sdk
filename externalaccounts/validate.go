package externalaccounts

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Validation messages of the create params. None echoes the value.
const (
	messageRequired    = "is required"
	messageCountryCode = "must be an ISO 3166-1 alpha-3 code"
	messageBIC         = "must be a BIC of 8 or 11 letters and digits"
	messageDigits      = "must contain only the digits 0 to 9"
)

// bicPattern is the spec's pattern for a BIC (SWIFT code).
var bicPattern = regexp.MustCompile(`^[A-Za-z]{4}[A-Za-z]{2}[A-Za-z0-9]{2}([A-Za-z0-9]{3})?$`)

// requireString refuses a value that is blank after trimming space.
func requireString(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return &shared.ValidationError{Field: field, Message: messageRequired}
	}
	return nil
}

// requireLength refuses a value that is not exactly length characters long.
func requireLength(field, value string, length int) error {
	if utf8.RuneCountInString(value) != length {
		return &shared.ValidationError{Field: field, Message: "must be exactly " + strconv.Itoa(length) + " characters"}
	}
	return nil
}

// requireCountryCode refuses a value that is not an ISO 3166-1 alpha-3 code.
func requireCountryCode(field, value string) error {
	if !shared.IsCountryCode(value) {
		return &shared.ValidationError{Field: field, Message: messageCountryCode}
	}
	return nil
}

// requireBIC refuses a value that does not match the spec's BIC pattern.
func requireBIC(field, value string) error {
	if !bicPattern.MatchString(value) {
		return &shared.ValidationError{Field: field, Message: messageBIC}
	}
	return nil
}

// optionalDigits refuses a set value that holds anything but ASCII digits.
// An empty value passes.
func optionalDigits(field, value string) error {
	for _, character := range value {
		if character < '0' || character > '9' {
			return &shared.ValidationError{Field: field, Message: messageDigits}
		}
	}
	return nil
}

// firstError returns the first non-nil error of results, in order, and nil
// when every check passed.
func firstError(results ...error) error {
	for _, err := range results {
		if err != nil {
			return err
		}
	}
	return nil
}
