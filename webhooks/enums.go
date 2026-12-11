package webhooks

// EventEpoch is the starting point from which a webhook endpoint receives
// events. It is an open enum: values the SDK does not name are sent and
// decoded unchanged, and report IsKnown false. Values come from the
// event_epoch enum of the spec schema CreateWebhook.
type EventEpoch string

// Event epochs the SDK names.
const (
	// EventEpochWebhookCreation starts at the endpoint's creation. Bridge
	// also sends a small number of events from just before it.
	EventEpochWebhookCreation EventEpoch = "webhook_creation"
	// EventEpochBeginningOfTime starts at the account's first event.
	EventEpochBeginningOfTime EventEpoch = "beginning_of_time"
)

// IsKnown reports whether e is one of the EventEpoch constants, matched
// exactly.
func (e EventEpoch) IsKnown() bool {
	switch e {
	case EventEpochWebhookCreation, EventEpochBeginningOfTime:
		return true
	}
	return false
}

// EventCategory is a category of webhook events an endpoint receives, such
// as "transfer". It is an open enum: unknown values decode unchanged and are
// never rejected or normalized, and IsKnown reports whether the SDK names the
// value. Values come from the spec schema WebhookEventCategory, the same set
// as webhook.Category (CD-7, CD-31).
type EventCategory string

// Event categories the SDK names.
const (
	// EventCategoryCustomer is customer events.
	EventCategoryCustomer EventCategory = "customer"
	// EventCategoryKYCLink is KYC link events.
	EventCategoryKYCLink EventCategory = "kyc_link"
	// EventCategoryExternalAccount is external account events (CD-31).
	EventCategoryExternalAccount EventCategory = "external_account"
	// EventCategoryBridgeWalletActivity is Bridge wallet activity events.
	EventCategoryBridgeWalletActivity EventCategory = "bridge_wallet.activity"
	// EventCategoryVirtualAccountActivity is virtual account activity events.
	EventCategoryVirtualAccountActivity EventCategory = "virtual_account.activity"
	// EventCategoryTransfer is transfer events.
	EventCategoryTransfer EventCategory = "transfer"
	// EventCategoryLiquidationAddressDrain is liquidation address drain events.
	EventCategoryLiquidationAddressDrain EventCategory = "liquidation_address.drain"
	// EventCategoryStaticMemoActivity is static memo activity events.
	EventCategoryStaticMemoActivity EventCategory = "static_memo.activity"
	// EventCategoryCardAccount is card account events.
	EventCategoryCardAccount EventCategory = "card_account"
	// EventCategoryCardTransaction is card transaction events.
	EventCategoryCardTransaction EventCategory = "card_transaction"
	// EventCategoryCardWithdrawal is card withdrawal events.
	EventCategoryCardWithdrawal EventCategory = "card_withdrawal"
	// EventCategoryPostedCardAccountTransaction is posted card account
	// transaction events.
	EventCategoryPostedCardAccountTransaction EventCategory = "posted_card_account_transaction"
	// EventCategoryRFI is request for information (RFI) events.
	EventCategoryRFI EventCategory = "rfi"
)

// IsKnown reports whether c is one of the EventCategory constants. The match
// is exact, so "TRANSFER" is not known.
func (c EventCategory) IsKnown() bool {
	switch c {
	case EventCategoryCustomer, EventCategoryKYCLink, EventCategoryExternalAccount,
		EventCategoryBridgeWalletActivity, EventCategoryVirtualAccountActivity,
		EventCategoryTransfer, EventCategoryLiquidationAddressDrain,
		EventCategoryStaticMemoActivity, EventCategoryCardAccount,
		EventCategoryCardTransaction, EventCategoryCardWithdrawal,
		EventCategoryPostedCardAccountTransaction, EventCategoryRFI:
		return true
	}
	return false
}

// Status is the status of a webhook endpoint. Only active endpoints receive
// events automatically. It is an open enum: values the SDK does not name
// decode unchanged and report IsKnown false. Values come from the status enum
// of the spec schema Webhook.
type Status string

// Statuses the SDK names.
const (
	// StatusActive is an endpoint that receives events.
	StatusActive Status = "active"
	// StatusDisabled is an endpoint that receives no events.
	StatusDisabled Status = "disabled"
	// StatusDeleted is a deleted endpoint.
	StatusDeleted Status = "deleted"
)

// IsKnown reports whether s is one of the Status constants, matched exactly.
func (s Status) IsKnown() bool {
	switch s {
	case StatusActive, StatusDisabled, StatusDeleted:
		return true
	}
	return false
}
