package externalaccounts

// ColombianBankCode is the code of a Colombian bank, such as "1007"
// (Bancolombia). It is an open set: unknown values are sent unchanged, and
// IsKnown reports whether the value is in the spec schema ColombianBankCode.
// The SDK names no constants; the spec's description lists the bank behind
// each code.
type ColombianBankCode string

// colombianBankCodes holds the 50 values of the spec schema
// ColombianBankCode.
var colombianBankCodes = map[ColombianBankCode]struct{}{
	"1001": {},
	"1002": {},
	"1006": {},
	"1007": {},
	"1009": {},
	"1012": {},
	"1013": {},
	"1019": {},
	"1023": {},
	"1032": {},
	"1040": {},
	"1047": {},
	"1051": {},
	"1052": {},
	"1053": {},
	"1059": {},
	"1060": {},
	"1061": {},
	"1062": {},
	"1063": {},
	"1065": {},
	"1066": {},
	"1067": {},
	"1069": {},
	"1070": {},
	"1071": {},
	"1097": {},
	"1121": {},
	"1283": {},
	"1286": {},
	"1289": {},
	"1292": {},
	"1303": {},
	"1370": {},
	"1507": {},
	"1551": {},
	"1558": {},
	"1637": {},
	"1801": {},
	"1802": {},
	"1803": {},
	"1804": {},
	"1805": {},
	"1808": {},
	"1809": {},
	"1811": {},
	"1812": {},
	"1814": {},
	"1815": {},
	"1816": {},
}

// IsKnown reports whether c is one of the spec's ColombianBankCode values.
func (c ColombianBankCode) IsKnown() bool {
	_, known := colombianBankCodes[c]
	return known
}
