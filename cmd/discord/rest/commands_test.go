package rest

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCommandRetryRechecksLock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Bucket", "commands")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := &Client{rateLimitBuckets: make(map[string]time.Time)}
	lost := errors.New("lost lock")
	checks := 0
	check := func() error {
		checks++
		if checks > 1 {
			return lost
		}
		return nil
	}
	req, err := c.request("DELETE", srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.do(t.Context(), "delete_global_application_command", guarded(check, req), nil); err != lost {
		t.Fatalf("expected lock loss after rate limit, got %v", err)
	}
}
