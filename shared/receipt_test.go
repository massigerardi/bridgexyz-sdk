package shared_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// fullReceipt is a receipt with every spec property set.
const fullReceipt = `{
	"initial_amount": "100.00", "initial_amount_currency": "usd",
	"developer_fee": "1.00", "developer_fee_currency": "usd",
	"exchange_fee": "0.50", "exchange_fee_currency": "usd",
	"developer_exchange_fee": {"amount": "0.25", "currency": "usdc"},
	"pre_conversion_subtotal_amount": "98.50", "pre_conversion_subtotal_amount_currency": "usd",
	"mid_market_rate": "1.0001",
	"converted_amount": "98.49", "converted_amount_currency": "usdc",
	"subtotal_amount": "98.49", "subtotal_amount_currency": "usdc",
	"remaining_prefunded_balance": "500.00", "remaining_prefunded_balance_currency": "usd",
	"gas_fee": "0.01", "gas_fee_currency": "usdc",
	"final_amount": "98.48", "final_amount_currency": "usdc",
	"source_tx_hash": "0xsource", "destination_tx_hash": "0xdestination",
	"exchange_rate": "1.0",
	"url": "https://example.com/receipt",
	"bank_details": {
		"sending_routing_number": "routing", "ach_description": "description",
		"ach_trace_id": "trace", "wire_message": "message", "imad": "imad-value",
		"recipient_name": "recipient", "sending_bic": "sendingbic",
		"sepa_reference": "sepa", "uetr": "uetr", "receiving_account_last_four": "last-four",
		"receiving_bic": "receivingbic"
	}
}`

// decodeReceipt decodes data into a Receipt and fails the test on error.
func decodeReceipt(t *testing.T, data string) shared.Receipt {
	t.Helper()
	var receipt shared.Receipt
	if err := json.Unmarshal([]byte(data), &receipt); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	return receipt
}

func TestReceiptDecode(t *testing.T) {
	receipt := decodeReceipt(t, fullReceipt)
	if !receipt.InitialAmount.Equal(decimal.RequireFromString("100.00")) {
		t.Errorf("InitialAmount = %s, want 100.00", receipt.InitialAmount.String())
	}
	// decimal's String drops trailing zeros, so the kept scale is checked
	// through the exponent: "100.00" has two decimals.
	if got := receipt.InitialAmount.Exponent(); got != -2 {
		t.Errorf("InitialAmount exponent = %d, want -2 (scale of 100.00 kept)", got)
	}
	if receipt.InitialAmountCurrency != shared.CurrencyUSD || receipt.FinalAmountCurrency != shared.CurrencyUSDC {
		t.Errorf("currencies = %q, %q; want usd, usdc", receipt.InitialAmountCurrency, receipt.FinalAmountCurrency)
	}
	if receipt.FinalAmount == nil || !receipt.FinalAmount.Equal(decimal.RequireFromString("98.48")) {
		t.Errorf("FinalAmount = %v, want 98.48", receipt.FinalAmount)
	}
	if fee := receipt.DeveloperExchangeFee; fee == nil || !fee.Amount.Equal(decimal.RequireFromString("0.25")) {
		t.Error("DeveloperExchangeFee.Amount is not 0.25")
	}
	if details := receipt.BankDetails; details == nil || details.IMAD != "imad-value" || details.ReceivingAccountLastFour != "last-four" {
		t.Error("BankDetails.IMAD or ReceivingAccountLastFour not decoded")
	}
	if receipt.DestinationTxHash != "0xdestination" || receipt.URL != "https://example.com/receipt" {
		t.Errorf("DestinationTxHash, URL = %q, %q", receipt.DestinationTxHash, receipt.URL)
	}
	for _, rate := range []string{`"1.0"`, `1.0`} {
		decoded := decodeReceipt(t, `{"initial_amount":"1","developer_fee":"0","exchange_fee":"0","subtotal_amount":"1","exchange_rate":`+rate+`}`)
		if decoded.ExchangeRate == nil || !decoded.ExchangeRate.Equal(decimal.RequireFromString("1.0")) {
			t.Errorf("exchange_rate %s: ExchangeRate = %v, want 1.0", rate, decoded.ExchangeRate)
		}
	}
}

