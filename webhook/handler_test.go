package webhook_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/webhook"
	"github.com/massigerardi/bridgexyz-sdk/webhook/webhooktest"
)

// handlerCallbackErr is the error a failing callback returns.
var handlerCallbackErr = errors.New("handler test callback failed") //nolint:errname,staticcheck // the WHK-06 spec fixes this name

// handlerBodySentinel marks a signed body that must never reach a response or
// an error.
const handlerBodySentinel = "BODY-SENTINEL"

// handlerContextKey keys the value TestHandler puts on the request context.
type handlerContextKey struct{}

// handlerFixture is the shared setup of the handler tests: the openssl vector,
// the time it was signed at, a generated key and the public keys a Verifier
// built for the vector holds (the committed test key and the generated key).
type handlerFixture struct {
	header    string
	signature string
	body      []byte
	signedAt  time.Time
	key       *rsa.PrivateKey
	keys      []*rsa.PublicKey
}

// handlerSetup loads the openssl vector and generates the signing key.
func handlerSetup(t *testing.T) handlerFixture {
	t.Helper()
	vector, body := loadOpenSSLVector(t)
	key := generateKey(t)
	_, signature, found := strings.Cut(vector.Header, ",v0=")
	if !found {
		t.Fatal("openssl vector header has no v0")
	}
	return handlerFixture{
		header:    vector.Header,
		signature: signature,
		body:      body,
		signedAt:  time.UnixMilli(vector.T),
		key:       key,
		keys:      []*rsa.PublicKey{loadTestPublicKey(t), &key.PublicKey},
	}
}

// sign returns a header for body signed by key at the vector's t.
func (f handlerFixture) sign(t *testing.T, key *rsa.PrivateKey, body []byte) string {
	t.Helper()
	return signHeader(t, key, strconv.FormatInt(f.signedAt.UnixMilli(), 10), body)
}

// handlerRequest returns a request to "/" carrying body, with the signature
// header set when header is not empty.
func handlerRequest(t *testing.T, method, header string, body []byte) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, "/", bytes.NewReader(body))
	if header != "" {
		request.Header.Set(webhook.SignatureHeader, header)
	}
	return request
}

// handlerServe serves request with handler and returns the recorded response.
func handlerServe(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// handlerCase is one request, the Verifier that serves it and the status it
// must get.
type handlerCase struct {
	name     string
	verifier *webhook.Verifier
	request  *http.Request
	want     int
}

// handlerRejectCases returns one case for every non-200 outcome except the
// failing callback.
func handlerRejectCases(t *testing.T, fixture handlerFixture, opts ...webhook.Option) []handlerCase {
	t.Helper()
	verifier := handlerVerifier(t, fixture.signedAt, fixture.keys, opts...)
	staleVerifier := handlerVerifier(t, fixture.signedAt.Add(11*time.Minute), fixture.keys, opts...)
	oversize := bytes.Repeat([]byte(" "), webhook.MaxBodyBytes+1)
	notJSON := []byte("not json " + handlerBodySentinel)
	zeroVerifier := &webhook.Verifier{}
	for _, opt := range opts {
		opt(zeroVerifier)
	}
	signed := func(body []byte) *http.Request {
		return handlerRequest(t, http.MethodPost, fixture.sign(t, fixture.key, body), body)
	}
	return []handlerCase{
		{"GET", verifier, handlerRequest(t, http.MethodGet, fixture.header, fixture.body), http.StatusMethodNotAllowed},
		{"oversize body", verifier, signed(oversize), http.StatusRequestEntityTooLarge},
		{"missing header", verifier, handlerRequest(t, http.MethodPost, "", fixture.body), http.StatusUnauthorized},
		{"nonsense header", verifier, handlerRequest(t, http.MethodPost, "nonsense", fixture.body), http.StatusUnauthorized},
		{"wrong key", verifier, handlerRequest(t, http.MethodPost, fixture.sign(t, generateKey(t), fixture.body), fixture.body), http.StatusUnauthorized},
		{"stale", staleVerifier, handlerRequest(t, http.MethodPost, fixture.header, fixture.body), http.StatusBadRequest},
		{"not json", verifier, signed(notJSON), http.StatusBadRequest},
		{"empty object", verifier, signed([]byte("{}")), http.StatusBadRequest},
		{"zero verifier", zeroVerifier, signed(fixture.body), http.StatusUnauthorized},
	}
}

// handlerVerifier returns newFixedVerifier over keys at at, with opts applied.
func handlerVerifier(t *testing.T, at time.Time, keys []*rsa.PublicKey, opts ...webhook.Option) *webhook.Verifier {
	t.Helper()
	verifier := newFixedVerifier(t, at, keys...)
	for _, opt := range opts {
		opt(verifier)
	}
	return verifier
}

// handlerExpectRejected fails the test unless response has status want, the
// generic status text as its body and neither the body sentinel nor the
// vector's signature in it.
func handlerExpectRejected(t *testing.T, response *httptest.ResponseRecorder, want int, signature string) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("status = %d, want %d", response.Code, want)
	}
	body := response.Body.String()
	if body != http.StatusText(want)+"\n" {
		t.Fatalf("body = %q, want %q", body, http.StatusText(want)+"\n")
	}
	if strings.Contains(body, handlerBodySentinel) || strings.Contains(body, signature) {
		t.Fatal("response body leaks the request body or signature")
	}
}

