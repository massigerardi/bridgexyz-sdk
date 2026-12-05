package shared

// PaymentRail is the network a payment moves on: a fiat rail such as "ach" or
// a chain such as "ethereum". It is an open set: unknown values decode
// unchanged and are never normalized, and IsKnown reports whether the SDK
// names the value. Values come from the spec schemas PaymentRail,
// SepaSwiftInclusivePaymentRail, TransferSourcePaymentRail,
// OnrampSourceDepositPaymentRail, SepaSwiftInclusiveOfframpPaymentRail,
// VirtualAccountEventPaymentRails and VirtualAccountSourcePaymentRails, and
// from the description of VirtualAccountDestination.prefunded_account_id
// (docs/SCHEMA-MAP.md, shared types).
type PaymentRail string

// Payment rails the SDK names.
const (
	// PaymentRailACH is ACH.
	PaymentRailACH PaymentRail = "ach"
	// PaymentRailACHPush is an ACH push.
	PaymentRailACHPush PaymentRail = "ach_push"
	// PaymentRailACHSameDay is same-day ACH.
	PaymentRailACHSameDay PaymentRail = "ach_same_day"
	// PaymentRailArbitrum is the Arbitrum chain.
	PaymentRailArbitrum PaymentRail = "arbitrum"
	// PaymentRailAvalancheCChain is the Avalanche C-Chain.
	PaymentRailAvalancheCChain PaymentRail = "avalanche_c_chain"
	// PaymentRailBase is the Base chain.
	PaymentRailBase PaymentRail = "base"
	// PaymentRailBreB is Colombia's Bre-B.
	PaymentRailBreB PaymentRail = "bre_b"
	// PaymentRailBridgeWallet is a Bridge wallet.
	PaymentRailBridgeWallet PaymentRail = "bridge_wallet"
	// PaymentRailCelo is the Celo chain.
	PaymentRailCelo PaymentRail = "celo"
	// PaymentRailCoBankTransfer is a Colombian bank transfer.
	PaymentRailCoBankTransfer PaymentRail = "co_bank_transfer"
	// PaymentRailEthereum is the Ethereum chain.
	PaymentRailEthereum PaymentRail = "ethereum"
	// PaymentRailFasterPayments is UK Faster Payments.
	PaymentRailFasterPayments PaymentRail = "faster_payments"
	// PaymentRailFedNow is FedNow.
	PaymentRailFedNow PaymentRail = "fednow"
	// PaymentRailFiatDepositReturn is the return of a fiat deposit.
	PaymentRailFiatDepositReturn PaymentRail = "fiat_deposit_return"
	// PaymentRailLinea is the Linea chain.
	PaymentRailLinea PaymentRail = "linea"
	// PaymentRailOptimism is the Optimism chain.
	PaymentRailOptimism PaymentRail = "optimism"
	// PaymentRailPix is Brazil's Pix.
	PaymentRailPix PaymentRail = "pix"
	// PaymentRailPolygon is the Polygon chain.
	PaymentRailPolygon PaymentRail = "polygon"
	// PaymentRailPrefunded is a prefunded account. The spec names it only in
	// the description of VirtualAccountDestination.prefunded_account_id, not
	// in an enum.
	PaymentRailPrefunded PaymentRail = "prefunded"
	// PaymentRailRTP is US Real-Time Payments, seen on virtual account
	// events.
	PaymentRailRTP PaymentRail = "rtp"
	// PaymentRailSEPA is SEPA.
	PaymentRailSEPA PaymentRail = "sepa"
	// PaymentRailSolana is the Solana chain.
	PaymentRailSolana PaymentRail = "solana"
	// PaymentRailSPEI is Mexico's SPEI.
	PaymentRailSPEI PaymentRail = "spei"
	// PaymentRailStellar is the Stellar chain.
	PaymentRailStellar PaymentRail = "stellar"
	// PaymentRailSWIFT is SWIFT.
	PaymentRailSWIFT PaymentRail = "swift"
	// PaymentRailTempo is the Tempo chain.
	PaymentRailTempo PaymentRail = "tempo"
	// PaymentRailTron is the Tron chain.
	PaymentRailTron PaymentRail = "tron"
	// PaymentRailWire is a US domestic wire.
	PaymentRailWire PaymentRail = "wire"
	// PaymentRailXDC is the XDC Network.
	PaymentRailXDC PaymentRail = "xdc"
)

