package webhook

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
)

// Key parsing errors. They are fixed texts that never wrap the x509 error or
// quote the input, so a key never reaches a log through them.
var (
	errNotPEM         = errors.New("bridge: webhook public key is not PEM")
	errNotRSA         = errors.New("bridge: webhook public key is not an RSA key")
	errUnparseableKey = errors.New("bridge: webhook public key cannot be parsed")
)

// ParsePublicKey parses a webhook endpoint's public key, the public_key Bridge
// returns on the webhook endpoint. It accepts an SPKI PEM block
// (BEGIN PUBLIC KEY) and falls back to PKCS#1 (BEGIN RSA PUBLIC KEY). A PEM
// whose newlines were stored as literal \n escapes, as environment variables
// often hold it, is unescaped and parsed. The key must be RSA. The error text
// never contains pemText.
func ParsePublicKey(pemText string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemText))
	if block == nil {
		block, _ = pem.Decode([]byte(strings.ReplaceAll(pemText, `\n`, "\n")))
	}
	if block == nil {
		return nil, errNotPEM
	}
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		key, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errNotRSA
		}
		return key, nil
	}
	key, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, errUnparseableKey
	}
	return key, nil
}
