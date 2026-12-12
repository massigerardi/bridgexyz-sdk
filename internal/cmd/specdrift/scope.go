package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/schemamap"
)

// operationKeys are the keys of an OpenAPI path item that hold operations.
var operationKeys = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// route is one operation: an upper-case HTTP method and a spec path.
type route struct {
	method string
	path   string
}

// String returns the route as "METHOD path".
func (r route) String() string {
	return r.method + " " + r.path
}

// documentedRoutes returns the routes of the documented schema map rows.
// Undocumented and pseudo rows are skipped.
func documentedRoutes(operations []schemamap.Operation) []route {
	var routes []route
	for _, operation := range operations {
		if operation.SpecStatus == schemamap.StatusDocumented {
			routes = append(routes, route{method: operation.Method, path: operation.Path})
		}
	}
	return routes
}

// document is a decoded OpenAPI spec.
type document struct {
	paths      map[string]any
	components map[string]any
}

// parseDocument decodes data, which must be a JSON object with a paths
// object. name identifies the document in errors.
func parseDocument(name string, data []byte) (document, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return document{}, fmt.Errorf("%s is not a JSON object: %w", name, err)
	}
	paths, ok := root["paths"].(map[string]any)
	if !ok {
		return document{}, fmt.Errorf("%s has no paths object", name)
	}
	components, _ := root["components"].(map[string]any)
	return document{paths: paths, components: components}, nil
}

// operation returns the normalised compared value of r: its operation object
// together with the path item's path-level parameters, when present.
func (d document) operation(r route) (any, bool) {
	pathItem, ok := d.paths[r.path].(map[string]any)
	if !ok {
		return nil, false
	}
	operation, ok := pathItem[strings.ToLower(r.method)]
	if !ok {
		return nil, false
	}
	compared := map[string]any{"operation": operation}
	if parameters, ok := pathItem["parameters"]; ok {
		compared["parameters"] = parameters
	}
	return normalise(compared), true
}

// component returns the normalised component named by key, "<section>/<Name>".
func (d document) component(key string) (any, bool) {
	section, name, _ := strings.Cut(key, "/")
	entries, ok := d.components[section].(map[string]any)
	if !ok {
		return nil, false
	}
	value, ok := entries[name]
	if !ok {
		return nil, false
	}
	return normalise(value), true
}

// tags returns the set of tags carried by the operations of routes.
func (d document) tags(routes []route) map[string]bool {
	tags := map[string]bool{}
	for _, r := range routes {
		for _, tag := range d.operationTags(r) {
			tags[tag] = true
		}
	}
	return tags
}

// operationTags returns the tags of the operation at r.
func (d document) operationTags(r route) []string {
	pathItem, _ := d.paths[r.path].(map[string]any)
	operation, _ := pathItem[strings.ToLower(r.method)].(map[string]any)
	values, _ := operation["tags"].([]any)
	var tags []string
	for _, value := range values {
		if tag, ok := value.(string); ok {
			tags = append(tags, tag)
		}
	}
	return tags
}

// routes returns every operation route in the document.
func (d document) routes() []route {
	var routes []route
	for path, item := range d.paths {
		pathItem, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range operationKeys {
			if _, ok := pathItem[key]; ok {
				routes = append(routes, route{method: strings.ToUpper(key), path: path})
			}
		}
	}
	return routes
}
