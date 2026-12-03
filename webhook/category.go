package webhook

// Category is the event_category of a webhook event, such as "transfer". It
// is an open set: unknown values decode unchanged and are never rejected or
// normalized, and IsKnown reports whether the SDK names the value. Values come
// from the spec schema WebhookEventCategory (CD-7, CD-31).
type Category string

// Categories the SDK names.
const (
	// CategoryCustomer is a customer event.
	CategoryCustomer Category = "customer"
	// CategoryKYCLink is a KYC link event.
	CategoryKYCLink Category = "kyc_link"
	// CategoryExternalAccount is an external account event (CD-31).
	CategoryExternalAccount Category = "external_account"
	// CategoryBridgeWalletActivity is a Bridge wallet activity event.
	CategoryBridgeWalletActivity Category = "bridge_wallet.activity"
	// CategoryVirtualAccountActivity is a virtual account activity event.
	CategoryVirtualAccountActivity Category = "virtual_account.activity"
	// CategoryTransfer is a transfer event.
	CategoryTransfer Category = "transfer"
	// CategoryLiquidationAddressDrain is a liquidation address drain event.
	CategoryLiquidationAddressDrain Category = "liquidation_address.drain"
	// CategoryStaticMemoActivity is a static memo activity event.
	CategoryStaticMemoActivity Category = "static_memo.activity"
	// CategoryCardAccount is a card account event.
	CategoryCardAccount Category = "card_account"
	// CategoryCardTransaction is a card transaction event.
	CategoryCardTransaction Category = "card_transaction"
	// CategoryCardWithdrawal is a card withdrawal event.
	CategoryCardWithdrawal Category = "card_withdrawal"
	// CategoryPostedCardAccountTransaction is a posted card account transaction event.
	CategoryPostedCardAccountTransaction Category = "posted_card_account_transaction"
	// CategoryRFI is a request for information (RFI) event.
	CategoryRFI Category = "rfi"
)

// IsKnown reports whether c is one of the Category constants. The match is
// exact, so "TRANSFER" is not known.
func (c Category) IsKnown() bool {
	switch c {
	case CategoryCustomer, CategoryKYCLink, CategoryExternalAccount,
		CategoryBridgeWalletActivity, CategoryVirtualAccountActivity,
		CategoryTransfer, CategoryLiquidationAddressDrain,
		CategoryStaticMemoActivity, CategoryCardAccount,
		CategoryCardTransaction, CategoryCardWithdrawal,
		CategoryPostedCardAccountTransaction, CategoryRFI:
		return true
	default:
		return false
	}
}
