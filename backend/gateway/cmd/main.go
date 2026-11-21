package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/gateway/internal/config"
	"aziz.dev/gateway/internal/grpcclient"
	sqlcgen "aziz.dev/gateway/internal/postgres/sqlc"
	"aziz.dev/gateway/internal/security"
	"aziz.dev/gateway/internal/server"
	"aziz.dev/gateway/internal/user"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
	"aziz.dev/pkg/redis"
)

func main() {
	app.Main("gateway", run)
}

func run(ctx context.Context, cfg *appconfig.AppConfig) error {
	pgDB, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pgDB.Close()

	rdb, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	jwtService, err := security.NewService(&cfg.JWT, security.NewRefreshStore(rdb))
	if err != nil {
		return fmt.Errorf("init jwt service: %w", err)
	}

	grpcClients, err := grpcclient.NewClients(cfg.ShortenerServiceURL)
	if err != nil {
		return fmt.Errorf("init grpc clients: %w", err)
	}
	defer grpcClients.Close()

	userHandler := user.NewHandler(
		user.NewService(sqlcgen.New(pgDB), jwtService),
		grpcClients, // satisfies user.GuestLinkMerger
	)
	grpcHandler := grpcclient.NewHandler(grpcClients)
	router := server.NewRouter(userHandler, jwtService, grpcHandler)

	return httpserver.Run(ctx, "gateway", cfg.Service.Port, router)
}