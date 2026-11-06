package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aziz.dev/shortener/internal/configloader"
	"aziz.dev/shortener/internal/link"
	"aziz.dev/shortener/internal/postgres"
	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"aziz.dev/shortener/internal/server"
	"github.com/sirupsen/logrus"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	if err := run(); err != nil {
		logrus.WithError(err).Fatal("shortener stopped")
	}

	logrus.Info("shortener stopped gracefully")
}

func run() error {
	cfg, err := configloader.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// ctx is cancelled on Ctrl+C or SIGTERM (docker stop / k8s).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pgDB, err := postgres.NewClient(ctx, &cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pgDB.Close()

	linkService := link.NewService(sqlcgen.New(pgDB))

	go func() {
		if err := link.StartGRPC(linkService, cfg.Service.GRPCPort); err != nil {
			logrus.WithError(err).Fatal("Failed to start gRPC server")
		}
	}()

	router := server.NewRouter()

	srv := &http.Server{
		Addr:    ":" + cfg.Service.Port,
		Handler: router,
	}

	serverErr := make(chan error, 1)
	go func() {
		logrus.Infof("gateway listening on port %s", cfg.Service.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	return gracefulShutdown(ctx, srv, serverErr)
}

// gracefulShutdown blocks until the server fails or ctx is cancelled by a
// signal. On a signal it stops accepting new connections and waits for
// in-flight requests to finish, up to shutdownTimeout.
func gracefulShutdown(ctx context.Context, srv *http.Server, serverErr <-chan error) error {
	select {
	case err := <-serverErr:
		// Server died on its own (e.g. port already in use).
		return err
	case <-ctx.Done():
		logrus.Info("shutdown signal received, draining connections")
	}

	// ctx is already cancelled, so the shutdown deadline needs a fresh context.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}
	
	return nil
}