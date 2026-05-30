package config

import "testing"

func TestResolveDatabaseURLFromTelemetryDBEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("TELEMETRY_DB_HOST", "db.example")
	t.Setenv("TELEMETRY_DB_PORT", "5432")
	t.Setenv("TELEMETRY_DB_USER", "telemetry")
	t.Setenv("TELEMETRY_DB_PASSWORD", "secret")
	t.Setenv("TELEMETRY_DB_NAME", "telemetry")

	got := resolveDatabaseURL()
	want := "postgres://telemetry:secret@db.example:5432/telemetry?sslmode=disable"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLoadUsesTelemetryDBEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("TELEMETRY_DB_HOST", "127.0.0.1")
	t.Setenv("TELEMETRY_DB_PORT", "5433")
	t.Setenv("TELEMETRY_DB_USER", "telemetry")
	t.Setenv("TELEMETRY_DB_PASSWORD", "telemetry")
	t.Setenv("TELEMETRY_DB_NAME", "telemetry")

	cfg := Load()
	if cfg.DatabaseURL == "" {
		t.Fatal("expected database URL")
	}
}
