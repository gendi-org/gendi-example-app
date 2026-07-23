package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/gendi-org/gendi/parameters"

	"github.com/gendi-org/gendi-example-app/cmd/api/di"
	"github.com/gendi-org/gendi-example-app/internal/bootstrap"
	"github.com/gendi-org/gendi-example-app/migrations"
)

func appVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && s.Value != "" {
				return s.Value
			}
		}
	}
	return "dev"
}

//go:generate go run ../../tools/gendi/ --config=./gendi.yaml --out=./di/ --pkg=di
func main() {
	cfg := bootstrap.MustParseConfig[Config]()

	container := di.NewContainer(
		parameters.NewProviderComposite(
			di.DefaultContainerParameters,
			parameters.NewProviderStructTag(cfg),
			parameters.NewProviderMap(map[string]any{"app_version": appVersion()}),
		),
	)

	logger := container.MustLogger()
	pool := container.MustPgxPool()
	defer pool.Close()
	if err := migrations.Up(context.Background(), pool); err != nil {
		logger.Error("migrations failed", "err", err)
		os.Exit(1)
	}
	server := container.MustHttpServer()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", cfg.ListenAddr)
		errCh <- server.ListenAndServe()
	}()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	case sig := <-sigs:
		logger.Info("shutting down", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("shutdown error", "err", err)
		}
	}
}