// IsKnown reports whether r is one of the PaymentRail constants.
func (r PaymentRail) IsKnown() bool {
	switch r {
	case PaymentRailACH, PaymentRailACHPush, PaymentRailACHSameDay,
		PaymentRailArbitrum, PaymentRailAvalancheCChain, PaymentRailBase,
		PaymentRailBreB, PaymentRailBridgeWallet, PaymentRailCelo,
		PaymentRailCoBankTransfer, PaymentRailEthereum,
		PaymentRailFasterPayments, PaymentRailFedNow,
		PaymentRailFiatDepositReturn, PaymentRailLinea, PaymentRailOptimism,
		PaymentRailPix, PaymentRailPolygon, PaymentRailPrefunded,
		PaymentRailRTP, PaymentRailSEPA, PaymentRailSolana, PaymentRailSPEI,
		PaymentRailStellar, PaymentRailSWIFT, PaymentRailTempo, PaymentRailTron,
		PaymentRailWire, PaymentRailXDC:
		return true
	default:
		return false
	}
}

// PaymentScheme is the SEPA scheme of a payment. It is an open set: unknown
// values decode unchanged and are never normalized, and IsKnown reports
// whether the SDK names the value. Values come from the spec schema
// PaymentScheme (docs/SCHEMA-MAP.md, shared types).
type PaymentScheme string

// Payment schemes the SDK names.
const (
	// PaymentSchemeSEPACredit is a SEPA credit transfer.
	PaymentSchemeSEPACredit PaymentScheme = "sepa_credit"
	// PaymentSchemeSEPAInstant is a SEPA instant credit transfer.
	PaymentSchemeSEPAInstant PaymentScheme = "sepa_instant"
)

// IsKnown reports whether s is one of the PaymentScheme constants.
func (s PaymentScheme) IsKnown() bool {
	switch s {
	case PaymentSchemeSEPACredit, PaymentSchemeSEPAInstant:
		return true
	default:
		return false
	}
}

// TransferRailReferenceType says which rail identifier a reference_id holds.
// It is an open set: unknown values decode unchanged and are never
// normalized, and IsKnown reports whether the SDK names the value. Values
// come from the spec schema TransferRailReferenceType (docs/SCHEMA-MAP.md,
// shared types).
type TransferRailReferenceType string

// Transfer rail reference types the SDK names.
const (
	// TransferRailReferenceTypeTraceNumber is an ACH trace number.
	TransferRailReferenceTypeTraceNumber TransferRailReferenceType = "trace_number"
	// TransferRailReferenceTypeIMAD is a Fedwire IMAD.
	TransferRailReferenceTypeIMAD TransferRailReferenceType = "imad"
	// TransferRailReferenceTypeEndToEndID is an end-to-end id.
	TransferRailReferenceTypeEndToEndID TransferRailReferenceType = "end_to_end_id"
	// TransferRailReferenceTypeTransactionReference is a transaction
	// reference.
	TransferRailReferenceTypeTransactionReference TransferRailReferenceType = "transaction_reference"
)

// IsKnown reports whether t is one of the TransferRailReferenceType
// constants.
func (t TransferRailReferenceType) IsKnown() bool {
	switch t {
	case TransferRailReferenceTypeTraceNumber, TransferRailReferenceTypeIMAD,
		TransferRailReferenceTypeEndToEndID,
		TransferRailReferenceTypeTransactionReference:
		return true
	default:
		return false
	}
}

