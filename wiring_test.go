package bridge

import (
	"reflect"
	"slices"
	"testing"
)

// TestWiring checks that Client declares exactly the 12 FND-14 service fields
// in order and that each service sends through the client's one transport.
func TestWiring(t *testing.T) {
	client, err := New("sk-test-wiring", WithSandbox())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	services := []struct {
		name    string
		service any
		isNil   bool
	}{
		{"Customers", client.Customers, client.Customers == nil},
		{"AssociatedPersons", client.AssociatedPersons, client.AssociatedPersons == nil},
		{"KYCLinks", client.KYCLinks, client.KYCLinks == nil},
		{"ExternalAccounts", client.ExternalAccounts, client.ExternalAccounts == nil},
		{"Wallets", client.Wallets, client.Wallets == nil},
		{"VirtualAccounts", client.VirtualAccounts, client.VirtualAccounts == nil},
		{"Transfers", client.Transfers, client.Transfers == nil},
		{"LiquidationAddresses", client.LiquidationAddresses, client.LiquidationAddresses == nil},
		{"StaticMemos", client.StaticMemos, client.StaticMemos == nil},
		{"PrefundedAccounts", client.PrefundedAccounts, client.PrefundedAccounts == nil},
		{"ExchangeRates", client.ExchangeRates, client.ExchangeRates == nil},
		{"Webhooks", client.Webhooks, client.Webhooks == nil},
	}

	transportPointer := reflect.ValueOf(client.http).Pointer()
	for _, tc := range services {
		t.Run(tc.name, func(t *testing.T) {
			if tc.isNil {
				t.Fatalf("%s is nil", tc.name)
			}
			if unexportedField(tc.service, "client").Pointer() != transportPointer {
				t.Errorf("%s does not share the client's transport", tc.name)
			}
		})
	}

	wantFields := make([]string, 0, len(services))
	for _, tc := range services {
		wantFields = append(wantFields, tc.name)
	}
	var gotFields []string
	for field := range reflect.TypeFor[Client]().Fields() {
		if field.IsExported() {
			gotFields = append(gotFields, field.Name)
		}
	}
	if !slices.Equal(gotFields, wantFields) {
		t.Errorf("Client exported fields = %v, want %v", gotFields, wantFields)
	}
}

func unexportedField(service any, name string) reflect.Value {
	return reflect.ValueOf(service).Elem().FieldByName(name)
}
