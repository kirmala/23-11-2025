package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func CreateAndRunServer(r chi.Router, addr string) error {
	server := http.Server{
		Addr:              addr,
		Handler:           r,
		IdleTimeout:       5 * time.Minute,
		ReadHeaderTimeout: time.Minute,
	}
	return server.ListenAndServe()
}
