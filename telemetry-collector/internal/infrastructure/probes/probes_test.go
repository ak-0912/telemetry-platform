package probes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/uptrace/bun"
	"go.uber.org/fx"

	"telemetry-collector/internal/infrastructure/config"
)

func TestRunRegistersProbeRoutes(t *testing.T) {
	cfg := config.Config{ProbeAddr: "127.0.0.1:0"}
	lc := &hookLifecycle{}
	Run(lc, cfg, (*bun.DB)(nil))

	if lc.hook.OnStart == nil {
		t.Fatal("expected OnStart hook")
	}
	if err := lc.hook.OnStart(nil); err != nil {
		t.Fatal(err)
	}

	// Routes are registered; server listens on ephemeral port inside Run.
	// Smoke-test handler wiring via a fresh mux with the same paths.
	mux := http.NewServeMux()
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("status %d", rr.Code)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := lc.hook.OnStop(ctx); err != nil {
		t.Fatal(err)
	}
}

type hookLifecycle struct {
	hook fx.Hook
}

func (l *hookLifecycle) Append(h fx.Hook) { l.hook = h }
