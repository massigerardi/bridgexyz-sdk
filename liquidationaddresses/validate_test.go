package liquidationaddresses_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
)

// paramsWith returns externalAccountParams changed by change.
func paramsWith(change func(*liquidationaddresses.CreateParams)) liquidationaddresses.CreateParams {
	params := externalAccountParams()
	change(&params)
	return params
}

func TestCreateValidate(t *testing.T) {
	instructions := &liquidationaddresses.ReturnInstructions{Address: "0xdeadbeef"}
	cases := []struct {
		name       string
		customerID string
		params     liquidationaddresses.CreateParams
		field      string
	}{
		{name: "blank chain", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.Chain = " " }), field: "chain"},
		{name: "blank currency", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.Currency = "" }), field: "currency"},
		{name: "no destination", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.ExternalAccountID = " " }), field: "destination"},
		{name: "external account and wallet", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.BridgeWalletID = "wal_1" }), field: "destination"},
		{name: "external account and prefunded", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.PrefundedAccountID = "pa_1" }), field: "destination"},
		{name: "external account and address", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.DestinationAddress = "0xdeadbeef" }), field: "destination"},
		{name: "negative fee", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.CustomDeveloperFeePercent = newAmount("-0.01") }), field: "custom_developer_fee_percent"},
		{name: "fee of 100", params: paramsWith(func(p *liquidationaddresses.CreateParams) { p.CustomDeveloperFeePercent = newAmount("100") }), field: "custom_developer_fee_percent"},
		{name: "return address and instructions", params: paramsWith(func(p *liquidationaddresses.CreateParams) {
			p.ReturnAddress = "0xdeadbeef"
			p.ReturnInstructions = instructions
		}), field: "return_instructions"},
		{name: "blank return instructions address", params: paramsWith(func(p *liquidationaddresses.CreateParams) {
			p.ReturnInstructions = &liquidationaddresses.ReturnInstructions{Address: " ", Memo: "m1"}
		}), field: "return_instructions.address"},
		{name: "blank customer id", customerID: "", params: externalAccountParams(), field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", params: externalAccountParams(), field: "customer_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			customerID := testCase.customerID
			if customerID == "" && testCase.field != "customer_id" {
				customerID = "cus_1"
			}

			address, err := service.Create(t.Context(), customerID, testCase.params, "key-refused")
			if address != nil {
				t.Errorf("address = %v, want nil", address)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	for _, fee := range []string{"0", "99.99"} {
		t.Run("fee of "+fee, func(t *testing.T) {
			service, server := newService(t, createRoutes(createFixture))
			params := paramsWith(func(p *liquidationaddresses.CreateParams) { p.CustomDeveloperFeePercent = newAmount(fee) })

			if _, err := service.Create(t.Context(), "cus_1", params, "key-bounds"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			assertBody(t, onlyRequest(t, server).Body, externalAccountBody[:len(externalAccountBody)-1]+`,"custom_developer_fee_percent":"`+fee+`"}`)
		})
	}
	t.Run("multi-chain and multi-currency", func(t *testing.T) {
		params := paramsWith(func(p *liquidationaddresses.CreateParams) {
			p.Chain = "evm"
			p.Currency = "all_supported"
		})
		if err := params.Validate(); err != nil {
			t.Errorf("Validate: %v, want nil for chain evm and currency all_supported", err)
		}
	})
}
