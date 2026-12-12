package customers_test

import (
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	getKYCLinkFixture = "spec/customers/get_kyc_link.json"
	kycCustomerID     = "cus_k1"
	pathGetKYCLink    = "/customers/" + kycCustomerID + "/kyc_link"
	routeGetKYCLink   = "GET " + pathGetKYCLink
)

func TestGetKYCLink(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeGetKYCLink: {Status: 200, Fixture: getKYCLinkFixture},
	})

	link, err := service.GetKYCLink(t.Context(), kycCustomerID, customers.KYCLinkGetParams{
		Endorsement: shared.EndorsementSEPA,
		RedirectURI: "https://example.com/done?x=1",
		Dedicated:   new(false),
	})
	if err != nil {
		t.Fatalf("GetKYCLink: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pathGetKYCLink,
		"dedicated=false&endorsement=sepa&redirect_uri=https%3A%2F%2Fexample.com%2Fdone%3Fx%3D1")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if want := fixtureURL(t, getKYCLinkFixture); link.URL != want {
		t.Errorf("URL = %q, want %q", link.URL, want)
	}
}

func TestGetKYCLinkNoParams(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeGetKYCLink: {Status: 200, Fixture: getKYCLinkFixture},
	})

	if _, err := service.GetKYCLink(t.Context(), kycCustomerID, customers.KYCLinkGetParams{}); err != nil {
		t.Fatalf("GetKYCLink: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pathGetKYCLink, "")
	assertIdempotencyKey(t, got, "")
}

func TestGetKYCLinkRefusals(t *testing.T) {
	for _, id := range []string{"", "..", "a/b"} {
		t.Run("id "+id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			link, err := service.GetKYCLink(t.Context(), id, customers.KYCLinkGetParams{})
			if link != nil {
				t.Errorf("link = %v, want nil", link)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}
