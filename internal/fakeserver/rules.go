package fakeserver

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// keylessPost matches the one POST route that carries neither an
// idempotency key nor a body: external account verify. It is the fake
// server's own copy, written independently of the transport's allowlist.
var keylessPost = regexp.MustCompile(`^/customers/[A-Za-z0-9_-]+/external_accounts/[A-Za-z0-9_-]+/verify$`)

// checkRequest returns one message per header or body rule the request
// breaks. path is the escaped path without /v0, and route the matched route
// (the zero Route for an unknown one). Bodiless expectations come from the
// route alone, never from a central table.
func checkRequest(method, path string, header http.Header, body []byte, route Route) []string {
	var violations []string
	if header.Get("Api-Key") != APIKey {
		violations = append(violations, "Api-Key is missing or is not fakeserver.APIKey")
	}
	if userAgent := header.Get("User-Agent"); !strings.HasPrefix(userAgent, "bridge-sdk-go/") {
		violations = append(violations, fmt.Sprintf("User-Agent %q lacks the prefix bridge-sdk-go/", userAgent))
	}
	for _, name := range []string{"Content-Type", "Accept"} {
		if value := header.Get(name); value != "application/json" {
			violations = append(violations, fmt.Sprintf("%s is %q, want application/json", name, value))
		}
	}
	keyless := method == http.MethodPost && keylessPost.MatchString(path)
	_, hasKey := header["Idempotency-Key"]
	switch {
	case method == http.MethodPost && !keyless && strings.TrimSpace(header.Get("Idempotency-Key")) == "":
		violations = append(violations, "POST lacks a non-blank Idempotency-Key")
	case (method != http.MethodPost || keyless) && hasKey:
		violations = append(violations, "carries an Idempotency-Key it must not send")
	}
	if (keyless || route.ExpectEmptyBody) && len(body) > 0 {
		violations = append(violations, "carries a body on a bodiless route")
	}
	return violations
}
