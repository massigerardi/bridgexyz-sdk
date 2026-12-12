package webhook_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// eventVectorT is the t of the openssl vector, in Unix milliseconds.
const eventVectorT = 1767225600000

// eventFromVector returns the Event ConstructEvent decodes from the openssl
// vector, and the raw body it decoded.
func eventFromVector(t *testing.T) (*webhook.Event, []byte) {
	t.Helper()
	vector, body := loadOpenSSLVector(t)
	verifier := newFixedVerifier(t, time.UnixMilli(eventVectorT), loadTestPublicKey(t))
	event, err := verifier.ConstructEvent(vector.Header, body)
	if err != nil {
		t.Fatalf("ConstructEvent(openssl vector) = %v, want nil", err)
	}
	return event, body
}

// eventRawFields decodes body into its top-level raw JSON values.
func eventRawFields(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

func TestConstructEvent(t *testing.T) {
	t.Run("openssl vector", eventTestVector)
	t.Run("verification precedes decoding", eventTestVerifyFirst)
	t.Run("invalid envelopes", eventTestInvalid)
	t.Run("unknown values", eventTestUnknown)
}

func eventTestVector(t *testing.T) {
	event, body := eventFromVector(t)
	checks := []struct{ name, got, want string }{
		{"ID", event.ID, "wh_test_event_0001"},
		{"Type", event.Type, "transfer.updated.status_transitioned"},
		{"Action()", event.Action(), "updated.status_transitioned"},
		{"ObjectID", event.ObjectID, "transfer_test_0001"},
		{"ObjectStatus", event.ObjectStatus, "payment_processed"},
		{"APIVersion", event.APIVersion, "v0"},
		{"DeveloperID", event.DeveloperID, "developer_test_0001"},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %q, want %q", check.name, check.got, check.want)
		}
	}
	if event.Category != webhook.CategoryTransfer {
		t.Errorf("Category = %q, want %q", event.Category, webhook.CategoryTransfer)
	}
	if event.Sequence != 42 {
		t.Errorf("Sequence = %d, want 42", event.Sequence)
	}
	if want := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC); !event.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %v, want %v", event.CreatedAt.Time, want)
	}

	fields := eventRawFields(t, body)
	if !bytes.Equal(event.Object, fields["event_object"]) {
		t.Errorf("Object = %s, want %s", event.Object, fields["event_object"])
	}
	if !bytes.Equal(event.ObjectChanges, fields["event_object_changes"]) {
		t.Errorf("ObjectChanges = %s, want %s", event.ObjectChanges, fields["event_object_changes"])
	}
	for index := range body {
		body[index] = 'x'
	}
	if !bytes.Equal(event.Object, fields["event_object"]) || !bytes.Equal(event.ObjectChanges, fields["event_object_changes"]) {
		t.Error("Object or ObjectChanges changed with the caller's body: they alias it")
	}
}

func eventTestVerifyFirst(t *testing.T) {
	vector, body := loadOpenSSLVector(t)
	key := loadTestPublicKey(t)
	signedAt := time.UnixMilli(eventVectorT)

	event, err := newFixedVerifier(t, signedAt, key).ConstructEvent(vector.Header, []byte("not json"))
	if !errors.Is(err, webhook.ErrBadSignature) || errors.Is(err, webhook.ErrInvalidEvent) || event != nil {
		t.Errorf("ConstructEvent(vector header, non-JSON body) = %v, %v; want nil, ErrBadSignature", event, err)
	}

	event, err = newFixedVerifier(t, signedAt.Add(11*time.Minute), key).ConstructEvent(vector.Header, body)
	if !errors.Is(err, webhook.ErrStaleTimestamp) || event != nil {
		t.Errorf("ConstructEvent(11 minutes late) = %v, %v; want nil, ErrStaleTimestamp", event, err)
	}
}

