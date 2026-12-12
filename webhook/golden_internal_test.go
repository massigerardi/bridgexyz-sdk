package webhook

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

// goldenProvenance is the exact provenance note of testdata/webhook/golden.json.
const goldenProvenance = "Real Bridge sandbox webhook delivery captured on 2026-10-27. The body is withheld because it carries account identifiers. Kept: the signature header, the SHA-256 inner digest of t, a dot and the raw body, and the endpoint public key (D-01)."

// goldenProof is testdata/webhook/golden.json: a real Bridge signature with
// the inner digest it signs, but not the body (D-01).
type goldenProof struct {
	Provenance           string `json:"provenance"`
	Header               string `json:"header"`
	InnerDigestSHA256Hex string `json:"inner_digest_sha256_hex"`
	PublicKeyPEM         string `json:"public_key_pem"`
}

var (
	goldenHeaderPattern = regexp.MustCompile(`^t=[0-9]{13},v0=[A-Za-z0-9+/]{342}==$`)
	goldenDigestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// loadGolden decodes golden.json strictly: no unknown field and nothing after
// the object.
func loadGolden(t *testing.T) goldenProof {
	t.Helper()
	content, err := os.ReadFile(testkit.Path(t, "testdata", "webhook", "golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	var proof goldenProof
	if err := decoder.Decode(&proof); err != nil {
		t.Fatalf("decode golden.json: %v", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		t.Fatalf("golden.json has trailing data: %v", err)
	}
	return proof
}

func TestGolden(t *testing.T) {
	proof := loadGolden(t)
	if proof.Provenance != goldenProvenance {
		t.Errorf("provenance = %q, want the D-01 note", proof.Provenance)
	}
	if !goldenHeaderPattern.MatchString(proof.Header) {
		t.Fatal("header does not match t=<13 digits>,v0=<344 base64 characters>")
	}
	if !goldenDigestPattern.MatchString(proof.InnerDigestSHA256Hex) {
		t.Fatal("inner digest is not 64 lowercase hex characters")
	}
	if !strings.HasPrefix(proof.PublicKeyPEM, "-----BEGIN PUBLIC KEY-----") {
		t.Fatal("public key is not SPKI PEM")
	}

	key, err := ParsePublicKey(proof.PublicKeyPEM)
	if err != nil {
		t.Fatal(err)
	}
	if key.N.BitLen() != 2048 || key.E != 65537 {
		t.Fatalf("key is %d bits with exponent %d, want 2048 and 65537", key.N.BitLen(), key.E)
	}
	parsed, err := parseHeader(proof.Header)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.signatures) != 1 {
		t.Fatalf("parseHeader returned %d signatures, want 1", len(parsed.signatures))
	}
	digest, err := hex.DecodeString(proof.InnerDigestSHA256Hex)
	if err != nil {
		t.Fatal(err)
	}
	inner := [sha256.Size]byte(digest)
	keys := []*rsa.PublicKey{key}

	if !verifyDigest(keys, inner, parsed.signatures) {
		t.Error("verifyDigest(real Bridge signature, double hash) = false, want true")
	}
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, inner[:], parsed.signatures[0]) == nil {
		t.Error("the real Bridge signature verified over a single hash, want an error")
	}
	flipped := inner
	flipped[0] ^= 0x01
	if verifyDigest(keys, flipped, parsed.signatures) {
		t.Error("verifyDigest(flipped digest bit) = true, want false")
	}
}
