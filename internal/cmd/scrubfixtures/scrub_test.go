package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// customerCapture is an inline Blinx-style capture whose body mixes
// allowlisted values with every kind of PII the scrubber must replace.
const customerCapture = `{
  "probe": "p01", "step": "create", "capturedAt": "2026-10-27T05:47:37.741Z",
  "source": "sandbox", "confirmed": true, "note": "probe note",
  "request": {"method": "POST", "path": "/v0/customers", "headers": {"Api-Key": "sk-test-secret"}},
  "response": {
    "status": 201,
    "headers": {"x-request-id": "req-header-value"},
    "droppedHeaderNames": ["set-cookie"],
    "body": {"id":"cus_7f3a9b2c1d","email":"jane.doe@real.com","first_name":"Jane","account_number":"123456789","amount":"10.50","currency":"usd","state":"payment_processed","created_at":"2026-10-01T10:00:00Z","wallet":"0x1111111111111111111111111111111111111111"}
  }
}`

func TestScrubKeepsAllowlistAndReplacesPII(t *testing.T) {
	output, err := scrubCapture([]byte(customerCapture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	text := string(output)
	for _, kept := range []string{`"amount": "10.50"`, `"currency": "usd"`, `"state": "payment_processed"`, `"created_at": "2026-10-01T10:00:00Z"`} {
		if !strings.Contains(text, kept) {
			t.Errorf("output lacks %s:\n%s", kept, text)
		}
	}
	for _, original := range []string{"cus_7f3a9b2c1d", "jane.doe@real.com", "Jane", "123456789", "0x1111111111111111111111111111111111111111"} {
		if strings.Contains(text, original) {
			t.Errorf("output still holds %q:\n%s", original, text)
		}
	}
	if !strings.Contains(text, `"id": "bridge_id_X`) {
		t.Errorf("id is not a bridge_id_X<n> placeholder:\n%s", text)
	}
	for _, metadata := range []string{"probe", "capturedAt", "request", "headers", "sk-test-secret", "req-header-value", "set-cookie", "201"} {
		if strings.Contains(text, metadata) {
			t.Errorf("output holds capture metadata %q:\n%s", metadata, text)
		}
	}
	if !strings.HasPrefix(text, "{\n  \"") || !strings.HasSuffix(text, "}\n") || strings.HasSuffix(text, "\n\n") {
		t.Errorf("output is not a two-space indented object ending with one newline:\n%q", text)
	}
}

func TestScrubIsDeterministic(t *testing.T) {
	first, err := scrubCapture([]byte(customerCapture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	for range 5 {
		again, err := scrubCapture([]byte(customerCapture))
		if err != nil {
			t.Fatalf("scrubCapture: %v", err)
		}
		if !bytes.Equal(first, again) {
			t.Fatalf("outputs differ:\n%s\n%s", first, again)
		}
	}
}

func TestScrubMessage(t *testing.T) {
	capture := `{"response":{"body":{"code":"not_found","message":"Customer cus_7f3a9b2c1d with email jane.doe@real.com and account 123456789 not found"}}}`
	output, err := scrubCapture([]byte(capture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	const want = "{\n  \"code\": \"not_found\",\n  \"message\": \"Customer X1 with email user@example.invalid and account XXXXXXXXX not found\"\n}\n"
	if string(output) != want {
		t.Errorf("output = %q, want %q", output, want)
	}
}

func TestScrubPlaceholders(t *testing.T) {
	capture := `{"response":{"body":{"customer_id":"c-1","destination":{"to_address":"addr","account_owner":"c-1"},"payment_rails":["ach","wire"],"items":[{"note":"addr"}],"fee":1.50,"live":true,"memo":null,"source":{"key":{"destination.amount":"reason"}}}}}`
	output, err := scrubCapture([]byte(capture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	// Sorted walk: customer_id, destination.account_owner, destination.to_address,
	// items[0].note, source.key.destination.amount.
	const want = `{
  "customer_id": "bridge_customer_id_X1",
  "destination": {
    "account_owner": "X1",
    "to_address": "X2"
  },
  "fee": 1.50,
  "items": [
    {
      "note": "X2"
    }
  ],
  "live": true,
  "memo": null,
  "payment_rails": [
    "ach",
    "wire"
  ],
  "source": {
    "key": {
      "destination.amount": "X3"
    }
  }
}
`
	if string(output) != want {
		t.Errorf("output =\n%s\nwant\n%s", output, want)
	}
}

func TestScrubRejectsBadCaptures(t *testing.T) {
	for _, capture := range []string{`not json`, `{"response":{"status":200}}`, `{"probe":"p01"}`} {
		if _, err := scrubCapture([]byte(capture)); err == nil {
			t.Errorf("scrubCapture(%q) returned no error", capture)
		}
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "capture.json")
	out := filepath.Join(dir, "fixture.json")
	if err := os.WriteFile(in, []byte(customerCapture), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if code := run([]string{"-in", in, "-out", out}, &stderr); code != 0 {
		t.Fatalf("run = %d, stderr %q", code, stderr.String())
	}
	written, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := scrubCapture([]byte(customerCapture))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(written, want) {
		t.Errorf("written fixture differs from scrubCapture output")
	}
}

func TestRunFailures(t *testing.T) {
	dir := t.TempDir()
	badCapture := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badCapture, []byte(`{"secret":"jane.doe@real.com"`), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
	}{
		{"no flags", nil},
		{"missing -out", []string{"-in", badCapture}},
		{"unknown flag", []string{"-x"}},
		{"extra argument", []string{"-in", badCapture, "-out", filepath.Join(dir, "out.json"), "extra"}},
		{"missing input", []string{"-in", filepath.Join(dir, "absent.json"), "-out", filepath.Join(dir, "out.json")}},
		{"invalid capture", []string{"-in", badCapture, "-out", filepath.Join(dir, "out.json")}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if code := run(test.args, &stderr); code == 0 {
				t.Errorf("run = 0, want non-zero")
			}
			if strings.Contains(stderr.String(), "jane.doe") {
				t.Errorf("stderr echoes an input value: %q", stderr.String())
			}
		})
	}
}
