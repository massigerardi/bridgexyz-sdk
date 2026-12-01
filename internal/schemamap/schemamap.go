// Package schemamap parses the operations table of docs/SCHEMA-MAP.md, the
// single source of in-scope operations for the SDK and the spec drift tool.
package schemamap

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

// Spec status values of the operations table.
const (
	// StatusDocumented marks an operation present in the vendored spec.
	StatusDocumented = "documented"
	// StatusUndocumented marks an operation absent from the spec by design.
	// The drift tool skips it.
	StatusUndocumented = "undocumented"
	// StatusPseudo marks the transfer dry run, which shares POST /transfers
	// with the real create.
	StatusPseudo = "pseudo"
)

const (
	beginMarker = "<!-- schemamap:operations:begin -->"
	endMarker   = "<!-- schemamap:operations:end -->"
	columnCount = 9
)

var (
	rowIDPattern   = regexp.MustCompile(`^[A-Z]+-[0-9]+[a-z]?$`)
	methods        = []string{"GET", "POST", "PUT", "DELETE"}
	statuses       = []string{StatusDocumented, StatusUndocumented, StatusPseudo}
	separatorChars = "|-: "
)

// Operation is one row of the operations table, with its cells trimmed.
type Operation struct {
	// Row is the inventory id, for example FX-1 or TR-2d.
	Row string
	// Requirement is the v1 requirement id, for example FX-01.
	Requirement string
	// Method is the HTTP method: GET, POST, PUT or DELETE.
	Method string
	// Path is the spec's path template without the surrounding backticks.
	Path string
	// SpecComponent is the request and response schema text.
	SpecComponent string
	// Package is the Go service package.
	Package string
	// GoMethod is the Go method, for example "List / All".
	GoMethod string
	// Blinx is the Blinx facade method, or "—".
	Blinx string
	// SpecStatus is StatusDocumented, StatusUndocumented or StatusPseudo.
	SpecStatus string
}

// Parse reads the operations table between the schemamap:operations markers
// and returns its rows in document order. It returns an error when a marker
// is missing, the table has no rows, or a row breaks the grammar documented
// in the header of docs/SCHEMA-MAP.md.
func Parse(r io.Reader) ([]Operation, error) {
	lines, err := tableLines(r)
	if err != nil {
		return nil, err
	}
	var operations []Operation
	for _, line := range lines {
		operation, err := parseRow(line)
		if err != nil {
			return nil, err
		}
		operations = append(operations, operation)
	}
	if len(operations) == 0 {
		return nil, errors.New("schemamap: the operations table has no rows")
	}
	if err := checkUnique(operations); err != nil {
		return nil, err
	}
	return operations, nil
}

// tableLines returns the data rows between the markers, without the header
// row and the separator row.
func tableLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	foundBegin := false
	headerSkipped := false
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case !foundBegin:
			foundBegin = line == beginMarker
		case line == endMarker:
			return lines, nil
		case !headerSkipped:
			headerSkipped = true
		case !isSeparator(line):
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("schemamap: reading the schema map: %w", err)
	}
	if !foundBegin {
		return nil, errors.New("schemamap: missing line " + beginMarker)
	}
	return nil, errors.New("schemamap: missing line " + endMarker)
}

// isSeparator reports whether line is a |---| table separator row.
func isSeparator(line string) bool {
	return strings.Contains(line, "-") && strings.Trim(line, separatorChars) == ""
}

// parseRow splits a table row into its cells and checks each against the
// grammar.
func parseRow(line string) (Operation, error) {
	cells := splitCells(line)
	row := cells[0]
	if len(cells) != columnCount {
		return Operation{}, fmt.Errorf("schemamap: row %s: has %d cells, want %d", row, len(cells), columnCount)
	}
	if !rowIDPattern.MatchString(row) {
		return Operation{}, fmt.Errorf("schemamap: row %q: id does not match %s", row, rowIDPattern)
	}
	method, path, status := cells[2], cells[3], cells[8]
	if !slices.Contains(methods, method) {
		return Operation{}, fmt.Errorf("schemamap: row %s: unknown method %q", row, method)
	}
	if !strings.HasPrefix(path, "`/") || !strings.HasSuffix(path, "`") {
		return Operation{}, fmt.Errorf("schemamap: row %s: path %q is not a backticked path starting with /", row, path)
	}
	if !slices.Contains(statuses, status) {
		return Operation{}, fmt.Errorf("schemamap: row %s: unknown spec status %q", row, status)
	}
	return Operation{
		Row:           row,
		Requirement:   cells[1],
		Method:        method,
		Path:          strings.Trim(path, "`"),
		SpecComponent: cells[4],
		Package:       cells[5],
		GoMethod:      cells[6],
		Blinx:         cells[7],
		SpecStatus:    status,
	}, nil
}

// splitCells splits a |-delimited row into trimmed cells.
func splitCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := strings.Split(line, "|")
	for i, cell := range cells {
		cells[i] = strings.TrimSpace(cell)
	}
	return cells
}

// checkUnique refuses duplicate row ids, and two rows sharing a method and
// path when neither is a pseudo row.
func checkUnique(operations []Operation) error {
	rows := map[string]bool{}
	routeRows := map[string]string{}
	for _, operation := range operations {
		if rows[operation.Row] {
			return fmt.Errorf("schemamap: row %s: duplicate row id", operation.Row)
		}
		rows[operation.Row] = true
		if operation.SpecStatus == StatusPseudo {
			continue
		}
		route := operation.Method + " " + operation.Path
		if first, seen := routeRows[route]; seen {
			return fmt.Errorf("schemamap: rows %s and %s: both map %s", first, operation.Row, route)
		}
		routeRows[route] = operation.Row
	}
	return nil
}
