package config

import (
	"testing"
)

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@db:5432/telemetry?sslmode=disable")
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")

	cfg := Load()
	if cfg.DatabaseURL != "postgres://u:p@db:5432/telemetry?sslmode=disable" {
		t.Fatalf("DatabaseURL: %q", cfg.DatabaseURL)
	}
	if cfg.HTTPAddr != "127.0.0.1:9090" {
		t.Fatalf("HTTPAddr: %q", cfg.HTTPAddr)
	}
}

func TestLoadDefaultsHTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://local/test")
	t.Setenv("HTTP_ADDR", "")

	cfg := Load()
	if cfg.HTTPAddr != "0.0.0.0:8080" {
		t.Fatalf("HTTPAddr: %q", cfg.HTTPAddr)
	}
}
