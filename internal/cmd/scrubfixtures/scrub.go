package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// keptKeys are the keys whose string values are kept verbatim.
var keptKeys = []string{
	"amount", "available_balance", "balance", "currency", "payment_rail",
	"payment_rails", "chain", "state", "status", "type", "code", "error",
	"location", "event_type", "event_category", "kyc_status", "success",
	"count", "last_4", "endorsement", "endorsements",
}

// keptSuffixes are the key suffixes whose string values are kept verbatim.
var keptSuffixes = []string{"_amount", "_rate", "_balance", "_currency", "_at", "_percent"}

// keptIdentifierKeys are the keys of onboarding enum and requirement names
// (ToS status, capability states, requirement lists) and of account enums
// (account and owner types, checking or savings, deactivation reason, name
// match level, document type) that tests assert on. A
// string under one of them is kept only when it is a lowercase identifier
// (keptIdentifier), so free text and ids under the same keys are still
// replaced. Objects under them are walked as usual: their own keys decide.
var keptIdentifierKeys = []string{
	"tos_status", "persona_inquiry_type", "payin_crypto", "payout_crypto",
	"payin_fiat", "payout_fiat", "requirements_due", "future_requirements_due",
	"additional_requirements", "complete", "pending", "issues", "items",
	"all_of", "any_of", "verification_stage", "account_type",
	"account_owner_type", "checking_or_savings", "deactivation_reason",
	"match_level", "document_type",
}

// keptIdentifier matches the strings kept under keptIdentifierKeys and as an
// endorsement's name.
var keptIdentifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// keptCountry matches the only strings kept under a country key: ISO 3166-1
// alpha-3 codes such as "DEU". Names, alpha-2 codes and anything else under
// country are still replaced.
var keptCountry = regexp.MustCompile(`^[A-Z]{3}$`)

var (
	// messageEmail matches an email address inside a message.
	messageEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	// messageID matches a Bridge-style id inside a message: lowercase
	// letters, "_", then 6 or more alphanumerics.
	messageID = regexp.MustCompile(`\b[a-z]+_[A-Za-z0-9]{6,}\b`)
	// messageDigits matches a run of 6 or more digits inside a message.
	messageDigits = regexp.MustCompile(`[0-9]{6,}`)
	// messageWord matches one word of a message: a run of letters, digits
	// and underscores.
	messageWord = regexp.MustCompile(`[\p{L}\p{N}_]+`)
	// capitalizedWord matches a whole word that is one capital letter
	// followed by lowercase letters.
	capitalizedWord = regexp.MustCompile(`^\p{Lu}\p{Ll}+$`)
	// sentenceEnd matches the end of a sentence in the text between two
	// words.
	sentenceEnd = regexp.MustCompile(`[.!?]\s`)
)

// errNoBody reports a capture without a response.body.
var errNoBody = errors.New("input is not a JSON capture with a response.body")

// scrubCapture decodes a Blinx capture, scrubs its response.body and returns
// the body alone, indented by two spaces and ending with one newline.
func scrubCapture(capture []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(capture))
	decoder.UseNumber()
	var envelope struct {
		Response *struct {
			Body *any `json:"body"`
		} `json:"response"`
	}
	if err := decoder.Decode(&envelope); err != nil || envelope.Response == nil || envelope.Response.Body == nil {
		return nil, errNoBody
	}
	scrubbed := (&scrubber{numbers: map[string]int{}}).value("", "", *envelope.Response.Body)
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(scrubbed); err != nil {
		return nil, errors.New("encode the scrubbed body")
	}
	return output.Bytes(), nil
}

// scrubber replaces strings with placeholders. A repeated original value gets
// the same placeholder number, and numbers follow the walk order.
type scrubber struct {
	numbers map[string]int
}

// value scrubs a decoded JSON value found under key, inside an object found
// under enclosingKey. Objects are walked in sorted key order, array elements
// inherit key and enclosingKey, and booleans, numbers and null pass through.
func (s *scrubber) value(enclosingKey, key string, decoded any) any {
	switch typed := decoded.(type) {
	case map[string]any:
		scrubbed := make(map[string]any, len(typed))
		for _, childKey := range slices.Sorted(maps.Keys(typed)) {
			scrubbed[childKey] = s.value(key, childKey, typed[childKey])
		}
		return scrubbed
	case []any:
		scrubbed := make([]any, len(typed))
		for index, element := range typed {
			scrubbed[index] = s.value(enclosingKey, key, element)
		}
		return scrubbed
	case string:
		return s.text(enclosingKey, key, typed)
	default:
		return decoded
	}
}

// text scrubs a string found under key, inside an object found under
// enclosingKey.
func (s *scrubber) text(enclosingKey, key, original string) string {
	switch {
	case isKeptKey(key):
		return original
	case isIdentifierKey(enclosingKey, key) && keptIdentifier.MatchString(original):
		return original
	case key == "country" && keptCountry.MatchString(original):
		return original
	case key == "message":
		return s.message(original)
	case key == "id" || strings.HasSuffix(key, "_id"):
		return "bridge_" + key + "_" + s.placeholder(original)
	default:
		return s.placeholder(original)
	}
}

// message keeps a message's words and replaces inner emails, Bridge-style
// ids, runs of 6 or more digits and then capitalized words that do not start
// a sentence. The last rule closes 01-SECURITY residual R5 (personal names in
// messages). Residual: a name that starts a sentence survives.
func (s *scrubber) message(original string) string {
	scrubbed := messageEmail.ReplaceAllString(original, "user@example.invalid")
	scrubbed = messageID.ReplaceAllStringFunc(scrubbed, s.placeholder)
	scrubbed = messageDigits.ReplaceAllStringFunc(scrubbed, func(digits string) string {
		return strings.Repeat("X", len(digits))
	})
	return s.messageNames(scrubbed)
}

// messageNames replaces each capitalized word of message with a placeholder,
// unless it is the first word or the first word after a sentence end.
// All-caps words and words with digits are not capitalized words.
func (s *scrubber) messageNames(message string) string {
	var scrubbed strings.Builder
	previousEnd := 0
	for index, bounds := range messageWord.FindAllStringIndex(message, -1) {
		separator := message[previousEnd:bounds[0]]
		word := message[bounds[0]:bounds[1]]
		startsSentence := index == 0 || sentenceEnd.MatchString(separator)
		if capitalizedWord.MatchString(word) && !startsSentence {
			word = s.placeholder(word)
		}
		scrubbed.WriteString(separator)
		scrubbed.WriteString(word)
		previousEnd = bounds[1]
	}
	scrubbed.WriteString(message[previousEnd:])
	return scrubbed.String()
}

// placeholder returns "X<n>", where n is the number given to original the
// first time it was seen.
func (s *scrubber) placeholder(original string) string {
	number, seen := s.numbers[original]
	if !seen {
		number = len(s.numbers) + 1
		s.numbers[original] = number
	}
	return "X" + strconv.Itoa(number)
}

// isKeptKey reports whether string values under key are kept verbatim.
func isKeptKey(key string) bool {
	if slices.Contains(keptKeys, key) {
		return true
	}
	for _, suffix := range keptSuffixes {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

// isIdentifierKey reports whether a string under key, inside an object found
// under enclosingKey, is kept when it is a lowercase identifier: a value under
// keptIdentifierKeys, or an endorsement's name.
func isIdentifierKey(enclosingKey, key string) bool {
	return slices.Contains(keptIdentifierKeys, key) || (key == "name" && enclosingKey == "endorsements")
}
