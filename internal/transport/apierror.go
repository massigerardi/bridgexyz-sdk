package transport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// maxRetryAfter caps APIError.RetryAfter.
const maxRetryAfter = 24 * time.Hour

// errorEnvelope is the union of Bridge's error body shapes (CD-11).
type errorEnvelope struct {
	Code      string         `json:"code"`
	ErrorName string         `json:"error"`
	Message   string         `json:"message"`
	Location  string         `json:"location"`
	Name      string         `json:"name"`
	Source    errorSource    `json:"source"`
	Errors    []errorElement `json:"errors"`
}

// errorSource is the source object of an error body. Key is a JSON object of
// field reasons or a comma-separated string of field names.
type errorSource struct {
	Location string          `json:"location"`
	Key      json.RawMessage `json:"key"`
}

// errorElement is one entry of an error body's errors list.
type errorElement struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// newAPIError builds the APIError for a response with status 300 or above.
// StatusCode always comes from the HTTP status, never from the body (CD-12),
// and every envelope shape of CD-11 is decoded. A body that does not decode
// leaves only the HTTP-derived fields set.
func newAPIError(method, path string, status int, header http.Header, body []byte, now time.Time) *shared.APIError {
	apiErr := shared.APIError{
		StatusCode: status,
		Method:     method,
		Path:       path,
		RequestID:  header.Get("X-Request-Id"),
		RetryAfter: parseRetryAfter(header.Get("Retry-After"), now),
		RawBody:    bytes.Clone(body),
	}
	var envelope errorEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return &apiErr
	}
	apiErr.Code = firstNonEmpty(envelope.Code, envelope.ErrorName)
	apiErr.Message = envelope.Message
	if len(envelope.Errors) > 0 {
		apiErr.Code = firstNonEmpty(apiErr.Code, envelope.Errors[0].Code)
		apiErr.Message = firstNonEmpty(apiErr.Message, envelope.Errors[0].Message)
	}
	apiErr.Location = firstNonEmpty(envelope.Source.Location, envelope.Location)
	apiErr.Fields, apiErr.FieldReasons = decodeFields(envelope.Source.Key, envelope.Name)
	return &apiErr
}

// decodeFields returns the sorted field names and their reasons from
// source.key, falling back to the comma-separated top-level name when key is
// neither an object nor a string.
func decodeFields(key json.RawMessage, name string) ([]string, map[string]string) {
	var reasons map[string]json.RawMessage
	if err := json.Unmarshal(key, &reasons); err == nil && reasons != nil {
		return fieldReasons(reasons)
	}
	var names string
	if err := json.Unmarshal(key, &names); err == nil && bytes.HasPrefix(key, []byte(`"`)) {
		return splitNames(names), nil
	}
	return splitNames(name), nil
}

// fieldReasons returns the sorted keys of reasons and each key's reason as
// text: the string itself, or the raw JSON when the reason is not a string.
func fieldReasons(reasons map[string]json.RawMessage) ([]string, map[string]string) {
	if len(reasons) == 0 {
		return nil, nil
	}
	fields := make([]string, 0, len(reasons))
	texts := make(map[string]string, len(reasons))
	for field, reason := range reasons {
		fields = append(fields, field)
		var text string
		if err := json.Unmarshal(reason, &text); err != nil {
			text = string(reason)
		}
		texts[field] = text
	}
	slices.Sort(fields)
	return fields, texts
}

// splitNames splits a comma-separated list of names, trims each name, drops
// empty ones and sorts the rest. It returns nil when no name remains.
func splitNames(list string) []string {
	var names []string
	for name := range strings.SplitSeq(list, ",") {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			names = append(names, trimmed)
		}
	}
	slices.Sort(names)
	return names
}

// firstNonEmpty returns the first non-empty value, or "".
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// parseRetryAfter converts a Retry-After header, in delta-seconds or as an
// HTTP-date relative to now, to a duration clamped to 0..maxRetryAfter. An
// empty, unparseable, negative or past value gives 0.
func parseRetryAfter(value string, now time.Time) time.Duration {
	if value == "" {
		return 0
	}
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		clamped := min(max(seconds, 0), int64(maxRetryAfter/time.Second))
		return time.Duration(clamped) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	return min(max(date.Sub(now), 0), maxRetryAfter)
}
