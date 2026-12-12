package transport

import (
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// countingBody is a request body whose MarshalJSON counts its calls.
type countingBody struct {
	marshals *atomic.Int64
}

func (b countingBody) MarshalJSON() ([]byte, error) {
	b.marshals.Add(1)
	return []byte(`{"a":"b"}`), nil
}

func TestSend_Policy(t *testing.T) {
	keys := map[string]shared.IdempotencyKey{"empty key": "", "blank key": "   ", "CRLF key": "k\r\nX-Evil: 1"}
	for name, key := range keys {
		t.Run(name, func(t *testing.T) {
			var calls, marshals atomic.Int64
			client, err := New("sk-test-x", true, countingClient(&calls))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			request := Request{Method: http.MethodPost, Path: "/transfers", Body: countingBody{&marshals}, IdempotencyKey: key}
			if err := client.Send(t.Context(), request, nil); !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
				t.Fatalf("error = %v, want ErrIdempotencyKeyRequired", err)
			}
			if calls.Load() != 0 || marshals.Load() != 0 {
				t.Errorf("calls = %d, marshals = %d, want 0 and 0", calls.Load(), marshals.Load())
			}
		})
	}
}

func TestSend_MarshalOnce(t *testing.T) {
	var calls, marshals atomic.Int64
	client, err := New("sk-test-x", true, countingClient(&calls))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := client.Post(t.Context(), "/transfers", "k1", countingBody{&marshals}, nil); err != nil {
		t.Fatalf("Post: %v", err)
	}
	if marshals.Load() != 1 || calls.Load() != 1 {
		t.Errorf("marshals = %d, calls = %d, want 1 and 1", marshals.Load(), calls.Load())
	}
}

func TestSend_MarshalFailure(t *testing.T) {
	var calls atomic.Int64
	client, err := New("sk-test-x", true, countingClient(&calls))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = client.Post(t.Context(), "/transfers", "k1", make(chan int), nil)
	if err == nil || !strings.HasPrefix(err.Error(), "bridge:") {
		t.Fatalf("error = %v, want a bridge: encode error", err)
	}
	if calls.Load() != 0 {
		t.Errorf("calls = %d, want 0", calls.Load())
	}
}

func TestSend_NoRetry(t *testing.T) {
	var calls atomic.Int64
	double := roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, errors.New("connection reset")
	})
	client, err := New("sk-test-x", true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := client.Post(t.Context(), "/transfers", "k1", map[string]string{"a": "b"}, nil); err == nil {
		t.Fatal("error = nil, want a transport error")
	}
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}
}

func TestSend_ConcurrentPosts(t *testing.T) {
	var calls atomic.Int64
	client, err := New("sk-test-x", true, countingClient(&calls))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	const goroutines = 20
	errs := make(chan error, goroutines)
	var group sync.WaitGroup
	for range goroutines {
		group.Go(func() {
			var out map[string]any
			errs <- client.Post(t.Context(), "/transfers", "k1", map[string]string{"a": "b"}, &out)
		})
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("Post: %v", err)
		}
	}
	if calls.Load() != goroutines {
		t.Errorf("calls = %d, want %d", calls.Load(), goroutines)
	}
}
