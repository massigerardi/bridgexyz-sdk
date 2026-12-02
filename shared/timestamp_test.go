package shared

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestTimestampUnmarshal(t *testing.T) {
	// 1761543714805 ms is 2025-10-27T05:41:54.805Z.
	millisecondsInstant := time.Date(2025, 10, 27, 5, 41, 54, 805000000, time.UTC)
	valid := []struct {
		input string
		want  time.Time
	}{
		{input: `"2025-10-27T05:41:54.805Z"`, want: millisecondsInstant},
		{input: `1761543714805`, want: millisecondsInstant},
		{input: `"1761543714805"`, want: millisecondsInstant},
		{input: `"2026-10-27T05:41:54.805Z"`, want: time.Date(2026, 10, 27, 5, 41, 54, 805000000, time.UTC)},
		{input: `"2026-10-27T05:41:54Z"`, want: time.Date(2026, 10, 27, 5, 41, 54, 0, time.UTC)},
	}
	for _, test := range valid {
		var timestamp Timestamp
		if err := json.Unmarshal([]byte(test.input), &timestamp); err != nil {
			t.Fatalf("Unmarshal(%s): %v", test.input, err)
		}
		if !timestamp.Equal(test.want) {
			t.Errorf("Unmarshal(%s) = %v, want %v", test.input, timestamp.Time, test.want)
		}
	}

	timestamp := Timestamp{time.Now()}
	if err := json.Unmarshal([]byte(`null`), &timestamp); err != nil {
		t.Fatalf("Unmarshal(null): %v", err)
	}
	if !timestamp.IsZero() {
		t.Errorf("Unmarshal(null) = %v, want zero", timestamp.Time)
	}

	for _, input := range []string{`""`, `"yesterday"`} {
		var timestamp Timestamp
		err := json.Unmarshal([]byte(input), &timestamp)
		if err == nil {
			t.Fatalf("Unmarshal(%s) succeeded, want an error", input)
		}
		if strings.Contains(err.Error(), "yesterday") {
			t.Errorf("Unmarshal(%s) error echoes the input", input)
		}
	}
}

func TestTimestampMarshal(t *testing.T) {
	tests := []struct {
		name      string
		timestamp Timestamp
		want      string
	}{
		{
			name:      "offset converted to UTC",
			timestamp: Timestamp{time.Date(2026, 10, 27, 7, 41, 54, 805000000, time.FixedZone("", 2*3600))},
			want:      `"2026-10-27T05:41:54.805Z"`,
		},
		{name: "zero", timestamp: Timestamp{}, want: `null`},
	}
	for _, test := range tests {
		got, err := json.Marshal(test.timestamp)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", test.name, err)
		}
		if string(got) != test.want {
			t.Errorf("%s: Marshal = %s, want %s", test.name, got, test.want)
		}
	}
}
