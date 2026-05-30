package config

import (
	"net"
	"net/url"
	"os"
	"strings"
)

func resolvePostgresDSN() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL")); v != "" {
		return v
	}
	if host := strings.TrimSpace(os.Getenv("TELEMETRY_DB_HOST")); host != "" {
		return buildPostgresURL(
			getenv("TELEMETRY_DB_USER", "telemetry"),
			getenv("TELEMETRY_DB_PASSWORD", ""),
			host,
			getenv("TELEMETRY_DB_PORT", "5432"),
			getenv("TELEMETRY_DB_NAME", "telemetry"),
		)
	}
	return getenv("POSTGRES_DSN", "postgres://telemetry:telemetry@host.docker.internal:5433/telemetry?sslmode=disable")
}

func buildPostgresURL(user, password, host, port, database string) string {
	u := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(host, port),
		Path:   "/" + database,
	}
	if password != "" {
		u.User = url.UserPassword(user, password)
	} else {
		u.User = url.User(user)
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String()
}
