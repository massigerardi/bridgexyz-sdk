package shared_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// identitySentinels are the field values no formatted output may contain.
var identitySentinels = []string{
	"NUMBER-SENTINEL", "INFO-DESCRIPTION-SENTINEL", "FRONT-SENTINEL", "BACK-SENTINEL",
	"ISSUER-SENTINEL", "FILE-SENTINEL", "DOCUMENT-DESCRIPTION-SENTINEL",
	"COUNTRY-SENTINEL", "CITY-SENTINEL",
}

func TestRedactIdentityTypes(t *testing.T) {
	information := shared.IdentifyingInformation{
		Type:           shared.IdentificationTypePassport,
		IssuingCountry: identitySentinels[4],
		Number:         identitySentinels[0],
		Description:    identitySentinels[1],
		ImageFront:     identitySentinels[2],
		ImageBack:      identitySentinels[3],
	}
	document := shared.Document{
		Purposes:    []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress},
		File:        identitySentinels[5],
		Description: identitySentinels[6],
	}
	placeOfBirth := shared.PlaceOfBirth{Country: identitySentinels[7], City: identitySentinels[8]}
	values := map[string]any{
		"information value":      information,
		"information pointer":    &information,
		"information zero":       shared.IdentifyingInformation{},
		"document value":         document,
		"document pointer":       &document,
		"document zero":          shared.Document{},
		"place of birth value":   placeOfBirth,
		"place of birth pointer": &placeOfBirth,
		"place of birth zero":    shared.PlaceOfBirth{},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], identitySentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which is the wire format, so a container must implement
	// its own LogValue (Address precedent).
	containers := map[string]any{
		"information container":    struct{ Information shared.IdentifyingInformation }{Information: information},
		"information slice":        []shared.IdentifyingInformation{information},
		"document container":       struct{ Document shared.Document }{Document: document},
		"document slice":           []shared.Document{document},
		"place of birth container": struct{ PlaceOfBirth shared.PlaceOfBirth }{PlaceOfBirth: placeOfBirth},
		"place of birth slice":     []shared.PlaceOfBirth{placeOfBirth},
	}
	for _, name := range slices.Sorted(maps.Keys(containers)) {
		leaking := slices.DeleteFunc(leakingOutputs(containers[name], identitySentinels...), func(key string) bool { return key == "slog-json" })
		if len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
}

func TestRedactIdentityTypesZeroText(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{shared.IdentifyingInformation{}, "shared.IdentifyingInformation{[REDACTED]}"},
		{shared.Document{}, "shared.Document{[REDACTED]}"},
		{shared.PlaceOfBirth{}, "shared.PlaceOfBirth{[REDACTED]}"},
	}
	for _, test := range tests {
		if got := fmt.Sprint(test.value); got != test.want {
			t.Errorf("fmt.Sprint = %q, want %q", got, test.want)
		}
	}
}
