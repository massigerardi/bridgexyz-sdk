package customers_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	createTosLinkFixture        = "sandbox/customers/create_tos_link.json"
	getTosAcceptanceLinkFixture = "sandbox/customers/get_tos_acceptance_link.json"
	tosCustomerID               = "cus_tos1"
	routeCreateTosLink          = "POST /customers/tos_links"
	routeGetTosAcceptanceLink   = "GET /customers/" + tosCustomerID + "/tos_acceptance_link"
)

// linkSentinels are the URL and raw-byte values no formatted Link output may
// contain.
var linkSentinels = []string{"URL-SENTINEL", "RAW-SENTINEL"}

// fixtureURL returns the url field of the testdata fixture name, decoded
// into a local struct rather than an SDK type.
func fixtureURL(t *testing.T, name string) string {
	t.Helper()
	var fixture struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(fixtureBytes(t, name), &fixture); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	return fixture.URL
}

func TestCreateTosLink(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreateTosLink: {Status: 201, Fixture: createTosLinkFixture, ExpectEmptyBody: true},
	})

	link, err := service.CreateTosLink(t.Context(), "key-tos-link")
	if err != nil {
		t.Fatalf("CreateTosLink: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers/tos_links", "")
	assertIdempotencyKey(t, got, "key-tos-link")
	assertJSONBody(t, got.Body, "")

	if want := fixtureURL(t, createTosLinkFixture); link.URL != want {
		t.Errorf("URL = %q, want %q", link.URL, want)
	}
	if want := fixtureBytes(t, createTosLinkFixture); string(link.RawJSON()) != string(want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", link.RawJSON(), want)
	}
}

func TestCreateTosLinkKeysPerCall(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreateTosLink: {Status: 201, Fixture: createTosLinkFixture, ExpectEmptyBody: true},
	})

	keys := []shared.IdempotencyKey{"k1", "k2"}
	for _, key := range keys {
		if _, err := service.CreateTosLink(t.Context(), key); err != nil {
			t.Fatalf("CreateTosLink(%s): %v", key, err)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != len(keys) {
		t.Fatalf("recorded %d requests, want %d", len(recorded), len(keys))
	}
	for i, key := range keys {
		assertIdempotencyKey(t, recorded[i], key)
	}
}

func TestGetTosAcceptanceLink(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeGetTosAcceptanceLink: {Status: 200, Fixture: getTosAcceptanceLinkFixture},
	})

	link, err := service.GetTosAcceptanceLink(t.Context(), tosCustomerID)
	if err != nil {
		t.Fatalf("GetTosAcceptanceLink: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/"+tosCustomerID+"/tos_acceptance_link", "")
	assertIdempotencyKey(t, got, "")

	if want := fixtureURL(t, getTosAcceptanceLinkFixture); link.URL != want {
		t.Errorf("URL = %q, want %q", link.URL, want)
	}
}

func TestGetTosAcceptanceLinkRefusals(t *testing.T) {
	for _, id := range []string{"", "..", "a/b"} {
		t.Run("id "+id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			link, err := service.GetTosAcceptanceLink(t.Context(), id)
			if link != nil {
				t.Errorf("link = %v, want nil", link)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}

func TestRedactLink(t *testing.T) {
	link := customers.Link{URL: "URL-SENTINEL"}
	if !shared.AttachRawJSON(&link, []byte(`{"url":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&link) = false, want true")
	}
	assertNoLeaks(t, map[string]any{
		"value":   link,
		"pointer": &link,
		"zero":    customers.Link{},
	}, linkSentinels)

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which includes the URL but never the raw bytes, as for
	// Customer.
	nested := struct{ L customers.Link }{L: link}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}
	assertNestedLeaksOnlySlogJSON(t, nested, linkSentinels)

	want := "customers.Link{URL: [REDACTED]}"
	if got := fmt.Sprint(link); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", link); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
	if got := link.LogValue(); got.Kind() != slog.KindString || got.String() != "[REDACTED]" {
		t.Errorf("LogValue() = %v, want the string [REDACTED]", got)
	}
}
