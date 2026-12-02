package transport

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/massigerardi/bridge-sdk/shared"
)

// keylessPostPaths lists the POST routes that never carry an idempotency key
// or a body. Each pattern is anchored and matched against the escaped path, so
// an escaped "/" in an id or an extra segment never qualifies (CD-1). A new
// entry needs sandbox evidence and a test in the same change.
var keylessPostPaths = []*regexp.Regexp{
	regexp.MustCompile(`^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$`),
}

// checkPolicy refuses a request that breaks the transport policy, before any
// I/O. It runs these steps in order and returns the first failure:
//
//  1. path check (checkPath);
//  2. method allowlist: GET, POST, PUT or DELETE;
//  3. body rules: GET and DELETE carry no body;
//  4. idempotency: only a POST outside the keyless allowlist carries a key,
//     and it must carry a valid one.
//
// FND-09's refusal of simulate_ routes on a live client goes between the body
// rules and idempotency, as AGENTS.md states.
func (c *Client) checkPolicy(request Request) error {
	if err := checkPath(request.Path); err != nil {
		return err
	}
	if err := checkMethod(request.Method); err != nil {
		return err
	}
	if err := checkBody(request); err != nil {
		return err
	}
	return checkIdempotency(request)
}

// checkPath refuses a path that does not start with "/", holds "?", "#", "\",
// whitespace or a control character, or has a segment that is empty, cannot
// be unescaped, or unescapes to "." or "..". The error never contains path.
func checkPath(path string) error {
	invalid := &shared.ValidationError{
		Field:   "path",
		Message: "must be an absolute, escaped path of non-empty segments with no query, fragment, backslash, whitespace, control character or dot segment",
	}
	rest, ok := strings.CutPrefix(path, "/")
	if !ok || strings.ContainsAny(rest, `?#\`) || strings.ContainsFunc(rest, isSpaceOrControl) {
		return invalid
	}
	for segment := range strings.SplitSeq(rest, "/") {
		unescaped, err := url.PathUnescape(segment)
		if err != nil || segment == "" || unescaped == "." || unescaped == ".." {
			return invalid
		}
	}
	return nil
}

// isSpaceOrControl reports whether character is whitespace or a control
// character.
func isSpaceOrControl(character rune) bool {
	return unicode.IsSpace(character) || unicode.IsControl(character)
}

// checkMethod refuses any method other than GET, POST, PUT or DELETE,
// compared case-sensitively. The error never contains method.
func checkMethod(method string) error {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete:
		return nil
	default:
		return &shared.ValidationError{Field: "method", Message: "must be GET, POST, PUT or DELETE"}
	}
}

// checkBody refuses a GET or DELETE that carries a body.
func checkBody(request Request) error {
	if request.Body != nil && (request.Method == http.MethodGet || request.Method == http.MethodDelete) {
		return shared.ErrBodyNotAllowed
	}
	return nil
}

// checkIdempotency refuses a key on a non-POST or on a keyless POST, a body on
// a keyless POST, and a missing, blank or invalid key on any other POST.
func checkIdempotency(request Request) error {
	if request.Method != http.MethodPost {
		if request.IdempotencyKey != "" {
			return shared.ErrIdempotencyKeyNotAllowed
		}
		return nil
	}
	if isKeylessPost(request.Path) {
		if request.IdempotencyKey != "" {
			return shared.ErrIdempotencyKeyNotAllowed
		}
		if request.Body != nil {
			return shared.ErrBodyNotAllowed
		}
		return nil
	}
	if !request.IdempotencyKey.Valid() {
		return shared.ErrIdempotencyKeyRequired
	}
	return nil
}

// isKeylessPost reports whether the escaped path matches an entry of
// keylessPostPaths.
func isKeylessPost(path string) bool {
	for _, pattern := range keylessPostPaths {
		if pattern.MatchString(path) {
			return true
		}
	}
	return false
}
