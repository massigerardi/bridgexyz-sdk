// Package fakeserver is the offline stand-in for the Bridge API in tests. It
// serves literal JSON fixtures from the module-root testdata/ for exact
// "METHOD /escaped/path" routes, records every request, and reports every
// broken header rule. Its rules are written independently of the SDK's
// transport and never import it, so a transport bug cannot hide behind a
// shared rule.
//
// The client from HTTPClient accepts only https://api.sandbox.bridge.xyz/v0/
// URLs and sends a rewritten copy of each request to the local server, so no
// offline request ever reaches a real host.
package fakeserver

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

// APIKey is the sandbox API key the fake server expects in every Api-Key
// header.
const APIKey = "sk-test-fake"

const (
	// bridgeHost is the only host the HTTPClient accepts.
	bridgeHost = "api.sandbox.bridge.xyz"
	// versionPrefix starts every Bridge path and is stripped from route keys.
	versionPrefix = "/v0"
	// clientTimeout bounds every request sent through HTTPClient.
	clientTimeout = 10 * time.Second
)

// Route is the canned response for one route. Fixture is a path relative to
// the module-root testdata/, served byte for byte; an empty Fixture means an
// empty body. Header is copied onto the response (for example X-Request-Id or
// Retry-After). ExpectEmptyBody reports any request body sent to the route.
type Route struct {
	// Status is the response status code.
	Status int
	// Fixture is the response body file, relative to testdata/.
	Fixture string
	// Header holds the response headers.
	Header http.Header
	// ExpectEmptyBody makes the server report a non-empty request body.
	ExpectEmptyBody bool
}

// Request is one request as the fake server received it. Path is the escaped
// path without the /v0 prefix and RawQuery the query without "?".
type Request struct {
	// Method is the HTTP method.
	Method string
	// Path is the escaped path without the /v0 prefix.
	Path string
	// RawQuery is the query without "?".
	RawQuery string
	// Header holds the request headers.
	Header http.Header
	// Body is the request body.
	Body []byte
}

// Server is an http.Handler that checks every request against the fake
// server's rules, answers with the route's fixture and records the request.
// It is safe for concurrent use.
type Server struct {
	report   func(format string, args ...any)
	routes   map[string]Route
	local    *httptest.Server
	mu       sync.Mutex
	requests []Request
}

// New starts a local httptest server around NewHandler, with t.Errorf as the
// report func, and closes it in t.Cleanup. Tests build a transport client
// with APIKey, the sandbox flag and the Server's HTTPClient.
func New(t testing.TB, routes map[string]Route) *Server {
	t.Helper()
	server := NewHandler(t.Errorf, routes)
	server.local = httptest.NewServer(server)
	t.Cleanup(server.local.Close)
	return server
}

// NewHandler returns a Server that serves routes and sends every rule
// violation to report. It starts no listener, so its HTTPClient refuses every
// request; the package's own tests call ServeHTTP directly.
func NewHandler(report func(format string, args ...any), routes map[string]Route) *Server {
	return &Server{report: report, routes: routes}
}

// HTTPClient returns a client whose RoundTripper accepts only https requests
// to api.sandbox.bridge.xyz under /v0/. Any other request is reported and
// fails without being sent. An accepted request is cloned, and the clone is
// sent to the local server; the caller's request is never mutated.
func (s *Server) HTTPClient() *http.Client {
	return &http.Client{Transport: hostRewriter{server: s}, Timeout: clientTimeout}
}

// Recorded returns a copy of the requests received so far, in arrival order.
func (s *Server) Recorded() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// ServeHTTP records the request, reports every rule violation and answers
// with the route's status, headers and fixture bytes. An unknown route is
// answered 404 {} and an unreadable fixture 500 {}, both reported.
func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		s.report("fake server: read body of %s %s: %v", request.Method, request.URL.EscapedPath(), err)
		writeEmptyJSON(writer, http.StatusBadRequest)
		return
	}
	path, hasPrefix := strings.CutPrefix(request.URL.EscapedPath(), versionPrefix)
	if !hasPrefix {
		s.report("fake server: %s %s: path lacks the %s prefix", request.Method, request.URL.EscapedPath(), versionPrefix)
	}
	s.record(Request{Method: request.Method, Path: path, RawQuery: request.URL.RawQuery, Header: request.Header.Clone(), Body: body})

	route, known := s.routes[request.Method+" "+path]
	for _, violation := range checkRequest(request.Method, path, request.Header, body, route) {
		s.report("fake server: %s %s: %s", request.Method, path, violation)
	}
	if !known {
		s.report("fake server: no route for %s %s", request.Method, path)
		writeEmptyJSON(writer, http.StatusNotFound)
		return
	}
	fixture, err := readFixture(route.Fixture)
	if err != nil {
		s.report("fake server: read fixture for %s %s: %v", request.Method, path, err)
		writeEmptyJSON(writer, http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	for name, values := range route.Header {
		writer.Header()[name] = slices.Clone(values)
	}
	writer.WriteHeader(route.Status)
	if _, err := writer.Write(fixture); err != nil {
		s.report("fake server: write response for %s %s: %v", request.Method, path, err)
	}
}

// record appends request to the recorded requests under the mutex.
func (s *Server) record(request Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, request)
}

// writeEmptyJSON answers with status and the body {}.
func writeEmptyJSON(writer http.ResponseWriter, status int) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = io.WriteString(writer, "{}")
}

// readFixture reads fixture, a path relative to the module-root testdata/.
// An empty fixture is an empty body.
func readFixture(fixture string) ([]byte, error) {
	if fixture == "" {
		return nil, nil
	}
	root, err := testkit.Root()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(root, "testdata", filepath.FromSlash(fixture)))
}

// hostRewriter is the RoundTripper behind HTTPClient.
type hostRewriter struct {
	server *Server
}

// RoundTrip refuses a request that is not https to the sandbox host under
// /v0/, and otherwise sends a clone of it to the local server.
func (r hostRewriter) RoundTrip(request *http.Request) (*http.Response, error) {
	err := checkTarget(request.URL)
	if err == nil && r.server.local == nil {
		err = errors.New("HTTPClient needs a Server started by New")
	}
	if err != nil {
		if request.Body != nil {
			_ = request.Body.Close()
		}
		r.server.report("fake server: %v", err)
		return nil, fmt.Errorf("fake server: %w", err)
	}
	clone := request.Clone(request.Context())
	clone.URL.Scheme = "http"
	clone.URL.Host = r.server.local.Listener.Addr().String()
	clone.Host = ""
	return r.server.local.Client().Transport.RoundTrip(clone)
}

// checkTarget refuses a URL whose scheme is not https, whose host is not the
// sandbox host or whose escaped path does not start with /v0/.
func checkTarget(target *url.URL) error {
	switch {
	case target.Scheme != "https":
		return fmt.Errorf("refused scheme %q, want https", target.Scheme)
	case target.Host != bridgeHost:
		return fmt.Errorf("refused host %q, want %s", target.Host, bridgeHost)
	case !strings.HasPrefix(target.EscapedPath(), versionPrefix+"/"):
		return fmt.Errorf("refused path %q, want the %s/ prefix", target.EscapedPath(), versionPrefix)
	}
	return nil
}
