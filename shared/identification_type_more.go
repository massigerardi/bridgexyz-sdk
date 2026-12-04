package shared

// Identification types the SDK names, in spec order, continued from
// identification_type.go.
const (
	// IdentificationTypeKVK is the spec value "kvk".
	IdentificationTypeKVK IdentificationType = "kvk"
	// IdentificationTypeMatricule is the spec value "matricule".
	IdentificationTypeMatricule IdentificationType = "matricule"
	// IdentificationTypeMF is the spec value "mf".
	IdentificationTypeMF IdentificationType = "mf"
	// IdentificationTypeMN is the spec value "mn".
	IdentificationTypeMN IdentificationType = "mn"
	// IdentificationTypeMS is the spec value "ms".
	IdentificationTypeMS IdentificationType = "ms"
	// IdentificationTypeMST is the spec value "mst".
	IdentificationTypeMST IdentificationType = "mst"
	// IdentificationTypeNIC is the spec value "nic".
	IdentificationTypeNIC IdentificationType = "nic"
	// IdentificationTypeNICN is the spec value "nicn".
	IdentificationTypeNICN IdentificationType = "nicn"
	// IdentificationTypeNIE is the spec value "nie".
	IdentificationTypeNIE IdentificationType = "nie"
	// IdentificationTypeNIF is the spec value "nif".
	IdentificationTypeNIF IdentificationType = "nif"
	// IdentificationTypeNIN is the spec value "nin".
	IdentificationTypeNIN IdentificationType = "nin"
	// IdentificationTypeNINO is the spec value "nino".
	IdentificationTypeNINO IdentificationType = "nino"
	// IdentificationTypeNIP is the spec value "nip".
	IdentificationTypeNIP IdentificationType = "nip"
	// IdentificationTypeNIPC is the spec value "nipc".
	IdentificationTypeNIPC IdentificationType = "nipc"
	// IdentificationTypeNIPT is the spec value "nipt".
	IdentificationTypeNIPT IdentificationType = "nipt"
	// IdentificationTypeNIT is the spec value "nit".
	IdentificationTypeNIT IdentificationType = "nit"
	// IdentificationTypeNPWP is the spec value "npwp".
	IdentificationTypeNPWP IdentificationType = "npwp"
	// IdentificationTypeNRIC is the spec value "nric".
	IdentificationTypeNRIC IdentificationType = "nric"
	// IdentificationTypeNRN is the spec value "nrn".
	IdentificationTypeNRN IdentificationType = "nrn"
	// IdentificationTypeNRT is the spec value "nrt".
	IdentificationTypeNRT IdentificationType = "nrt"
	// IdentificationTypeNTN is the spec value "ntn".
	IdentificationTypeNTN IdentificationType = "ntn"
	// IdentificationTypeNUIT is the spec value "nuit".
	IdentificationTypeNUIT IdentificationType = "nuit"
	// IdentificationTypeNZBN is the spec value "nzbn".
	IdentificationTypeNZBN IdentificationType = "nzbn"
	// IdentificationTypeOIB is the spec value "oib".
	IdentificationTypeOIB IdentificationType = "oib"
	// IdentificationTypeORGNR is the spec value "orgnr".
	IdentificationTypeORGNR IdentificationType = "orgnr"
	// IdentificationTypeOther is the spec value "other".
	IdentificationTypeOther IdentificationType = "other"
	// IdentificationTypePAN is the spec value "pan".
	IdentificationTypePAN IdentificationType = "pan"
	// IdentificationTypePartitaIVA is the spec value "partita_iva".
	IdentificationTypePartitaIVA IdentificationType = "partita_iva"
	// IdentificationTypePESEL is the spec value "pesel".
	IdentificationTypePESEL IdentificationType = "pesel"
	// IdentificationTypePIB is the spec value "pib".
	IdentificationTypePIB IdentificationType = "pib"
	// IdentificationTypePIN is the spec value "pin".
	IdentificationTypePIN IdentificationType = "pin"
	// IdentificationTypePK is the spec value "pk".
	IdentificationTypePK IdentificationType = "pk"
	// IdentificationTypePPSN is the spec value "ppsn".
	IdentificationTypePPSN IdentificationType = "ppsn"
	// IdentificationTypeQID is the spec value "qid".
	IdentificationTypeQID IdentificationType = "qid"
	// IdentificationTypeRC is the spec value "rc".
	IdentificationTypeRC IdentificationType = "rc"
	// IdentificationTypeREGON is the spec value "regon".
	IdentificationTypeREGON IdentificationType = "regon"
	// IdentificationTypeRFC is the spec value "rfc".
	IdentificationTypeRFC IdentificationType = "rfc"
	// IdentificationTypeRICN is the spec value "ricn".
	IdentificationTypeRICN IdentificationType = "ricn"
	// IdentificationTypeRIF is the spec value "rif".
	IdentificationTypeRIF IdentificationType = "rif"
	// IdentificationTypeRN is the spec value "rn".
	IdentificationTypeRN IdentificationType = "rn"
	// IdentificationTypeRNC is the spec value "rnc".
	IdentificationTypeRNC IdentificationType = "rnc"
	// IdentificationTypeRNOKPP is the spec value "rnokpp".
	IdentificationTypeRNOKPP IdentificationType = "rnokpp"
	// IdentificationTypeRP is the spec value "rp".
	IdentificationTypeRP IdentificationType = "rp"
	// IdentificationTypeRRN is the spec value "rrn".
	IdentificationTypeRRN IdentificationType = "rrn"
	// IdentificationTypeRTN is the spec value "rtn".
	IdentificationTypeRTN IdentificationType = "rtn"
	// IdentificationTypeRUC is the spec value "ruc".
	IdentificationTypeRUC IdentificationType = "ruc"
	// IdentificationTypeRUT is the spec value "rut".
	IdentificationTypeRUT IdentificationType = "rut"
	// IdentificationTypeSI is the spec value "si".
	IdentificationTypeSI IdentificationType = "si"
	// IdentificationTypeSIN is the spec value "sin".
	IdentificationTypeSIN IdentificationType = "sin"
	// IdentificationTypeSIREN is the spec value "siren".
	IdentificationTypeSIREN IdentificationType = "siren"
	// IdentificationTypeSIRET is the spec value "siret".
	IdentificationTypeSIRET IdentificationType = "siret"
	// IdentificationTypeSPI is the spec value "spi".
	IdentificationTypeSPI IdentificationType = "spi"
	// IdentificationTypeSSM is the spec value "ssm".
	IdentificationTypeSSM IdentificationType = "ssm"
	// IdentificationTypeSSN is the spec value "ssn".
	IdentificationTypeSSN IdentificationType = "ssn"
	// IdentificationTypeSteuerID is the spec value "steuer_id".
	IdentificationTypeSteuerID IdentificationType = "steuer_id"
	// IdentificationTypeSTRN is the spec value "strn".
	IdentificationTypeSTRN IdentificationType = "strn"
	// IdentificationTypeTCKN is the spec value "tckn".
	IdentificationTypeTCKN IdentificationType = "tckn"
	// IdentificationTypeTFN is the spec value "tfn".
	IdentificationTypeTFN IdentificationType = "tfn"
	// IdentificationTypeTIN is the spec value "tin".
	IdentificationTypeTIN IdentificationType = "tin"
	// IdentificationTypeTPIN is the spec value "tpin".
	IdentificationTypeTPIN IdentificationType = "tpin"
	// IdentificationTypeTRN is the spec value "trn".
	IdentificationTypeTRN IdentificationType = "trn"
	// IdentificationTypeUCN is the spec value "ucn".
	IdentificationTypeUCN IdentificationType = "ucn"
	// IdentificationTypeUEN is the spec value "uen".
	IdentificationTypeUEN IdentificationType = "uen"
	// IdentificationTypeUIC is the spec value "uic".
	IdentificationTypeUIC IdentificationType = "uic"
	// IdentificationTypeUID is the spec value "uid".
	IdentificationTypeUID IdentificationType = "uid"
	// IdentificationTypeUSC is the spec value "usc".
	IdentificationTypeUSC IdentificationType = "usc"
	// IdentificationTypeUSTIDNR is the spec value "ust_idnr".
	IdentificationTypeUSTIDNR IdentificationType = "ust_idnr"
	// IdentificationTypeUTR is the spec value "utr".
	IdentificationTypeUTR IdentificationType = "utr"
	// IdentificationTypeVAT is the spec value "vat".
	IdentificationTypeVAT IdentificationType = "vat"
	// IdentificationTypeVKN is the spec value "vkn".
	IdentificationTypeVKN IdentificationType = "vkn"
	// IdentificationTypeVOEN is the spec value "voen".
	IdentificationTypeVOEN IdentificationType = "voen"
	// IdentificationTypeYTunnus is the spec value "y_tunnus".
	IdentificationTypeYTunnus IdentificationType = "y_tunnus"
)
