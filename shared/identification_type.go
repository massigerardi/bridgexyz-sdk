package shared

// IdentificationType is the type of an identifying document or tax
// identification number, such as "passport" or "ssn". It is an open set:
// unknown values decode unchanged and are never normalized, and IsKnown
// reports whether the SDK names the value. Values come from the type enum of
// the spec schema IdentifyingInformation (docs/SCHEMA-MAP.md, shared types).
//
// Constant names are the type name followed by each underscore-separated part
// of the value, title-cased when the part is one of the words drivers,
// license, matriculate, military, national, passport, permanent, residency,
// state, or, provincial, visa, cedula, juridica, emirates, broj, matricule,
// other, partita, steuer or tunnus, and upper-cased otherwise:
// "drivers_license" is IdentificationTypeDriversLicense, "ssn" is
// IdentificationTypeSSN, "steuer_id" is IdentificationTypeSteuerID, "y_tunnus"
// is IdentificationTypeYTunnus.
type IdentificationType string

// Identification types the SDK names, in spec order. The list continues in
// identification_type_more.go.
const (
	// IdentificationTypeDriversLicense is the spec value "drivers_license".
	IdentificationTypeDriversLicense IdentificationType = "drivers_license"
	// IdentificationTypeMatriculateID is the spec value "matriculate_id".
	IdentificationTypeMatriculateID IdentificationType = "matriculate_id"
	// IdentificationTypeMilitaryID is the spec value "military_id".
	IdentificationTypeMilitaryID IdentificationType = "military_id"
	// IdentificationTypeNationalID is the spec value "national_id".
	IdentificationTypeNationalID IdentificationType = "national_id"
	// IdentificationTypePassport is the spec value "passport".
	IdentificationTypePassport IdentificationType = "passport"
	// IdentificationTypePermanentResidencyID is the spec value "permanent_residency_id".
	IdentificationTypePermanentResidencyID IdentificationType = "permanent_residency_id"
	// IdentificationTypeStateOrProvincialID is the spec value "state_or_provincial_id".
	IdentificationTypeStateOrProvincialID IdentificationType = "state_or_provincial_id"
	// IdentificationTypeVisa is the spec value "visa".
	IdentificationTypeVisa IdentificationType = "visa"
	// IdentificationTypeABN is the spec value "abn".
	IdentificationTypeABN IdentificationType = "abn"
	// IdentificationTypeACN is the spec value "acn".
	IdentificationTypeACN IdentificationType = "acn"
	// IdentificationTypeAHV is the spec value "ahv".
	IdentificationTypeAHV IdentificationType = "ahv"
	// IdentificationTypeAK is the spec value "ak".
	IdentificationTypeAK IdentificationType = "ak"
	// IdentificationTypeAOM is the spec value "aom".
	IdentificationTypeAOM IdentificationType = "aom"
	// IdentificationTypeARBN is the spec value "arbn".
	IdentificationTypeARBN IdentificationType = "arbn"
	// IdentificationTypeAVS is the spec value "avs".
	IdentificationTypeAVS IdentificationType = "avs"
	// IdentificationTypeBC is the spec value "bc".
	IdentificationTypeBC IdentificationType = "bc"
	// IdentificationTypeBCE is the spec value "bce".
	IdentificationTypeBCE IdentificationType = "bce"
	// IdentificationTypeBIN is the spec value "bin".
	IdentificationTypeBIN IdentificationType = "bin"
	// IdentificationTypeBIR is the spec value "bir".
	IdentificationTypeBIR IdentificationType = "bir"
	// IdentificationTypeBP is the spec value "bp".
	IdentificationTypeBP IdentificationType = "bp"
	// IdentificationTypeBRN is the spec value "brn".
	IdentificationTypeBRN IdentificationType = "brn"
	// IdentificationTypeBSN is the spec value "bsn".
	IdentificationTypeBSN IdentificationType = "bsn"
	// IdentificationTypeBVN is the spec value "bvn".
	IdentificationTypeBVN IdentificationType = "bvn"
	// IdentificationTypeCC is the spec value "cc".
	IdentificationTypeCC IdentificationType = "cc"
	// IdentificationTypeCDI is the spec value "cdi".
	IdentificationTypeCDI IdentificationType = "cdi"
	// IdentificationTypeCedulaJuridica is the spec value "cedula_juridica".
	IdentificationTypeCedulaJuridica IdentificationType = "cedula_juridica"
	// IdentificationTypeCF is the spec value "cf".
	IdentificationTypeCF IdentificationType = "cf"
	// IdentificationTypeCIF is the spec value "cif".
	IdentificationTypeCIF IdentificationType = "cif"
	// IdentificationTypeCIN is the spec value "cin".
	IdentificationTypeCIN IdentificationType = "cin"
	// IdentificationTypeCIPC is the spec value "cipc".
	IdentificationTypeCIPC IdentificationType = "cipc"
	// IdentificationTypeCN is the spec value "cn".
	IdentificationTypeCN IdentificationType = "cn"
	// IdentificationTypeCNP is the spec value "cnp".
	IdentificationTypeCNP IdentificationType = "cnp"
	// IdentificationTypeCNPJ is the spec value "cnpj".
	IdentificationTypeCNPJ IdentificationType = "cnpj"
	// IdentificationTypeCPF is the spec value "cpf".
	IdentificationTypeCPF IdentificationType = "cpf"
	// IdentificationTypeCPR is the spec value "cpr".
	IdentificationTypeCPR IdentificationType = "cpr"
	// IdentificationTypeCRC is the spec value "crc".
	IdentificationTypeCRC IdentificationType = "crc"
	// IdentificationTypeCRIB is the spec value "crib".
	IdentificationTypeCRIB IdentificationType = "crib"
	// IdentificationTypeCRN is the spec value "crn".
	IdentificationTypeCRN IdentificationType = "crn"
	// IdentificationTypeCRO is the spec value "cro".
	IdentificationTypeCRO IdentificationType = "cro"
	// IdentificationTypeCUI is the spec value "cui".
	IdentificationTypeCUI IdentificationType = "cui"
	// IdentificationTypeCUIL is the spec value "cuil".
	IdentificationTypeCUIL IdentificationType = "cuil"
	// IdentificationTypeCURP is the spec value "curp".
	IdentificationTypeCURP IdentificationType = "curp"
	// IdentificationTypeCUIT is the spec value "cuit".
	IdentificationTypeCUIT IdentificationType = "cuit"
	// IdentificationTypeCVR is the spec value "cvr".
	IdentificationTypeCVR IdentificationType = "cvr"
	// IdentificationTypeEDRPOU is the spec value "edrpou".
	IdentificationTypeEDRPOU IdentificationType = "edrpou"
	// IdentificationTypeEIN is the spec value "ein".
	IdentificationTypeEIN IdentificationType = "ein"
	// IdentificationTypeEMBG is the spec value "embg".
	IdentificationTypeEMBG IdentificationType = "embg"
	// IdentificationTypeEmiratesID is the spec value "emirates_id".
	IdentificationTypeEmiratesID IdentificationType = "emirates_id"
	// IdentificationTypeEN is the spec value "en".
	IdentificationTypeEN IdentificationType = "en"
	// IdentificationTypeFIN is the spec value "fin".
	IdentificationTypeFIN IdentificationType = "fin"
	// IdentificationTypeFN is the spec value "fn".
	IdentificationTypeFN IdentificationType = "fn"
	// IdentificationTypeGSTIN is the spec value "gstin".
	IdentificationTypeGSTIN IdentificationType = "gstin"
	// IdentificationTypeGUI is the spec value "gui".
	IdentificationTypeGUI IdentificationType = "gui"
	// IdentificationTypeHETU is the spec value "hetu".
	IdentificationTypeHETU IdentificationType = "hetu"
	// IdentificationTypeHKID is the spec value "hkid".
	IdentificationTypeHKID IdentificationType = "hkid"
	// IdentificationTypeHN is the spec value "hn".
	IdentificationTypeHN IdentificationType = "hn"
	// IdentificationTypeIC is the spec value "ic".
	IdentificationTypeIC IdentificationType = "ic"
	// IdentificationTypeICO is the spec value "ico".
	IdentificationTypeICO IdentificationType = "ico"
	// IdentificationTypeID is the spec value "id".
	IdentificationTypeID IdentificationType = "id"
	// IdentificationTypeIDBroj is the spec value "id_broj".
	IdentificationTypeIDBroj IdentificationType = "id_broj"
	// IdentificationTypeIDNO is the spec value "idno".
	IdentificationTypeIDNO IdentificationType = "idno"
	// IdentificationTypeIDNP is the spec value "idnp".
	IdentificationTypeIDNP IdentificationType = "idnp"
	// IdentificationTypeIDNR is the spec value "idnr".
	IdentificationTypeIDNR IdentificationType = "idnr"
	// IdentificationTypeIF is the spec value "if".
	IdentificationTypeIF IdentificationType = "if"
	// IdentificationTypeIIN is the spec value "iin".
	IdentificationTypeIIN IdentificationType = "iin"
	// IdentificationTypeIK is the spec value "ik".
	IdentificationTypeIK IdentificationType = "ik"
	// IdentificationTypeINN is the spec value "inn".
	IdentificationTypeINN IdentificationType = "inn"
	// IdentificationTypeIRD is the spec value "ird".
	IdentificationTypeIRD IdentificationType = "ird"
	// IdentificationTypeITIN is the spec value "itin".
	IdentificationTypeITIN IdentificationType = "itin"
	// IdentificationTypeITR is the spec value "itr".
	IdentificationTypeITR IdentificationType = "itr"
	// IdentificationTypeIVA is the spec value "iva".
	IdentificationTypeIVA IdentificationType = "iva"
	// IdentificationTypeJMBG is the spec value "jmbg".
	IdentificationTypeJMBG IdentificationType = "jmbg"
	// IdentificationTypeKBO is the spec value "kbo".
	IdentificationTypeKBO IdentificationType = "kbo"
)