// ChargeBearer says which party bears SWIFT charges. It is an open set:
// unknown values decode unchanged and are never normalized, and IsKnown
// reports whether the SDK names the value. Values come from the spec schema
// ChargeBearer (docs/SCHEMA-MAP.md, shared types).
type ChargeBearer string

// Charge bearers the SDK names.
const (
	// ChargeBearerOUR means the sender pays all charges.
	ChargeBearerOUR ChargeBearer = "our"
	// ChargeBearerSHA means the sender pays its own bank's charges and the
	// other charges are deducted from the amount.
	ChargeBearerSHA ChargeBearer = "sha"
	// ChargeBearerBEN means the receiver pays all charges, deducted from the
	// amount.
	ChargeBearerBEN ChargeBearer = "ben"
)

// IsKnown reports whether b is one of the ChargeBearer constants.
func (b ChargeBearer) IsKnown() bool {
	switch b {
	case ChargeBearerOUR, ChargeBearerSHA, ChargeBearerBEN:
		return true
	default:
		return false
	}
}

// CoBankTransferDocumentType is a Colombian identity document type used on
// the co_bank_transfer rail. It is an open set: unknown values decode
// unchanged and are never normalized, and IsKnown reports whether the SDK
// names the value. Values come from the spec schema
// CoBankTransferDocumentType (docs/SCHEMA-MAP.md, shared types).
type CoBankTransferDocumentType string

// Colombian document types the SDK names.
const (
	// CoBankTransferDocumentTypeCC is a cédula de ciudadanía.
	CoBankTransferDocumentTypeCC CoBankTransferDocumentType = "cc"
	// CoBankTransferDocumentTypeCE is a cédula de extranjería.
	CoBankTransferDocumentTypeCE CoBankTransferDocumentType = "ce"
	// CoBankTransferDocumentTypeNIT is a NIT tax id.
	CoBankTransferDocumentTypeNIT CoBankTransferDocumentType = "nit"
	// CoBankTransferDocumentTypeRUT is a RUT registration.
	CoBankTransferDocumentTypeRUT CoBankTransferDocumentType = "rut"
	// CoBankTransferDocumentTypePA is a passport.
	CoBankTransferDocumentTypePA CoBankTransferDocumentType = "pa"
	// CoBankTransferDocumentTypePPT is a permiso de protección temporal.
	CoBankTransferDocumentTypePPT CoBankTransferDocumentType = "ppt"
	// CoBankTransferDocumentTypeTI is the spec value "ti".
	CoBankTransferDocumentTypeTI CoBankTransferDocumentType = "ti"
	// CoBankTransferDocumentTypeRC is the spec value "rc".
	CoBankTransferDocumentTypeRC CoBankTransferDocumentType = "rc"
	// CoBankTransferDocumentTypeTE is the spec value "te".
	CoBankTransferDocumentTypeTE CoBankTransferDocumentType = "te"
	// CoBankTransferDocumentTypeDIE is the spec value "die".
	CoBankTransferDocumentTypeDIE CoBankTransferDocumentType = "die"
	// CoBankTransferDocumentTypeND is the spec value "nd".
	CoBankTransferDocumentTypeND CoBankTransferDocumentType = "nd"
)

// IsKnown reports whether d is one of the CoBankTransferDocumentType
// constants.
func (d CoBankTransferDocumentType) IsKnown() bool {
	switch d {
	case CoBankTransferDocumentTypeCC, CoBankTransferDocumentTypeCE,
		CoBankTransferDocumentTypeNIT, CoBankTransferDocumentTypeRUT,
		CoBankTransferDocumentTypePA, CoBankTransferDocumentTypePPT,
		CoBankTransferDocumentTypeTI, CoBankTransferDocumentTypeRC,
		CoBankTransferDocumentTypeTE, CoBankTransferDocumentTypeDIE,
		CoBankTransferDocumentTypeND:
		return true
	default:
		return false
	}
}
