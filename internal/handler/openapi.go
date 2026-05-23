package handler

import (
	"net/http"
	"os"

	"github.com/egbertp/go-app-boilerplate/internal/server"
)

type OpenAPIHandler struct {
	Base
}

func NewOpenAPIHandler(s *server.Server) *OpenAPIHandler {
	return &OpenAPIHandler{Base: NewBase(s)}
}

// ServeUI renders the Stoplight Elements documentation page. The page and the
// OpenAPI specs it references are served from the static/ directory, so the
// process must be run from the project root.
func (h *OpenAPIHandler) ServeUI(w http.ResponseWriter, r *http.Request) {
	page, err := os.ReadFile("static/stoplight-elements.html")
	if err != nil {
		WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(page)
}
