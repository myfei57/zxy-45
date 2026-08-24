package console

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"
)

// Server wraps the API handler with lifecycle management.
type Server struct {
	api  *API
	addr string
	srv  *http.Server
}

// NewServer creates a Server.
func NewServer(api *API, addr string) *Server {
	return &Server{api: api, addr: addr}
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.api.Router()
}

// Start begins serving and blocks until the server stops.
func (s *Server) Start() error {
	s.srv = &http.Server{Addr: s.addr, Handler: s.Handler()}
	log.Printf("tunnelops listening on %s", s.addr)
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}
	shutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.srv.Shutdown(shutCtx)
}
