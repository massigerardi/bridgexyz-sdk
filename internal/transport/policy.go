package transport

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/massigerardi/bridgexyz-sdk/shared"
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
//  4. simulate_ refusal: a live client refuses a path with a simulate_
//     segment with shared.ErrSandboxOnly (CD-26);
//  5. idempotency: only a POST outside the keyless allowlist carries a key,
//     and it must carry a valid one.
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
	if !c.sandbox && hasSimulateSegment(request.Path) {
		return shared.ErrSandboxOnly
	}
	return checkIdempotency(request)
}

// checkPath refuses a path that does not start with "/", holds "?", "#", "\",
// whitespace or a control character, or has a segment that is empty, cannot
// be unescaped, unescapes to "." or "..", or unescapes to text holding a
// control character (such as %0A or %00). An escaped space (%20) is accepted.
// The error never contains path.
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
		if err != nil || segment == "" || unescaped == "." || unescaped == ".." || strings.ContainsFunc(unescaped, unicode.IsControl) {
			return invalid
		}
	}
	return nil
}

// hasSimulateSegment reports whether the escaped path, unescaped once and
// lower-cased, has a segment that starts with "simulate_". The whole path is
// unescaped before it is split, so an escaped "/" cannot hide a simulate_
// segment inside an id. A path that cannot be unescaped returns true, so the
// check fails closed (CD-26).
func hasSimulateSegment(path string) bool {
	unescaped, err := url.PathUnescape(path)
	if err != nil {
		return true
	}
	for segment := range strings.SplitSeq(strings.ToLower(unescaped), "/") {
		if strings.HasPrefix(segment, "simulate_") {
			return true
		}
	}
	return false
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
