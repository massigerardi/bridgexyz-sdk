package shared

// Currency is a lowercase fiat or crypto currency code such as "usd". It is
// an open set: unknown values decode unchanged and are never normalized, and
// IsKnown reports whether the SDK names the value. Values come from the spec
// schemas Currency, CryptoCurrency, FiatCurrency, EuroInclusiveCurrency,
// EuroInclusiveFiatCurrency and the inline from/to enum of GET
// /exchange_rates (docs/SCHEMA-MAP.md, shared types).
type Currency string

// Currency codes the SDK names.
const (
	// CurrencyBRL is the Brazilian real.
	CurrencyBRL Currency = "brl"
	// CurrencyCOP is the Colombian peso.
	CurrencyCOP Currency = "cop"
	// CurrencyEUR is the euro.
	CurrencyEUR Currency = "eur"
	// CurrencyEURC is the EURC stablecoin.
	CurrencyEURC Currency = "eurc"
	// CurrencyGBP is the pound sterling.
	CurrencyGBP Currency = "gbp"
	// CurrencyMXN is the Mexican peso.
	CurrencyMXN Currency = "mxn"
	// CurrencyNGN is the Nigerian naira.
	CurrencyNGN Currency = "ngn"
	// CurrencyOUSD is the OUSD token.
	CurrencyOUSD Currency = "ousd"
	// CurrencyPathUSD is the pathUSD token.
	CurrencyPathUSD Currency = "path_usd"
	// CurrencyPYUSD is the PayPal USD stablecoin.
	CurrencyPYUSD Currency = "pyusd"
	// CurrencyUSD is the US dollar.
	CurrencyUSD Currency = "usd"
	// CurrencyUSDB is the USDB stablecoin.
	CurrencyUSDB Currency = "usdb"
	// CurrencyUSDC is the USDC stablecoin.
	CurrencyUSDC Currency = "usdc"
	// CurrencyUSDLLinea is the USDL token on Linea.
	CurrencyUSDLLinea Currency = "usdl_linea"
	// CurrencyUSDT is the USDT stablecoin.
	CurrencyUSDT Currency = "usdt"
)

// IsKnown reports whether c is one of the Currency constants. The match is
// exact, so "USD" is not known.
func (c Currency) IsKnown() bool {
	switch c {
	case CurrencyBRL, CurrencyCOP, CurrencyEUR, CurrencyEURC, CurrencyGBP,
		CurrencyMXN, CurrencyNGN, CurrencyOUSD, CurrencyPathUSD, CurrencyPYUSD,
		CurrencyUSD, CurrencyUSDB, CurrencyUSDC, CurrencyUSDLLinea, CurrencyUSDT:
		return true
	default:
		return false
	}
}

// Chain is a blockchain such as "ethereum". It is an open set: unknown values
// decode unchanged and are never normalized, and IsKnown reports whether the
// SDK names the value. Values come from the spec schemas OfframpChain and
// BridgeWalletChain (docs/SCHEMA-MAP.md, shared types).
type Chain string

// Chains the SDK names.
const (
	// ChainArbitrum is Arbitrum.
	ChainArbitrum Chain = "arbitrum"
	// ChainAvalancheCChain is the Avalanche C-Chain.
	ChainAvalancheCChain Chain = "avalanche_c_chain"
	// ChainBase is Base.
	ChainBase Chain = "base"
	// ChainCelo is Celo.
	ChainCelo Chain = "celo"
	// ChainEthereum is Ethereum.
	ChainEthereum Chain = "ethereum"
	// ChainLinea is Linea.
	ChainLinea Chain = "linea"
	// ChainMonad is the Monad network, seen on wallets (BridgeWalletChain).
	ChainMonad Chain = "monad"
	// ChainOptimism is Optimism.
	ChainOptimism Chain = "optimism"
	// ChainPolygon is Polygon.
	ChainPolygon Chain = "polygon"
	// ChainSolana is Solana.
	ChainSolana Chain = "solana"
	// ChainStellar is Stellar.
	ChainStellar Chain = "stellar"
	// ChainTempo is Tempo.
	ChainTempo Chain = "tempo"
	// ChainTron is Tron.
	ChainTron Chain = "tron"
	// ChainXDC is the XDC Network.
	ChainXDC Chain = "xdc"
)

