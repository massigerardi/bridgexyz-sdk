package virtualaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// paramsWith returns walletParams changed by change.
func paramsWith(change func(*virtualaccounts.CreateParams)) virtualaccounts.CreateParams {
	params := walletParams()
	change(&params)
	return params
}

func TestCreateValidate(t *testing.T) {
	railFee := map[shared.PaymentRail]virtualaccounts.FeeParams{shared.PaymentRailWire: {FeeAmount: newAmount("5.00")}}
	cases := []struct {
		name       string
		customerID string
		params     virtualaccounts.CreateParams
		field      string
	}{
		{name: "blank source currency", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Source.Currency = " " }), field: "source.currency"},
		{name: "blank destination currency", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Destination.Currency = "" }), field: "destination.currency"},
		{name: "blank payment rail", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Destination.PaymentRail = "" }), field: "destination.payment_rail"},
		{name: "no target", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Destination.BridgeWalletID = "" }), field: "destination"},
		{name: "address and wallet", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Destination.Address = "0xdeadbeef" }), field: "destination"},
		{name: "wallet and prefunded", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.Destination.PrefundedAccountID = "pa_1" }), field: "destination"},
		{name: "negative fee", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.DeveloperFeePercent = newAmount("-0.01") }), field: "developer_fee_percent"},
		{name: "fee of 100", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.DeveloperFeePercent = newAmount("100") }), field: "developer_fee_percent"},
		{name: "fee and fee config", params: paramsWith(func(p *virtualaccounts.CreateParams) {
			p.DeveloperFeePercent = newAmount("0.1")
			p.FeeConfig = &virtualaccounts.FeeConfig{Rails: railFee}
		}), field: "fee_config"},
		{name: "empty fee config", params: paramsWith(func(p *virtualaccounts.CreateParams) { p.FeeConfig = &virtualaccounts.FeeConfig{} }), field: "fee_config"},
		{name: "empty default fee", params: paramsWith(func(p *virtualaccounts.CreateParams) {
			p.FeeConfig = &virtualaccounts.FeeConfig{Default: &virtualaccounts.FeeParams{}, Rails: railFee}
		}), field: "fee_config"},
		{name: "empty rail fee", params: paramsWith(func(p *virtualaccounts.CreateParams) {
			p.FeeConfig = &virtualaccounts.FeeConfig{Rails: map[shared.PaymentRail]virtualaccounts.FeeParams{shared.PaymentRailWire: {}}}
		}), field: "fee_config"},
		{name: "blank customer id", customerID: "", params: walletParams(), field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", params: walletParams(), field: "customer_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			customerID := testCase.customerID
			if customerID == "" && testCase.field != "customer_id" {
				customerID = "cus_1"
			}

			account, err := service.Create(t.Context(), customerID, testCase.params, "key-refused")
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	for _, fee := range []string{"0", "99.99"} {
		t.Run("fee of "+fee, func(t *testing.T) {
			service, server := newService(t, createRoutes(createUSDFixture))
			params := paramsWith(func(p *virtualaccounts.CreateParams) { p.DeveloperFeePercent = newAmount(fee) })

			if _, err := service.Create(t.Context(), "cus_1", params, "key-bounds"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			assertBody(t, onlyRequest(t, server).Body, walletBody[:len(walletBody)-1]+`,"developer_fee_percent":"`+fee+`"}`)
		})
	}
	t.Run("unknown enums", func(t *testing.T) {
		params := paramsWith(func(p *virtualaccounts.CreateParams) {
			p.Source.Currency = "xyz"
			p.Destination.PaymentRail = "new_chain"
		})
		if err := params.Validate(); err != nil {
			t.Errorf("Validate: %v, want nil for unknown enums", err)
		}
	})
}
