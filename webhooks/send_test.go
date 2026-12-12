package webhooks_test

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	sendFixture = "spec/webhooks/send.json"
	sendPath    = "/webhooks/wep_123/send"
	routeSend   = "POST " + sendPath
	sendEventID = "wh_tmneA3b1rTv1q4gkvmPU53n"
	sendBody    = `{"event_id":"wh_tmneA3b1rTv1q4gkvmPU53n"}`
)

// sendRoutes serves fixture with status on the send route of wep_123.
func sendRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeSend: {Status: status, Fixture: fixture}}
}

func TestSend(t *testing.T) {
	service, server := newService(t, sendRoutes(http.StatusOK, sendFixture))

	result, err := service.Send(t.Context(), "wep_123", webhooks.SendParams{EventID: sendEventID}, "key-send")
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, sendPath, "")
	assertIdempotencyKey(t, got, "key-send")
	assertBody(t, got.Body, sendBody)

	const wantMessage = "Successfully sent the webhook event. This does not guarantee immediate delivery to the endpoint."
	if result.Message != wantMessage {
		t.Errorf("Message = %q, want %q", result.Message, wantMessage)
	}
	if !bytes.Equal(result.RawJSON(), fixtureBytes(t, sendFixture)) {
		t.Errorf("RawJSON() = %s, want the fixture bytes", result.RawJSON())
	}
}

func TestSendRefusesBadWebhookID(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "wep/123"} {
		t.Run(id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			result, err := service.Send(t.Context(), id, webhooks.SendParams{EventID: sendEventID}, "key-send")
			if result != nil {
				t.Errorf("result = %v, want nil", result)
			}
			assertValidation(t, err, "webhook_id")
			assertNoRequests(t, server)
		})
	}
}

func TestSendRefusesBlankEventID(t *testing.T) {
	for _, eventID := range []string{"", " ", "\t\n"} {
		t.Run(eventID, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			result, err := service.Send(t.Context(), "wep_123", webhooks.SendParams{EventID: eventID}, "key-send")
			if result != nil {
				t.Errorf("result = %v, want nil", result)
			}
			assertValidation(t, err, "event_id")
			assertNoRequests(t, server)
		})
	}
}

func TestSendRefusesBlankKey(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{})

	result, err := service.Send(t.Context(), "wep_123", webhooks.SendParams{EventID: sendEventID}, "")
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	if !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
		t.Errorf("err = %v, want shared.ErrIdempotencyKeyRequired", err)
	}
	assertNoRequests(t, server)
}

func TestSendAPIError(t *testing.T) {
	service, server := newService(t, sendRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	result, err := service.Send(t.Context(), "wep_123", webhooks.SendParams{EventID: sendEventID}, "key-once")
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", apiError.StatusCode)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, sendPath, "")
	assertIdempotencyKey(t, got, "key-once")
}
