package shared_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/massigerardi/bridge-sdk/shared"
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

// addressSentinels are the field values no formatted output may contain.
var addressSentinels = []string{"STREET-SENTINEL", "CITY-SENTINEL", "PC-SENTINEL"}

func sentinelAddress() shared.Address {
	return shared.Address{StreetLine1: addressSentinels[0], City: addressSentinels[1], PostalCode: addressSentinels[2], Country: "USA"}
}

func TestAddressRedactionVerbs(t *testing.T) {
	address := sentinelAddress()
	nested := struct{ Home shared.Address }{Home: address}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		t.Run(verb, func(t *testing.T) {
			outputs := map[string]string{
				"value":   fmt.Sprintf(verb, address),
				"pointer": fmt.Sprintf(verb, &address),
				"nested":  fmt.Sprintf(verb, nested),
			}
			for shape, output := range outputs {
				assertAddressRedacted(t, shape, output)
			}
			if got, want := outputs["value"], "shared.Address{[REDACTED]}"; got != want {
				t.Errorf("value = %q, want %q", got, want)
			}
		})
	}
	if got, want := address.String(), "shared.Address{[REDACTED]}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestAddressRedactionSlog(t *testing.T) {
	address := sentinelAddress()
	t.Run("text", func(t *testing.T) {
		var output bytes.Buffer
		nested := struct{ Home shared.Address }{Home: address}
		slog.New(slog.NewTextHandler(&output, nil)).Info("customer", "address", address, "pointer", &address, "nested", nested)
		assertAddressRedacted(t, "text", output.String())
	})
	t.Run("json", func(t *testing.T) {
		var output bytes.Buffer
		slog.New(slog.NewJSONHandler(&output, nil)).Info("customer", "address", address, "pointer", &address)
		assertAddressRedacted(t, "json", output.String())
	})
}

func assertAddressRedacted(t *testing.T, label, output string) {
	t.Helper()
	for _, sentinel := range addressSentinels {
		if addressLeaks(output, sentinel) {
			t.Errorf("%s output leaks %s: %s", label, sentinel, output)
		}
	}
}

// addressLeaks reports whether output holds sentinel as text, as lowercase
// hex or as space-separated decimal bytes.
func addressLeaks(output, sentinel string) bool {
	decimals := make([]string, len(sentinel))
	for index := range len(sentinel) {
		decimals[index] = strconv.Itoa(int(sentinel[index]))
	}
	return strings.Contains(output, sentinel) ||
		strings.Contains(output, hex.EncodeToString([]byte(sentinel))) ||
		strings.Contains(output, strings.Join(decimals, " "))
}
