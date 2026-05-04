package middleware

import (
	"github.com/egbertp/go-app-boilerplate/internal/server"
)

type Middlewares struct {
	Global          *GlobalMiddlewares
}


func NewMiddlewares(s *server.Server) *Middlewares {

	if s.LoggerService != nil {
	}

	return &Middlewares{
		Global:          NewGlobalMiddlewares(s),
	}
}
