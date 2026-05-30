package probes

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/uptrace/bun"
	"go.uber.org/fx"

	"telemetry-collector/internal/infrastructure/config"
)

// Run starts the HTTP probe server (/health/live, /health/ready) on cfg.ProbeAddr.
func Run(lc fx.Lifecycle, cfg config.Config, db *bun.DB) {
	addr := cfg.ProbeAddr
	if addr == "" {
		addr = ":9002"
	}

	var ready atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			ready.Store(true)
			go func() {
				log.Printf("probe server listening on %s", addr)
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Printf("probe server error: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ready.Store(false)
			return srv.Shutdown(ctx)
		},
	})
}
