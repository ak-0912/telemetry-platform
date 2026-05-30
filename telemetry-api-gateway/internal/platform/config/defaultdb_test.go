package config

import (
	"net"
	"testing"
)

func TestGatewayHexToIP(t *testing.T) {
	t.Parallel()
	ip, err := gatewayHexToIP("010011AC")
	if err != nil {
		t.Fatal(err)
	}
	if !ip.Equal(net.IPv4(172, 17, 0, 1)) {
		t.Fatalf("got %s", ip)
	}
	if _, err := gatewayHexToIP("bad"); err == nil {
		t.Fatal("expected error for bad hex")
	}
}

func TestFirstHostAcceptingTCP(t *testing.T) {
	t.Parallel()
	if got := firstHostAcceptingTCP(nil, "5433", 10); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestDedupeHosts(t *testing.T) {
	t.Parallel()
	got := dedupeHosts([]string{"a", "b", "a", "", "b"})
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("got %#v", got)
	}
}

func TestGetenvDefault(t *testing.T) {
	t.Setenv("TEST_GETENV_DEFAULT", "custom")
	if got := getenvDefault("TEST_GETENV_DEFAULT", "fallback"); got != "custom" {
		t.Fatalf("got %q", got)
	}
	if got := getenvDefault("TEST_GETENV_DEFAULT_MISSING", "fallback"); got != "fallback" {
		t.Fatalf("got %q", got)
	}
}

func TestDefaultDBHostUsesEnv(t *testing.T) {
	t.Setenv("DATABASE_HOST", "db.example")
	if got := defaultDBHost("5433"); got != "db.example" {
		t.Fatalf("got %q", got)
	}
}

func TestCandidateDBHostsNonDocker(t *testing.T) {
	if inDocker() {
		t.Skip("candidate list differs inside Docker")
	}
	hosts := candidateDBHosts()
	if len(hosts) == 0 {
		t.Fatal("expected candidates")
	}
}

func TestDefaultDatabaseURLBuildsFromEnv(t *testing.T) {
	t.Setenv("DATABASE_HOST", "127.0.0.1")
	t.Setenv("DATABASE_USER", "telemetry")
	t.Setenv("DATABASE_PASSWORD", "telemetry")
	t.Setenv("DATABASE_PORT", "5433")
	t.Setenv("DATABASE_DB", "telemetry")

	got := defaultDatabaseURL()
	want := "postgres://telemetry:telemetry@127.0.0.1:5433/telemetry?sslmode=disable"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
