// Command exchangerates reads Bridge's indicative USD to MXN exchange rate in
// the sandbox and prints the midmarket, buy and sell rates and when Bridge
// last updated them. It is read-only: it sends a single GET /exchange_rates
// request.
//
// Run it from the module root:
//
//	go run ./examples/exchangerates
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
	"time"

	bridge "github.com/massigerardi/bridgexyz-sdk"
	"github.com/massigerardi/bridgexyz-sdk/internal/dotenv"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run reads the USD to MXN rate and prints it.
func run() error {
	client, err := newClient()
	if err != nil {
		return err
	}
	rate, err := client.ExchangeRates.Get(context.Background(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		return err
	}
	fmt.Println("pair:", shared.CurrencyUSD, "to", shared.CurrencyMXN)
	fmt.Println("midmarket rate:", rate.MidmarketRate)
	fmt.Println("buy rate:", rate.BuyRate)
	fmt.Println("sell rate:", rate.SellRate)
	fmt.Println("updated at:", rate.UpdatedAt.Format(time.RFC3339))
	return nil
}

// newClient loads .env.test, when present, and builds a sandbox client.
func newClient() (*bridge.Client, error) {
	if err := dotenv.Load(".env.test"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return bridge.New(os.Getenv("BRIDGE_API_KEY"), bridge.WithSandbox())
}
