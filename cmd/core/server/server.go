package server

import (
	"net/http"
	"time"

	"github.com/cufee/aftermath/internal/log"
)

type Handler struct {
	Path string
	Func http.HandlerFunc
}

func NewServer(port string, handlers []Handler, middleware ...func(http.Handler) http.Handler) *http.Server {
	mux := http.NewServeMux()
	for _, h := range handlers {
		mux.Handle(h.Path, h.Func)
	}

	var finalHandler http.Handler = mux
	for i := len(middleware) - 1; i >= 0; i-- { // Reverse order for correct chaining
		finalHandler = middleware[i](finalHandler)
	}

	return &http.Server{
		Addr:         "0.0.0.0:" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  5 * time.Second,
		Handler:      finalHandler,
	}
}

func Serve(srv *http.Server) {
	log.Info().Str("addr", srv.Addr).Msg("starting a server")
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("HTTP server stopped")
	}
}
