package main

import (
	"reflect"
	"slices"
	"strings"
)

// componentRefPrefix starts every $ref the closure follows.
const componentRefPrefix = "#/components/"

// ignoredKeys are the documentation keys normalise removes (CD-27).
var ignoredKeys = map[string]bool{"description": true, "summary": true, "example": true, "examples": true}

// report lists the in-scope drift, each list sorted. Operations are
// "METHOD path" and components "<section>/<Name>".
type report struct {
	addedOperations   []string
	removedOperations []string
	changedOperations []string
	addedComponents   []string
	removedComponents []string
	changedComponents []string
}

// compareDocuments compares the in-scope routes, the operations added under
// in-scope tags, and the union of both documents' component closures.
func compareDocuments(vendored, current document, routes []route) report {
	var drift report
	drift.removedOperations, drift.changedOperations = compareOperations(vendored, current, routes)
	drift.addedOperations = addedOperations(vendored, current, routes)
	drift.addedComponents, drift.removedComponents, drift.changedComponents = compareComponents(vendored, current, routes)
	return drift
}

// compareOperations returns the sorted routes missing from current and the
// sorted routes whose compared values differ.
func compareOperations(vendored, current document, routes []route) (removed, changed []string) {
	for _, r := range routes {
		vendoredValue, _ := vendored.operation(r)
		currentValue, inCurrent := current.operation(r)
		switch {
		case !inCurrent:
			removed = append(removed, r.String())
		case !reflect.DeepEqual(vendoredValue, currentValue):
			changed = append(changed, r.String())
		}
	}
	slices.Sort(removed)
	slices.Sort(changed)
	return removed, changed
}

// compareComponents returns the sorted added, removed and changed components
// over the union of both documents' closures.
func compareComponents(vendored, current document, routes []route) (added, removed, changed []string) {
	components := vendored.closure(routes)
	for key := range current.closure(routes) {
		components[key] = true
	}
	for key := range components {
		vendoredValue, inVendored := vendored.component(key)
		currentValue, inCurrent := current.component(key)
		switch {
		case inVendored && inCurrent:
			if !reflect.DeepEqual(vendoredValue, currentValue) {
				changed = append(changed, key)
			}
		case inCurrent:
			added = append(added, key)
		case inVendored:
			removed = append(removed, key)
		}
	}
	slices.Sort(added)
	slices.Sort(removed)
	slices.Sort(changed)
	return added, removed, changed
}

// addedOperations returns the sorted operations present in current, absent
// from vendored, and tagged with a tag of the in-scope operations.
func addedOperations(vendored, current document, routes []route) []string {
	scopeTags := vendored.tags(routes)
	var added []string
	for _, r := range current.routes() {
		if _, inVendored := vendored.operation(r); inVendored {
			continue
		}
		if slices.ContainsFunc(current.operationTags(r), func(tag string) bool { return scopeTags[tag] }) {
			added = append(added, r.String())
		}
	}
	slices.Sort(added)
	return added
}

// closure returns the components reached through $ref from the operations of
// routes, transitively. A key whose component is absent from the document is
// still included.
func (d document) closure(routes []route) map[string]bool {
	visited := map[string]bool{}
	var pending []string
	for _, r := range routes {
		if value, ok := d.operation(r); ok {
			pending = append(pending, componentRefs(value)...)
		}
	}
	for len(pending) > 0 {
		key := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if visited[key] {
			continue
		}
		visited[key] = true
		if value, ok := d.component(key); ok {
			pending = append(pending, componentRefs(value)...)
		}
	}
	return visited
}

// componentRefs returns the "<section>/<Name>" keys of every
// #/components/<section>/<Name> $ref inside value.
func componentRefs(value any) []string {
	var keys []string
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			ref, isString := child.(string)
			if key == "$ref" && isString && strings.HasPrefix(ref, componentRefPrefix) {
				keys = append(keys, strings.TrimPrefix(ref, componentRefPrefix))
				continue
			}
			keys = append(keys, componentRefs(child)...)
		}
	case []any:
		for _, child := range typed {
			keys = append(keys, componentRefs(child)...)
		}
	}
	return keys
}

// normalise returns a deep copy of value without the description, summary,
// example and examples keys. Keys of a properties object are schema property
// names and stay, with their own subtrees normalised.
func normalise(value any) any {
	return normaliseValue(value, false)
}

// normaliseValue normalises value. inProperties reports whether value is the
// object of a properties key, whose keys are never removed.
func normaliseValue(value any, inProperties bool) any {
	switch typed := value.(type) {
	case map[string]any:
		normalised := make(map[string]any, len(typed))
		for key, child := range typed {
			if !inProperties && ignoredKeys[key] {
				continue
			}
			normalised[key] = normaliseValue(child, !inProperties && key == "properties")
		}
		return normalised
	case []any:
		normalised := make([]any, len(typed))
		for i, child := range typed {
			normalised[i] = normaliseValue(child, false)
		}
		return normalised
	default:
		return value
	}
}
