// Package logger provides shared logging configuration for all telemetry services.
package logger

import (
	"fmt"
	"log"
	"os"
)

// Logger is a simple structured logger interface used across services.
type Logger interface {
	Debug(msg string, keysAndValues ...interface{})
	Info(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	Fatal(msg string, keysAndValues ...interface{})
}

// SimpleLogger is a basic logger implementation.
type SimpleLogger struct {
	level  string
	logger *log.Logger
}

// NewSimpleLogger creates a new simple logger.
func NewSimpleLogger(level string) *SimpleLogger {
	return &SimpleLogger{
		level:  level,
		logger: log.New(os.Stdout, "", log.LstdFlags),
	}
}

// Debug logs a debug message.
func (l *SimpleLogger) Debug(msg string, keysAndValues ...interface{}) {
	if l.level == "debug" {
		l.logger.Printf("[DEBUG] %s %v\n", msg, keysAndValues)
	}
}

// Info logs an info message.
func (l *SimpleLogger) Info(msg string, keysAndValues ...interface{}) {
	l.logger.Printf("[INFO] %s %v\n", msg, keysAndValues)
}

// Warn logs a warning message.
func (l *SimpleLogger) Warn(msg string, keysAndValues ...interface{}) {
	l.logger.Printf("[WARN] %s %v\n", msg, keysAndValues)
}

// Error logs an error message.
func (l *SimpleLogger) Error(msg string, keysAndValues ...interface{}) {
	l.logger.Printf("[ERROR] %s %v\n", msg, keysAndValues)
}

// Fatal logs a fatal message and exits.
func (l *SimpleLogger) Fatal(msg string, keysAndValues ...interface{}) {
	l.logger.Fatalf("[FATAL] %s %v\n", msg, keysAndValues)
}
