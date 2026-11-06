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

	"aziz.dev/redirect/internal/configloader"
	"aziz.dev/redirect/internal/postgres"
	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"aziz.dev/redirect/internal/redis"
	"aziz.dev/redirect/internal/resolve"
	"aziz.dev/redirect/internal/server"
	"github.com/sirupsen/logrus"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	if err := run(); err != nil {
		logrus.WithError(err).Fatal("redirect stopped")
	}

	logrus.Info("redirect stopped gracefully")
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

	rdb, err := redis.NewClient(ctx, &cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	resolveHandler := resolve.NewHandler(resolve.NewService(sqlcgen.New(pgDB), rdb))
	router := server.NewRouter(resolveHandler)

	srv := &http.Server {
		Addr: ":" + cfg.Service.Port,
		Handler: router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout: 60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logrus.Infof("redirect listening on port %s", cfg.Service.Port)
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