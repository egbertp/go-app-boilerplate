package handler

import (
	"net/http"

	"github.com/egbertp/go-app-boilerplate/internal/server"
	"github.com/egbertp/go-app-boilerplate/internal/validation"
)

// ExampleHandler demonstrates the typed Handle wrapper, request decoding, and
// validation. It is safe to delete once you have real handlers.
type ExampleHandler struct {
	Base
}

func NewExampleHandler(s *server.Server) *ExampleHandler {
	return &ExampleHandler{Base: NewBase(s)}
}

type GreetRequest struct {
	Name string `json:"name" validate:"required,min=2,max=50"`
}

// Validate satisfies validation.Validatable; it runs the struct-tag rules.
func (r *GreetRequest) Validate() error {
	return validation.Struct(r)
}

type GreetResponse struct {
	Message string `json:"message"`
}

// Greet is registered via handler.Handle, which decodes and validates the body
// before invoking this function.
func (h *ExampleHandler) Greet(_ *http.Request, req GreetRequest) (GreetResponse, error) {
	return GreetResponse{Message: "Hello, " + req.Name + "!"}, nil
}
