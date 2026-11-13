package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/redirect/internal/config"
	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"aziz.dev/redirect/internal/resolve"
	"aziz.dev/redirect/internal/server"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
)

func main() {
	app.Main("redirect", run)
}

func run(ctx context.Context, cfg *appconfig.AppConfig) error {
	pgDB, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pgDB.Close()

	resolveHandler := resolve.NewHandler(resolve.NewService(sqlcgen.New(pgDB)))
	return httpserver.Run(ctx, "redirect", cfg.Service.Port, server.NewRouter(resolveHandler))
}