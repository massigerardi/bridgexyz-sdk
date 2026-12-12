package transport

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// rawSentinel sits in an unmodelled key or an error body, so it must never
// reach an error message or a formatted probe.
const rawSentinel = "RAW-SENTINEL"

// rawProbe is a top-level response type that embeds shared.Raw.
type rawProbe struct {
	shared.Raw
	Midmarket shared.Amount `json:"midmarket_rate"`
	Note      string        `json:"note"`
}

// rawSend calls Get /exchange_rates through a Client whose transport answers
// with status and body, decoding into out.
func rawSend(t *testing.T, status int, body string, out any) error {
	t.Helper()
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	client, err := New("sk-test-fake", true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client.Get(t.Context(), "/exchange_rates", nil, out)
}

func TestSend_AttachesRaw(t *testing.T) {
	t.Run("probe", func(t *testing.T) {
		const body = `{"midmarket_rate":"1.5","note":"n","extra":"` + rawSentinel + `"}`
		var got rawProbe
		if err := rawSend(t, http.StatusOK, body, &got); err != nil {
			t.Fatalf("Get: %v", err)
		}
		if raw := got.RawJSON(); string(raw) != body {
			t.Errorf("RawJSON() = %s, want %s", raw, body)
		}
		if !got.Midmarket.Equal(decimal.RequireFromString("1.5")) {
			t.Errorf("Midmarket = %s, want 1.5", got.Midmarket)
		}
		if got.Note != "n" {
			t.Errorf("Note = %q, want n", got.Note)
		}
		printed := fmt.Sprintf("%+v", got)
		if !strings.Contains(printed, "n") || strings.Contains(printed, rawSentinel) {
			t.Errorf("%%+v = %s, want the note and not the sentinel", printed)
		}
	})
	t.Run("map is a no-op", func(t *testing.T) {
		var got map[string]any
		if err := rawSend(t, http.StatusOK, `{"note":"n"}`, &got); err != nil {
			t.Fatalf("Get: %v", err)
		}
		if len(got) != 1 || got["note"] != "n" {
			t.Errorf("map = %v, want note n", got)
		}
	})
	t.Run("api error", func(t *testing.T) {
		var got rawProbe
		err := rawSend(t, http.StatusNotFound, `{"code":"not_found","message":"`+rawSentinel+`"}`, &got)
		if _, ok := errors.AsType[*shared.APIError](err); !ok {
			t.Fatalf("error %v is not *shared.APIError", err)
		}
		if strings.Contains(err.Error(), rawSentinel) {
			t.Errorf("Error() = %q, leaks the body", err.Error())
		}
		if got.RawJSON() != nil {
			t.Error("RawJSON() is attached after a 404")
		}
	})
	t.Run("undecodable", func(t *testing.T) {
		var got rawProbe
		err := rawSend(t, http.StatusOK, `{"note":"`+rawSentinel+`","midmarket_rate":`, &got)
		if _, ok := errors.AsType[*shared.UnreadableResponseError](err); !ok {
			t.Fatalf("error %v is not *shared.UnreadableResponseError", err)
		}
		if strings.Contains(err.Error(), rawSentinel) {
			t.Errorf("Error() = %q, leaks the body", err.Error())
		}
		if got.RawJSON() != nil {
			t.Error("RawJSON() is attached after a failed decode")
		}
	})
	t.Run("empty body", func(t *testing.T) {
		var got rawProbe
		if err := rawSend(t, http.StatusOK, "", &got); err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.RawJSON() != nil {
			t.Error("RawJSON() is attached for an empty body")
		}
	})
}
