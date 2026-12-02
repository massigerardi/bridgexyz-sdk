package dotenv

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFixture writes content to a file under t.TempDir and returns its path.
func writeFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// unsetOnCleanup unsets every key when the test finishes.
func unsetOnCleanup(t *testing.T, keys ...string) {
	t.Helper()
	t.Cleanup(func() {
		for _, key := range keys {
			if err := os.Unsetenv(key); err != nil {
				t.Errorf("unset %s: %v", key, err)
			}
		}
	})
}

// assertEnv fails the test unless key is set to want.
func assertEnv(t *testing.T, key, want string) {
	t.Helper()
	got, present := os.LookupEnv(key)
	if !present {
		t.Errorf("%s is not set, want %q", key, want)
		return
	}
	if got != want {
		t.Errorf("%s = %q, want %q", key, got, want)
	}
}

func TestLoad_SetsUnsetKeys(t *testing.T) {
	unsetOnCleanup(t, "BRIDGE_DOTENV_T1_A", "BRIDGE_DOTENV_T1_B")
	path := writeFixture(t, "BRIDGE_DOTENV_T1_A=alpha\nBRIDGE_DOTENV_T1_B=\"quoted\"\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T1_A", "alpha")
	assertEnv(t, "BRIDGE_DOTENV_T1_B", "\"quoted\"")
}

func TestLoad_EnvironmentWins(t *testing.T) {
	t.Setenv("BRIDGE_DOTENV_T2_A", "from-environment")
	path := writeFixture(t, "BRIDGE_DOTENV_T2_A=from-file\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T2_A", "from-environment")
}

func TestLoad_EmptyEnvironmentValueWins(t *testing.T) {
	t.Setenv("BRIDGE_DOTENV_T3_A", "")
	path := writeFixture(t, "BRIDGE_DOTENV_T3_A=from-file\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T3_A", "")
}

func TestLoad_SkipsBlankAndCommentLines(t *testing.T) {
	unsetOnCleanup(t, "BRIDGE_DOTENV_T4_A", "BRIDGE_DOTENV_T4_EMPTY")
	path := writeFixture(t, "\n   \n# BRIDGE_DOTENV_T4_COMMENT=x\n\t  # indented comment\nBRIDGE_DOTENV_T4_A=alpha\nBRIDGE_DOTENV_T4_EMPTY=\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T4_A", "alpha")
	assertEnv(t, "BRIDGE_DOTENV_T4_EMPTY", "")
	if _, present := os.LookupEnv("BRIDGE_DOTENV_T4_COMMENT"); present {
		t.Error("BRIDGE_DOTENV_T4_COMMENT is set from a comment line")
	}
}

func TestLoad_SplitsOnFirstEquals(t *testing.T) {
	unsetOnCleanup(t, "BRIDGE_DOTENV_T5_A")
	path := writeFixture(t, "BRIDGE_DOTENV_T5_A = a=b== \n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T5_A", "a=b==")
}

func TestLoad_FirstDuplicateWins(t *testing.T) {
	unsetOnCleanup(t, "BRIDGE_DOTENV_T6_A")
	path := writeFixture(t, "BRIDGE_DOTENV_T6_A=first\nBRIDGE_DOTENV_T6_A=second\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	assertEnv(t, "BRIDGE_DOTENV_T6_A", "first")
}

func TestLoad_MissingFileWrapsErrNotExist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.env")

	err := Load(path)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want fs.ErrNotExist", err)
	}
	if !strings.HasPrefix(err.Error(), "bridge:") {
		t.Errorf("err = %q, want prefix \"bridge:\"", err)
	}
}

func TestLoad_MalformedLineErrorOmitsValue(t *testing.T) {
	unsetOnCleanup(t, "BRIDGE_DOTENV_T8_A")
	path := writeFixture(t, "BRIDGE_DOTENV_T8_A=alpha\nSECRETVALUE-WITHOUT-EQUALS\n")

	err := Load(path)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), ":2") {
		t.Errorf("err = %q, want line number \":2\"", err)
	}
	if strings.Contains(err.Error(), "SECRETVALUE") {
		t.Errorf("err = %q, must not contain the line's text", err)
	}
}

func TestLoad_EmptyKeyErrorOmitsValue(t *testing.T) {
	path := writeFixture(t, "# comment\n = SECRETVALUE\n")

	err := Load(path)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), ":2") {
		t.Errorf("err = %q, want line number \":2\"", err)
	}
	if strings.Contains(err.Error(), "SECRETVALUE") {
		t.Errorf("err = %q, must not contain the line's text", err)
	}
}

// unsetForTest unsets key for the rest of the test and restores its original
// state, set or absent, when the test finishes.
func unsetForTest(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
}

func TestLoad_NeverSetsGateFlags(t *testing.T) {
	unsetForTest(t, "BRIDGE_SANDBOX")
	unsetForTest(t, "BRIDGE_SANDBOX_WRITE")
	unsetOnCleanup(t, "BRIDGE_DOTENV_T10_A")
	path := writeFixture(t, "BRIDGE_SANDBOX=1\nBRIDGE_SANDBOX_WRITE=1\nBRIDGE_DOTENV_T10_A=alpha\n")

	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"BRIDGE_SANDBOX", "BRIDGE_SANDBOX_WRITE"} {
		if _, present := os.LookupEnv(key); present {
			t.Errorf("%s is set from the file, want it absent", key)
		}
	}
	assertEnv(t, "BRIDGE_DOTENV_T10_A", "alpha")
}