func TestHandler(t *testing.T) {
	fixture := handlerSetup(t)
	calls := 0
	countingHandler := func(verifier *webhook.Verifier) http.Handler {
		return verifier.Handler(func(context.Context, *webhook.Event) error {
			calls++
			return nil
		})
	}

	t.Run("openssl vector", func(t *testing.T) {
		var received []*webhook.Event
		var marker any
		verifier := newFixedVerifier(t, fixture.signedAt, fixture.keys...)
		handler := verifier.Handler(func(ctx context.Context, event *webhook.Event) error {
			received = append(received, event)
			marker = ctx.Value(handlerContextKey{})
			return nil
		})
		request := handlerRequest(t, http.MethodPost, fixture.header, fixture.body)
		request = request.WithContext(context.WithValue(request.Context(), handlerContextKey{}, "marker"))
		response := handlerServe(handler, request)
		if response.Code != http.StatusOK || response.Body.Len() != 0 {
			t.Fatalf("response = %d %q, want 200 with an empty body", response.Code, response.Body.String())
		}
		if len(received) != 1 || received[0].ID != "wh_test_event_0001" {
			t.Fatalf("callback received %v, want one event wh_test_event_0001", received)
		}
		if marker != "marker" {
			t.Fatalf("callback context value = %v, want marker", marker)
		}
	})

	for _, testCase := range handlerRejectCases(t, fixture) {
		t.Run(testCase.name, func(t *testing.T) {
			calls = 0
			response := handlerServe(countingHandler(testCase.verifier), testCase.request)
			handlerExpectRejected(t, response, testCase.want, fixture.signature)
			if testCase.want == http.StatusMethodNotAllowed && response.Header().Get("Allow") != http.MethodPost {
				t.Fatalf("Allow = %q, want POST", response.Header().Get("Allow"))
			}
			if calls != 0 {
				t.Fatalf("callback called %d times, want 0", calls)
			}
		})
	}

	t.Run("body at the cap", func(t *testing.T) {
		calls = 0
		padded := append(bytes.Clone(fixture.body), bytes.Repeat([]byte(" "), webhook.MaxBodyBytes-len(fixture.body))...)
		verifier := newFixedVerifier(t, fixture.signedAt, fixture.keys...)
		request := handlerRequest(t, http.MethodPost, fixture.sign(t, fixture.key, padded), padded)
		response := handlerServe(countingHandler(verifier), request)
		if response.Code != http.StatusOK || calls != 1 {
			t.Fatalf("status = %d with %d calls, want 200 with 1 call", response.Code, calls)
		}
	})

	t.Run("callback error", func(t *testing.T) {
		verifier := newFixedVerifier(t, fixture.signedAt, fixture.keys...)
		handler := verifier.Handler(func(context.Context, *webhook.Event) error { return handlerCallbackErr })
		response := handlerServe(handler, handlerRequest(t, http.MethodPost, fixture.header, fixture.body))
		handlerExpectRejected(t, response, http.StatusInternalServerError, fixture.signature)
	})

	t.Run("nil callback", func(t *testing.T) {
		defer func() {
			message, isString := recover().(string)
			if !isString || !strings.HasPrefix(message, "bridge: webhook") {
				t.Fatalf("panic = %q, want one starting with bridge: webhook", message)
			}
		}()
		newFixedVerifier(t, fixture.signedAt, fixture.keys...).Handler(nil)
	})
}

func TestHandler_Webhooktest(t *testing.T) {
	_, body := loadOpenSSLVector(t)
	key, publicKeyPEM := webhooktest.GenerateKey(t)
	publicKey, err := webhook.ParsePublicKey(publicKeyPEM)
	if err != nil {
		t.Fatal(err)
	}
	newHandler := func(t *testing.T) http.Handler {
		verifier, err := webhook.NewVerifier([]*rsa.PublicKey{publicKey})
		if err != nil {
			t.Fatal(err)
		}
		return verifier.Handler(func(context.Context, *webhook.Event) error { return nil })
	}

	if response := handlerServe(newHandler(t), webhooktest.NewRequest(t, key, body)); response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}

	synctest.Test(t, func(t *testing.T) {
		request := webhooktest.NewRequest(t, key, body)
		time.Sleep(webhook.DefaultTolerance + time.Millisecond)
		if response := handlerServe(newHandler(t), request); response.Code != http.StatusBadRequest {
			t.Fatalf("stale status = %d, want 400", response.Code)
		}
	})
}
