// Package router wires handlers onto a net/http ServeMux and applies the
// global middleware chain.
package router

import (
	"net/http"

	"github.com/egbertp/go-app-boilerplate/internal/handler"
	"github.com/egbertp/go-app-boilerplate/internal/middleware"
	"github.com/egbertp/go-app-boilerplate/internal/server"
)

// New builds the application's http.Handler: routes wrapped in global
// middleware (outermost first).
func New(s *server.Server, h *handler.Handlers) http.Handler {
	mux := http.NewServeMux()

	// System routes.
	mux.HandleFunc("GET /status", h.Health.Check)
	mux.HandleFunc("GET /docs", h.OpenAPI.ServeUI)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Versioned API routes.
	mux.Handle("POST /api/v1/greet", handler.Handle(h.Example.Greet, http.StatusOK))

	return middleware.Chain(mux,
		middleware.RequestID,
		middleware.Logger(*s.Logger),
		middleware.Recover(*s.Logger),
		middleware.CORS(s.Config.Server.CORSAllowedOrigins),
		middleware.SecureHeaders,
	)
}
