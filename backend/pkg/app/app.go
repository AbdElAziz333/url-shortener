package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"

	"aziz.dev/pkg/config"
)

// Main configures logging, loads config into C, creates a context that is
// cancelled on SIGINT/SIGTERM, and runs the service. It exits non-zero on error.
func Main[C any](name string, run func(ctx context.Context, cfg *C) error) {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	cfg, err := config.Load[C](name)
	if err != nil {
		logrus.WithError(err).Fatalf("%s: load config", name)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, cfg)
	stop() // Fatal below skips defers, so release the signal handler explicitly

	if err != nil {
		logrus.WithError(err).Fatalf("%s stopped", name)
	}
	logrus.Infof("%s stopped gracefully", name)
}