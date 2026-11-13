package main

import (
	"context"
	"fmt"

	appconfig "aziz.dev/shortener/internal/config"
	"aziz.dev/shortener/internal/link"
	sqlcgen "aziz.dev/shortener/internal/postgres/sqlc"
	"aziz.dev/shortener/internal/server"
	"aziz.dev/pkg/app"
	"aziz.dev/pkg/httpserver"
	"aziz.dev/pkg/postgres"
	"golang.org/x/sync/errgroup"
)

func main() {
	app.Main("shortener", run)
}

func run(ctx context.Context, cfg *appconfig.AppConfig) error {
	pgDB, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pgDB.Close()

	linkService := link.NewService(sqlcgen.New(pgDB))

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return link.ServeGRPC(ctx, linkService, cfg.GRPCPort)
	})
	
	g.Go(func() error {
		return httpserver.Run(ctx, "shortener", cfg.Service.Port, server.NewRouter())
	})
	return g.Wait()
}