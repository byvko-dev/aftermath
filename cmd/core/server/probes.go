package server

import (
	"context"
	"net/http"
	"sync"
	"time"
)

func Probes(running context.Context, ping func(context.Context) error) []Handler {
	var mu sync.Mutex
	var checked time.Time
	var healthy bool
	ready := func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if running.Err() == nil && time.Since(checked) >= 2*time.Second {
			ctx, cancel := context.WithTimeout(running, time.Second)
			defer cancel()
			healthy = ping(ctx) == nil
			checked = time.Now()
		}
		if !healthy || running.Err() != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}
	return []Handler{
		{Path: "GET /livez", Func: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }},
		{Path: "GET /readyz", Func: ready},
	}
}
