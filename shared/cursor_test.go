package shared_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestCursorParamsValidate(t *testing.T) {
	tests := []struct {
		name      string
		params    shared.CursorParams
		wantField string
	}{
		{name: "limit unset", params: shared.CursorParams{Limit: 0}},
		{name: "limit 1", params: shared.CursorParams{Limit: 1}},
		{name: "limit 100", params: shared.CursorParams{Limit: 100}},
		{name: "limit -1", params: shared.CursorParams{Limit: -1}, wantField: "limit"},
		{name: "limit 101", params: shared.CursorParams{Limit: 101}, wantField: "limit"},
		{name: "starting_after alone", params: shared.CursorParams{StartingAfter: "id_a"}},
		{name: "ending_before alone", params: shared.CursorParams{EndingBefore: "id_b"}},
		{name: "both cursors", params: shared.CursorParams{StartingAfter: "id_a", EndingBefore: "id_b"}, wantField: "starting_after"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.params.Validate()
			if test.wantField == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			validation, ok := errors.AsType[*shared.ValidationError](err)
			if !ok {
				t.Fatalf("Validate() = %v, want *shared.ValidationError", err)
			}
			if validation.Field != test.wantField {
				t.Errorf("Field = %q, want %q", validation.Field, test.wantField)
			}
			if !shared.IsValidation(err) {
				t.Error("IsValidation(err) = false, want true")
			}
			if strings.Contains(err.Error(), "id_a") || strings.Contains(err.Error(), "id_b") || strings.Contains(err.Error(), "-1") || strings.Contains(err.Error(), "101") {
				t.Errorf("Error() = %q echoes the input", err.Error())
			}
		})
	}
}
