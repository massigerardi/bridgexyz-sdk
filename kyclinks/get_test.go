package kyclinks_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const getFixture = "sandbox/kyclinks/get.json"

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		"GET /kyc_links/bridge_id_X4": {Status: 200, Fixture: getFixture},
	})

	link, err := service.Get(t.Context(), "bridge_id_X4")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/kyc_links/bridge_id_X4", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertGetFixtureLink(t, link)
}

// assertGetFixtureLink fails unless link holds the values of the get fixture.
func assertGetFixtureLink(t *testing.T, link *kyclinks.KYCLink) {
	t.Helper()
	if link.ID != "bridge_id_X4" || link.CustomerID != "bridge_customer_id_X1" {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", link.ID, link.CustomerID, "bridge_id_X4", "bridge_customer_id_X1")
	}
	if link.Type != kyclinks.TypeBusiness {
		t.Errorf("Type = %q, want %q", link.Type, kyclinks.TypeBusiness)
	}
	if link.KYCStatus != shared.KYCStatusNotStarted || !link.KYCStatus.IsKnown() {
		t.Errorf("KYCStatus = %q (IsKnown %v), want %q and known", link.KYCStatus, link.KYCStatus.IsKnown(), shared.KYCStatusNotStarted)
	}
	if link.TosStatus != kyclinks.TosStatusPending || !link.TosStatus.IsKnown() {
		t.Errorf("TosStatus = %q (IsKnown %v), want %q and known", link.TosStatus, link.TosStatus.IsKnown(), kyclinks.TosStatusPending)
	}
	if link.PersonaInquiryType != "business" {
		t.Errorf("PersonaInquiryType = %q, want %q", link.PersonaInquiryType, "business")
	}
	wantCreated := time.Date(2026, 10, 27, 5, 30, 59, 386_000_000, time.UTC)
	if !link.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", link.CreatedAt.Time, wantCreated)
	}
	if want := fixtureBytes(t, getFixture); !bytes.Equal(link.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", link.RawJSON(), want)
	}
}

func TestGetRefusals(t *testing.T) {
	for _, kycLinkID := range []string{"", ".", "..", "a/b", "a%2Fb"} {
		t.Run(kycLinkID, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			link, err := service.Get(t.Context(), kycLinkID)
			if link != nil {
				t.Errorf("link = %v, want nil", link)
			}
			assertValidation(t, err, "kyc_link_id")
			assertNoRequests(t, server)
		})
	}
}
