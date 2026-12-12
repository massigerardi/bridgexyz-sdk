package webhook_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// transferProbe stands in for transfers.Transfer, which lands in a later phase.
type transferProbe struct {
	shared.Raw
	ID     string        `json:"id"`
	State  string        `json:"state"`
	Amount shared.Amount `json:"amount"`
}

// decodePlainProbe is a resource type that does not embed shared.Raw.
type decodePlainProbe struct {
	ID string `json:"id"`
}

func TestDecodeObject(t *testing.T) {
	t.Run("openssl vector into transferProbe", decodeTestVector)
	t.Run("RawJSON is attached and copied", decodeTestRawJSON)
	t.Run("types without Raw", decodeTestWithoutRaw)
	t.Run("empty input is an error", decodeTestEmpty)
	t.Run("empty object versus null", decodeTestEmptyObject)
	t.Run("decode failures do not leak bytes", decodeTestFailure)
}

func decodeTestVector(t *testing.T) {
	event, _ := eventFromVector(t)
	transfer, err := webhook.DecodeObject[transferProbe](event)
	if err != nil {
		t.Fatalf("DecodeObject = %v, want nil", err)
	}
	if transfer.ID != "transfer_test_0001" {
		t.Errorf("ID = %q, want %q", transfer.ID, "transfer_test_0001")
	}
	if transfer.State != "payment_processed" {
		t.Errorf("State = %q, want %q", transfer.State, "payment_processed")
	}
	if !transfer.Amount.Equal(decimal.RequireFromString("10.50")) {
		t.Errorf("Amount = %s, want 10.50", transfer.Amount.String())
	}
}

func decodeTestRawJSON(t *testing.T) {
	event, _ := eventFromVector(t)
	original := bytes.Clone(event.Object)
	transfer, err := webhook.DecodeObject[transferProbe](event)
	if err != nil {
		t.Fatalf("DecodeObject = %v, want nil", err)
	}
	raw := transfer.RawJSON()
	if !bytes.Equal(raw, event.Object) {
		t.Fatalf("RawJSON() = %s, want %s", raw, event.Object)
	}
	if !bytes.Contains(raw, []byte("\n")) {
		t.Errorf("RawJSON() = %s, want the vector's whitespace kept", raw)
	}
	raw[0] = 'x'
	if !bytes.Equal(event.Object, original) {
		t.Error("changing RawJSON() changed event.Object: they alias")
	}
	if !bytes.Equal(transfer.RawJSON(), original) {
		t.Error("changing RawJSON() changed the stored bytes: they alias")
	}
}

func decodeTestWithoutRaw(t *testing.T) {
	event, _ := eventFromVector(t)
	plain, err := webhook.DecodeObject[decodePlainProbe](event)
	if err != nil || plain.ID != "transfer_test_0001" {
		t.Errorf("DecodeObject[decodePlainProbe] = %+v, %v; want id transfer_test_0001, nil", plain, err)
	}
	fields, err := webhook.DecodeObject[map[string]any](event)
	if err != nil || fields["id"] != "transfer_test_0001" {
		t.Errorf("DecodeObject[map[string]any] id = %v, %v; want transfer_test_0001, nil", fields["id"], err)
	}
}

func decodeTestEmpty(t *testing.T) {
	cases := []struct {
		name  string
		event *webhook.Event
	}{
		{"nil event", nil},
		{"nil object", &webhook.Event{}},
		{"empty object bytes", &webhook.Event{Object: []byte{}}},
		{"null", &webhook.Event{Object: json.RawMessage(`null`)}},
		{"padded null", &webhook.Event{Object: json.RawMessage("  null\n")}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			transfer, err := webhook.DecodeObject[transferProbe](testCase.event)
			decodeCheckFailure(t, transfer, err)
		})
	}
}

func decodeTestEmptyObject(t *testing.T) {
	transfer, err := webhook.DecodeObject[transferProbe](&webhook.Event{Object: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatalf("DecodeObject({}) = %v, want nil", err)
	}
	if transfer.ID != "" || transfer.State != "" || !transfer.Amount.IsZero() {
		t.Errorf("DecodeObject({}) = %+v, want the zero value", transfer)
	}
	_, err = webhook.DecodeObject[transferProbe](&webhook.Event{Object: json.RawMessage(`null`)})
	if err == nil {
		t.Error("DecodeObject(null) = nil error, want an error")
	}
}

func decodeTestFailure(t *testing.T) {
	for _, object := range []string{`[1]`, `{"id":123,"note":"decode-secret-sentinel"}`} {
		t.Run(object, func(t *testing.T) {
			transfer, err := webhook.DecodeObject[transferProbe](&webhook.Event{Object: json.RawMessage(object)})
			decodeCheckFailure(t, transfer, err)
			for _, leaked := range []string{"[1]", "decode-secret-sentinel"} {
				if strings.Contains(err.Error(), leaked) {
					t.Errorf("error text %q contains %q", err, leaked)
				}
			}
		})
	}
	partial := `{"state":"payment_processed","id":123}`
	transfer, err := webhook.DecodeObject[transferProbe](&webhook.Event{Object: json.RawMessage(partial)})
	decodeCheckFailure(t, transfer, err)
}

// decodeCheckFailure asserts a non-nil bridge: error and a zero transferProbe
// with no RawJSON attached.
func decodeCheckFailure(t *testing.T, transfer transferProbe, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("DecodeObject = nil error, want an error")
	}
	if !strings.HasPrefix(err.Error(), "bridge:") {
		t.Errorf("error text %q does not start with bridge:", err)
	}
	if transfer.ID != "" || transfer.State != "" || !transfer.Amount.IsZero() || transfer.RawJSON() != nil {
		t.Errorf("DecodeObject = %+v, want the zero value", transfer)
	}
}
