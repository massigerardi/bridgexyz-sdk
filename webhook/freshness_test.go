package webhook_test

import (
	"crypto/rsa"
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// freshnessVerifier returns a Verifier over key, built with opts, whose clock
// always reads now.
func freshnessVerifier(t *testing.T, now time.Time, key *rsa.PublicKey, opts ...webhook.Option) *webhook.Verifier {
	t.Helper()
	verifier, err := webhook.NewVerifier([]*rsa.PublicKey{key}, opts...)
	if err != nil {
		t.Fatal(err)
	}
	webhook.SetClock(verifier, func() time.Time { return now })
	return verifier
}

// freshnessCase is one clock offset from the vector's t and the error Verify
// must return with the clock there.
type freshnessCase struct {
	name   string
	offset time.Duration
	want   error
}

// freshnessExpect fails the test unless verifier.Verify(header, body) returns
// nil when want is nil, or an error matching want otherwise.
func freshnessExpect(t *testing.T, verifier *webhook.Verifier, header string, body []byte, want error) {
	t.Helper()
	err := verifier.Verify(header, body)
	if want == nil && err != nil {
		t.Fatalf("Verify = %v, want nil", err)
	}
	if want != nil && !errors.Is(err, want) {
		t.Fatalf("Verify = %v, want %v", err, want)
	}
}

// freshnessRunCases runs each case against the openssl vector with the clock
// at the vector's t plus the case's offset.
func freshnessRunCases(t *testing.T, cases []freshnessCase, opts ...webhook.Option) {
	t.Helper()
	vector, body := loadOpenSSLVector(t)
	key := loadTestPublicKey(t)
	signedAt := time.UnixMilli(vector.T)
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			verifier := freshnessVerifier(t, signedAt.Add(testCase.offset), key, opts...)
			freshnessExpect(t, verifier, vector.Header, body, testCase.want)
		})
	}
}

func TestVerify_Freshness(t *testing.T) {
	t.Run("default window", func(t *testing.T) {
		freshnessRunCases(t, []freshnessCase{
			{"plus 10m", 10 * time.Minute, nil},
			{"plus 10m 1ms", 10*time.Minute + time.Millisecond, webhook.ErrStaleTimestamp},
			{"minus 10m", -10 * time.Minute, nil},
			{"minus 10m 1ms", -10*time.Minute - time.Millisecond, webhook.ErrStaleTimestamp},
		})
	})

	t.Run("custom window", func(t *testing.T) {
		freshnessRunCases(t, []freshnessCase{
			{"plus 60s", 60 * time.Second, nil},
			{"plus 60s 1ms", 60*time.Second + time.Millisecond, webhook.ErrStaleTimestamp},
			{"minus 60s", -60 * time.Second, nil},
			{"minus 60s 1ms", -60*time.Second - time.Millisecond, webhook.ErrStaleTimestamp},
		}, webhook.WithTolerance(time.Minute))
	})

	t.Run("last option wins", func(t *testing.T) {
		freshnessRunCases(t, []freshnessCase{
			{"plus 2m", 2 * time.Minute, webhook.ErrStaleTimestamp},
		}, webhook.WithTolerance(time.Hour), webhook.WithTolerance(time.Minute))
	})

	vector, body := loadOpenSSLVector(t)
	signedAt := time.UnixMilli(vector.T)
	privateKey := generateKey(t)
	generatedVerifier := freshnessVerifier(t, signedAt, &privateKey.PublicKey)

	t.Run("max int64 timestamp", func(t *testing.T) {
		header := signHeader(t, privateKey, strconv.FormatInt(math.MaxInt64, 10), body)
		freshnessExpect(t, generatedVerifier, header, body, webhook.ErrStaleTimestamp)
	})

	t.Run("epoch timestamp", func(t *testing.T) {
		header := signHeader(t, privateKey, "0", body)
		freshnessExpect(t, generatedVerifier, header, body, webhook.ErrStaleTimestamp)
	})

	t.Run("stale before signature", func(t *testing.T) {
		staleAt := signedAt.Add(-webhook.DefaultTolerance - time.Millisecond)
		header := signHeader(t, privateKey, strconv.FormatInt(staleAt.UnixMilli(), 10), body)
		testKeyVerifier := freshnessVerifier(t, signedAt, loadTestPublicKey(t))
		freshnessExpect(t, testKeyVerifier, header, body, webhook.ErrStaleTimestamp)
	})
}

func TestNewVerifier_Tolerance(t *testing.T) {
	if webhook.DefaultTolerance != 10*time.Minute {
		t.Fatalf("DefaultTolerance = %v, want 10m", webhook.DefaultTolerance)
	}
	keys := []*rsa.PublicKey{loadTestPublicKey(t)}
	tolerances := map[string]time.Duration{"zero": 0, "negative": -time.Second}
	for name, tolerance := range tolerances {
		t.Run(name, func(t *testing.T) {
			verifier, err := webhook.NewVerifier(keys, webhook.WithTolerance(tolerance))
			if verifier != nil {
				t.Fatal("NewVerifier returned a Verifier, want nil")
			}
			if err == nil || !strings.HasPrefix(err.Error(), "bridge: webhook") {
				t.Fatalf("NewVerifier error = %v, want one starting with bridge: webhook", err)
			}
		})
	}
}

func TestVerify_DefaultClock(t *testing.T) {
	_, body := loadOpenSSLVector(t)
	privateKey := generateKey(t)
	synctest.Test(t, func(t *testing.T) {
		verifier, err := webhook.NewVerifier([]*rsa.PublicKey{&privateKey.PublicKey})
		if err != nil {
			t.Fatal(err)
		}
		header := signHeader(t, privateKey, strconv.FormatInt(time.Now().UnixMilli(), 10), body)
		freshnessExpect(t, verifier, header, body, nil)

		time.Sleep(webhook.DefaultTolerance + time.Millisecond)
		freshnessExpect(t, verifier, header, body, webhook.ErrStaleTimestamp)
	})
}
