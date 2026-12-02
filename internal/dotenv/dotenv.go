// Package dotenv is a minimal KEY=VALUE loader for the SDK's own sandbox
// tests and examples. It handles no quotes, no export prefix and no variable
// expansion.
package dotenv

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// gateFlags are the sandbox gate flags, which Load never sets.
var gateFlags = []string{"BRIDGE_SANDBOX", "BRIDGE_SANDBOX_WRITE"}

// Load reads path and sets each KEY=VALUE pair with os.Setenv, unless the key
// is already present in the environment (even as an empty string). It never
// sets the gate flags BRIDGE_SANDBOX and BRIDGE_SANDBOX_WRITE: they are read
// from the environment only, so a .env.test file cannot open a sandbox gate.
// Blank lines and lines starting with # are skipped. A line splits at its
// first =, and the key and value are trimmed. When a key appears twice, the
// first one wins. Errors name the path and the 1-based line number, never the
// line's text.
func Load(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("bridge: dotenv: read %s: %w", path, err)
	}
	for index, rawLine := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := parseLine(line)
		if !ok {
			return fmt.Errorf("bridge: dotenv: %s:%d: expected KEY=VALUE", path, index+1)
		}
		if _, present := os.LookupEnv(key); present || slices.Contains(gateFlags, key) {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("bridge: dotenv: %s:%d: set variable: %w", path, index+1, err)
		}
	}
	return nil
}

// parseLine splits line at its first = into a trimmed key and value. It
// reports false when there is no = or the key is empty.
func parseLine(line string) (key, value string, ok bool) {
	key, value, found := strings.Cut(line, "=")
	key = strings.TrimSpace(key)
	if !found || key == "" {
		return "", "", false
	}
	return key, strings.TrimSpace(value), true
}
