package infrastructure

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"go.uber.org/fx"
	"telemetry-streamer/internal/infrastructure/config"
	"telemetry-streamer/internal/observability"
)

func runProbeServer(lc fx.Lifecycle, cfg config.Config) {
	var ready atomic.Bool

	mux := http.NewServeMux()
	mux.Handle("/metrics", observability.MetricsHandler())
	registerProbeRoutes(mux, &ready)

	server := &http.Server{
		Addr:              cfg.ProbeAddr,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			ready.Store(true)
			go func() {
				if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					slog.Error("probe server stopped", "err", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ready.Store(false)
			return server.Shutdown(ctx)
		},
	})
}
