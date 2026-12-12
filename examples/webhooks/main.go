// Command webhooks lists the developer's webhook endpoints in the Bridge
// sandbox and prints how many it got and each one's id and status. It is
// read-only: it sends a single GET /webhooks request.
//
// Run it from the module root:
//
//	go run ./examples/webhooks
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
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run lists the webhook endpoints and prints the count, ids and statuses.
func run() error {
	client, err := newClient()
	if err != nil {
		return err
	}
	page, err := client.Webhooks.List(context.Background())
	if err != nil {
		return err
	}
	fmt.Println("webhook endpoints:", len(page.Data))
	for _, endpoint := range page.Data {
		fmt.Println(endpoint.ID, endpoint.Status)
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
