package transport

import (
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestNewAPIError(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		body         string
		code         string
		message      string
		location     string
		fields       []string
		fieldReasons map[string]string
	}{
		{
			name:         "shape 1 source key object",
			status:       400,
			body:         `{"code":"invalid_parameters","message":"Please resubmit the following parameters that are either missing or invalid","source":{"location":"body","key":{"destination.amount":"is only allowed 2 digits max of precision"}}}`,
			code:         "invalid_parameters",
			message:      "Please resubmit the following parameters that are either missing or invalid",
			location:     "body",
			fields:       []string{"destination.amount"},
			fieldReasons: map[string]string{"destination.amount": "is only allowed 2 digits max of precision"},
		},
		{
			name:     "shape 2 source key string",
			status:   400,
			body:     `{"code":"invalid_parameters","message":"bad","source":{"location":"body","key":"amount, currency,,on_behalf_of"}}`,
			code:     "invalid_parameters",
			message:  "bad",
			location: "body",
			fields:   []string{"amount", "currency", "on_behalf_of"},
		},
		{
			name:    "shape 3 code and message",
			status:  404,
			body:    `{"code":"not_found","message":"External account not found with id bridge_ea_X7"}`,
			code:    "not_found",
			message: "External account not found with id bridge_ea_X7",
		},
		{
			name:    "shape 4 error and message",
			status:  422,
			body:    `{"error":"Bad Idempotency Key","message":"Your idempotency key has already been used on another request"}`,
			code:    "Bad Idempotency Key",
			message: "Your idempotency key has already been used on another request",
		},
		{
			name:    "shape 5 message only",
			status:  422,
			body:    `{"message":"Cannot set Idempotency-Key on this request"}`,
			message: "Cannot set Idempotency-Key on this request",
		},
		{
			name:     "shape 6 top-level location and name",
			status:   401,
			body:     `{"code":"invalid","location":"header","name":"Api-Key","message":"Invalid Api-Key header"}`,
			code:     "invalid",
			message:  "Invalid Api-Key header",
			location: "header",
			fields:   []string{"Api-Key"},
		},
		{
			name:    "shape 7 comma-separated name",
			status:  400,
			body:    `{"code":"bad_customer_request","message":"fields missing from customer body.","name":"ssn,first_name"}`,
			code:    "bad_customer_request",
			message: "fields missing from customer body.",
			fields:  []string{"first_name", "ssn"},
		},
		{
			name:    "shape 8 errors list",
			status:  500,
			body:    `{"errors":[{"code":"unexpected","message":"An expected error occurred, you may try again later"}]}`,
			code:    "unexpected",
			message: "An expected error occurred, you may try again later",
		},
		{name: "shape 9 empty object", status: 500, body: `{}`},
		{name: "shape 9 empty body", status: 500, body: ``},
		{name: "shape 9 html", status: 502, body: `<html>502</html>`},
		{name: "shape 9 json array", status: 500, body: `[1,2]`},
		{name: "shape 9 wrong field type", status: 500, body: `{"code":7,"message":"m"}`},
		{
			name:    "status spoof",
			status:  400,
			body:    `{"status":200,"code":"invalid_parameters","message":"m"}`,
			code:    "invalid_parameters",
			message: "m",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			apiErr := newAPIError(http.MethodPost, "/transfers", test.status, http.Header{}, []byte(test.body), time.Now())
			if apiErr.StatusCode != test.status || apiErr.Method != http.MethodPost || apiErr.Path != "/transfers" {
				t.Errorf("HTTP fields = %d %s %s, want %d POST /transfers", apiErr.StatusCode, apiErr.Method, apiErr.Path, test.status)
			}
			if apiErr.Code != test.code {
				t.Errorf("Code = %q, want %q", apiErr.Code, test.code)
			}
			if apiErr.Message != test.message {
				t.Errorf("Message = %q, want %q", apiErr.Message, test.message)
			}
			if apiErr.Location != test.location {
				t.Errorf("Location = %q, want %q", apiErr.Location, test.location)
			}
			if !reflect.DeepEqual(apiErr.Fields, test.fields) {
				t.Errorf("Fields = %#v, want %#v", apiErr.Fields, test.fields)
			}
			if !reflect.DeepEqual(apiErr.FieldReasons, test.fieldReasons) {
				t.Errorf("FieldReasons = %#v, want %#v", apiErr.FieldReasons, test.fieldReasons)
			}
			if string(apiErr.RawBody) != test.body {
				t.Errorf("RawBody = %q, want %q", apiErr.RawBody, test.body)
			}
		})
	}

	t.Run("raw body is a copy", func(t *testing.T) {
		body := []byte(`{"code":"not_found"}`)
		apiErr := newAPIError("GET", "/x", 404, http.Header{}, body, time.Now())
		body[2] = 'X'
		if string(apiErr.RawBody) != `{"code":"not_found"}` {
			t.Errorf("RawBody = %q after mutating the input", apiErr.RawBody)
		}
	})

	t.Run("request id from header", func(t *testing.T) {
		header := http.Header{"X-Request-Id": {"req_404"}, "Retry-After": {"2"}}
		apiErr := newAPIError("GET", "/x", 404, header, []byte(`{}`), time.Now())
		if apiErr.RequestID != "req_404" {
			t.Errorf("RequestID = %q, want req_404", apiErr.RequestID)
		}
		if apiErr.RetryAfter != 2*time.Second {
			t.Errorf("RetryAfter = %s, want 2s", apiErr.RetryAfter)
		}
	})
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		value string
		want  time.Duration
	}{
		{"delta seconds", "2", 2 * time.Second},
		{"future date", now.Add(30 * time.Second).Format(http.TimeFormat), 30 * time.Second},
		{"past date", now.Add(-30 * time.Second).Format(http.TimeFormat), 0},
		{"negative", "-5", 0},
		{"unparseable", "abc", 0},
		{"empty", "", 0},
		{"huge delta", "999999999999", 24 * time.Hour},
		{"far future date", now.Add(48 * time.Hour).Format(http.TimeFormat), 24 * time.Hour},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parseRetryAfter(test.value, now); got != test.want {
				t.Errorf("parseRetryAfter(%q) = %s, want %s", test.value, got, test.want)
			}
		})
	}
}