// IsKnown reports whether t is one of the IdentificationType constants.
func (t IdentificationType) IsKnown() bool {
	switch t {
	case IdentificationTypeDriversLicense, IdentificationTypeMatriculateID,
		IdentificationTypeMilitaryID, IdentificationTypeNationalID,
		IdentificationTypePassport, IdentificationTypePermanentResidencyID,
		IdentificationTypeStateOrProvincialID, IdentificationTypeVisa,
		IdentificationTypeABN, IdentificationTypeACN, IdentificationTypeAHV,
		IdentificationTypeAK, IdentificationTypeAOM, IdentificationTypeARBN,
		IdentificationTypeAVS, IdentificationTypeBC, IdentificationTypeBCE,
		IdentificationTypeBIN, IdentificationTypeBIR, IdentificationTypeBP,
		IdentificationTypeBRN, IdentificationTypeBSN, IdentificationTypeBVN,
		IdentificationTypeCC, IdentificationTypeCDI,
		IdentificationTypeCedulaJuridica, IdentificationTypeCF,
		IdentificationTypeCIF, IdentificationTypeCIN, IdentificationTypeCIPC,
		IdentificationTypeCN, IdentificationTypeCNP, IdentificationTypeCNPJ,
		IdentificationTypeCPF, IdentificationTypeCPR, IdentificationTypeCRC,
		IdentificationTypeCRIB, IdentificationTypeCRN, IdentificationTypeCRO,
		IdentificationTypeCUI, IdentificationTypeCUIL, IdentificationTypeCURP,
		IdentificationTypeCUIT, IdentificationTypeCVR, IdentificationTypeEDRPOU,
		IdentificationTypeEIN, IdentificationTypeEMBG,
		IdentificationTypeEmiratesID, IdentificationTypeEN,
		IdentificationTypeFIN, IdentificationTypeFN, IdentificationTypeGSTIN,
		IdentificationTypeGUI, IdentificationTypeHETU, IdentificationTypeHKID,
		IdentificationTypeHN, IdentificationTypeIC, IdentificationTypeICO,
		IdentificationTypeID, IdentificationTypeIDBroj, IdentificationTypeIDNO,
		IdentificationTypeIDNP, IdentificationTypeIDNR, IdentificationTypeIF,
		IdentificationTypeIIN, IdentificationTypeIK, IdentificationTypeINN,
		IdentificationTypeIRD, IdentificationTypeITIN, IdentificationTypeITR,
		IdentificationTypeIVA, IdentificationTypeJMBG, IdentificationTypeKBO,
		IdentificationTypeKVK, IdentificationTypeMatricule,
		IdentificationTypeMF, IdentificationTypeMN, IdentificationTypeMS,
		IdentificationTypeMST, IdentificationTypeNIC, IdentificationTypeNICN,
		IdentificationTypeNIE, IdentificationTypeNIF, IdentificationTypeNIN,
		IdentificationTypeNINO, IdentificationTypeNIP, IdentificationTypeNIPC,
		IdentificationTypeNIPT, IdentificationTypeNIT, IdentificationTypeNPWP,
		IdentificationTypeNRIC, IdentificationTypeNRN, IdentificationTypeNRT,
		IdentificationTypeNTN, IdentificationTypeNUIT, IdentificationTypeNZBN,
		IdentificationTypeOIB, IdentificationTypeORGNR, IdentificationTypeOther,
		IdentificationTypePAN, IdentificationTypePartitaIVA,
		IdentificationTypePESEL, IdentificationTypePIB, IdentificationTypePIN,
		IdentificationTypePK, IdentificationTypePPSN, IdentificationTypeQID,
		IdentificationTypeRC, IdentificationTypeREGON, IdentificationTypeRFC,
		IdentificationTypeRICN, IdentificationTypeRIF, IdentificationTypeRN,
		IdentificationTypeRNC, IdentificationTypeRNOKPP, IdentificationTypeRP,
		IdentificationTypeRRN, IdentificationTypeRTN, IdentificationTypeRUC,
		IdentificationTypeRUT, IdentificationTypeSI, IdentificationTypeSIN,
		IdentificationTypeSIREN, IdentificationTypeSIRET, IdentificationTypeSPI,
		IdentificationTypeSSM, IdentificationTypeSSN,
		IdentificationTypeSteuerID, IdentificationTypeSTRN,
		IdentificationTypeTCKN, IdentificationTypeTFN, IdentificationTypeTIN,
		IdentificationTypeTPIN, IdentificationTypeTRN, IdentificationTypeUCN,
		IdentificationTypeUEN, IdentificationTypeUIC, IdentificationTypeUID,
		IdentificationTypeUSC, IdentificationTypeUSTIDNR, IdentificationTypeUTR,
		IdentificationTypeVAT, IdentificationTypeVKN, IdentificationTypeVOEN,
		IdentificationTypeYTunnus:
		return true
	default:
		return false
	}
}
