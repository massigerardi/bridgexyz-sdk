package main

import (
	"os"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

func TestRunVendoredSpec(t *testing.T) {
	vendoredPath := testkit.Path(t, "spec", "bridge-openapi.json")
	schemaMapPath := testkit.Path(t, "docs", "SCHEMA-MAP.md")
	vendored, err := os.ReadFile(vendoredPath)
	if err != nil {
		t.Fatal(err)
	}

	self := runWith(t, "-vendored", vendoredPath, "-schema-map", schemaMapPath, "-current", vendoredPath)
	if self.code != exitClean || !strings.Contains(self.stdout, "no drift\n") {
		t.Fatalf("self-comparison: exit code = %d, stdout:\n%s\nstderr:\n%s", self.code, self.stdout, self.stderr)
	}

	extended := edit(t, vendored, func(spec map[string]any) {
		eventType := object(t, spec, "components", "schemas", "VirtualAccountEventType")
		eventType["enum"] = append(array(t, eventType, "enum"), "new_event_type")
	})
	got := runWith(t, "-vendored", vendoredPath, "-schema-map", schemaMapPath, "-current", writeFile(t, "current.json", extended))
	if got.code != exitDrift {
		t.Fatalf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", got.code, exitDrift, got.stdout, got.stderr)
	}
	shaLines(t, got.stdout)
	if !strings.Contains(got.stdout, "\nchanged component: schemas/VirtualAccountEventType\n") {
		t.Errorf("stdout lacks the changed VirtualAccountEventType line:\n%s", got.stdout)
	}
}
