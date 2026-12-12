package externalaccounts_test

import (
	"bytes"
	"errors"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	routeCreate = "POST /customers/cus_1/external_accounts"
	pathCreate  = "/customers/cus_1/external_accounts"
	keyCreate   = shared.IdempotencyKey("key-1")
)

// runCreateCase creates the case's params against a fake server answering 201
// with its fixture, and checks the request and the decoded account.
func runCreateCase(t *testing.T, name string) {
	t.Helper()
	testCase := createCases[name]
	service, server := newService(t, map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: testCase.fixture}})

	account, err := service.Create(t.Context(), "cus_1", testCase.newParams(), keyCreate)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, keyCreate)
	assertJSONBody(t, got.Body, testCase.body)
	if account.ID != testCase.id {
		t.Errorf("ID = %q, want %q", account.ID, testCase.id)
	}
	if account.AccountType != testCase.accountType || !account.AccountType.IsKnown() {
		t.Errorf("AccountType = %q (IsKnown %v), want %q and known", account.AccountType, account.AccountType.IsKnown(), testCase.accountType)
	}
	if account.Currency != testCase.currency {
		t.Errorf("Currency = %q, want %q", account.Currency, testCase.currency)
	}
	if want := fixtureBytes(t, testCase.fixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestCreateUS(t *testing.T) { runCreateCase(t, "us") }

func TestCreateIBAN(t *testing.T) { runCreateCase(t, "iban") }

func TestCreateSWIFT(t *testing.T) { runCreateCase(t, "swift") }

func TestCreateCLABE(t *testing.T) { runCreateCase(t, "clabe") }

func TestCreatePixKey(t *testing.T) { runCreateCase(t, "pix key") }

func TestCreatePixBRCode(t *testing.T) { runCreateCase(t, "pix br code") }

func TestCreateGB(t *testing.T) { runCreateCase(t, "gb") }

func TestCreateBreB(t *testing.T) { runCreateCase(t, "bre b") }

func TestCreateCOBankTransfer(t *testing.T) { runCreateCase(t, "co bank transfer") }

func TestCreateDecodesSharedFields(t *testing.T) {
	service, _ := newService(t, map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: "spec/externalaccounts/create_us.json"}})

	account, err := service.Create(t.Context(), "cus_1", usParams(), keyCreate)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if account.CustomerID != "cust_123" || account.AccountOwnerName != "John Doe" || account.BankName != "Wells Fargo" {
		t.Errorf("CustomerID, AccountOwnerName, BankName = %q, %q, %q, want cust_123, John Doe, Wells Fargo", account.CustomerID, account.AccountOwnerName, account.BankName)
	}
	if !account.Active || account.Last4 != "1111" {
		t.Errorf("Active, Last4 = %v, %q, want true, 1111", account.Active, account.Last4)
	}
	if account.BeneficiaryAddressValid == nil || !*account.BeneficiaryAddressValid {
		t.Errorf("BeneficiaryAddressValid = %v, want true", account.BeneficiaryAddressValid)
	}
	if account.CreatedAt.IsZero() || account.UpdatedAt.IsZero() {
		t.Errorf("CreatedAt, UpdatedAt = %v, %v, want both set", account.CreatedAt.Time, account.UpdatedAt.Time)
	}
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"}})

	account, err := service.Create(t.Context(), "cus_1", ibanParams(), keyCreate)
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertIdempotencyKey(t, got, keyCreate)
}

func TestCreateLeavesParamsUnchanged(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(createCases)) {
		t.Run(name, func(t *testing.T) {
			testCase := createCases[name]
			service, _ := newService(t, map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: testCase.fixture}})
			params := testCase.newParams()

			if _, err := service.Create(t.Context(), "cus_1", params, keyCreate); err != nil {
				t.Fatalf("Create: %v", err)
			}
			if want := testCase.newParams(); !reflect.DeepEqual(params, want) {
				t.Errorf("params changed by Create")
			}
		})
	}
}

func TestParamsHaveNoDiscriminators(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeFor[externalaccounts.USParams](),
		reflect.TypeFor[externalaccounts.IBANParams](),
		reflect.TypeFor[externalaccounts.SWIFTParams](),
		reflect.TypeFor[externalaccounts.CLABEParams](),
		reflect.TypeFor[externalaccounts.PixKeyParams](),
		reflect.TypeFor[externalaccounts.PixBRCodeParams](),
		reflect.TypeFor[externalaccounts.GBParams](),
		reflect.TypeFor[externalaccounts.BreBParams](),
		reflect.TypeFor[externalaccounts.COBankTransferParams](),
	}
	for _, paramsType := range types {
		for _, field := range reflect.VisibleFields(paramsType) {
			if field.Name == "AccountType" || field.Name == "Currency" {
				t.Errorf("%s has field %s, want none: the SDK writes it", paramsType.Name(), field.Name)
			}
		}
	}
}
