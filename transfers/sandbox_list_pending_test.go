package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestSandboxListPending(t *testing.T) {
	service := transfers.NewService(sandboxtest.Client(t))

	page, err := service.ListPending(t.Context(), transfers.ListPendingParams{CursorParams: shared.CursorParams{Limit: 100}})
	if err != nil {
		t.Fatalf("ListPending: %v", err)
	}
	t.Logf("pending: count %d, %d items", page.Count, len(page.Data))
	for _, transfer := range page.Data {
		t.Logf("pending transfer %s in state %s", transfer.ID, transfer.State)
	}

	seen := map[string]bool{}
	for transfer, err := range service.AllPending(t.Context(), transfers.ListPendingParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("AllPending: %v", err)
		}
		t.Logf("AllPending yielded transfer %s in state %s", transfer.ID, transfer.State)
		if seen[transfer.ID] {
			t.Errorf("AllPending yielded transfer %s twice", transfer.ID)
		}
		seen[transfer.ID] = true
		if len(seen) == 3 {
			break
		}
	}
	t.Logf("AllPending yielded %d distinct transfers", len(seen))
}
