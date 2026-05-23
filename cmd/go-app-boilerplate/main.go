package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/egbertp/go-app-boilerplate/internal/config"
	"github.com/egbertp/go-app-boilerplate/internal/handler"
	"github.com/egbertp/go-app-boilerplate/internal/logger"
	"github.com/egbertp/go-app-boilerplate/internal/router"
	"github.com/egbertp/go-app-boilerplate/internal/server"
)

const shutdownTimeout = 30 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		// No logger yet; fail loudly on misconfiguration.
		panic("failed to load config: " + err.Error())
	}

	log := logger.New(cfg)

	srv := server.New(cfg, &log)
	handlers := handler.New(srv)
	srv.SetupHTTPServer(router.New(srv, handlers))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Start(); err != nil {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	<-ctx.Done()
	stop() // restore default signal handling so a second signal force-quits
	log.Info().Msg("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("server forced to shutdown")
	}

	log.Info().Msg("server exited properly")
}
