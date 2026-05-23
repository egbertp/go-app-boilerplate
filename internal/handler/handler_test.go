package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egbertp/go-app-boilerplate/internal/config"
	"github.com/egbertp/go-app-boilerplate/internal/handler"
	"github.com/egbertp/go-app-boilerplate/internal/server"
	"github.com/rs/zerolog"
)

func testServer() *server.Server {
	log := zerolog.Nop()
	return server.New(&config.Config{Env: "test"}, &log)
}

func TestHealthCheck(t *testing.T) {
	h := handler.NewHealthHandler(testServer())

	rec := httptest.NewRecorder()
	h.Check(rec, httptest.NewRequest(http.MethodGet, "/status", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("body = %q, want it to contain status ok", rec.Body.String())
	}
}

func TestGreet(t *testing.T) {
	h := handler.NewExampleHandler(testServer())
	greet := handler.Handle(h.Greet, http.StatusOK)

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantSubstr string
	}{
		{"valid", `{"name":"Ada"}`, http.StatusOK, `"message":"Hello, Ada!"`},
		{"too short", `{"name":"A"}`, http.StatusBadRequest, `"field":"name"`},
		{"missing name", `{}`, http.StatusBadRequest, `is required`},
		{"unknown field", `{"nickname":"x"}`, http.StatusBadRequest, `invalid request body`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/greet", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			greet(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantSubstr) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tt.wantSubstr)
			}
		})
	}
}
