package config

import "testing"

func TestResolvePostgresDSNFromTelemetryDBEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("TELEMETRY_DB_HOST", "db.example")
	t.Setenv("TELEMETRY_DB_PORT", "5432")
	t.Setenv("TELEMETRY_DB_USER", "telemetry")
	t.Setenv("TELEMETRY_DB_PASSWORD", "secret")
	t.Setenv("TELEMETRY_DB_NAME", "telemetry")

	got := resolvePostgresDSN()
	want := "postgres://telemetry:secret@db.example:5432/telemetry?sslmode=disable"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestResolvePostgresDSNTrimsTelemetryDBEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("TELEMETRY_DB_HOST", " db.example ")
	t.Setenv("TELEMETRY_DB_PORT", " 5432 ")
	t.Setenv("TELEMETRY_DB_USER", " telemetry ")
	t.Setenv("TELEMETRY_DB_PASSWORD", " secret ")
	t.Setenv("TELEMETRY_DB_NAME", " telemetry ")

	got := resolvePostgresDSN()
	want := "postgres://telemetry:secret@db.example:5432/telemetry?sslmode=disable"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLoadProbeAddrDefault(t *testing.T) {
	t.Setenv("PROBE_ADDR", "")
	cfg := Load()
	if cfg.ProbeAddr != ":9002" {
		t.Fatalf("ProbeAddr: %q", cfg.ProbeAddr)
	}
}
