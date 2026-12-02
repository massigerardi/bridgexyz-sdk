package shared

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDateUnmarshal(t *testing.T) {
	var date Date
	if err := json.Unmarshal([]byte(`"2026-12-01"`), &date); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if want := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC); !date.Equal(want) {
		t.Errorf("Unmarshal = %v, want %v", date.Time, want)
	}
	if date.Location() != time.UTC {
		t.Errorf("Unmarshal location = %v, want UTC", date.Location())
	}

	date = Date{time.Now()}
	if err := json.Unmarshal([]byte(`null`), &date); err != nil {
		t.Fatalf("Unmarshal(null): %v", err)
	}
	if !date.IsZero() {
		t.Errorf("Unmarshal(null) = %v, want zero", date.Time)
	}

	for _, input := range []string{`""`, `"2026-13-01"`, `20261201`, `"2026-12-01T00:00:00Z"`} {
		var date Date
		if err := json.Unmarshal([]byte(input), &date); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want an error", input)
		}
	}
}

func TestDateMarshal(t *testing.T) {
	var decoded Date
	if err := json.Unmarshal([]byte(`"2026-12-01"`), &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	tests := []struct {
		name string
		date Date
		want string
	}{
		{name: "decoded date", date: decoded, want: `"2026-12-01"`},
		{name: "zero", date: Date{}, want: `null`},
	}
	for _, test := range tests {
		got, err := json.Marshal(test.date)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", test.name, err)
		}
		if string(got) != test.want {
			t.Errorf("%s: Marshal = %s, want %s", test.name, got, test.want)
		}
	}
}
