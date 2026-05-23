package handler

import (
	"net/http"
	"time"

	"github.com/egbertp/go-app-boilerplate/internal/server"
)

type HealthHandler struct {
	Base
	startedAt time.Time
}

func NewHealthHandler(s *server.Server) *HealthHandler {
	return &HealthHandler{
		Base:      NewBase(s),
		startedAt: time.Now(),
	}
}

type healthResponse struct {
	Status string    `json:"status"`
	Env    string    `json:"env"`
	Uptime string    `json:"uptime"`
	Time   time.Time `json:"time"`
}

// Check reports liveness. Extend it with real dependency checks (database,
// cache, downstream services) and return 503 when any of them fail.
func (h *HealthHandler) Check(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, healthResponse{
		Status: "ok",
		Env:    h.server.Config.Env,
		Uptime: time.Since(h.startedAt).Round(time.Second).String(),
		Time:   time.Now().UTC(),
	})
}
