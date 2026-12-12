package staticmemos_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// paramsWith returns addressParams changed by change.
func paramsWith(change func(*staticmemos.CreateParams)) staticmemos.CreateParams {
	params := addressParams()
	change(&params)
	return params
}

func TestCreateValidate(t *testing.T) {
	cases := []struct {
		name       string
		customerID string
		params     staticmemos.CreateParams
		field      string
	}{
		{name: "blank source currency", params: paramsWith(func(p *staticmemos.CreateParams) { p.Source.Currency = " " }), field: "source.currency"},
		{name: "blank destination currency", params: paramsWith(func(p *staticmemos.CreateParams) { p.Destination.Currency = "" }), field: "destination.currency"},
		{name: "blank payment rail", params: paramsWith(func(p *staticmemos.CreateParams) { p.Destination.PaymentRail = "" }), field: "destination.payment_rail"},
		{name: "no address or wallet", params: paramsWith(func(p *staticmemos.CreateParams) { p.Destination.Address = " " }), field: "destination"},
		{name: "negative fee", params: paramsWith(func(p *staticmemos.CreateParams) { p.DeveloperFeePercent = newAmount("-1") }), field: "developer_fee_percent"},
		{name: "fee of 100", params: paramsWith(func(p *staticmemos.CreateParams) { p.DeveloperFeePercent = newAmount("100") }), field: "developer_fee_percent"},
		{name: "blank customer id", customerID: "", params: addressParams(), field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", params: addressParams(), field: "customer_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			customerID := testCase.customerID
			if customerID == "" && testCase.field != "customer_id" {
				customerID = "cus_1"
			}

			memo, err := service.Create(t.Context(), customerID, testCase.params, "key-refused")
			if memo != nil {
				t.Errorf("memo = %v, want nil", memo)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	accepted := []struct {
		name   string
		params staticmemos.CreateParams
	}{
		{name: "fee of 0", params: paramsWith(func(p *staticmemos.CreateParams) { p.DeveloperFeePercent = newAmount("0") })},
		{name: "fee of 99.99", params: paramsWith(func(p *staticmemos.CreateParams) { p.DeveloperFeePercent = newAmount("99.99") })},
		{name: "wallet only", params: paramsWith(func(p *staticmemos.CreateParams) {
			p.Destination.Address = ""
			p.Destination.BridgeWalletID = "wal_1"
		})},
		{name: "address and wallet", params: paramsWith(func(p *staticmemos.CreateParams) { p.Destination.BridgeWalletID = "wal_1" })},
		{name: "unknown enums", params: paramsWith(func(p *staticmemos.CreateParams) {
			p.Source.Currency = "xyz"
			p.Destination.PaymentRail = "new_chain"
		})},
	}
	for _, testCase := range accepted {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.params.Validate(); err != nil {
				t.Errorf("Validate: %v, want nil", err)
			}
		})
	}
}
