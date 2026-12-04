package shared

// DocumentPurpose is what an uploaded document proves, such as
// "proof_of_address". It is an open set: unknown values decode unchanged and
// are never normalized, and IsKnown reports whether the SDK names the value.
// Values are the union of the purposes enums of the spec schemas
// IndividualDocuments and BusinessDocuments (docs/SCHEMA-MAP.md, shared
// types). Bridge accepts the business-only purposes only on business
// customers, which Document.Validate does not check.
//
// Constant names are the type name followed by each underscore-separated part
// of the value, title-cased when the part is one of the words proof, of,
// account, purpose, address, individual, name, change, relationship, source,
// funds, wealth, tax, identification, other, comfort, letter, business,
// formation, directors, registry, signature, certificate, evidence, good,
// standing, flow, marketing, materials, ownership, chart, information, entity,
// nature, signatory, authority, shareholder or register, and upper-cased
// otherwise: "proof_of_address" is DocumentPurposeProofOfAddress,
// "e_signature_certificate" is DocumentPurposeESignatureCertificate,
// "aml_comfort_letter" is DocumentPurposeAMLComfortLetter.
type DocumentPurpose string

// Document purposes the SDK names: the IndividualDocuments purposes in spec
// order, then the purposes only BusinessDocuments lists, in spec order.
const (
	// DocumentPurposeProofOfAccountPurpose is the spec value "proof_of_account_purpose".
	DocumentPurposeProofOfAccountPurpose DocumentPurpose = "proof_of_account_purpose"
	// DocumentPurposeProofOfAddress is the spec value "proof_of_address".
	DocumentPurposeProofOfAddress DocumentPurpose = "proof_of_address"
	// DocumentPurposeProofOfIndividualNameChange is the spec value "proof_of_individual_name_change".
	DocumentPurposeProofOfIndividualNameChange DocumentPurpose = "proof_of_individual_name_change"
	// DocumentPurposeProofOfRelationship is the spec value "proof_of_relationship".
	DocumentPurposeProofOfRelationship DocumentPurpose = "proof_of_relationship"
	// DocumentPurposeProofOfSourceOfFunds is the spec value "proof_of_source_of_funds".
	DocumentPurposeProofOfSourceOfFunds DocumentPurpose = "proof_of_source_of_funds"
	// DocumentPurposeProofOfSourceOfWealth is the spec value "proof_of_source_of_wealth".
	DocumentPurposeProofOfSourceOfWealth DocumentPurpose = "proof_of_source_of_wealth"
	// DocumentPurposeProofOfTaxIdentification is the spec value "proof_of_tax_identification".
	DocumentPurposeProofOfTaxIdentification DocumentPurpose = "proof_of_tax_identification"
	// DocumentPurposeOther is the spec value "other".
	DocumentPurposeOther DocumentPurpose = "other"
	// DocumentPurposeAMLComfortLetter is the spec value "aml_comfort_letter".
	DocumentPurposeAMLComfortLetter DocumentPurpose = "aml_comfort_letter"
	// DocumentPurposeBusinessFormation is the spec value "business_formation".
	DocumentPurposeBusinessFormation DocumentPurpose = "business_formation"
	// DocumentPurposeDirectorsRegistry is the spec value "directors_registry".
	DocumentPurposeDirectorsRegistry DocumentPurpose = "directors_registry"
	// DocumentPurposeESignatureCertificate is the spec value "e_signature_certificate".
	DocumentPurposeESignatureCertificate DocumentPurpose = "e_signature_certificate"
	// DocumentPurposeEvidenceOfGoodStanding is the spec value "evidence_of_good_standing".
	DocumentPurposeEvidenceOfGoodStanding DocumentPurpose = "evidence_of_good_standing"
	// DocumentPurposeFlowOfFunds is the spec value "flow_of_funds".
	DocumentPurposeFlowOfFunds DocumentPurpose = "flow_of_funds"
	// DocumentPurposeMarketingMaterials is the spec value "marketing_materials".
	DocumentPurposeMarketingMaterials DocumentPurpose = "marketing_materials"
	// DocumentPurposeOwnershipChart is the spec value "ownership_chart".
	DocumentPurposeOwnershipChart DocumentPurpose = "ownership_chart"
	// DocumentPurposeOwnershipInformation is the spec value "ownership_information".
	DocumentPurposeOwnershipInformation DocumentPurpose = "ownership_information"
	// DocumentPurposeProofOfEntityNameChange is the spec value "proof_of_entity_name_change".
	DocumentPurposeProofOfEntityNameChange DocumentPurpose = "proof_of_entity_name_change"
	// DocumentPurposeProofOfNatureOfBusiness is the spec value "proof_of_nature_of_business".
	DocumentPurposeProofOfNatureOfBusiness DocumentPurpose = "proof_of_nature_of_business"
	// DocumentPurposeProofOfSignatoryAuthority is the spec value "proof_of_signatory_authority".
	DocumentPurposeProofOfSignatoryAuthority DocumentPurpose = "proof_of_signatory_authority"
	// DocumentPurposeShareholderRegister is the spec value "shareholder_register".
	DocumentPurposeShareholderRegister DocumentPurpose = "shareholder_register"
)

// IsKnown reports whether p is one of the DocumentPurpose constants.
func (p DocumentPurpose) IsKnown() bool {
	switch p {
	case DocumentPurposeProofOfAccountPurpose, DocumentPurposeProofOfAddress,
		DocumentPurposeProofOfIndividualNameChange,
		DocumentPurposeProofOfRelationship, DocumentPurposeProofOfSourceOfFunds,
		DocumentPurposeProofOfSourceOfWealth,
		DocumentPurposeProofOfTaxIdentification, DocumentPurposeOther,
		DocumentPurposeAMLComfortLetter, DocumentPurposeBusinessFormation,
		DocumentPurposeDirectorsRegistry, DocumentPurposeESignatureCertificate,
		DocumentPurposeEvidenceOfGoodStanding, DocumentPurposeFlowOfFunds,
		DocumentPurposeMarketingMaterials, DocumentPurposeOwnershipChart,
		DocumentPurposeOwnershipInformation,
		DocumentPurposeProofOfEntityNameChange,
		DocumentPurposeProofOfNatureOfBusiness,
		DocumentPurposeProofOfSignatoryAuthority,
		DocumentPurposeShareholderRegister:
		return true
	default:
		return false
	}
}
