// Package config provides shared configuration utilities for all telemetry services.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Common configuration struct that can be embedded or extended by individual services.
type CommonConfig struct {
	// Service metadata
	ServiceName    string
	ServiceVersion string
	Environment    string

	// Logging
	LogLevel string

	// Observability
	MetricsPort int
	ProbeAddr   string

	// Database (optional, for API gateway & collector)
	DatabaseURL string

	// Message Queue (optional, for collector & streamer)
	MessageQueueAddr string
	MessageQueuePort int

	// Graceful shutdown
	ShutdownTimeout time.Duration
}

// NewCommonConfig creates a common config from environment variables.
func NewCommonConfig(serviceName string) *CommonConfig {
	return &CommonConfig{
		ServiceName:     serviceName,
		ServiceVersion:  GetEnvOrDefault("SERVICE_VERSION", "v1.0.0"),
		Environment:     GetEnvOrDefault("ENVIRONMENT", "development"),
		LogLevel:        GetEnvOrDefault("LOG_LEVEL", "info"),
		MetricsPort:     GetEnvAsInt("METRICS_PORT", 9090),
		ProbeAddr:       GetEnvOrDefault("PROBE_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		MessageQueueAddr: GetEnvOrDefault("MESSAGE_QUEUE_ADDR", "localhost"),
		MessageQueuePort: GetEnvAsInt("MESSAGE_QUEUE_PORT", 50051),
		ShutdownTimeout: GetEnvAsDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
	}
}

// GetEnvOrDefault retrieves an environment variable or returns a default value.
func GetEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// GetEnvAsInt retrieves an environment variable as an integer or returns a default.
func GetEnvAsInt(key string, defaultValue int) int {
	valStr := os.Getenv(key)
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultValue
}

// GetEnvAsDuration retrieves an environment variable as a duration or returns a default.
func GetEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valStr := os.Getenv(key)
	if val, err := time.ParseDuration(valStr); err == nil {
		return val
	}
	return defaultValue
}

// GetEnvAsBool retrieves an environment variable as a boolean.
func GetEnvAsBool(key string, defaultValue bool) bool {
	valStr := os.Getenv(key)
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return defaultValue
}

// Validate performs basic validation of common config.
func (c *CommonConfig) Validate() error {
	if c.ServiceName == "" {
		return fmt.Errorf("service name cannot be empty")
	}
	if c.Environment == "" {
		return fmt.Errorf("environment cannot be empty")
	}
	return nil
}
