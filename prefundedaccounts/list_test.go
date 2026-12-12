package prefundedaccounts_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	listFixture      = "spec/prefundedaccounts/list.json"
	listEmptyFixture = "spec/prefundedaccounts/list_empty.json"
	listPath         = "/prefunded_accounts"
	routeList        = "GET " + listPath
)

// listRoutes serves fixture with status on the list route.
func listRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeList: {Status: status, Fixture: fixture}}
}

// fixtureAccount is one list fixture item decoded without SDK types.
type fixtureAccount struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// listFixtureContent is the list fixture decoded without SDK types.
type listFixtureContent struct {
	items    []fixtureAccount
	elements []json.RawMessage
}

// decodeListFixture decodes the list fixture's items and item bytes, in
// fixture order.
func decodeListFixture(t *testing.T) listFixtureContent {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	content := listFixtureContent{elements: envelope.Data}
	for _, element := range envelope.Data {
		var item fixtureAccount
		if err := json.Unmarshal(element, &item); err != nil {
			t.Fatalf("decode fixture item: %v", err)
		}
		content.items = append(content.items, item)
	}
	return content
}

// accountIDs returns the ids of accounts in order.
func accountIDs(accounts []prefundedaccounts.PrefundedAccount) []string {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	return ids
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(http.StatusOK, listFixture))

	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	want := decodeListFixture(t)
	wantIDs := make([]string, 0, len(want.items))
	for _, item := range want.items {
		wantIDs = append(wantIDs, item.ID)
	}
	if page.Count != 0 {
		t.Errorf("Count = %d, want 0", page.Count)
	}
	if ids := accountIDs(page.Data); !slices.Equal(ids, wantIDs) {
		t.Fatalf("Data ids = %v, want %v", ids, wantIDs)
	}

	account := page.Data[0]
	if wantBalance := decimal.RequireFromString("134.12"); !account.AvailableBalance.Equal(wantBalance) {
		t.Errorf("AvailableBalance = %s, want %s", account.AvailableBalance.String(), wantBalance)
	}
	if account.Currency != shared.CurrencyUSD {
		t.Errorf("Currency = %q, want %q", account.Currency, shared.CurrencyUSD)
	}
	if account.Name != "my_account" {
		t.Errorf("Name = %q, want my_account", account.Name)
	}
	if !account.CreatedAt.Equal(want.items[0].CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", account.CreatedAt.Time, want.items[0].CreatedAt)
	}
	if !account.UpdatedAt.Equal(want.items[0].UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", account.UpdatedAt.Time, want.items[0].UpdatedAt)
	}

	var gotFirst, wantFirst any
	if err := json.Unmarshal(account.RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(want.elements[0], &wantFirst); err != nil {
		t.Fatalf("decode fixture element 0: %v", err)
	}
	if !reflect.DeepEqual(gotFirst, wantFirst) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestListEmpty(t *testing.T) {
	service, _ := newService(t, listRoutes(http.StatusOK, listEmptyFixture))

	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page == nil {
		t.Fatal("page = nil, want a page")
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestListAPIError(t *testing.T) {
	service, server := newService(t, listRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	page, err := service.List(t.Context())
	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusUnauthorized || apiError.Code != "not_allowed" {
		t.Errorf("StatusCode, Code = %d, %q, want 401, not_allowed", apiError.StatusCode, apiError.Code)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, listPath, "")
}
