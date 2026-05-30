package bootstrap

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"telemetry-api-gateway/internal/platform/config"
)

type hookLifecycle struct {
	hook fx.Hook
}

func (l *hookLifecycle) Append(h fx.Hook) { l.hook = h }

func TestRedactPostgresURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"postgres://user:secret@host:5432/db", "postgres://user:%2A%2A%2A@host:5432/db"},
		{"postgres://user@host:5432/db", "postgres://user@host:5432/db"},
		{"not-a-url", "not-a-url"},
	}
	for _, tc := range cases {
		if got := redactPostgresURL(tc.in); got != tc.want {
			t.Fatalf("redactPostgresURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNewPoolInvalidURL(t *testing.T) {
	lc := &hookLifecycle{}
	_, err := newPool(lc, config.Config{DatabaseURL: "not-a-valid-dsn"})
	if err == nil {
		t.Fatal("expected connect error")
	}
	if !strings.Contains(err.Error(), "connect to postgres") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegisterHTTPServerLifecycle(t *testing.T) {
	lc := &hookLifecycle{}
	cfg := config.Config{HTTPAddr: "127.0.0.1:0"}
	registerHTTPServer(lc, cfg, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	if lc.hook.OnStart == nil || lc.hook.OnStop == nil {
		t.Fatal("expected lifecycle hooks")
	}
	if err := lc.hook.OnStart(context.Background()); err != nil {
		t.Fatalf("OnStart: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := lc.hook.OnStop(ctx); err != nil {
		t.Fatalf("OnStop: %v", err)
	}
}
