package liquidationaddresses

import "github.com/massigerardi/bridge-sdk/shared"

// Drain is one payout of a liquidation address: the deposit Bridge received
// and where it sent the funds. It covers the spec schema Drain except
// swift_tracking, the SWIFT gpi tracking of a BNY payout, which is not
// modelled and is reachable through RawJSON (CD-89).
//
// The spec's list schema is malformed (CD-8). The sandbox produced no drain
// when observed in sandbox on 2026-12-07, so the fields follow the spec
// schema and are not sandbox-verified (CD-89). Drains are listed with the
// CD-25 paging rules.
//
// String, GoString, Format and LogValue show only ID, CustomerID,
// LiquidationAddressID, State, Currency, Destination.PaymentRail and
// Destination.Currency, never the amount, addresses, memos, tx hashes,
// external account id, references, IMAD, trace or tracking numbers, receipt,
// return details or raw bytes. RawJSON returns the unredacted response; do
// not log it.
type Drain struct {
	shared.Raw
	// ID is the id of the drain.
	ID string `json:"id"`
	// CustomerID is the id of the customer that owns the liquidation
	// address.
	CustomerID string `json:"customer_id"`
	// LiquidationAddressID is the id of the liquidation address the drain
	// came from.
	LiquidationAddressID string `json:"liquidation_address_id"`
	// Amount is the amount of the drain.
	Amount shared.Amount `json:"amount"`
	// Currency is the currency of Amount.
	Currency shared.Currency `json:"currency"`
	// State is the state of the drain, such as funds_received or refunded.
	// It is a plain string until LIQ-09 adds DrainState, as
	// LiquidationAddress.State is.
	State string `json:"state"`
	// CreatedAt is when the drain was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the drain was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
	// DepositTxHash is the hash of the liquidation address deposit that
	// triggered the drain.
	DepositTxHash string `json:"deposit_tx_hash"`
	// FromAddress is the blockchain address that sent the deposit.
	FromAddress string `json:"from_address"`
	// SourcePaymentRail is the rail the funds came from.
	SourcePaymentRail shared.PaymentRail `json:"source_payment_rail"`
	// Destination is where Bridge sends the funds.
	Destination DrainDestination `json:"destination"`
	// DestinationTxHash is the hash of the withdrawal to the destination.
	DestinationTxHash string `json:"destination_tx_hash"`
	// RefundTxHash is the hash of the refund, set when the drain was
	// returned.
	RefundTxHash string `json:"refund_tx_hash"`
	// ReturnDetails says why the drain was returned, nil unless it was.
	ReturnDetails *DrainReturnDetails `json:"return_details"`
	// Receipt is the money breakdown of the drain, nil until Bridge reports
	// it.
	Receipt *DrainReceipt `json:"receipt"`
	// ExchangeDetails describes the trade of the drain, nil when there is
	// none.
	ExchangeDetails *ExchangeDetails `json:"exchange_details"`
}

// DrainDestination is where a drain sends its funds. It covers the spec
// schema DrainDestination. Every fmt verb prints
// liquidationaddresses.DrainDestination{[REDACTED]}, and slog prints the
// same.
type DrainDestination struct {
	// PaymentRail is the rail Bridge pays out on.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Currency is the currency Bridge pays out in.
	Currency shared.Currency `json:"currency"`
	// ToAddress is the crypto address the customer receives the funds at.
	ToAddress string `json:"to_address"`
	// BlockchainMemo is the memo sent on chain, for chains that support
	// memos only.
	BlockchainMemo string `json:"blockchain_memo"`
	// ExternalAccountID is the external bank account Bridge sends the funds
	// to.
	ExternalAccountID string `json:"external_account_id"`
	// WireMessage is the message sent with a wire payout.
	WireMessage string `json:"wire_message"`
	// SEPAReference is the reference sent with a SEPA payout.
	SEPAReference string `json:"sepa_reference"`
	// SWIFTReference is the reference sent with a SWIFT payout.
	SWIFTReference string `json:"swift_reference"`
	// SPEIReference is the reference sent with a SPEI payout.
	SPEIReference string `json:"spei_reference"`
	// Reference is the reference sent with a payout on the newer rails,
	// such as Pix, Faster Payments and FedNow.
	Reference string `json:"reference"`
	// ACHReference is the reference sent with an ACH payout.
	ACHReference string `json:"ach_reference"`
	// ChargeBearer says which party bears the charges of a SWIFT payout. It
	// is only present on the swift rail when a charge bearer was set.
	ChargeBearer shared.ChargeBearer `json:"charge_bearer"`
	// SWIFTDetails holds the SWIFT payout instructions applied to the drain.
	// It is only present on the swift rail once instructions have been set.
	SWIFTDetails *SWIFTDetails `json:"swift_details"`
	// IMAD is the IMAD of a wire payout, if available.
	IMAD string `json:"imad"`
	// TraceNumber is the trace number of an ACH payout.
	TraceNumber string `json:"trace_number"`
	// TrackingNumber is the primary tracking identifier of a fiat payout.
	// Its format depends on the rail: the UETR for SWIFT, SEPA and FPS, the
	// clave de rastreo for SPEI, the end-to-end id for Pix.
	TrackingNumber string `json:"tracking_number"`
	// TransactionID is the unique transaction identifier of the payout.
	//
	// Deprecated: use TrackingNumber instead.
	TransactionID string `json:"transaction_id"`
	// SendingInstitutionName is the name of the institution sending the
	// funds.
	SendingInstitutionName string `json:"sending_institution_name"`
	// UETR is the unique end-to-end transaction reference of the payout.
	//
	// Deprecated: use TrackingNumber instead.
	UETR string `json:"uetr"`
}

