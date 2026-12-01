package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownload(t *testing.T) {
	const limit = 16
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{name: "200 with a small body", status: http.StatusOK, body: `{"paths":{}}`},
		{name: "200 at the cap", status: http.StatusOK, body: strings.Repeat("a", limit)},
		{name: "200 over the cap", status: http.StatusOK, body: strings.Repeat("a", limit+1), wantErr: true},
		{name: "500", status: http.StatusInternalServerError, body: "{}", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(testCase.body))
			}))
			defer server.Close()

			body, err := download(t.Context(), server.Client(), server.URL, limit)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("download returned %q, want an error", body)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != testCase.body {
				t.Errorf("body = %q, want %q", body, testCase.body)
			}
		})
	}
}
