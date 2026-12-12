// Command specdrift compares the vendored Bridge OpenAPI spec with the
// current latest.json and reports structural changes to the operations
// docs/SCHEMA-MAP.md puts in scope and to the components they reference
// through $ref.
//
// Run it manually from the module root before a release. It never runs in CI
// (D-13):
//
//	go run ./internal/cmd/specdrift [-vendored file] [-schema-map file] [-current file]
//
// The flags are:
//
//	-vendored    the vendored spec (default spec/bridge-openapi.json)
//	-schema-map  the schema map holding the in-scope operations
//	             (default docs/SCHEMA-MAP.md)
//	-current     read the current spec from this file instead of fetching
//	             latest.json
//
// The comparison ignores description, summary, example and examples keys,
// except schema properties with those names. The exit codes are (CD-27):
//
//	0  no in-scope structural change. A notice is printed when the file
//	   changed anyway (wording, examples or out-of-scope changes only)
//	1  in-scope operations or components were added, removed or changed
//	2  the check could not run: bad flags, an unreadable or invalid file,
//	   or a fetch error
//
// The command only reads. Re-vendoring the spec stays a manual step.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/massigerardi/bridgexyz-sdk/internal/schemamap"
)

// Exit codes (CD-27).
const (
	exitClean = 0
	exitDrift = 1
	exitError = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, fetchLatest))
}

// run parses args, loads the vendored and current specs, prints their
// SHA-256 values and the drift report to stdout, and returns the exit code.
// fetch supplies the current spec unless -current names a file.
func run(args []string, stdout, stderr io.Writer, fetch func(context.Context) ([]byte, error)) int {
	flags := flag.NewFlagSet("specdrift", flag.ContinueOnError)
	flags.SetOutput(stderr)
	vendoredPath := flags.String("vendored", "spec/bridge-openapi.json", "the vendored spec")
	schemaMapPath := flags.String("schema-map", "docs/SCHEMA-MAP.md", "the schema map holding the in-scope operations")
	currentPath := flags.String("current", "", "read the current spec from this file instead of fetching latest.json")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitClean
		}
		return fail(stderr, err)
	}
	if flags.NArg() > 0 {
		return fail(stderr, fmt.Errorf("unexpected argument %q", flags.Arg(0)))
	}
	vendoredBytes, err := os.ReadFile(*vendoredPath)
	if err != nil {
		return fail(stderr, err)
	}
	routes, err := readScope(*schemaMapPath)
	if err != nil {
		return fail(stderr, err)
	}
	currentBytes, err := currentSpec(*currentPath, fetch)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "vendored SHA-256: %x\n", sha256.Sum256(vendoredBytes))
	fmt.Fprintf(stdout, "current SHA-256: %x\n", sha256.Sum256(currentBytes))
	drift, err := check(vendoredBytes, currentBytes, routes)
	if err != nil {
		return fail(stderr, err)
	}
	return printReport(stdout, drift, bytes.Equal(vendoredBytes, currentBytes))
}

// fail writes err to stderr with the specdrift prefix and returns exitError.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "specdrift: "+err.Error())
	return exitError
}

// readScope reads the schema map at path and returns its documented routes.
func readScope(path string) ([]route, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	operations, err := schemamap.Parse(file)
	if err != nil {
		return nil, err
	}
	return documentedRoutes(operations), nil
}

// currentSpec reads the current spec from path, or calls fetch once when
// path is empty.
func currentSpec(path string, fetch func(context.Context) ([]byte, error)) ([]byte, error) {
	if path != "" {
		return os.ReadFile(path)
	}
	return fetch(context.Background())
}

// check decodes both specs, refuses a documented route missing from the
// vendored spec, and compares them.
func check(vendoredBytes, currentBytes []byte, routes []route) (report, error) {
	vendored, err := parseDocument("the vendored spec", vendoredBytes)
	if err != nil {
		return report{}, err
	}
	current, err := parseDocument("the current spec", currentBytes)
	if err != nil {
		return report{}, err
	}
	for _, documented := range routes {
		if _, ok := vendored.operation(documented); !ok {
			return report{}, fmt.Errorf("documented operation %s is missing from the vendored spec", documented)
		}
	}
	return compareDocuments(vendored, current, routes), nil
}

// printReport writes every report entry, or the no-drift or notice line when
// the report is empty, and returns the exit code.
func printReport(stdout io.Writer, drift report, sameBytes bool) int {
	sections := []struct {
		prefix  string
		entries []string
	}{
		{"added operation: ", drift.addedOperations},
		{"removed operation: ", drift.removedOperations},
		{"changed operation: ", drift.changedOperations},
		{"added component: ", drift.addedComponents},
		{"removed component: ", drift.removedComponents},
		{"changed component: ", drift.changedComponents},
	}
	found := false
	for _, section := range sections {
		for _, entry := range section.entries {
			fmt.Fprintln(stdout, section.prefix+entry)
			found = true
		}
	}
	switch {
	case found:
		return exitDrift
	case sameBytes:
		fmt.Fprintln(stdout, "no drift")
	default:
		fmt.Fprintln(stdout, "notice: the spec file changed, but nothing in scope changed structurally (wording, examples or out-of-scope changes only)")
	}
	return exitClean
}
