package kyclinks_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	createFixture = "sandbox/kyclinks/create.json"
	routeCreate   = "POST /kyc_links"
)

// createRoutes serves the scrubbed sandbox capture with its observed 201.
func createRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: createFixture}}
}

// fullCreateParams returns params with all nine fields set, a non-ASCII full
// name and a redirect URI with a query and a non-ASCII character.
func fullCreateParams() *kyclinks.CreateParams {
	return &kyclinks.CreateParams{
		Email:                           "zoe@example.com",
		Type:                            kyclinks.TypeIndividual,
		FullName:                        "Zoë Łukasiewicz-Ōta",
		Endorsements:                    []shared.Endorsement{shared.EndorsementBase, shared.EndorsementSEPA},
		RedirectURI:                     "https://example.com/done?x=1&y=é",
		TransliteratedFirstName:         "Zoe",
		TransliteratedMiddleName:        "Maria",
		TransliteratedLastName:          "Lukasiewicz-Ota",
		TransliteratedBusinessLegalName: "Lukasiewicz Ota GmbH",
	}
}

func TestCreateLink(t *testing.T) {
	cases := []struct {
		name   string
		params *kyclinks.CreateParams
		body   string
	}{
		{
			name:   "all fields",
			params: fullCreateParams(),
			body: `{"email":"zoe@example.com","type":"individual","full_name":"Zoë Łukasiewicz-Ōta",` +
				`"endorsements":["base","sepa"],"redirect_uri":"https://example.com/done?x=1&y=é",` +
				`"transliterated_first_name":"Zoe","transliterated_middle_name":"Maria",` +
				`"transliterated_last_name":"Lukasiewicz-Ota","transliterated_business_legal_name":"Lukasiewicz Ota GmbH"}`,
		},
		{
			name:   "required only",
			params: &kyclinks.CreateParams{Email: "zoe@example.com", Type: kyclinks.TypeBusiness},
			body:   `{"email":"zoe@example.com","type":"business"}`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createRoutes())

			link, err := service.Create(t.Context(), testCase.params, "key-create")
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPost, "/kyc_links", "")
			assertIdempotencyKey(t, got, "key-create")
			assertJSONBody(t, got.Body, testCase.body)
			assertSentStrings(t, got.Body, testCase.params)
			assertFixtureLink(t, link)
		})
	}
}

// assertSentStrings fails unless the redirect URI and names decoded from body
// equal params' values byte for byte.
func assertSentStrings(t *testing.T, body []byte, params *kyclinks.CreateParams) {
	t.Helper()
	var sent kyclinks.CreateParams
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	pairs := map[string][2]string{
		"redirect_uri":                       {sent.RedirectURI, params.RedirectURI},
		"full_name":                          {sent.FullName, params.FullName},
		"transliterated_first_name":          {sent.TransliteratedFirstName, params.TransliteratedFirstName},
		"transliterated_middle_name":         {sent.TransliteratedMiddleName, params.TransliteratedMiddleName},
		"transliterated_last_name":           {sent.TransliteratedLastName, params.TransliteratedLastName},
		"transliterated_business_legal_name": {sent.TransliteratedBusinessLegalName, params.TransliteratedBusinessLegalName},
	}
	for field, pair := range pairs {
		if pair[0] != pair[1] {
			t.Errorf("sent %s = %q, want %q", field, pair[0], pair[1])
		}
	}
}

// assertFixtureLink fails unless link holds the values of the create fixture.
func assertFixtureLink(t *testing.T, link *kyclinks.KYCLink) {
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
	if link.KYCLinkURL != "X5" || link.TosLinkURL != "X6" {
		t.Errorf("KYCLinkURL, TosLinkURL = %q, %q, want %q, %q", link.KYCLinkURL, link.TosLinkURL, "X5", "X6")
	}
	if link.PersonaInquiryType != "business" {
		t.Errorf("PersonaInquiryType = %q, want %q", link.PersonaInquiryType, "business")
	}
	wantCreated := time.Date(2026, 10, 27, 5, 30, 59, 386_000_000, time.UTC)
	if !link.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", link.CreatedAt.Time, wantCreated)
	}
	if len(link.RejectionReasons) != 0 {
		t.Errorf("len(RejectionReasons) = %d, want 0", len(link.RejectionReasons))
	}
	if want := fixtureBytes(t, createFixture); !bytes.Equal(link.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", link.RawJSON(), want)
	}
}

func TestLinkEnumsIsKnown(t *testing.T) {
	for _, status := range []kyclinks.TosStatus{kyclinks.TosStatusPending, kyclinks.TosStatusApproved} {
		if !status.IsKnown() {
			t.Errorf("TosStatus(%q).IsKnown() = false, want true", status)
		}
	}
	for _, linkType := range []kyclinks.Type{kyclinks.TypeIndividual, kyclinks.TypeBusiness} {
		if !linkType.IsKnown() {
			t.Errorf("Type(%q).IsKnown() = false, want true", linkType)
		}
	}
	for _, unknown := range []string{"", "PENDING", "zzz"} {
		if kyclinks.TosStatus(unknown).IsKnown() {
			t.Errorf("TosStatus(%q).IsKnown() = true, want false", unknown)
		}
		if kyclinks.Type(unknown).IsKnown() {
			t.Errorf("Type(%q).IsKnown() = true, want false", unknown)
		}
	}
}

func TestCreateLinkLeavesParamsUnchanged(t *testing.T) {
	service, _ := newService(t, createRoutes())
	params := fullCreateParams()
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params before: %v", err)
	}

	if _, err := service.Create(t.Context(), params, "key-unchanged"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params after: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params after Create = %s, want unchanged %s", after, before)
	}
}

func TestValidateLink(t *testing.T) {
	cases := []struct {
		name   string
		params *kyclinks.CreateParams
		field  string
	}{
		{name: "nil params", params: nil, field: "params"},
		{name: "blank email", params: &kyclinks.CreateParams{Email: " ", Type: kyclinks.TypeIndividual}, field: "email"},
		{name: "blank type", params: &kyclinks.CreateParams{Email: "zoe@example.com"}, field: "type"},
		{
			name:   "blank endorsement",
			params: &kyclinks.CreateParams{Email: "zoe@example.com", Type: kyclinks.TypeIndividual, Endorsements: []shared.Endorsement{shared.EndorsementBase, " "}},
			field:  "endorsements[1]",
		},
		{
			name:   "redirect uri without scheme",
			params: &kyclinks.CreateParams{Email: "zoe@example.com", Type: kyclinks.TypeIndividual, RedirectURI: "not a url"},
			field:  "redirect_uri",
		},
		{
			name:   "unparsable redirect uri",
			params: &kyclinks.CreateParams{Email: "zoe@example.com", Type: kyclinks.TypeIndividual, RedirectURI: "https://[::1"},
			field:  "redirect_uri",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			link, err := service.Create(t.Context(), testCase.params, "key-refused")
			if link != nil {
				t.Errorf("link = %v, want nil", link)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