// IsKnown reports whether c is one of the Chain constants.
func (c Chain) IsKnown() bool {
	switch c {
	case ChainArbitrum, ChainAvalancheCChain, ChainBase, ChainCelo,
		ChainEthereum, ChainLinea, ChainMonad, ChainOptimism, ChainPolygon,
		ChainSolana, ChainStellar, ChainTempo, ChainTron, ChainXDC:
		return true
	default:
		return false
	}
}

// Endorsement is a customer endorsement, the approval to use a product or
// region such as "sepa". It is an open set: unknown values decode unchanged
// and are never normalized, and IsKnown reports whether the SDK names the
// value. Values come from the spec schema EndorsementType
// (docs/SCHEMA-MAP.md, shared types).
type Endorsement string

// Endorsements the SDK names.
const (
	// EndorsementBase is the base endorsement.
	EndorsementBase Endorsement = "base"
	// EndorsementCards is the cards endorsement.
	EndorsementCards Endorsement = "cards"
	// EndorsementCOP is the Colombian peso endorsement.
	EndorsementCOP Endorsement = "cop"
	// EndorsementFasterPayments is the UK Faster Payments endorsement.
	EndorsementFasterPayments Endorsement = "faster_payments"
	// EndorsementPix grants both EndorsementPixOnramp and
	// EndorsementPixOfframp.
	EndorsementPix Endorsement = "pix"
	// EndorsementPixOnramp is BRL deposits via Pix.
	EndorsementPixOnramp Endorsement = "pix_onramp"
	// EndorsementPixOfframp is BRL withdrawals via Pix.
	EndorsementPixOfframp Endorsement = "pix_offramp"
	// EndorsementSEPA is the SEPA endorsement.
	EndorsementSEPA Endorsement = "sepa"
	// EndorsementSPEI is the SPEI endorsement.
	EndorsementSPEI Endorsement = "spei"
)

// IsKnown reports whether e is one of the Endorsement constants.
func (e Endorsement) IsKnown() bool {
	switch e {
	case EndorsementBase, EndorsementCards, EndorsementCOP,
		EndorsementFasterPayments, EndorsementPix, EndorsementPixOnramp,
		EndorsementPixOfframp, EndorsementSEPA, EndorsementSPEI:
		return true
	default:
		return false
	}
}

// TravelRuleWalletType is the custody model of a wallet in travel-rule data.
// It is an open set: unknown values decode unchanged and are never
// normalized, and IsKnown reports whether the SDK names the value. Values
// come from the spec schema TravelRuleWalletType (docs/SCHEMA-MAP.md, shared
// types).
type TravelRuleWalletType string

// Travel-rule wallet types the SDK names.
const (
	// TravelRuleWalletTypeHosted is a wallet a developer or regulated entity
	// manages for the customer.
	TravelRuleWalletTypeHosted TravelRuleWalletType = "hosted"
	// TravelRuleWalletTypeExternal is a wallet of an external exchange or a
	// smart contract.
	TravelRuleWalletTypeExternal TravelRuleWalletType = "external"
	// TravelRuleWalletTypeSelfCustodied is a wallet whose private keys the
	// customer controls.
	TravelRuleWalletTypeSelfCustodied TravelRuleWalletType = "self_custodied"
)

// IsKnown reports whether w is one of the TravelRuleWalletType constants.
func (w TravelRuleWalletType) IsKnown() bool {
	switch w {
	case TravelRuleWalletTypeHosted, TravelRuleWalletTypeExternal,
		TravelRuleWalletTypeSelfCustodied:
		return true
	default:
		return false
	}
}

// VirtualAccountActivationStatus is the activation status of a virtual
// account or static memo. It is an open set: unknown values decode unchanged
// and are never normalized, and IsKnown reports whether the SDK names the
// value. Values come from the spec schema VirtualAccountActivationStatus
// (docs/SCHEMA-MAP.md, shared types).
type VirtualAccountActivationStatus string

// Virtual account activation statuses the SDK names.
const (
	// VirtualAccountActivationStatusActivated is an active account.
	VirtualAccountActivationStatusActivated VirtualAccountActivationStatus = "activated"
	// VirtualAccountActivationStatusDeactivated is a deactivated account.
	VirtualAccountActivationStatusDeactivated VirtualAccountActivationStatus = "deactivated"
)

// IsKnown reports whether s is one of the VirtualAccountActivationStatus
// constants.
func (s VirtualAccountActivationStatus) IsKnown() bool {
	switch s {
	case VirtualAccountActivationStatusActivated,
		VirtualAccountActivationStatusDeactivated:
		return true
	default:
		return false
	}
}
