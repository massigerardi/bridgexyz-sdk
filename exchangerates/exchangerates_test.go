package exchangerates_test

import (
	"errors"
	"maps"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/exchangerates"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	routeGet       = "GET /exchange_rates"
	sandboxFixture = "sandbox/exchangerates/get_usd_mxn.json"
	specFixture    = "spec/exchangerates/get.json"
	rawSentinel    = "RAW-SENTINEL"
)

// newService returns a Service backed by a fake server serving route for GET
// /exchange_rates, and the server.
func newService(t *testing.T, route fakeserver.Route) (*exchangerates.Service, *fakeserver.Server) {
	t.Helper()
	server := fakeserver.New(t, map[string]fakeserver.Route{routeGet: route})
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return exchangerates.NewService(client), server
}

// assertAmount fails unless got equals the decimal want.
func assertAmount(t *testing.T, name string, got shared.Amount, want string) {
	t.Helper()
	if !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%s = %s, want %s", name, got, want)
	}
}

// assertTime fails unless got is the instant want in RFC 3339.
func assertTime(t *testing.T, got shared.Timestamp, want string) {
	t.Helper()
	wantTime, err := time.Parse(time.RFC3339Nano, want)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(wantTime) {
		t.Errorf("UpdatedAt = %s, want %s", got.Time, want)
	}
}

// assertOneRequest fails unless server recorded exactly one keyless GET
// /exchange_rates with rawQuery.
func assertOneRequest(t *testing.T, server *fakeserver.Server, rawQuery string) {
	t.Helper()
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	got := recorded[0]
	if got.Method != http.MethodGet || got.Path != "/exchange_rates" {
		t.Errorf("request = %s %s, want GET /exchange_rates", got.Method, got.Path)
	}
	if got.RawQuery != rawQuery {
		t.Errorf("RawQuery = %q, want %q", got.RawQuery, rawQuery)
	}
	if values := got.Header.Values("Idempotency-Key"); len(values) > 0 {
		t.Errorf("Idempotency-Key present on a GET: %d values", len(values))
	}
}

func TestGet_SandboxFixture(t *testing.T) {
	service, server := newService(t, fakeserver.Route{Status: 200, Fixture: sandboxFixture})

	rate, err := service.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertOneRequest(t, server, "from=usd&to=mxn")
	assertAmount(t, "MidmarketRate", rate.MidmarketRate, "20.00025")
	assertAmount(t, "BuyRate", rate.BuyRate, "20.100251")
	assertAmount(t, "SellRate", rate.SellRate, "19.900249")
	assertTime(t, rate.UpdatedAt, "2026-10-27T05:41:54.805Z")

	fixture, err := os.ReadFile(testkit.Path(t, "testdata", sandboxFixture))
	if err != nil {
		t.Fatal(err)
	}
	if got := rate.RawJSON(); string(got) != string(fixture) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", got, fixture)
	}
}

func TestGet_SpecFixture(t *testing.T) {
	service, server := newService(t, fakeserver.Route{Status: 200, Fixture: specFixture})

	rate, err := service.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyEUR)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertOneRequest(t, server, "from=usd&to=eur")
	assertAmount(t, "MidmarketRate", rate.MidmarketRate, "0.93425")
	assertAmount(t, "BuyRate", rate.BuyRate, "0.9389")
	assertAmount(t, "SellRate", rate.SellRate, "0.9296")
	assertTime(t, rate.UpdatedAt, "2026-01-15T12:00:00Z")
}

func TestGet_KeepsPrecision(t *testing.T) {
	service, _ := newService(t, fakeserver.Route{Status: 200, Fixture: sandboxFixture})

	rate, err := service.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := rate.BuyRate.String(); got != "20.100251" {
		t.Errorf("BuyRate.String() = %q, want %q", got, "20.100251")
	}
}

func TestGet_BlankCurrencyIsRefusedLocally(t *testing.T) {
	cases := map[string]struct {
		from, to  shared.Currency
		wantField string
	}{
		"empty from": {from: "", to: shared.CurrencyMXN, wantField: "from"},
		"space from": {from: " ", to: shared.CurrencyMXN, wantField: "from"},
		"empty to":   {from: shared.CurrencyUSD, to: "", wantField: "to"},
		"both empty": {from: "", to: "", wantField: "from"},
	}
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		testCase := cases[name]
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, fakeserver.Route{Status: 200, Fixture: sandboxFixture})

			rate, err := service.Get(t.Context(), testCase.from, testCase.to)
			if rate != nil {
				t.Errorf("rate = %+v, want nil", rate)
			}
			validation, ok := errors.AsType[*shared.ValidationError](err)
			if !ok {
				t.Fatalf("err = %v, want *shared.ValidationError", err)
			}
			if validation.Field != testCase.wantField {
				t.Errorf("Field = %q, want %q", validation.Field, testCase.wantField)
			}
			if recorded := server.Recorded(); len(recorded) != 0 {
				t.Errorf("recorded %d requests, want 0", len(recorded))
			}
		})
	}
}

func TestGet_SendsUnknownCurrencyUnchanged(t *testing.T) {
	service, server := newService(t, fakeserver.Route{Status: 200, Fixture: sandboxFixture})

	if _, err := service.Get(t.Context(), shared.CurrencyUSD, "zzz"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertOneRequest(t, server, "from=usd&to=zzz")
}

func TestGet_Unauthorized(t *testing.T) {
	service, _ := newService(t, fakeserver.Route{Status: 401, Fixture: "errors/401_not_allowed.json"})

	rate, err := service.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if rate != nil {
		t.Errorf("rate = %+v, want nil", rate)
	}
	if !shared.IsUnauthorized(err) {
		t.Errorf("IsUnauthorized(%v) = false, want true", err)
	}
}

func TestRedactRate_RawNeverPrints(t *testing.T) {
	var rate exchangerates.Rate
	body := []byte(`{"midmarket_rate":"1.5","unmodelled":"` + rawSentinel + `"}`)
	if !shared.AttachRawJSON(&rate, body) {
		t.Fatal("AttachRawJSON(&rate) = false, want true")
	}
	values := map[string]any{
		"value":   rate,
		"pointer": &rate,
		"nested":  struct{ Rate exchangerates.Rate }{Rate: rate},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		outputs := testkit.RedactionOutputs(values[name])
		for _, key := range slices.Sorted(maps.Keys(outputs)) {
			if testkit.ContainsSecret(outputs[key], rawSentinel) {
				t.Errorf("%s prints the raw bytes under %s", name, key)
			}
		}
	}
}
