package webhook

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

// parseHeaderCase is one TestParseHeader row. A row with malformed set must
// fail with ErrMalformedHeader; any other row must parse to the wanted values.
type parseHeaderCase struct {
	name         string
	header       string
	malformed    bool
	timestamp    string
	milliseconds int64
	signatures   [][]byte
}

// "c2ln" is the base64 of "sig" and "cw==" the base64 of "s". "YR==" decodes
// leniently but sets padding bits, so strict base64 rejects it.
var (
	headerSignature = []byte("sig")
	headerPadded    = []byte("s")
)

var parseHeaderCases = []parseHeaderCase{
	{name: "one v0", header: "t=1,v0=c2ln", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerSignature}},
	{name: "millisecond t", header: "t=1767225600000,v0=c2ln", timestamp: "1767225600000", milliseconds: 1767225600000, signatures: [][]byte{headerSignature}},
	{name: "spaces trimmed", header: " t = 1 , v0 = c2ln ", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerSignature}},
	{name: "padded v0", header: "t=1,v0=cw==", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerPadded}},
	{name: "unknown name ignored", header: "t=1,v1=AAAA,v0=c2ln", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerSignature}},
	{name: "part without equals ignored", header: "t=1,noequals,v0=c2ln", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerSignature}},
	{name: "two v0 in order", header: "t=1,v0=c2ln,v0=cw==", timestamp: "1", milliseconds: 1, signatures: [][]byte{headerSignature, headerPadded}},
	{name: "non-strict v0 dropped", header: "t=1,v0=YR==", timestamp: "1", milliseconds: 1},
	{name: "16 v0", header: "t=1" + strings.Repeat(",v0=c2ln", 16), timestamp: "1", milliseconds: 1, signatures: slices.Repeat([][]byte{headerSignature}, 16)},
	{name: "empty header", header: "", malformed: true},
	{name: "separators only", header: " , , ", malformed: true},
	{name: "no t", header: "v0=c2ln", malformed: true},
	{name: "empty t", header: "t=,v0=c2ln", malformed: true},
	{name: "letters in t", header: "t=abc,v0=c2ln", malformed: true},
	{name: "negative t", header: "t=-1,v0=c2ln", malformed: true},
	{name: "signed t", header: "t=+1,v0=c2ln", malformed: true},
	{name: "decimal t", header: "t=1.5,v0=c2ln", malformed: true},
	{name: "20-digit t", header: "t=12345678901234567890,v0=c2ln", malformed: true},
	{name: "duplicate t", header: "t=1,t=1,v0=c2ln", malformed: true},
	{name: "t alone", header: "t=1", malformed: true},
	{name: "empty v0", header: "t=1,v0=", malformed: true},
	{name: "empty v0 values only", header: "t=1,v0=,v0=", malformed: true},
	{name: "17 v0", header: "t=1" + strings.Repeat(",v0=c2ln", 17), malformed: true},
}

func TestParseHeader(t *testing.T) {
	for _, testCase := range parseHeaderCases {
		t.Run(testCase.name, func(t *testing.T) {
			parsed, err := parseHeader(testCase.header)
			if testCase.malformed {
				if !errors.Is(err, ErrMalformedHeader) {
					t.Fatalf("parseHeader = %v, want ErrMalformedHeader", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseHeader = %v, want nil", err)
			}
			if parsed.timestamp != testCase.timestamp || parsed.milliseconds != testCase.milliseconds {
				t.Errorf("t = %q (%d ms), want %q (%d ms)", parsed.timestamp, parsed.milliseconds, testCase.timestamp, testCase.milliseconds)
			}
			if !slices.EqualFunc(parsed.signatures, testCase.signatures, bytes.Equal) {
				t.Errorf("signatures = %q, want %q", parsed.signatures, testCase.signatures)
			}
		})
	}
}
