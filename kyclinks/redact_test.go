package kyclinks_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// assertRedacted fails if value, pointer or zero leaks any of secrets, or if
// a struct holding value leaks one anywhere but slog-json. slog's JSON
// handler encodes a container without LogValue through json.Marshal, which is
// the unredacted wire format (AGENTS.md Redaction).
func assertRedacted(t *testing.T, value, pointer, zero, nested any, secrets ...string) {
	t.Helper()
	values := map[string]any{"value": value, "pointer": pointer, "zero": zero}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], secrets...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, secrets...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

// assertLogKeys fails unless value is a slog group with exactly keys, in
// order.
func assertLogKeys(t *testing.T, value slog.Value, keys ...string) {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", value.Kind())
	}
	var got []string
	for _, attr := range value.Group() {
		got = append(got, attr.Key)
	}
	if !slices.Equal(got, keys) {
		t.Errorf("LogValue() keys = %v, want %v", got, keys)
	}
}

// assertText fails unless String and GoString both return want.
func assertText(t *testing.T, stringText, goStringText, want string) {
	t.Helper()
	if stringText != want {
		t.Errorf("String() = %q, want %q", stringText, want)
	}
	if goStringText != want {
		t.Errorf("GoString() = %q, want %q", goStringText, want)
	}
}

func TestRedactLink(t *testing.T) {
	link := kyclinks.KYCLink{
		ID:         "kyc_redact",
		Type:       kyclinks.TypeIndividual,
		CustomerID: "cus_redact",
		FullName:   "NAME-SENTINEL",
		Email:      "EMAIL-SENTINEL",
		KYCLinkURL: "KYC-URL-SENTINEL",
		KYCStatus:  shared.KYCStatusNotStarted,
		RejectionReasons: []kyclinks.RejectionReason{
			{DeveloperReason: "DEVELOPER-REASON-SENTINEL", Reason: "REASON-SENTINEL"},
		},
		TosLinkURL: "TOS-URL-SENTINEL",
		TosStatus:  kyclinks.TosStatusPending,
	}
	if !shared.AttachRawJSON(&link, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&link) = false, want true")
	}
	sentinels := []string{
		"NAME-SENTINEL", "EMAIL-SENTINEL", "KYC-URL-SENTINEL", "TOS-URL-SENTINEL",
		"DEVELOPER-REASON-SENTINEL", "REASON-SENTINEL", "RAW-SENTINEL",
	}
	nested := struct{ L kyclinks.KYCLink }{L: link}
	assertRedacted(t, link, &link, kyclinks.KYCLink{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[kyclinks.KYCLink]{Count: 1, Data: []kyclinks.KYCLink{link}}
	pages := map[string]any{"page": page, "page pointer": &page}
	for _, name := range slices.Sorted(maps.Keys(pages)) {
		if leaking := leakingOutputs(pages[name], sentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}

	want := "kyclinks.KYCLink{ID: kyc_redact, CustomerID: cus_redact, Type: individual, KYCStatus: not_started, TosStatus: pending}"
	assertText(t, link.String(), link.GoString(), want)
	assertLogKeys(t, link.LogValue(), "id", "customer_id", "type", "kyc_status", "tos_status")
}

func TestRedactCreateParams(t *testing.T) {
	params := kyclinks.CreateParams{
		Email:                           "EMAIL-SENTINEL",
		Type:                            "TYPE-SENTINEL",
		FullName:                        "NAME-SENTINEL",
		Endorsements:                    []shared.Endorsement{"ENDORSEMENT-SENTINEL"},
		RedirectURI:                     "REDIRECT-SENTINEL",
		TransliteratedFirstName:         "FIRST-SENTINEL",
		TransliteratedMiddleName:        "MIDDLE-SENTINEL",
		TransliteratedLastName:          "LAST-SENTINEL",
		TransliteratedBusinessLegalName: "BUSINESS-SENTINEL",
	}
	nested := struct{ P kyclinks.CreateParams }{P: params}
	assertRedacted(t, params, &params, kyclinks.CreateParams{}, nested,
		"EMAIL-SENTINEL", "TYPE-SENTINEL", "NAME-SENTINEL", "ENDORSEMENT-SENTINEL", "REDIRECT-SENTINEL",
		"FIRST-SENTINEL", "MIDDLE-SENTINEL", "LAST-SENTINEL", "BUSINESS-SENTINEL")

	want := "kyclinks.CreateParams{[REDACTED]}"
	assertText(t, params.String(), params.GoString(), want)
	if got := params.LogValue(); got.Kind() != slog.KindString || got.String() != want {
		t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), want)
	}
}

func TestRedactRejectionReason(t *testing.T) {
	reason := kyclinks.RejectionReason{DeveloperReason: "DEVELOPER-REASON-SENTINEL", Reason: "REASON-SENTINEL"}
	nested := struct{ R kyclinks.RejectionReason }{R: reason}
	assertRedacted(t, reason, &reason, kyclinks.RejectionReason{}, nested,
		"DEVELOPER-REASON-SENTINEL", "REASON-SENTINEL")

	want := "kyclinks.RejectionReason{[REDACTED]}"
	assertText(t, reason.String(), reason.GoString(), want)
	if got := reason.LogValue(); got.Kind() != slog.KindString || got.String() != want {
		t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), want)
	}
}

func TestRedactListParams(t *testing.T) {
	params := kyclinks.ListParams{
		CursorParams: shared.CursorParams{Limit: 5, StartingAfter: "cus_cursor"},
		CustomerID:   "cus_filter",
		Email:        "EMAIL-SENTINEL",
	}
	nested := struct{ P kyclinks.ListParams }{P: params}
	assertRedacted(t, params, &params, kyclinks.ListParams{}, nested, "EMAIL-SENTINEL")

	want := "kyclinks.ListParams{[REDACTED]}"
	assertText(t, params.String(), params.GoString(), want)
	if got := fmt.Sprint(params); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", params); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
	if got := params.LogValue(); got.Kind() != slog.KindString || got.String() != want {
		t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), want)
	}
}
