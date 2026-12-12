// Command virtualaccounts lists up to five virtual accounts in the Bridge sandbox and prints
// how many it got and each one's id. It is read-only: it sends a single
// GET /virtual_accounts request.
//
// Run it from the module root:
//
//	go run ./examples/virtualaccounts
//
// It reads BRIDGE_API_KEY from the environment or, when the environment does
// not set it, from .env.test in the working directory.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	bridge "github.com/massigerardi/bridgexyz-sdk"
	"github.com/massigerardi/bridgexyz-sdk/internal/dotenv"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run lists the virtual accounts and prints the count and the ids.
func run() error {
	client, err := newClient()
	if err != nil {
		return err
	}
	params := virtualaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 5}}
	page, err := client.VirtualAccounts.ListAcrossCustomers(context.Background(), params)
	if err != nil {
		return err
	}
	fmt.Println("virtual accounts:", len(page.Data))
	for _, account := range page.Data {
		fmt.Println(account.ID)
	}
	return nil
}

// newClient loads .env.test, when present, and builds a sandbox client.
func newClient() (*bridge.Client, error) {
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return bridge.New(os.Getenv("BRIDGE_API_KEY"), bridge.WithSandbox())
}
