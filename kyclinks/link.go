package kyclinks

import "github.com/massigerardi/bridgexyz-sdk/shared"

// KYCLink is a hosted KYC link and the customer it onboards. It covers the
// spec schema IndividualKycLinkResponse.
//
// KYCLinkURL and TosLinkURL work like bearer tokens: anyone holding them can
// act in the customer's onboarding flow. String, GoString, Format and
// LogValue show only ID, CustomerID, Type, KYCStatus and TosStatus, never the
// name, email, URLs or rejection reasons. RawJSON returns the unredacted
// response; do not log it.
type KYCLink struct {
	shared.Raw
	// ID is the id of the KYC link.
	ID string `json:"id"`
	// Type is the kind of customer the link onboards.
	Type Type `json:"type"`
	// CustomerID is the id of the customer Bridge created for the link.
	CustomerID string `json:"customer_id"`
	// FullName is the customer's full name. It is never printed.
	FullName string `json:"full_name"`
	// Email is the customer's email address. It is never printed.
	Email string `json:"email"`
	// KYCLinkURL is the URL of the hosted KYC flow. It is never printed.
	KYCLinkURL string `json:"kyc_link"`
	// KYCStatus is the status of the customer's KYC or KYB review.
	KYCStatus shared.KYCStatus `json:"kyc_status"`
	// RejectionReasons lists why the review was rejected. It is never
	// printed.
	//
	// Deprecated: Bridge deprecates rejection_reasons on KYC links.
	RejectionReasons []RejectionReason `json:"rejection_reasons"`
	// TosLinkURL is the URL of the hosted terms of service acceptance. It is
	// never printed.
	TosLinkURL string `json:"tos_link"`
	// TosStatus is the status of the customer's terms of service acceptance.
	TosStatus TosStatus `json:"tos_status"`
	// CreatedAt is when the link was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// PersonaInquiryType is the kind of identity inquiry behind the link,
	// such as "business". It was observed in sandbox on 2026-10-27, not in
	// the spec (CD-43).
	PersonaInquiryType string `json:"persona_inquiry_type"`
}

// RejectionReason is one reason a KYC review was rejected. Every fmt verb
// prints kyclinks.RejectionReason{[REDACTED]}, because a reason can quote
// personal data.
//
// Deprecated: Bridge deprecates rejection_reasons on KYC links.
type RejectionReason struct {
	// DeveloperReason is the reason written for the developer.
	DeveloperReason string `json:"developer_reason"`
	// Reason is the reason written for the customer.
	Reason string `json:"reason"`
	// CreatedAt is when the reason was recorded. Bridge may send null, which
	// decodes to the zero Timestamp.
	CreatedAt shared.Timestamp `json:"created_at"`
}
