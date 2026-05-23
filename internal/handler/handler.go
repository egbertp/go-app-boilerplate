// Package handler holds HTTP handlers and the shared helpers for writing
// JSON responses and errors.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/egbertp/go-app-boilerplate/internal/errs"
	"github.com/egbertp/go-app-boilerplate/internal/middleware"
	"github.com/egbertp/go-app-boilerplate/internal/server"
	"github.com/egbertp/go-app-boilerplate/internal/validation"
)

// Base carries the shared dependencies every handler needs. Embed it in
// concrete handler structs.
type Base struct {
	server *server.Server
}

func NewBase(s *server.Server) Base {
	return Base{server: s}
}

// WriteJSON encodes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// WriteError maps err to an HTTP status and JSON body. Known *errs.HTTPError
// values keep their status and detail; anything else becomes a 500 and is
// logged with the underlying error.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var httpErr *errs.HTTPError
	if errors.As(err, &httpErr) {
		if httpErr.Status >= 500 {
			middleware.LoggerFrom(r.Context()).Error().Err(err).Msg("request failed")
		}
		WriteJSON(w, httpErr.Status, httpErr)
		return
	}

	middleware.LoggerFrom(r.Context()).Error().Err(err).Msg("unhandled error")
	WriteJSON(w, http.StatusInternalServerError, errs.NewInternalServerError())
}

// Handle adapts a typed handler into an http.HandlerFunc. It decodes and
// validates the request body into Req, invokes fn, and writes the result as
// JSON with successStatus. Use a struct (often empty) for Req when there is no
// request body.
func Handle[Req any, Res any](fn func(r *http.Request, req Req) (Res, error), successStatus int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req Req
		if err := validation.DecodeAndValidate(r, &req); err != nil {
			WriteError(w, r, err)
			return
		}

		res, err := fn(r, req)
		if err != nil {
			WriteError(w, r, err)
			return
		}

		WriteJSON(w, successStatus, res)
	}
}
