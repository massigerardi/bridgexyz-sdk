package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRunOperationalErrors(t *testing.T) {
	vendored := writeFile(t, "vendored.json", []byte(baseSpec))
	schemaMapPath := writeFile(t, "SCHEMA-MAP.md", []byte(defaultSchemaMap))
	failingFetch := func(context.Context) ([]byte, error) { return nil, errors.New("connection refused") }
	missingRow := "| TR-3 | TRF-03 | GET | `/transfers/{transferID}` | — → TransferResponse | transfers | Get | transfers.get | documented |"
	cases := []struct {
		name  string
		fetch func(context.Context) ([]byte, error)
		args  []string
	}{
		{name: "fetch error", fetch: failingFetch, args: []string{"-vendored", vendored, "-schema-map", schemaMapPath}},
		{name: "current is not JSON", args: []string{"-vendored", vendored, "-schema-map", schemaMapPath, "-current", writeFile(t, "current.json", []byte("not json"))}},
		{name: "current has no paths object", args: []string{"-vendored", vendored, "-schema-map", schemaMapPath, "-current", writeFile(t, "current.json", []byte(`{"paths": []}`))}},
		{name: "vendored file missing", args: []string{"-vendored", vendored + ".missing", "-schema-map", schemaMapPath, "-current", vendored}},
		{name: "schema map without markers", args: []string{"-vendored", vendored, "-schema-map", writeFile(t, "SCHEMA-MAP.md", []byte(tableHeader+rowFX1+"\n")), "-current", vendored}},
		{name: "documented row missing from the vendored spec", args: []string{"-vendored", vendored, "-schema-map", writeFile(t, "SCHEMA-MAP.md", []byte(schemaMap(rowFX1, missingRow))), "-current", vendored}},
		{name: "unknown flag", args: []string{"-update"}},
		{name: "positional argument", args: []string{"-current", vendored, "extra"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var got result
			if testCase.fetch != nil {
				got = runFetching(t, testCase.fetch, testCase.args...)
			} else {
				got = runWith(t, testCase.args...)
			}
			if got.code != exitError {
				t.Fatalf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", got.code, exitError, got.stdout, got.stderr)
			}
			if !strings.Contains(got.stderr, "specdrift: ") {
				t.Errorf("stderr = %q, want a specdrift: message", got.stderr)
			}
			for _, clean := range []string{"no drift", "notice:"} {
				if strings.Contains(got.stdout, clean) {
					t.Errorf("stdout contains %q:\n%s", clean, got.stdout)
				}
			}
			if drift := driftLines(got.stdout); len(drift) > 0 {
				t.Errorf("stdout reports drift %q", drift)
			}
		})
	}
}

func TestRunFetchCalls(t *testing.T) {
	vendored := writeFile(t, "vendored.json", []byte(baseSpec))
	schemaMapPath := writeFile(t, "SCHEMA-MAP.md", []byte(defaultSchemaMap))
	changed := edit(t, []byte(baseSpec), func(spec map[string]any) {
		object(t, spec, "components", "schemas", "B")["enum"] = []any{"x"}
	})
	calls := 0
	fetch := func(context.Context) ([]byte, error) {
		calls++
		return changed, nil
	}

	withCurrent := runFetching(t, fetch, "-vendored", vendored, "-schema-map", schemaMapPath, "-current", vendored)
	if calls != 0 || withCurrent.code != exitClean {
		t.Fatalf("with -current: fetch calls = %d, exit code = %d; want 0 and %d", calls, withCurrent.code, exitClean)
	}

	fetched := runFetching(t, fetch, "-vendored", vendored, "-schema-map", schemaMapPath)
	if calls != 1 {
		t.Fatalf("without -current: fetch calls = %d, want 1", calls)
	}
	if fetched.code != exitDrift || !strings.Contains(fetched.stdout, "changed component: schemas/B\n") {
		t.Errorf("without -current: exit code = %d, stdout:\n%s\nwant %d and the fetched bytes compared", fetched.code, fetched.stdout, exitDrift)
	}
}
