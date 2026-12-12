package shared_test

import (
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pageSentinel is the hidden item value no page output may contain.
const pageSentinel = "PAGE-SENTINEL"

// loggedItem is a page item that redacts itself: fmt and slog show only ID.
type loggedItem struct {
	ID     string
	Secret string
}

// String returns loggedItem{ID: ...}. It never shows Secret.
func (i loggedItem) String() string { return "loggedItem{ID: " + i.ID + "}" }

// Format writes String for every verb and flag.
func (i loggedItem) Format(state fmt.State, _ rune) { _, _ = io.WriteString(state, i.String()) }

// LogValue returns a slog group of id. It never shows Secret.
func (i loggedItem) LogValue() slog.Value { return slog.GroupValue(slog.String("id", i.ID)) }

// unloggedItem is a page item without LogValue.
type unloggedItem struct {
	Secret string
}

// groupKeys returns the keys of a slog group value, in order.
func groupKeys(t *testing.T, value slog.Value) []string {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("Kind() = %v, want Group", value.Kind())
	}
	var keys []string
	for _, attr := range value.Group() {
		keys = append(keys, attr.Key)
	}
	return keys
}

func TestRedactPage(t *testing.T) {
	page := shared.Page[loggedItem]{Count: 2, Data: []loggedItem{
		{ID: "item_a", Secret: pageSentinel},
		{ID: "item_b", Secret: pageSentinel},
	}}
	values := map[string]any{"value": page, "pointer": &page, "zero": shared.Page[loggedItem]{}}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], pageSentinel); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, so a caller-owned container still leaks there (AR-3).
	nested := struct{ P shared.Page[loggedItem] }{P: page}
	leaking := slices.DeleteFunc(leakingOutputs(nested, pageSentinel), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}

	logValue := page.LogValue()
	if got, want := groupKeys(t, logValue), []string{"count", "data"}; !slices.Equal(got, want) {
		t.Errorf("LogValue() keys = %v, want %v", got, want)
	}
	if got, want := groupKeys(t, logValue.Group()[1].Value), []string{"0", "1"}; !slices.Equal(got, want) {
		t.Errorf("LogValue() data keys = %v, want %v", got, want)
	}
	logged := testkit.RedactionOutputs(page)["slog-json"]
	for _, want := range []string{`"count":2`, "item_a", "item_b"} {
		if !strings.Contains(logged, want) {
			t.Errorf("slog-json = %s, want %s", logged, want)
		}
	}

	plainPage := shared.Page[unloggedItem]{Count: 1, Data: []unloggedItem{{Secret: pageSentinel}}}
	outputs := testkit.RedactionOutputs(plainPage)
	for _, key := range []string{"slog-json", "slog-text"} {
		if testkit.ContainsSecret(outputs[key], pageSentinel) {
			t.Errorf("%s = %s, leaks the item", key, outputs[key])
		}
		if !strings.Contains(outputs[key], "[REDACTED]") {
			t.Errorf("%s = %s, want [REDACTED]", key, outputs[key])
		}
	}
}
