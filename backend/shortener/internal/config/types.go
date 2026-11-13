package config

import pkgconfig "aziz.dev/pkg/config"

type AppConfig struct {
	Service  pkgconfig.Service
	Postgres pkgconfig.Postgres

	GRPCPort string `env:"GRPC_PORT,required,notEmpty"`
}