package webhook

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// maxSignatures caps the v0 values one header may carry. The sender chooses
// t, so freshness alone does not bound the RSA work a long header costs.
// Bridge sends one v0, two while an endpoint rotates its key.
const maxSignatures = 16

// signedHeader is a parsed signature header.
type signedHeader struct {
	// timestamp is the t text exactly as sent, which is what Bridge signs.
	timestamp string
	// milliseconds is t as Unix milliseconds.
	milliseconds int64
	// signatures holds every v0 that decoded as strict base64.
	signatures [][]byte
}

// Verify checks that body was signed by Bridge with one of the Verifier's
// keys. header is the value of the SignatureHeader request header and body is
// the exact raw request body: Verify never decodes, trims or re-encodes it.
//
// It returns nil when the delivery verifies. Otherwise the error is one of
// ErrMalformedHeader, ErrStaleTimestamp or ErrBadSignature, checked in that
// order; match them with errors.Is. A Verifier with no keys, such as the zero
// Verifier, returns ErrNoKeys for every delivery before it reads the header.
func (v *Verifier) Verify(header string, body []byte) error {
	if len(v.keys) == 0 {
		return ErrNoKeys
	}
	parsed, err := parseHeader(header)
	if err != nil {
		return err
	}
	at := time.UnixMilli(parsed.milliseconds)
	now := v.now()
	if at.Before(now.Add(-v.tolerance)) || at.After(now.Add(v.tolerance)) {
		return ErrStaleTimestamp
	}
	if !verifyDigest(v.keys, signedDigest(parsed.timestamp, body), parsed.signatures) {
		return ErrBadSignature
	}
	return nil
}

// parseHeader parses t=<ms>,v0=<base64>[,v0=<base64>...]. Each part is split
// on its first "=" because base64 padding contains "=". Parts without "=",
// empty v0 values and unknown names are skipped. A v0 that is not strict
// base64 is counted but kept out of the signatures, so it never verifies.
func parseHeader(header string) (signedHeader, error) {
	var parsed signedHeader
	seenTimestamp := false
	nonEmptySignatures := 0
	for part := range strings.SplitSeq(header, ",") {
		name, value, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		switch name {
		case "t":
			if seenTimestamp || !allDigits(value) {
				return signedHeader{}, ErrMalformedHeader
			}
			milliseconds, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return signedHeader{}, ErrMalformedHeader
			}
			seenTimestamp = true
			parsed.timestamp, parsed.milliseconds = value, milliseconds
		case "v0":
			if value == "" {
				continue
			}
			nonEmptySignatures++
			if signature, err := base64.StdEncoding.Strict().DecodeString(value); err == nil {
				parsed.signatures = append(parsed.signatures, signature)
			}
		}
	}
	if !seenTimestamp || nonEmptySignatures == 0 || nonEmptySignatures > maxSignatures {
		return signedHeader{}, ErrMalformedHeader
	}
	return parsed, nil
}

// allDigits reports whether value is non-empty and holds only ASCII digits.
// strconv.ParseInt alone would also accept a sign.
func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range []byte(value) {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

// signedDigest is the inner digest Bridge signs over: SHA256(t + "." + body),
// with t exactly as sent and body as received.
func signedDigest(timestamp string, body []byte) [sha256.Size]byte {
	hash := sha256.New()
	hash.Write([]byte(timestamp + "."))
	hash.Write(body)
	return [sha256.Size]byte(hash.Sum(nil))
}

// verifyDigest reports whether any signature verifies under any key over
// SHA256(inner). rsa.VerifyPKCS1v15 does not hash its input, so the second
// hash of Bridge's double hash is applied here.
func verifyDigest(keys []*rsa.PublicKey, inner [sha256.Size]byte, signatures [][]byte) bool {
	outer := sha256.Sum256(inner[:])
	for _, key := range keys {
		for _, signature := range signatures {
			if rsa.VerifyPKCS1v15(key, crypto.SHA256, outer[:], signature) == nil {
				return true
			}
		}
	}
	return false
}