func TestReceiptDecodeSandboxShape(t *testing.T) {
	// Virtual account history receipts carry no *_currency keys (CD-47).
	inputs := map[string]string{
		"gas fee set":  `{"initial_amount":"10.0","developer_fee":"0.0","exchange_fee":"0.0","subtotal_amount":"10.0","url":"https://example.com/r","gas_fee":"0.0","destination_tx_hash":"0xhash"}`,
		"gas fee null": `{"initial_amount":"10.0","developer_fee":"0.0","exchange_fee":"0.0","subtotal_amount":"10.0","url":"https://example.com/r","gas_fee":null,"destination_tx_hash":"0xhash"}`,
	}
	for _, name := range slices.Sorted(maps.Keys(inputs)) {
		receipt := decodeReceipt(t, inputs[name])
		currencies := []shared.Currency{
			receipt.InitialAmountCurrency, receipt.DeveloperFeeCurrency, receipt.ExchangeFeeCurrency,
			receipt.SubtotalAmountCurrency, receipt.GasFeeCurrency, receipt.FinalAmountCurrency,
		}
		if slices.ContainsFunc(currencies, func(currency shared.Currency) bool { return currency != "" }) {
			t.Errorf("%s: currencies = %q, want all empty", name, currencies)
		}
		if receipt.FinalAmount != nil {
			t.Errorf("%s: FinalAmount = %v, want nil", name, receipt.FinalAmount)
		}
		if !receipt.SubtotalAmount.Equal(decimal.RequireFromString("10.0")) {
			t.Errorf("%s: SubtotalAmount = %s, want 10.0", name, receipt.SubtotalAmount.String())
		}
	}
}

func TestDeveloperRejectionDecode(t *testing.T) {
	var withReference shared.DeveloperRejection
	if err := json.Unmarshal([]byte(`{"transfer_id":"tr_1","reference":{"reference_id":"IMAD123","reference_type":"imad"}}`), &withReference); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if withReference.TransferID != "tr_1" {
		t.Errorf("TransferID = %q, want tr_1", withReference.TransferID)
	}
	if reference := withReference.Reference; reference == nil || reference.ReferenceID != "IMAD123" || !reference.ReferenceType.IsKnown() {
		t.Error("Reference not decoded with id IMAD123 and a known type")
	}

	var withoutReference shared.DeveloperRejection
	if err := json.Unmarshal([]byte(`{"transfer_id":"tr_2"}`), &withoutReference); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if withoutReference.TransferID != "tr_2" || withoutReference.Reference != nil {
		t.Errorf("TransferID = %q, Reference = %v; want tr_2 and nil", withoutReference.TransferID, withoutReference.Reference)
	}
}

// receiptAmountSentinels are the amount values no formatted output may
// contain, one per amount field.
var receiptAmountSentinels = []string{
	"1101.11", "1102.22", "1103.33", "1104.44", "1105.55", "1106.66",
	"1107.77", "1108.88", "1109.99", "1110.13", "1111.17", "1112.19",
}

// receiptTextSentinels are the hash, URL and bank detail values no formatted
// output may contain.
var receiptTextSentinels = []string{
	"SOURCE-HASH-SENTINEL", "DESTINATION-HASH-SENTINEL", "URL-SENTINEL",
	"ROUTING-SENTINEL", "ACH-DESCRIPTION-SENTINEL", "ACH-TRACE-SENTINEL",
	"WIRE-MESSAGE-SENTINEL", "IMAD-SENTINEL", "RECIPIENT-SENTINEL",
	"SENDING-BIC-SENTINEL", "SEPA-REFERENCE-SENTINEL", "UETR-SENTINEL",
	"LAST-FOUR-SENTINEL", "RECEIVING-BIC-SENTINEL",
}

