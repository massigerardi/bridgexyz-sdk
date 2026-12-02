// Package request builds escaped paths and url.Values queries for service packages.
package request

import (
	"net/url"
	"strings"

	"github.com/massigerardi/bridge-sdk/shared"
)

// PathSegment returns value escaped with url.PathEscape for use as one path
// segment. url.PathEscape leaves "", "." and ".." unchanged, and those would
// change the path the request is sent to, so PathSegment refuses a blank or
// whitespace-only value and exactly "." or ".." with a *shared.ValidationError
// for field. The error never contains value.
func PathSegment(field, value string) (string, error) {
	if strings.TrimSpace(value) == "" || value == "." || value == ".." {
		return "", &shared.ValidationError{Field: field, Message: "must be a non-empty ID other than . or .."}
	}
	return url.PathEscape(value), nil
}

// Path joins base and each segment with "/" by plain concatenation. It does
// not clean, resolve dot segments or re-escape, so every segment must come
// from PathSegment or be a constant.
func Path(base string, escapedSegments ...string) string {
	var path strings.Builder
	path.WriteString(base)
	for _, segment := range escapedSegments {
		path.WriteString("/")
		path.WriteString(segment)
	}
	return path.String()
}
