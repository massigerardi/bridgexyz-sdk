package transport_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// TestPathSegmentRefusalSendsNothing proves an id that request.PathSegment
// refuses never reaches the network: only the accepted id is sent.
func TestPathSegmentRefusalSendsNothing(t *testing.T) {
	server := fakeserver.New(t, map[string]fakeserver.Route{
		"GET /customers/cus_ok": {Status: http.StatusOK, Fixture: "sandbox/exchangerates/get_usd_mxn.json"},
	})
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ids := []struct {
		id      string
		refused bool
	}{
		{id: "a%2Fb", refused: true},
		{id: "cus_ok"},
	}
	for _, test := range ids {
		segment, err := request.PathSegment("customer_id", test.id)
		if test.refused {
			if _, ok := errors.AsType[*shared.ValidationError](err); !ok {
				t.Errorf("PathSegment(%q) error = %v, want *shared.ValidationError", test.id, err)
			}
		}
		if err != nil {
			continue
		}
		if err := client.Get(t.Context(), request.Path("/customers", segment), nil, &map[string]any{}); err != nil {
			t.Errorf("Get %q: %v", segment, err)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	if recorded[0].Method != http.MethodGet || recorded[0].Path != "/customers/cus_ok" {
		t.Errorf("recorded %s %s, want GET /customers/cus_ok", recorded[0].Method, recorded[0].Path)
	}
}
