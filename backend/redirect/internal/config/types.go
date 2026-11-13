package config

import pkgconfig "aziz.dev/pkg/config"

type AppConfig struct {
	Service  pkgconfig.Service
	Postgres pkgconfig.Postgres
	Redis    pkgconfig.Redis
}