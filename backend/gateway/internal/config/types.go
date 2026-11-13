package config

import (
	"time"

	pkgconfig "aziz.dev/pkg/config"
)

type AppConfig struct {
	Service  pkgconfig.Service
	Postgres pkgconfig.Postgres
	Redis    pkgconfig.Redis
	JWT      JWT

	ShortenerServiceURL string `env:"SHORTENER_SERVICE_URL,required,notEmpty"`
}

type JWT struct {
	Secret        string        `env:"JWT_SECRET,required,notEmpty"`
	AccessExpiry  time.Duration `env:"JWT_ACCESS_EXPIRY,required"`
	RefreshExpiry time.Duration `env:"JWT_REFRESH_EXPIRY,required"`
}