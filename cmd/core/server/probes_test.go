package server

import (
	"context"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestProbes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		running, stop := context.WithCancel(t.Context())
		defer stop()
		calls := 0
		probes := Probes(running, func(ctx context.Context) error {
			calls++
			if calls == 1 {
				<-ctx.Done()
			}
			return ctx.Err()
		})
		check := func(want int) {
			for _, h := range probes {
				w := httptest.NewRecorder()
				h.Func(w, httptest.NewRequest("GET", "/", nil))
				if h.Path == "GET /readyz" && w.Code != want || h.Path == "GET /livez" && w.Code != 200 {
					t.Fatalf("%s returned %d", h.Path, w.Code)
				}
			}
		}
		check(503)
		check(503)
		time.Sleep(2 * time.Second)
		check(200)
		stop()
		check(503)
		if calls != 2 {
			t.Fatalf("got %d pings", calls)
		}
	})
}
