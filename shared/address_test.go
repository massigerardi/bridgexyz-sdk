package shared_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestAddressDecode(t *testing.T) {
	tests := []struct {
		name string
		body string
		want shared.Address
	}{
		{
			name: "rfi response subdivision",
			body: `{"street_line_1":"123 Main St","street_line_2":"Apt 4B","city":"San Francisco","subdivision":"CA","postal_code":"94105","country":"USA"}`,
			want: shared.Address{StreetLine1: "123 Main St", StreetLine2: "Apt 4B", City: "San Francisco", Subdivision: "CA", PostalCode: "94105", Country: "USA"},
		},
		{
			name: "external account state",
			body: `{"street_line_1":"123 Main St","city":"San Francisco","state":"CA","postal_code":"94102","country":"USA"}`,
			want: shared.Address{StreetLine1: "123 Main St", City: "San Francisco", State: "CA", PostalCode: "94102", Country: "USA"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got shared.Address
			if err := json.Unmarshal([]byte(test.body), &got); err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("decoded fields differ from %s", test.body)
			}
		})
	}
}

func TestAddressEncodeOmitsEmptyOptionals(t *testing.T) {
	encoded, err := json.Marshal(shared.Address{StreetLine1: "1 Main St", City: "Austin", Country: "USA"})
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]any
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"street_line_1": "1 Main St", "city": "Austin", "country": "USA"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("encoded = %s, want only street_line_1, city and country", encoded)
	}
}