// DrainReceipt is the money breakdown of a drain. It covers the spec schema
// DrainReceipt, which differs from shared.Receipt: it adds OutgoingAmount
// and DestinationCurrency and has no per-amount currencies. Every fmt verb
// prints liquidationaddresses.DrainReceipt{[REDACTED]}, and slog prints the
// same.
type DrainReceipt struct {
	// InitialAmount is the amount of the drain, in the fiat currency the
	// liquidation address currency is pegged to.
	InitialAmount shared.Amount `json:"initial_amount"`
	// DeveloperFee is the developer's fee, deducted from InitialAmount
	// before conversion.
	DeveloperFee shared.Amount `json:"developer_fee"`
	// SubtotalAmount is InitialAmount less DeveloperFee.
	SubtotalAmount shared.Amount `json:"subtotal_amount"`
	// GasFee is the gas fee deducted from a crypto withdrawal, nil when the
	// withdrawal costs no gas.
	GasFee *shared.Amount `json:"gas_fee,omitempty"`
	// ConvertedAmount is the amount after conversion, in the destination
	// currency or its pegged fiat currency.
	ConvertedAmount shared.Amount `json:"converted_amount"`
	// ExchangeRate is the effective exchange rate. The spec gives it no
	// type, and it decodes from a string or a number.
	ExchangeRate *shared.Amount `json:"exchange_rate,omitempty"`
	// OutgoingAmount is the final amount of the drain: ConvertedAmount less
	// any gas fee.
	OutgoingAmount shared.Amount `json:"outgoing_amount"`
	// DestinationCurrency is the currency the customer receives.
	DestinationCurrency shared.Currency `json:"destination_currency"`
	// URL is the address of a user-facing copy of the receipt.
	URL string `json:"url"`
}

// DrainReturnDetails says why a drain was returned. It covers the spec
// schema DrainReturnDetails.
type DrainReturnDetails struct {
	// Reason is the reason the returning financial institution gave.
	Reason string `json:"reason"`
	// RiskRejectionReason is Bridge's risk-related reason for the return,
	// such as Exceeds Transaction Limits. It is only present when Bridge
	// gives one.
	RiskRejectionReason string `json:"risk_rejection_reason"`
}

// ExchangeDetails describes the currency conversion of a drain. It covers
// the spec schema ExchangeDetails.
type ExchangeDetails struct {
	// FixedRate is the target exchange rate.
	FixedRate *shared.Amount `json:"fixed_rate,omitempty"`
	// EstimatedMarketRate is the rate estimated as achievable from current
	// market conditions.
	EstimatedMarketRate *shared.Amount `json:"estimated_market_rate,omitempty"`
	// TradedMarketRate is the effective exchange rate achieved.
	TradedMarketRate *shared.Amount `json:"traded_market_rate,omitempty"`
	// TradeAtMarket says whether the trade was executed at the market rate.
	TradeAtMarket bool `json:"trade_at_market"`
	// UpdatedAt is when the exchange details were last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}
