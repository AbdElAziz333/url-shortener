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

	"aziz.dev/gateway/internal/configloader"
	"aziz.dev/gateway/internal/grpcclient"
	"aziz.dev/gateway/internal/postgres"
	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/redis"
	"aziz.dev/gateway/internal/security"
	"aziz.dev/gateway/internal/server"
	"aziz.dev/gateway/internal/user"
	"github.com/sirupsen/logrus"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	if err := run(); err != nil {
		logrus.WithError(err).Fatal("gateway stopped")
	}

	logrus.Info("gateway stopped gracefully")
}

// run wires up dependencies, starts the HTTP server and blocks until it stops.
// Every resource is released through defer, which is why run returns an error
// instead of calling Fatal: Fatal would exit without running the defers.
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

	jwtService, err := security.NewService(&cfg.JWT, security.NewRefreshStore(rdb))
	if err != nil {
		return fmt.Errorf("init jwt service: %w", err)
	}

	grpcClients, err := grpcclient.NewClients(cfg.Service.ShortenerServiceURL)
	if err != nil {
		return fmt.Errorf("init grpc clients: %w", err)
	}
	defer grpcClients.Close()

	userHandler := user.NewHandler(user.NewService(sqlcgen.New(pgDB), jwtService))
	grpcHandler := grpcclient.NewHandler(grpcClients)
	router := server.NewRouter(userHandler, jwtService, grpcHandler)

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