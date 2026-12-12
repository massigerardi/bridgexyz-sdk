package shared_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestIdentityEncode(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{
			name: "identifying information",
			value: shared.IdentifyingInformation{
				Type:           shared.IdentificationTypePassport,
				IssuingCountry: "USA",
				Number:         "N1",
				Expiration:     shared.Date{Time: time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC)},
				ImageFront:     "data:image/png;base64,AAA",
			},
			want: `{"type":"passport","issuing_country":"USA","number":"N1","expiration":"2030-01-02","image_front":"data:image/png;base64,AAA"}`,
		},
		{
			name: "identifying information with every field",
			value: shared.IdentifyingInformation{
				Type:           shared.IdentificationTypeOther,
				IssuingCountry: "DEU",
				Number:         "N2",
				Description:    "residence card",
				Expiration:     shared.Date{Time: time.Date(2031, 5, 6, 0, 0, 0, 0, time.UTC)},
				ImageFront:     "data:image/png;base64,AAA",
				ImageBack:      "data:image/png;base64,BBB",
			},
			want: `{"type":"other","issuing_country":"DEU","number":"N2","description":"residence card","expiration":"2031-05-06","image_front":"data:image/png;base64,AAA","image_back":"data:image/png;base64,BBB"}`,
		},
		{
			name:  "identifying information with required fields only",
			value: shared.IdentifyingInformation{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA"},
			want:  `{"type":"ssn","issuing_country":"USA"}`,
		},
		{
			name:  "document",
			value: shared.Document{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: "data:application/pdf;base64,AAA"},
			want:  `{"purposes":["proof_of_address"],"file":"data:application/pdf;base64,AAA"}`,
		},
		{
			name: "document with description",
			value: shared.Document{
				Purposes:    []shared.DocumentPurpose{shared.DocumentPurposeOther, shared.DocumentPurposeAMLComfortLetter},
				File:        "data:application/pdf;base64,AAA",
				Description: "letter",
			},
			want: `{"purposes":["other","aml_comfort_letter"],"file":"data:application/pdf;base64,AAA","description":"letter"}`,
		},
		{
			name:  "place of birth",
			value: shared.PlaceOfBirth{Country: "DEU"},
			want:  `{"country":"DEU"}`,
		},
		{
			name:  "place of birth with city",
			value: shared.PlaceOfBirth{Country: "DEU", City: "Berlin"},
			want:  `{"country":"DEU","city":"Berlin"}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := json.Marshal(test.value)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if got, want := decodeAny(t, encoded), decodeAny(t, []byte(test.want)); !reflect.DeepEqual(got, want) {
				t.Errorf("Marshal = %s, want %s", encoded, test.want)
			}
		})
	}
}

// decodeAny decodes data into an any for order-independent comparison.
func decodeAny(t *testing.T, data []byte) any {
	t.Helper()
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal(%s): %v", data, err)
	}
	return decoded
}

// invalidValue is put in every invalid part; no error text may contain it.
const invalidValue = "QQQQ"

type validator interface {
	Validate(field string) error
}

func TestIdentityValidate(t *testing.T) {
	validFile := "data:application/pdf;base64,AAA"
	tests := []struct {
		name      string
		value     validator
		wantField string
	}{
		{"identifying information valid", shared.IdentifyingInformation{Type: shared.IdentificationTypePassport, IssuingCountry: "USA"}, ""},
		{"identifying information unknown type", shared.IdentifyingInformation{Type: "zzz_new_type", IssuingCountry: "USA"}, ""},
		{"identifying information blank type", shared.IdentifyingInformation{Type: " ", IssuingCountry: "USA", Number: invalidValue}, "item.type"},
		{"identifying information missing type", shared.IdentifyingInformation{IssuingCountry: "USA"}, "item.type"},
		{"identifying information blank country", shared.IdentifyingInformation{Type: shared.IdentificationTypeSSN, IssuingCountry: "  "}, "item.issuing_country"},
		{"identifying information malformed country", shared.IdentifyingInformation{Type: shared.IdentificationTypeSSN, IssuingCountry: invalidValue}, "item.issuing_country"},
		{"identifying information lower-case country", shared.IdentifyingInformation{Type: shared.IdentificationTypeSSN, IssuingCountry: "usa"}, "item.issuing_country"},
		{"document valid", shared.Document{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: validFile}, ""},
		{"document unknown purpose", shared.Document{Purposes: []shared.DocumentPurpose{"zzz_new_purpose"}, File: validFile}, ""},
		{"document no purposes", shared.Document{File: validFile}, "item.purposes"},
		{"document empty purposes", shared.Document{Purposes: []shared.DocumentPurpose{}, File: validFile}, "item.purposes"},
		{"document blank purpose", shared.Document{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress, " "}, File: validFile}, "item.purposes"},
		{"document blank file", shared.Document{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}, File: " ", Description: invalidValue}, "item.file"},
		{"place of birth valid", shared.PlaceOfBirth{Country: "DEU"}, ""},
		{"place of birth blank country", shared.PlaceOfBirth{City: invalidValue}, "item.country"},
		{"place of birth malformed country", shared.PlaceOfBirth{Country: invalidValue}, "item.country"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.value.Validate("item")
			if test.wantField == "" {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}
			validationErr, ok := errors.AsType[*shared.ValidationError](err)
			if !ok {
				t.Fatalf("Validate = %v, want *shared.ValidationError", err)
			}
			if validationErr.Field != test.wantField {
				t.Errorf("Field = %q, want %q", validationErr.Field, test.wantField)
			}
			if strings.Contains(err.Error(), invalidValue) {
				t.Errorf("error %q contains the invalid value", err)
			}
		})
	}
}

func TestIsCountryCode(t *testing.T) {
	tests := []struct {
		code string
		want bool
	}{
		{"USA", true},
		{"DEU", true},
		{"usa", false},
		{"US", false},
		{"USAA", false},
		{"", false},
		{"U1A", false},
		{"ÜSA", false},
	}
	for _, test := range tests {
		if got := shared.IsCountryCode(test.code); got != test.want {
			t.Errorf("IsCountryCode(%q) = %v, want %v", test.code, got, test.want)
		}
	}
}
