// Command {{.AppName}} is the {{.AppName}} HTTP service entrypoint.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"{{.ModulePath}}/internal/config"
	"{{.ModulePath}}/internal/handler"
	"{{.ModulePath}}/internal/repository"
	"{{.ModulePath}}/internal/service"
	"{{.ModulePath}}/internal/web"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cfg := config.Load()

	logger := newLogger()

	// Wire dependencies from the inside out: repository → service → handler.
	repo := repository.NewMemoryGreetingRepository()
	greetings := service.NewGreetingService(repo, cfg.GreetingPrefix)
	httpHandler := handler.NewHTTP(greetings)

	// The HTTP adapter owns the API routes; the SPA handler is the fallback for
	// everything else so client-side routes render the embedded UI. The adapter
	// already returns a routed handler, so no outer mux is needed.
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpHandler.Handler(web.SPAHandler()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.WithFields(logrus.Fields{"version": version, "addr": cfg.Addr}).Info("{{.AppName}} listening")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.WithError(err).Fatal("http server failed")
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.WithError(err).Error("graceful shutdown failed")
	}
}

// newLogger returns the process logger configured as JSON, with the level
// taken from LOG_LEVEL (default info). It configures the logrus standard
// logger in place so the handler's package-level logging shares the format.
// Unknown levels fall back to info.
func newLogger() *logrus.Logger {
	logger := logrus.StandardLogger()
	logger.SetFormatter(&logrus.JSONFormatter{})

	level := logrus.InfoLevel
	if raw := os.Getenv("LOG_LEVEL"); raw != "" {
		parsed, err := logrus.ParseLevel(raw)
		if err != nil {
			logger.WithField("log_level", raw).Warn("invalid LOG_LEVEL, defaulting to info")
		} else {
			level = parsed
		}
	}
	logger.SetLevel(level)
	return logger
}
