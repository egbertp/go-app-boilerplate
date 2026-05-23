package handler

import (
	"github.com/egbertp/go-app-boilerplate/internal/server"
)

// Handlers is the registry of all HTTP handlers, wired in the router.
type Handlers struct {
	Health  *HealthHandler
	OpenAPI *OpenAPIHandler
	Example *ExampleHandler
}

func New(s *server.Server) *Handlers {
	return &Handlers{
		Health:  NewHealthHandler(s),
		OpenAPI: NewOpenAPIHandler(s),
		Example: NewExampleHandler(s),
	}
}
