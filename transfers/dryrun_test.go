package transfers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

const (
	dryRunFixture      = "sandbox/transfers/dry_run.json"
	dryRunValidFixture = "spec/transfers/dry_run_valid.json"
)

// dryRunRoutes serves fixture on POST /transfers with status.
func dryRunRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: status, Fixture: fixture}}
}

func TestDryRun(t *testing.T) {
	service, server := newService(t, dryRunRoutes(200, dryRunFixture))

	result, err := service.DryRun(t.Context(), walletToAddressParams(), "key-dry")
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-dry")
	wantBody := strings.TrimSuffix(walletToAddressFields, "}") + `,"dry_run":true}`
	if string(got.Body) != wantBody {
		t.Errorf("body = %s, want exactly %s", got.Body, wantBody)
	}

	if result.State != transfers.DryRunStateValid || !result.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and known", result.State, result.State.IsKnown(), transfers.DryRunStateValid)
	}
	if len(result.Notes) != 0 {
		t.Errorf("Notes = %q, want empty", result.Notes)
	}
	if want := fixtureBytes(t, dryRunFixture); !bytes.Equal(result.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", result.RawJSON(), want)
	}
}

func TestDryRunSpecExample(t *testing.T) {
	service, _ := newService(t, dryRunRoutes(201, dryRunValidFixture))

	result, err := service.DryRun(t.Context(), walletToAddressParams(), "key-dry-spec")
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	if result.State != transfers.DryRunStateValid {
		t.Errorf("State = %q, want %q", result.State, transfers.DryRunStateValid)
	}
	if want := []string{"This is a valid transfer route"}; !slices.Equal(result.Notes, want) {
		t.Errorf("Notes = %q, want %q", result.Notes, want)
	}
}

func TestDryRunLeavesParamsUnchanged(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))
	params := walletToAddressParams()
	params.DeveloperFeePercent = newAmount("1.5")
	params.Destination.Amount = newAmount("1.20")
	params.Features = &transfers.Features{FlexibleAmount: new(false)}
	params.ReturnInstructions = &transfers.ReturnInstructions{Address: "return_1", Memo: "return memo"}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}

	if _, err := service.DryRun(t.Context(), params, "key-dry-first"); err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	if _, err := service.Create(t.Context(), params, "key-create-after"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	if want := strings.TrimSuffix(string(before), "}") + `,"dry_run":true}`; string(recorded[0].Body) != want {
		t.Errorf("DryRun body = %s, want exactly %s", recorded[0].Body, want)
	}
	createBody := recorded[1].Body
	if !bytes.Equal(createBody, before) {
		t.Errorf("Create body = %s, want exactly %s", createBody, before)
	}
	if bytes.Contains(createBody, []byte("dry_run")) {
		t.Errorf("Create body = %s, want no dry_run key", createBody)
	}
}

func TestDryRunRefusesBeforeIO(t *testing.T) {
	t.Run("blank on_behalf_of", func(t *testing.T) {
		service, server := newService(t, map[string]fakeserver.Route{})
		params := walletToAddressParams()
		params.OnBehalfOf = " "

		result, err := service.DryRun(t.Context(), params, "key-refused")
		if result != nil {
			t.Errorf("result = %v, want nil", result)
		}
		assertValidation(t, err, "on_behalf_of")
		assertNoRequests(t, server)
	})
	t.Run("blank key", func(t *testing.T) {
		service, server := newService(t, map[string]fakeserver.Route{})

		result, err := service.DryRun(t.Context(), walletToAddressParams(), " ")
		if result != nil {
			t.Errorf("result = %v, want nil", result)
		}
		if !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
			t.Errorf("err = %v, want shared.ErrIdempotencyKeyRequired", err)
		}
		assertNoRequests(t, server)
	})
}

func TestDryRunErrorStatus(t *testing.T) {
	service, server := newService(t, dryRunRoutes(404, "errors/404_not_found.json"))

	result, err := service.DryRun(t.Context(), walletToAddressParams(), "key-dry-404")
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	assertIdempotencyKey(t, onlyRequest(t, server), "key-dry-404")
}

func TestDryRunStateIsKnown(t *testing.T) {
	for _, state := range []transfers.DryRunState{transfers.DryRunStateValid, transfers.DryRunStateInvalid} {
		if !state.IsKnown() {
			t.Errorf("%q.IsKnown() = false, want true", state)
		}
	}
	for _, state := range []transfers.DryRunState{"", "pending"} {
		if state.IsKnown() {
			t.Errorf("%q.IsKnown() = true, want false", state)
		}
	}
}
