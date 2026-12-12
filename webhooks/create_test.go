package webhooks_test

import (
	"bytes"
	"crypto/rsa"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	createSpecFixture      = "spec/webhooks/create.json"
	createParseableKey     = "spec/webhooks/create_parseable_key.json"
	routeCreate            = "POST /webhooks"
	pathCreate             = "/webhooks"
	createURL              = "https://example.com/hooks"
	createBodyCategories   = `{"url":"https://example.com/hooks","event_epoch":"webhook_creation","event_categories":["transfer","customer"]}`
	createBodyNoCategories = `{"url":"https://example.com/hooks","event_epoch":"webhook_creation"}`
)

// createRoutes serves fixture with the documented 201.
func createRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: fixture}}
}

func TestCreateWithCategories(t *testing.T) {
	service, server := newService(t, createRoutes(createParseableKey))
	params := webhooks.CreateParams{
		URL:             createURL,
		EventEpoch:      webhooks.EventEpochWebhookCreation,
		EventCategories: []webhooks.EventCategory{webhooks.EventCategoryTransfer, webhooks.EventCategoryCustomer},
	}

	if _, err := service.Create(t.Context(), params, "key-1"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-1")
	assertBody(t, got.Body, createBodyCategories)
}

func TestCreateWithoutCategories(t *testing.T) {
	for name, categories := range map[string][]webhooks.EventCategory{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, createRoutes(createParseableKey))
			params := webhooks.CreateParams{URL: createURL, EventEpoch: webhooks.EventEpochWebhookCreation, EventCategories: categories}

			if _, err := service.Create(t.Context(), params, "key-2"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPost, pathCreate, "")
			assertIdempotencyKey(t, got, "key-2")
			assertBody(t, got.Body, createBodyNoCategories)
		})
	}
}

func TestCreateSpecExample(t *testing.T) {
	service, _ := newService(t, createRoutes(createSpecFixture))

	endpoint, err := service.Create(t.Context(), webhooks.CreateParams{URL: createURL, EventEpoch: webhooks.EventEpochWebhookCreation}, "key-spec")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if endpoint.ID != "wep_123" || endpoint.URL != "https://my_endpoint.xyz/hooks" {
		t.Errorf("ID, URL = %q, %q, want %q, %q", endpoint.ID, endpoint.URL, "wep_123", "https://my_endpoint.xyz/hooks")
	}
	if endpoint.Status != webhooks.StatusDisabled {
		t.Errorf("Status = %q, want %q", endpoint.Status, webhooks.StatusDisabled)
	}
	if !strings.HasPrefix(endpoint.PublicKey, `-----BEGIN PUBLIC KEY-----\n`) {
		t.Errorf("PublicKey does not start with the PEM header and a literal \\n escape")
	}
	assertSpecCategories(t, endpoint.EventCategories)
	if want := fixtureBytes(t, createSpecFixture); !bytes.Equal(endpoint.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", endpoint.RawJSON(), want)
	}
}

// assertSpecCategories fails unless categories are the spec example's eight,
// in order, with only liquidation_address and virtual_account unknown.
func assertSpecCategories(t *testing.T, categories []webhooks.EventCategory) {
	t.Helper()
	want := []webhooks.EventCategory{
		webhooks.EventCategoryCustomer, "liquidation_address", "virtual_account",
		webhooks.EventCategoryVirtualAccountActivity, webhooks.EventCategoryCardAccount,
		webhooks.EventCategoryCardTransaction, webhooks.EventCategoryCardWithdrawal,
		webhooks.EventCategoryPostedCardAccountTransaction,
	}
	if !slices.Equal(categories, want) {
		t.Fatalf("EventCategories = %q, want %q", categories, want)
	}
	for _, category := range categories {
		wantKnown := category != "liquidation_address" && category != "virtual_account"
		if category.IsKnown() != wantKnown {
			t.Errorf("EventCategory(%q).IsKnown() = %v, want %v", category, category.IsKnown(), wantKnown)
		}
	}
}