// sentinelAmount returns the Amount holding the decimal text.
func sentinelAmount(text string) shared.Amount {
	return shared.Amount{Decimal: decimal.RequireFromString(text)}
}

func sentinelReceipt() shared.Receipt {
	amounts := receiptAmountSentinels
	texts := receiptTextSentinels
	return shared.Receipt{
		InitialAmount:               sentinelAmount(amounts[0]),
		DeveloperFee:                sentinelAmount(amounts[1]),
		ExchangeFee:                 sentinelAmount(amounts[2]),
		SubtotalAmount:              sentinelAmount(amounts[3]),
		PreConversionSubtotalAmount: new(sentinelAmount(amounts[4])),
		MidMarketRate:               new(sentinelAmount(amounts[5])),
		ConvertedAmount:             new(sentinelAmount(amounts[6])),
		RemainingPrefundedBalance:   new(sentinelAmount(amounts[7])),
		GasFee:                      new(sentinelAmount(amounts[8])),
		FinalAmount:                 new(sentinelAmount(amounts[9])),
		ExchangeRate:                new(sentinelAmount(amounts[10])),
		DeveloperExchangeFee:        &shared.ReceiptFee{Amount: sentinelAmount(amounts[11]), Currency: shared.CurrencyUSDC},
		SourceTxHash:                texts[0],
		DestinationTxHash:           texts[1],
		URL:                         texts[2],
		BankDetails: &shared.ReceiptBankDetails{
			SendingRoutingNumber: texts[3], ACHDescription: texts[4], ACHTraceID: texts[5],
			WireMessage: texts[6], IMAD: texts[7], RecipientName: texts[8], SendingBIC: texts[9],
			SEPAReference: texts[10], UETR: texts[11], ReceivingAccountLastFour: texts[12],
			ReceivingBIC: texts[13],
		},
	}
}

func TestRedactReceipt(t *testing.T) {
	sentinels := slices.Concat(receiptAmountSentinels, receiptTextSentinels)
	receipt := sentinelReceipt()
	values := map[string]any{
		"receipt value":        receipt,
		"receipt pointer":      &receipt,
		"receipt zero":         shared.Receipt{},
		"fee value":            *receipt.DeveloperExchangeFee,
		"bank details value":   *receipt.BankDetails,
		"fee pointer":          receipt.DeveloperExchangeFee,
		"bank details pointer": receipt.BankDetails,
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], sentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which is the wire format, so a container must implement
	// its own LogValue (Address precedent).
	containers := map[string]any{
		"receipt container": struct{ Receipt shared.Receipt }{Receipt: receipt},
		"receipt slice":     []shared.Receipt{receipt},
	}
	for _, name := range slices.Sorted(maps.Keys(containers)) {
		leaking := slices.DeleteFunc(leakingOutputs(containers[name], sentinels...), func(key string) bool { return key == "slog-json" })
		if len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	if got, want := fmt.Sprint(receipt), "shared.Receipt{[REDACTED]}"; got != want {
		t.Errorf("fmt.Sprint = %q, want %q", got, want)
	}
}

func TestRedactDeveloperRejection(t *testing.T) {
	const referenceSentinel = "REFERENCE-ID-SENTINEL"
	reference := shared.TransferRailReference{ReferenceID: referenceSentinel, ReferenceType: shared.TransferRailReferenceTypeIMAD}
	rejection := shared.DeveloperRejection{TransferID: "tr_1", Reference: &reference}
	values := map[string]any{
		"rejection value":   rejection,
		"rejection pointer": &rejection,
		"reference value":   reference,
		"reference pointer": &reference,
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], referenceSentinel); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	if got, want := fmt.Sprint(rejection), "shared.DeveloperRejection{TransferID: tr_1}"; got != want {
		t.Errorf("fmt.Sprint(rejection) = %q, want %q", got, want)
	}
	if got, want := fmt.Sprint(reference), "shared.TransferRailReference{ReferenceType: imad}"; got != want {
		t.Errorf("fmt.Sprint(reference) = %q, want %q", got, want)
	}
}
