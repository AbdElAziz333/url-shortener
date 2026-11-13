package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Load fills T from environment variables. Variables prefixed with the
// service name override the unprefixed ones, so a shared .env can hold
// GATEWAY_APP_PORT=8080 and REDIRECT_APP_PORT=8082 side by side.
func Load[T any](service string) (*T, error) {
	if appEnv := os.Getenv("APP_ENV"); appEnv == "" || appEnv == "local" {
		loadDotEnv()
	}

	var cfg T
	opts := env.Options{Environment: scopedEnv(service)}
	if err := env.ParseWithOptions(&cfg, opts); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &cfg, nil
}

// scopedEnv returns the process environment where SERVICE_FOO overrides FOO.
// APP_NAME defaults to the service name.
func scopedEnv(service string) map[string]string {
	prefix := strings.ToUpper(strings.ReplaceAll(service, "-", "_")) + "_"

	out := make(map[string]string)
	scoped := make(map[string]string)
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			continue
		}
		if strings.HasPrefix(k, prefix) {
			scoped[strings.TrimPrefix(k, prefix)] = v
		} else {
			out[k] = v
		}
	}
	for k, v := range scoped { // scoped values win
		out[k] = v
	}
	if out["APP_NAME"] == "" {
		out["APP_NAME"] = service
	}
	return out
}