func TestCreateParseableKey(t *testing.T) {
	service, _ := newService(t, createRoutes(createParseableKey))

	endpoint, err := service.Create(t.Context(), webhooks.CreateParams{URL: createURL, EventEpoch: webhooks.EventEpochWebhookCreation}, "key-pem")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	key, err := webhook.ParsePublicKey(endpoint.PublicKey)
	if err != nil {
		t.Fatalf("webhook.ParsePublicKey(endpoint.PublicKey): %v", err)
	}
	if _, err := webhook.NewVerifier([]*rsa.PublicKey{key}); err != nil {
		t.Errorf("webhook.NewVerifier: %v", err)
	}
	if want := fixtureBytes(t, createParseableKey); !bytes.Equal(endpoint.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", endpoint.RawJSON(), want)
	}
}

func TestCreateRefusesBeforeIO(t *testing.T) {
	cases := []struct {
		name   string
		params webhooks.CreateParams
		field  string
	}{
		{name: "blank url", params: webhooks.CreateParams{URL: " ", EventEpoch: webhooks.EventEpochWebhookCreation}, field: "url"},
		{name: "http url", params: webhooks.CreateParams{URL: "http://example.com/hooks", EventEpoch: webhooks.EventEpochWebhookCreation}, field: "url"},
		{name: "url without host", params: webhooks.CreateParams{URL: "https:///hooks", EventEpoch: webhooks.EventEpochWebhookCreation}, field: "url"},
		{name: "relative url", params: webhooks.CreateParams{URL: "/hooks", EventEpoch: webhooks.EventEpochWebhookCreation}, field: "url"},
		{name: "unparseable url", params: webhooks.CreateParams{URL: "https://exa mple.com/%zz", EventEpoch: webhooks.EventEpochWebhookCreation}, field: "url"},
		{name: "blank epoch", params: webhooks.CreateParams{URL: createURL, EventEpoch: " "}, field: "event_epoch"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			endpoint, err := service.Create(t.Context(), testCase.params, "key-refused")
			if endpoint != nil {
				t.Errorf("endpoint = %v, want nil", endpoint)
			}
			assertValidation(t, err, testCase.field)
			if strings.TrimSpace(testCase.params.URL) != "" && strings.Contains(err.Error(), testCase.params.URL) {
				t.Errorf("error %q contains the URL", err)
			}
			assertNoRequests(t, server)
		})
	}
}

func TestCreateRefusesBlankKey(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{})

	endpoint, err := service.Create(t.Context(), webhooks.CreateParams{URL: createURL, EventEpoch: webhooks.EventEpochWebhookCreation}, "")
	if endpoint != nil {
		t.Errorf("endpoint = %v, want nil", endpoint)
	}
	if err == nil {
		t.Fatal("Create with a blank key: err = nil, want a refusal")
	}
	assertNoRequests(t, server)
}

func TestCreatePassesUnknownValues(t *testing.T) {
	service, server := newService(t, createRoutes(createParseableKey))
	params := webhooks.CreateParams{URL: createURL, EventEpoch: "sdk_unnamed_epoch", EventCategories: []webhooks.EventCategory{"sdk_unnamed_category"}}

	if _, err := service.Create(t.Context(), params, "key-unknown"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	assertBody(t, onlyRequest(t, server).Body, `{"url":"https://example.com/hooks","event_epoch":"sdk_unnamed_epoch","event_categories":["sdk_unnamed_category"]}`)
}

func TestCreateAPIError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	endpoint, err := service.Create(t.Context(), webhooks.CreateParams{URL: createURL, EventEpoch: webhooks.EventEpochWebhookCreation}, "key-once")
	if endpoint != nil {
		t.Errorf("endpoint = %v, want nil", endpoint)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertIdempotencyKey(t, got, "key-once")
}
