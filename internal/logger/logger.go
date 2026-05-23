// Package logger builds the application's zerolog.Logger from config.
package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"

	"github.com/egbertp/go-app-boilerplate/internal/config"
)

// New returns the root logger. In "json" format it writes structured logs to
// stdout (suitable for production log collectors); otherwise it uses a
// human-friendly console writer.
func New(cfg *config.Config) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	var w io.Writer = os.Stdout
	if cfg.Log.Format != "json" {
		w = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: "2006-01-02 15:04:05"}
	}

	return zerolog.New(w).
		Level(parseLevel(cfg.Log.Level)).
		With().
		Timestamp().
		Str("env", cfg.Env).
		Logger()
}

func parseLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}
