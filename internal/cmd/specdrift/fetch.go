package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// latestURL is the source URL of the vendored spec, as pinned in
// spec/README.md.
const latestURL = "https://withbridge-image1-sv-usw2-monorail-openapi.s3.amazonaws.com/latest.json"

// maxSpecBytes caps the downloaded spec at 32 MiB.
const maxSpecBytes = 32 << 20

// fetchLatest downloads the current latest.json.
func fetchLatest(ctx context.Context) ([]byte, error) {
	return download(ctx, &http.Client{Timeout: 30 * time.Second}, latestURL, maxSpecBytes)
}

// download GETs url with client and returns the body. It returns an error on
// a non-200 status or a body longer than limit bytes.
func download(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: status %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", url, err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("fetching %s: body exceeds %d bytes", url, limit)
	}
	return body, nil
}
