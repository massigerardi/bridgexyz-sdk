package prefundedaccounts_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	getFixture = "spec/prefundedaccounts/get.json"
	getPath    = "/prefunded_accounts/pa_1"
	routeGet   = "GET " + getPath
)

// fixtureAccountContent is the get fixture decoded without SDK types.
type fixtureAccountContent struct {
	fixtureAccount
	Name string `json:"name"`
}

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: http.StatusOK, Fixture: getFixture}})

	account, err := service.Get(t.Context(), "pa_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, getPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	fixture := fixtureBytes(t, getFixture)
	var want fixtureAccountContent
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if account.ID != want.ID {
		t.Errorf("ID = %q, want %q", account.ID, want.ID)
	}
	if wantBalance := decimal.RequireFromString("134.12"); !account.AvailableBalance.Equal(wantBalance) {
		t.Errorf("AvailableBalance = %s, want %s", account.AvailableBalance.String(), wantBalance)
	}
	if account.Currency != shared.CurrencyUSD {
		t.Errorf("Currency = %q, want %q", account.Currency, shared.CurrencyUSD)
	}
	if account.Name != want.Name {
		t.Errorf("Name = %q, want %q", account.Name, want.Name)
	}
	if !account.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", account.CreatedAt.Time, want.CreatedAt)
	}
	if !account.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", account.UpdatedAt.Time, want.UpdatedAt)
	}

	var gotRaw, wantRaw any
	if err := json.Unmarshal(account.RawJSON(), &gotRaw); err != nil {
		t.Fatalf("decode RawJSON(): %v", err)
	}
	if err := json.Unmarshal(fixture, &wantRaw); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if !reflect.DeepEqual(gotRaw, wantRaw) {
		t.Error("RawJSON() does not decode equal to the fixture")
	}
}

func TestGetAPIError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: http.StatusNotFound, Fixture: "errors/404_not_found.json"}})

	account, err := service.Get(t.Context(), "pa_1")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", apiError.StatusCode)
	}
	if !shared.IsNotFound(err) {
		t.Error("IsNotFound = false, want true")
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, getPath, "")
}

func TestGetRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "dot": ".", "dot dot": "..", "slash": "a/b", "encoded slash": "a%2Fb"}
	for name, badID := range badIDs {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			account, err := service.Get(t.Context(), badID)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, "prefunded_account_id")
			assertNoRequests(t, server)
		})
	}
}
