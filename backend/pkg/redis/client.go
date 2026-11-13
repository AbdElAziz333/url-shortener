package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"

	"aziz.dev/pkg/config"
)

func New(ctx context.Context, cfg config.Redis) (*redis.Client, error) {
	logrus.WithField("addr", cfg.Addr).Info("connecting to redis")

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Username: cfg.User, // the gateway version ignored this
		Password: cfg.Password,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	logrus.Info("connected to redis")
	return client, nil
}