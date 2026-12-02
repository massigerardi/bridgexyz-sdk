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

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridge-sdk/shared"
)

// rawSentinel sits in an unmodelled key, so it reaches the probe only through
// its raw bytes.
const rawSentinel = "RAW-SENTINEL"

// rawBody is a response body with two modelled keys and one unmodelled key.
const rawBody = `{"midmarket_rate":"20.00025","note":"n","extra":"` + rawSentinel + `"}`

// rawProbe is a top-level response type that embeds shared.Raw.
type rawProbe struct {
	shared.Raw
	Midmarket shared.Amount `json:"midmarket_rate"`
	Note      string        `json:"note"`
}

// rawDecodedProbe decodes rawBody and attaches its bytes, as the transport
// does.
func rawDecodedProbe(t *testing.T) rawProbe {
	t.Helper()
	var probe rawProbe
	if err := json.Unmarshal([]byte(rawBody), &probe); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !shared.AttachRawJSON(&probe, []byte(rawBody)) {
		t.Fatal("AttachRawJSON(&probe) = false, want true")
	}
	return probe
}

func TestRawDecodingUnchanged(t *testing.T) {
	probe := rawDecodedProbe(t)
	if !probe.Midmarket.Equal(decimal.RequireFromString("20.00025")) {
		t.Errorf("Midmarket = %s, want 20.00025", probe.Midmarket)
	}
	if probe.Note != "n" {
		t.Errorf("Note = %q, want n", probe.Note)
	}
	if printed := fmt.Sprintf("%+v", probe); !strings.Contains(printed, "n") || !strings.Contains(printed, "20.00025") {
		t.Errorf("%%+v = %s, want the modelled field values", printed)
	}
	if got := probe.RawJSON(); string(got) != rawBody {
		t.Errorf("RawJSON() = %s, want %s", got, rawBody)
	}
}

func TestRawNoPrintingLeak(t *testing.T) {
	probe := rawDecodedProbe(t)
	nested := struct{ Rate rawProbe }{Rate: probe}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		t.Run(verb, func(t *testing.T) {
			outputs := map[string]string{
				"value":   fmt.Sprintf(verb, probe),
				"pointer": fmt.Sprintf(verb, &probe),
				"nested":  fmt.Sprintf(verb, nested),
			}
			for shape, output := range outputs {
				if rawLeaks(output) {
					t.Errorf("%s output leaks the raw bytes: %s", shape, output)
				}
			}
		})
	}
	t.Run("slog text", func(t *testing.T) {
		var output bytes.Buffer
		slog.New(slog.NewTextHandler(&output, nil)).Info("rate", "rate", probe, "pointer", &probe, "nested", nested)
		if rawLeaks(output.String()) {
			t.Errorf("slog text leaks the raw bytes: %s", output.String())
		}
	})
	t.Run("slog json", func(t *testing.T) {
		var output bytes.Buffer
		slog.New(slog.NewJSONHandler(&output, nil)).Info("rate", "rate", probe, "pointer", &probe, "nested", nested)
		if rawLeaks(output.String()) {
			t.Errorf("slog json leaks the raw bytes: %s", output.String())
		}
	})
}

func TestRawMarshalOmitsRawBytes(t *testing.T) {
	probe := rawDecodedProbe(t)
	encoded, err := json.Marshal(probe)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if rawLeaks(string(encoded)) {
		t.Errorf("Marshal = %s, leaks the raw bytes", encoded)
	}
	var keys map[string]any
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	want := map[string]any{"midmarket_rate": "20.00025", "note": "n"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("Marshal = %s, want only midmarket_rate and note", encoded)
	}
}

func TestRawCopySemantics(t *testing.T) {
	input := []byte(rawBody)
	var probe rawProbe
	shared.AttachRawJSON(&probe, input)
	first := probe.RawJSON()
	if string(first) != rawBody {
		t.Fatalf("RawJSON() = %s, want %s", first, rawBody)
	}
	for index := range first {
		first[index] = 'X'
	}
	if got := probe.RawJSON(); string(got) != rawBody {
		t.Errorf("after mutating the returned slice, RawJSON() = %s, want %s", got, rawBody)
	}
	for index := range input {
		input[index] = 'Y'
	}
	if got := probe.RawJSON(); string(got) != rawBody {
		t.Errorf("after mutating the input slice, RawJSON() = %s, want %s", got, rawBody)
	}
	if got := (rawProbe{}).RawJSON(); got != nil {
		t.Errorf("zero value RawJSON() = %q, want nil", got)
	}
}

func TestRawAttachResult(t *testing.T) {
	data := []byte(rawBody)
	tests := []struct {
		name   string
		target any
		want   bool
	}{
		{"pointer to embedder", &rawProbe{}, true},
		{"plain struct pointer", &struct{ A int }{}, false},
		{"nil", nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := shared.AttachRawJSON(test.target, data); got != test.want {
				t.Errorf("AttachRawJSON = %v, want %v", got, test.want)
			}
		})
	}
}

// rawLeaks reports whether output holds rawSentinel as text, as lowercase hex
// or as space-separated decimal bytes.
func rawLeaks(output string) bool {
	decimals := make([]string, len(rawSentinel))
	for index := range len(rawSentinel) {
		decimals[index] = strconv.Itoa(int(rawSentinel[index]))
	}
	return strings.Contains(output, rawSentinel) ||
		strings.Contains(output, hex.EncodeToString([]byte(rawSentinel))) ||
		strings.Contains(output, strings.Join(decimals, " "))
}
