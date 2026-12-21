package imageinput

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Open returns a successful response for streaming. The caller closes its body.
func Open(ctx context.Context, rawURL string, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gifgrep")
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return resp, nil
}

func Fetch(rawURL string, timeout time.Duration) ([]byte, error) {
	resp, err := Open(context.Background(), rawURL, timeout)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	return Read(resp.Body)
}
