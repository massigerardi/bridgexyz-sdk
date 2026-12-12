// Command associatedpersons lists the associated persons of one business
// customer in the Bridge sandbox and prints how many it got and each one's id.
// It is read-only: it sends a single
// GET /customers/{customerID}/associated_persons request. Bridge has no global
// associated-persons list, so the business customer id is required.
//
// Run it from the module root:
//
//	go run ./examples/associatedpersons -customer <id>
//
// It reads BRIDGE_API_KEY from the environment or, when the environment does
// not set it, from .env.test in the working directory.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"

	bridge "github.com/massigerardi/bridgexyz-sdk"
	"github.com/massigerardi/bridgexyz-sdk/internal/dotenv"
)

func main() {
	customerID := flag.String("customer", "", "id of the business customer whose associated persons to list (required)")
	flag.Parse()
	if *customerID == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*customerID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run lists the customer's associated persons and prints the count and the
// ids.
func run(customerID string) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	page, err := client.AssociatedPersons.List(context.Background(), customerID)
	if err != nil {
		return err
	}
	fmt.Println("associated persons:", len(page.Data))
	for _, person := range page.Data {
		fmt.Println(person.ID)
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
