package sandboxtest

import (
	"strings"
	"testing"
)

// runGated runs call in a subtest named "gated" and reports whether that
// subtest skipped and whether call returned.
func runGated(t *testing.T, call func(t *testing.T)) (skipped, returned bool) {
	t.Helper()
	var gated *testing.T
	t.Run("gated", func(t *testing.T) {
		gated = t
		call(t)
		returned = true
	})
	return gated.Skipped(), returned
}

// assertSkipped fails the test unless call skips without returning.
func assertSkipped(t *testing.T, call func(t *testing.T)) {
	t.Helper()
	skipped, returned := runGated(t, call)
	if !skipped {
		t.Error("gated subtest did not skip")
	}
	if returned {
		t.Error("gated call returned without skipping")
	}
}

// sandboxFlagValues are BRIDGE_SANDBOX values that must not enable the gate.
var sandboxFlagValues = []struct{ name, value string }{
	{"empty", ""},
	{"true", "true"},
	{"yes", "yes"},
	{"zero", "0"},
	{"leading_space", " 1"},
}

func TestSkipMessages(t *testing.T) {
	if !strings.Contains(skipSandbox, "set BRIDGE_SANDBOX=1") {
		t.Errorf("skipSandbox = %q, want it to contain \"set BRIDGE_SANDBOX=1\"", skipSandbox)
	}
	if !strings.Contains(skipWrite, "set BRIDGE_SANDBOX_WRITE=1") {
		t.Errorf("skipWrite = %q, want it to contain \"set BRIDGE_SANDBOX_WRITE=1\"", skipWrite)
	}
	for _, hint := range []string{"BRIDGE_API_KEY", ".env.test.example"} {
		if !strings.Contains(missingKey, hint) {
			t.Errorf("missingKey = %q, want it to contain %q", missingKey, hint)
		}
	}
}

func TestAPIKey_SkipsWithoutFlag(t *testing.T) {
	for _, flag := range sandboxFlagValues {
		t.Run(flag.name, func(t *testing.T) {
			t.Setenv("BRIDGE_SANDBOX", flag.value)
			t.Setenv("BRIDGE_API_KEY", "sk-test-unit")
			assertSkipped(t, func(t *testing.T) { APIKey(t) })
		})
	}
}

func TestClient_SkipsWithoutFlag(t *testing.T) {
	t.Setenv("BRIDGE_SANDBOX", "")
	t.Setenv("BRIDGE_API_KEY", "sk-test-unit")
	assertSkipped(t, func(t *testing.T) { Client(t) })
}

func TestClient_WithFlagReturnsClient(t *testing.T) {
	t.Setenv("BRIDGE_SANDBOX", "1")
	t.Setenv("BRIDGE_API_KEY", "sk-test-unit")
	if client := Client(t); client == nil {
		t.Error("Client returned nil")
	}
}

func TestRequireWrite_SkipsWithoutWriteFlag(t *testing.T) {
	for _, value := range []string{"", "true"} {
		t.Run("write="+value, func(t *testing.T) {
			t.Setenv("BRIDGE_SANDBOX", "1")
			t.Setenv("BRIDGE_SANDBOX_WRITE", value)
			assertSkipped(t, RequireWrite)
		})
	}
}

func TestRequireWrite_ReturnsWithWriteFlag(t *testing.T) {
	t.Setenv("BRIDGE_SANDBOX", "1")
	t.Setenv("BRIDGE_SANDBOX_WRITE", "1")
	skipped, returned := runGated(t, RequireWrite)
	if skipped {
		t.Error("RequireWrite skipped with BRIDGE_SANDBOX_WRITE=1")
	}
	if !returned {
		t.Error("RequireWrite did not return")
	}
}

func TestIdempotencyKey_Unique(t *testing.T) {
	seen := make(map[string]bool)
	for range 100 {
		key := IdempotencyKey(t)
		if !key.Valid() {
			t.Errorf("key %d is not Valid", len(seen))
		}
		if !strings.HasPrefix(string(key), "sdk-test-") {
			t.Errorf("%q lacks prefix \"sdk-test-\"", string(key))
		}
		seen[string(key)] = true
	}
	if len(seen) != 100 {
		t.Errorf("100 calls gave %d distinct keys, want 100", len(seen))
	}
}

func TestUniqueEmail_Unique(t *testing.T) {
	seen := make(map[string]bool)
	for range 100 {
		email := UniqueEmail(t)
		if email != strings.ToLower(email) {
			t.Errorf("%q is not lower-case", email)
		}
		if !strings.HasPrefix(email, "sdk-test-") || !strings.HasSuffix(email, "@example.com") {
			t.Errorf("%q does not match sdk-test-…@example.com", email)
		}
		seen[email] = true
	}
	if len(seen) != 100 {
		t.Errorf("100 calls gave %d distinct emails, want 100", len(seen))
	}
}
