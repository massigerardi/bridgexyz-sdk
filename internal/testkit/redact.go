package testkit

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
)

// redactionVerbs are the fmt verbs RedactionOutputs formats a value with.
var redactionVerbs = []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"}

// RedactionOutputs formats value with every fmt verb in redactionVerbs and
// logs it once through slog's text and JSON handlers. The 9 outputs are keyed
// by verb, "slog-text" and "slog-json".
func RedactionOutputs(value any) map[string]string {
	outputs := make(map[string]string, len(redactionVerbs)+2)
	for _, verb := range redactionVerbs {
		outputs[verb] = fmt.Sprintf(verb, value)
	}
	var textBuffer, jsonBuffer bytes.Buffer
	slog.New(slog.NewTextHandler(&textBuffer, nil)).Info("redact", slog.Any("value", value))
	slog.New(slog.NewJSONHandler(&jsonBuffer, nil)).Info("redact", slog.Any("value", value))
	outputs["slog-text"] = textBuffer.String()
	outputs["slog-json"] = jsonBuffer.String()
	return outputs
}

// ContainsSecret reports whether output holds secret as text, as lowercase
// hex (%x), as space-separated decimal bytes (%d of a []byte) or as standard
// base64 (slog's JSON handler and json.Marshal encode a []byte that way).
func ContainsSecret(output, secret string) bool {
	secretBytes := []byte(secret)
	decimals := strings.Trim(fmt.Sprintf("%d", secretBytes), "[]")
	return strings.Contains(output, secret) ||
		strings.Contains(output, hex.EncodeToString(secretBytes)) ||
		strings.Contains(output, decimals) ||
		strings.Contains(output, base64.StdEncoding.EncodeToString(secretBytes))
}
