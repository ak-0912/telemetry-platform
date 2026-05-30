package config

import (
	"net"
	"net/url"
	"os"
	"strings"
)

func resolveDatabaseURL() string {
	if v := strings.TrimSpace(os.Getenv("DATABASE_URL")); v != "" {
		return v
	}
	if host := strings.TrimSpace(os.Getenv("TELEMETRY_DB_HOST")); host != "" {
		return buildPostgresURL(
			getenvDefault("TELEMETRY_DB_USER", "telemetry"),
			getenvDefault("TELEMETRY_DB_PASSWORD", ""),
			host,
			getenvDefault("TELEMETRY_DB_PORT", "5432"),
			getenvDefault("TELEMETRY_DB_NAME", "telemetry"),
		)
	}
	return defaultDatabaseURL()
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
