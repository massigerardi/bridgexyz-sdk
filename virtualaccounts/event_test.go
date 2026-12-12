package virtualaccounts_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// allSourceKeys are the 26 VirtualAccountEventSource keys, each sent with
// the value "v-<key>" by allFieldsEvent, except payment_rail.
var allSourceKeys = []string{
	"account_number", "bank_beneficiary_address", "bank_beneficiary_name", "bank_code", "bank_name",
	"bank_routing_number", "bic", "charge_bearer", "clabe", "description", "end_to_end_id", "iban",
	"iban_last_4", "imad", "originator_address", "originator_name", "payment_scheme",
	"recipient_name", "reference", "sender_bank_routing_number", "sender_name", "trace_number",
	"tracking_number", "uetr", "wire_message",
}

// allFieldsEvent is a hand-written event with every VirtualAccountEvent key
// and every VirtualAccountEventSource key.
const allFieldsEvent = `{
	"id": "ev_1", "type": "payment_submitted", "customer_id": "cus_1", "virtual_account_id": "va_1",
	"amount": "10.5", "currency": "usdc", "developer_fee_amount": "0.25", "exchange_fee_amount": "0.1",
	"subtotal_amount": "10.15", "accrued_funds_amount": "3.3", "combined_from": ["ev_a", "ev_b"],
	"combined_subtotal_amount": "13.45", "gas_fee": "0.01", "deposit_id": "dep_1",
	"destination_tx_hash": "0xabc", "destination_payment_rail": "base",
	"created_at": "2026-11-09T18:22:48.517Z",
	"receipt": {"initial_amount": "10.5", "developer_fee": "0.25", "exchange_fee": "0.1", "subtotal_amount": "10.15"},
	"refund": {"code": "R03", "reason": "r", "refunded_at": "2026-11-10T00:00:00.000Z", "risk_rejection_reason": "x"},
	"developer_rejection": {"transfer_id": "tr_1"},
	"source": {
		"payment_rail": "wire",
		"account_number": "v-account_number", "bank_beneficiary_address": "v-bank_beneficiary_address",
		"bank_beneficiary_name": "v-bank_beneficiary_name", "bank_code": "v-bank_code", "bank_name": "v-bank_name",
		"bank_routing_number": "v-bank_routing_number", "bic": "v-bic", "charge_bearer": "v-charge_bearer",
		"clabe": "v-clabe", "description": "v-description", "end_to_end_id": "v-end_to_end_id", "iban": "v-iban",
		"iban_last_4": "v-iban_last_4", "imad": "v-imad", "originator_address": "v-originator_address",
		"originator_name": "v-originator_name", "payment_scheme": "v-payment_scheme",
		"recipient_name": "v-recipient_name", "reference": "v-reference",
		"sender_bank_routing_number": "v-sender_bank_routing_number", "sender_name": "v-sender_name",
		"trace_number": "v-trace_number", "tracking_number": "v-tracking_number", "uetr": "v-uetr",
		"wire_message": "v-wire_message"
	}
}`

// decodeHistoryPage decodes the history fixture name into its events.
func decodeHistoryPage(t *testing.T, name string) []virtualaccounts.Event {
	t.Helper()
	service, _ := newService(t, historyRoutes(name))
	page, err := service.ListHistory(t.Context(), "cus_1", "va_1", virtualaccounts.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory %s: %v", name, err)
	}
	return page.Data
}

func TestHistorySpecExample(t *testing.T) {
	events := decodeHistoryPage(t, historySpecFixture)
	if len(events) != 4 {
		t.Fatalf("len(Data) = %d, want 4", len(events))
	}
	for _, event := range events {
		if event.Source == nil || event.Source.PaymentRail == "" {
			t.Errorf("%s Source = %v, want a payment rail", event.ID, event.Source)
		}
	}
	first := events[0]
	if !first.Amount.Equal(decimal.RequireFromString("120.0")) {
		t.Errorf("Amount = %s, want 120.0", first.Amount.String())
	}
	assertAmount(t, "SubtotalAmount", first.SubtotalAmount, "120.0")
	assertAmount(t, "DeveloperFeeAmount", first.DeveloperFeeAmount, "1.25")
	if events[2].Source.PaymentRail != shared.PaymentRailSPEI || events[2].Source.CLABE == "" {
		t.Errorf("SPEI source = %q with CLABE %v, want spei with a CLABE", events[2].Source.PaymentRail, events[2].Source.CLABE != "")
	}

	refund := events[3]
	if refund.Type != virtualaccounts.EventTypeRefund || refund.Refund == nil {
		t.Fatalf("event 3 = %s with Refund %v, want a refund with details", refund.Type, refund.Refund)
	}
	if refund.Refund.Code != "R03" || refund.Refund.Reason == "" || refund.Refund.RefundedAt == "" || refund.Refund.RiskRejectionReason == "" {
		t.Errorf("Refund code %q, reason, refunded_at or risk reason missing", refund.Refund.Code)
	}
	for _, event := range events[:3] {
		if event.Refund != nil {
			t.Errorf("%s Refund set, want nil", event.ID)
		}
	}
}

func TestHistorySandboxReceipts(t *testing.T) {
	events := decodeHistoryPage(t, historyFixture)
	types := map[virtualaccounts.EventType]int{}
	for _, event := range events {
		types[event.Type]++
		processed := event.Type == virtualaccounts.EventTypePaymentProcessed
		if processed && (event.Receipt == nil || event.DestinationPaymentRail != shared.PaymentRailEthereum || event.DestinationTxHash == "") {
			t.Errorf("%s: Receipt %v, rail %q, tx hash set %v, want a receipt, ethereum and a tx hash", event.ID,
				event.Receipt != nil, event.DestinationPaymentRail, event.DestinationTxHash != "")
		}
		if event.Type == virtualaccounts.EventTypeFundsReceived && event.Receipt != nil {
			t.Errorf("%s: Receipt set, want nil", event.ID)
		}
	}
	if types[virtualaccounts.EventTypePaymentProcessed] != 2 || types[virtualaccounts.EventTypeFundsReceived] != 2 {
		t.Errorf("types = %v, want 2 payment_processed and 2 funds_received", types)
	}
}

