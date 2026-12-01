package shared

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestUnreadableResponseError(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &UnreadableResponseError{StatusCode: 200, Err: io.ErrUnexpectedEOF})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Error("errors.Is(err, io.ErrUnexpectedEOF) = false, want true")
	}
	unreadable, ok := errors.AsType[*UnreadableResponseError](err)
	if !ok {
		t.Fatal("errors.AsType[*UnreadableResponseError] = false, want true")
	}
	want := "bridge: HTTP 200: response body could not be read or decoded; the request may have been processed: unexpected EOF"
	if got := unreadable.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	for _, part := range []string{"HTTP 200", "may have been processed"} {
		if !strings.Contains(unreadable.Error(), part) {
			t.Errorf("Error() lacks %q", part)
		}
	}
}
