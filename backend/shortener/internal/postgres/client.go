package postgres

import (
	"context"
	"fmt"
	"net/url"

	"aziz.dev/shortener/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

func NewClient(ctx context.Context, cfg *config.PostgresConfig) (*pgxpool.Pool, error) {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     cfg.Host + ":5432",
		Path:     cfg.DBName,
		RawQuery: "sslmode=disable",
	}

	logrus.WithFields(logrus.Fields{
		"host":   cfg.Host,
		"dbname": cfg.DBName,
	}).Info("connecting to postgres")

	db, err := pgxpool.New(ctx, dsn.String())
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	logrus.Info("connected to postgres")
	return db, nil
}