func TestHistoryEventDecodesEveryField(t *testing.T) {
	var event virtualaccounts.Event
	if err := json.Unmarshal([]byte(allFieldsEvent), &event); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for name, values := range map[string][2]string{
		"ID": {event.ID, "ev_1"}, "Type": {string(event.Type), "payment_submitted"},
		"CustomerID": {event.CustomerID, "cus_1"}, "VirtualAccountID": {event.VirtualAccountID, "va_1"},
		"Currency": {string(event.Currency), "usdc"}, "DepositID": {event.DepositID, "dep_1"},
		"DestinationTxHash": {event.DestinationTxHash, "0xabc"}, "DestinationPaymentRail": {string(event.DestinationPaymentRail), "base"},
		"CreatedAt": {event.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z"), "2026-11-09T18:22:48.517Z"},
	} {
		if values[0] != values[1] {
			t.Errorf("%s = %q, want %q", name, values[0], values[1])
		}
	}
	if !event.Amount.Equal(decimal.RequireFromString("10.5")) {
		t.Errorf("Amount = %s, want 10.5", event.Amount.String())
	}
	assertAmount(t, "DeveloperFeeAmount", event.DeveloperFeeAmount, "0.25")
	assertAmount(t, "ExchangeFeeAmount", event.ExchangeFeeAmount, "0.1")
	assertAmount(t, "SubtotalAmount", event.SubtotalAmount, "10.15")
	assertAmount(t, "AccruedFundsAmount", event.AccruedFundsAmount, "3.3")
	assertAmount(t, "CombinedSubtotalAmount", event.CombinedSubtotalAmount, "13.45")
	assertAmount(t, "GasFee", event.GasFee, "0.01")
	if !slices.Equal(event.CombinedFrom, []string{"ev_a", "ev_b"}) {
		t.Errorf("CombinedFrom = %v, want [ev_a ev_b]", event.CombinedFrom)
	}
	if event.Receipt == nil || !event.Receipt.InitialAmount.Equal(decimal.RequireFromString("10.5")) {
		t.Error("Receipt.InitialAmount does not equal 10.5")
	}
	if event.DeveloperRejection == nil || event.DeveloperRejection.TransferID != "tr_1" {
		t.Errorf("DeveloperRejection = %v, want transfer tr_1", event.DeveloperRejection)
	}
	wantRefund := virtualaccounts.Refund{Code: "R03", Reason: "r", RefundedAt: "2026-11-10T00:00:00.000Z", RiskRejectionReason: "x"}
	if event.Refund == nil || *event.Refund != wantRefund {
		t.Error("Refund does not hold every refund field")
	}
	assertEverySourceField(t, event.Source)
}

// assertEverySourceField fails unless source holds "v-<key>" in the field of
// every allSourceKeys key and wire as its payment rail.
func assertEverySourceField(t *testing.T, source *virtualaccounts.EventSource) {
	t.Helper()
	if source == nil {
		t.Fatal("Source = nil, want every source field")
	}
	if source.PaymentRail != shared.PaymentRailWire {
		t.Errorf("Source.PaymentRail = %q, want wire", source.PaymentRail)
	}
	fields := map[string]string{
		"account_number": source.AccountNumber, "bank_beneficiary_address": source.BankBeneficiaryAddress,
		"bank_beneficiary_name": source.BankBeneficiaryName, "bank_code": source.BankCode, "bank_name": source.BankName,
		"bank_routing_number": source.BankRoutingNumber, "bic": source.BIC, "charge_bearer": source.ChargeBearer,
		"clabe": source.CLABE, "description": source.Description, "end_to_end_id": source.EndToEndID, "iban": source.IBAN,
		"iban_last_4": source.IBANLast4, "imad": source.IMAD, "originator_address": source.OriginatorAddress,
		"originator_name": source.OriginatorName, "payment_scheme": source.PaymentScheme,
		"recipient_name": source.RecipientName, "reference": source.Reference,
		"sender_bank_routing_number": source.SenderBankRoutingNumber, "sender_name": source.SenderName,
		"trace_number": source.TraceNumber, "tracking_number": source.TrackingNumber, "uetr": source.UETR,
		"wire_message": source.WireMessage,
	}
	if len(fields)+1 != 26 || len(allSourceKeys) != len(fields) {
		t.Fatalf("checking %d source fields and %d keys, want 25 plus payment_rail", len(fields), len(allSourceKeys))
	}
	for _, key := range allSourceKeys {
		if got, want := fields[key], "v-"+key; got != want {
			t.Errorf("Source %s = %q, want %q", key, got, want)
		}
	}
}

func TestHistoryEventTypeDecodes(t *testing.T) {
	for raw, want := range map[string]struct {
		eventType virtualaccounts.EventType
		known     bool
	}{
		`{"id":"ev_1","type":"funds_below_threshold","accrued_funds_amount":"1.5"}`: {virtualaccounts.EventTypeFundsBelowThreshold, true},
		`{"id":"ev_2","type":"zzz_new_type"}`:                                       {"zzz_new_type", false},
	} {
		var event virtualaccounts.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		if event.Type != want.eventType || event.Type.IsKnown() != want.known {
			t.Errorf("Type = %q (known %v), want %q (known %v)", event.Type, event.Type.IsKnown(), want.eventType, want.known)
		}
	}
}