func eventTestInvalid(t *testing.T) {
	key := generateKey(t)
	verifier := newFixedVerifier(t, time.UnixMilli(eventVectorT), &key.PublicKey)
	timestamp := strconv.FormatInt(eventVectorT, 10)
	for _, body := range []string{`not json`, `[1,2]`, `null`, `{}`, `{"event_id":""}`} {
		t.Run(body, func(t *testing.T) {
			event, err := verifier.ConstructEvent(signHeader(t, key, timestamp, []byte(body)), []byte(body))
			if !errors.Is(err, webhook.ErrInvalidEvent) || event != nil {
				t.Fatalf("ConstructEvent = %v, %v; want nil, ErrInvalidEvent", event, err)
			}
			if strings.Contains(err.Error(), body) {
				t.Errorf("error text %q contains the body", err)
			}
		})
	}
}

func eventTestUnknown(t *testing.T) {
	key := generateKey(t)
	verifier := newFixedVerifier(t, time.UnixMilli(eventVectorT), &key.PublicKey)
	body := []byte(`{"event_id":"wh_test_event_0002","event_category":"brand_new_thing",` +
		`"event_type":"brand_new_thing.exploded","event_object_status":null}`)
	event, err := verifier.ConstructEvent(signHeader(t, key, strconv.FormatInt(eventVectorT, 10), body), body)
	if err != nil {
		t.Fatalf("ConstructEvent(unknown category) = %v, want nil", err)
	}
	if event.Category.IsKnown() {
		t.Errorf("Category %q IsKnown() = true, want false", event.Category)
	}
	if got := event.Action(); got != "exploded" {
		t.Errorf("Action() = %q, want %q", got, "exploded")
	}
	if event.ObjectStatus != "" {
		t.Errorf("ObjectStatus = %q, want empty", event.ObjectStatus)
	}
}

func TestCategory(t *testing.T) {
	known := []webhook.Category{
		webhook.CategoryCustomer, webhook.CategoryKYCLink, webhook.CategoryExternalAccount,
		webhook.CategoryBridgeWalletActivity, webhook.CategoryVirtualAccountActivity,
		webhook.CategoryTransfer, webhook.CategoryLiquidationAddressDrain,
		webhook.CategoryStaticMemoActivity, webhook.CategoryCardAccount,
		webhook.CategoryCardTransaction, webhook.CategoryCardWithdrawal,
		webhook.CategoryPostedCardAccountTransaction, webhook.CategoryRFI,
	}
	if len(known) != 13 {
		t.Fatalf("len(known) = %d, want 13", len(known))
	}
	for _, category := range known {
		if !category.IsKnown() {
			t.Errorf("%q IsKnown() = false, want true", category)
		}
	}
	for _, category := range []webhook.Category{"", "TRANSFER", "external_acccount", "liquidation_address", "virtual_account"} {
		if category.IsKnown() {
			t.Errorf("%q IsKnown() = true, want false", category)
		}
	}
}

func TestAction(t *testing.T) {
	cases := []struct {
		category        webhook.Category
		eventType, want string
	}{
		{"virtual_account.activity", "virtual_account.activity.created", "created"},
		{"transfer", "transfer.updated.status_transitioned", "updated.status_transitioned"},
		{"liquidation_address", "liquidation_address.drain.created", "drain.created"},
		{"transfer", "customer.created", "customer.created"},
		{"transfer", "transfer", "transfer"},
		{"transfer", "transfer.", "transfer."},
		{"", ".created", ".created"},
	}
	for _, testCase := range cases {
		event := &webhook.Event{Category: testCase.category, Type: testCase.eventType}
		if got := event.Action(); got != testCase.want {
			t.Errorf("Action() of (%q, %q) = %q, want %q", testCase.category, testCase.eventType, got, testCase.want)
		}
	}
	var event *webhook.Event
	if got := event.Action(); got != "" {
		t.Errorf("nil Event Action() = %q, want empty", got)
	}
}
