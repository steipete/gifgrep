package imageinput

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestImageRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "gifgrep" || r.Method != http.MethodGet {
			t.Errorf("unexpected image request %q from %q", r.Method, r.UserAgent())
		}
		if r.URL.Path != "/ok" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, "GIF89a")
	}))
	defer srv.Close()
	data, err := Fetch(srv.URL+"/ok", time.Second)
	if err != nil || string(data) != "GIF89a" {
		t.Fatalf("fetch = %q, %v", data, err)
	}
	if _, err := Fetch(srv.URL+"/missing", time.Second); err == nil || err.Error() != "http 404" {
		t.Fatalf("missing image: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	resp, err := Open(ctx, srv.URL+"/ok", time.Second)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request: %v", err)
	}
}
