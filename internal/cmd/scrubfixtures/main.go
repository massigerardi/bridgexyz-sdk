// Command scrubfixtures turns a Blinx sandbox capture into a fixture that is
// safe to commit (D-09). It writes only the capture's response.body, with
// every string outside a fixed allowlist replaced by a placeholder:
//
//	go run ./internal/cmd/scrubfixtures -in <capture> -out <file>
//
// The output uses two-space indentation and ends with one newline. The same
// input always gives byte-identical output. Scrubbed files are never edited
// by hand: fix a rule here and run the command again. The command exits 1 on
// any error and never prints a value from the capture.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run parses args, scrubs the capture named by -in and writes the fixture to
// -out. It returns the exit code and reports errors to stderr.
func run(args []string, stderr io.Writer) int {
	flags := flag.NewFlagSet("scrubfixtures", flag.ContinueOnError)
	flags.SetOutput(stderr)
	inPath := flags.String("in", "", "the Blinx capture to read")
	outPath := flags.String("out", "", "the fixture file to write")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if *inPath == "" || *outPath == "" || flags.NArg() > 0 {
		return fail(stderr, errors.New("usage: scrubfixtures -in <capture> -out <file>"))
	}
	capture, err := os.ReadFile(*inPath)
	if err != nil {
		return fail(stderr, err)
	}
	fixture, err := scrubCapture(capture)
	if err != nil {
		return fail(stderr, err)
	}
	if err := os.WriteFile(*outPath, fixture, 0o600); err != nil {
		return fail(stderr, err)
	}
	return 0
}

// fail prints err to stderr and returns the error exit code.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "scrubfixtures: %v\n", err)
	return 1
}
