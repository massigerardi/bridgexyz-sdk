package prefundedaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
)

func TestSandboxList(t *testing.T) {
	client := sandboxtest.Client(t)

	service := prefundedaccounts.NewService(client)
	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	ids := accountIDs(page.Data)
	for index, id := range ids {
		if id == "" {
			t.Errorf("Data[%d].ID is empty", index)
		}
	}
	t.Logf("Count %d, %d items, ids %v", page.Count, len(ids), ids)
}
