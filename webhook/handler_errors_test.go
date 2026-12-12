package webhook_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// handlerErrorsRecord is one call to the error handler.
type handlerErrorsRecord struct {
	request *http.Request
	err     error
}

// handlerErrorsRecorder collects error handler calls from any goroutine.
type handlerErrorsRecorder struct {
	mutex   sync.Mutex
	records []handlerErrorsRecord
}

// record is the error handler: it appends one call under the mutex.
func (r *handlerErrorsRecorder) record(request *http.Request, err error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.records = append(r.records, handlerErrorsRecord{request: request, err: err})
}

// take returns the recorded calls and clears them.
func (r *handlerErrorsRecorder) take() []handlerErrorsRecord {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	records := r.records
	r.records = nil
	return records
}

// handlerErrorsChecks maps each reject case name to the check of the error it
// reports.
var handlerErrorsChecks = map[string]func(err error) bool{
	"GET": func(err error) bool { return strings.HasPrefix(err.Error(), "bridge: webhook") },
	"oversize body": func(err error) bool {
		tooLarge, found := errors.AsType[*http.MaxBytesError](err)
		return found && tooLarge.Limit == webhook.MaxBodyBytes
	},
	"missing header":  func(err error) bool { return errors.Is(err, webhook.ErrMalformedHeader) },
	"nonsense header": func(err error) bool { return errors.Is(err, webhook.ErrMalformedHeader) },
	"wrong key":       func(err error) bool { return errors.Is(err, webhook.ErrBadSignature) },
	"stale":           func(err error) bool { return errors.Is(err, webhook.ErrStaleTimestamp) },
	"not json":        func(err error) bool { return errors.Is(err, webhook.ErrInvalidEvent) },
	"empty object":    func(err error) bool { return errors.Is(err, webhook.ErrInvalidEvent) },
	"zero verifier":   func(err error) bool { return errors.Is(err, webhook.ErrNoKeys) },
}

// handlerErrorsExpectOne fails the test unless records holds exactly one call
// for request whose error passes check and leaks neither the body sentinel nor
// the signature.
func handlerErrorsExpectOne(t *testing.T, records []handlerErrorsRecord, request *http.Request, check func(error) bool, signature string) {
	t.Helper()
	if len(records) != 1 {
		t.Fatalf("error handler called %d times, want 1", len(records))
	}
	if records[0].request != request {
		t.Fatal("error handler got a different request than the one served")
	}
	if !check(records[0].err) {
		t.Fatalf("error handler got %v, which is not the expected error", records[0].err)
	}
	text := records[0].err.Error()
	if testkit.ContainsSecret(text, handlerBodySentinel) || strings.Contains(text, signature) {
		t.Fatal("reported error leaks the request body or signature")
	}
}

func TestHandler_ErrorHandler(t *testing.T) {
	fixture := handlerSetup(t)
	recorder := &handlerErrorsRecorder{}
	withRecorder := webhook.WithErrorHandler(recorder.record)
	succeed := func(context.Context, *webhook.Event) error { return nil }

	for _, testCase := range handlerRejectCases(t, fixture, withRecorder) {
		check, found := handlerErrorsChecks[testCase.name]
		if !found {
			t.Fatalf("reject case %q has no error check in handlerErrorsChecks", testCase.name)
		}
		t.Run(testCase.name, func(t *testing.T) {
			response := handlerServe(testCase.verifier.Handler(succeed), testCase.request)
			handlerExpectRejected(t, response, testCase.want, fixture.signature)
			handlerErrorsExpectOne(t, recorder.take(), testCase.request, check, fixture.signature)
		})
	}

	verifier := handlerVerifier(t, fixture.signedAt, fixture.keys, withRecorder)

	t.Run("callback error", func(t *testing.T) {
		request := handlerRequest(t, http.MethodPost, fixture.header, fixture.body)
		handler := verifier.Handler(func(context.Context, *webhook.Event) error { return handlerCallbackErr })
		handlerServe(handler, request)
		isCallbackErr := func(err error) bool { return errors.Is(err, handlerCallbackErr) }
		handlerErrorsExpectOne(t, recorder.take(), request, isCallbackErr, fixture.signature)
	})

	t.Run("success", func(t *testing.T) {
		request := handlerRequest(t, http.MethodPost, fixture.header, fixture.body)
		if response := handlerServe(verifier.Handler(succeed), request); response.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", response.Code)
		}
		if records := recorder.take(); len(records) != 0 {
			t.Fatalf("error handler called %d times on 200, want 0", len(records))
		}
	})

	t.Run("nil error handler", func(t *testing.T) {
		for _, testCase := range handlerRejectCases(t, fixture, webhook.WithErrorHandler(nil)) {
			response := handlerServe(testCase.verifier.Handler(succeed), testCase.request)
			if response.Code != testCase.want {
				t.Errorf("%s: status = %d, want %d", testCase.name, response.Code, testCase.want)
			}
		}
	})
}

func TestHandler_Concurrent(t *testing.T) {
	fixture := handlerSetup(t)
	recorder := &handlerErrorsRecorder{}
	verifier := handlerVerifier(t, fixture.signedAt, fixture.keys, webhook.WithErrorHandler(recorder.record))
	handler := verifier.Handler(func(context.Context, *webhook.Event) error { return nil })
	wrongKeyHeader := fixture.sign(t, generateKey(t), fixture.body)

	var group sync.WaitGroup
	for range 16 {
		group.Go(func() {
			for range 4 {
				valid := handlerServe(handler, handlerRequest(t, http.MethodPost, fixture.header, fixture.body))
				if valid.Code != http.StatusOK {
					t.Errorf("valid request status = %d, want 200", valid.Code)
				}
				invalid := handlerServe(handler, handlerRequest(t, http.MethodPost, wrongKeyHeader, fixture.body))
				if invalid.Code != http.StatusUnauthorized {
					t.Errorf("wrong-key request status = %d, want 401", invalid.Code)
				}
			}
		})
	}
	group.Wait()

	if records := recorder.take(); len(records) != 64 {
		t.Fatalf("error handler recorded %d errors, want 64", len(records))
	}
}
