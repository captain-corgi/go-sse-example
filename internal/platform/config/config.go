// Package config provides platform-level configuration management.
package config

import (
	"os"
	"strconv"
)

// Config holds the application configuration.
// All configuration is loaded from environment variables.
type Config struct {
	// Port is the HTTP server port (default: 8080)
	Port string

	// Environment is the deployment environment (development, staging, production)
	Environment string

	// ReadTimeout is the HTTP server read timeout in seconds (default: 30)
	ReadTimeout int

	// WriteTimeout is the HTTP server write timeout in seconds (default: 30)
	WriteTimeout int

	// AuthHeader is the header name for auth credentials (default: Authorization)
	AuthHeader string

	// AuthTokenPrefix is the expected token prefix (default: "Bearer ")
	AuthTokenPrefix string

	// StreamConnectTimeout is the timeout for establishing AI stream connection in seconds (default: 30)
	StreamConnectTimeout int

	// StreamIdleTimeout is the timeout for receiving events from AI stream in seconds (default: 120)
	// If no events are received within this duration, the stream is terminated.
	StreamIdleTimeout int

	// StreamShutdownTimeout is the timeout for graceful shutdown of active streams in seconds (default: 10)
	StreamShutdownTimeout int
}

// Load loads configuration from environment variables with defaults.
// Required env vars will cause an error if missing (none for v1).
func Load() (Config, error) {
	port := getEnv("PORT", "8080")
	env := getEnv("ENV", "development")
	readTimeout := getEnvInt("READ_TIMEOUT", 30)
	writeTimeout := getEnvInt("WRITE_TIMEOUT", 30)
	authHeader := getEnv("AUTH_HEADER", "Authorization")
	authTokenPrefix := getEnv("AUTH_TOKEN_PREFIX", "Bearer ")
	streamConnectTimeout := getEnvInt("STREAM_CONNECT_TIMEOUT", 30)
	streamIdleTimeout := getEnvInt("STREAM_IDLE_TIMEOUT", 120)
	streamShutdownTimeout := getEnvInt("STREAM_SHUTDOWN_TIMEOUT", 10)

	return Config{
		Port:                  port,
		Environment:           env,
		ReadTimeout:           readTimeout,
		WriteTimeout:          writeTimeout,
		AuthHeader:            authHeader,
		AuthTokenPrefix:       authTokenPrefix,
		StreamConnectTimeout:  streamConnectTimeout,
		StreamIdleTimeout:     streamIdleTimeout,
		StreamShutdownTimeout: streamShutdownTimeout,
	}, nil
}

// IsDevelopment returns true if the environment is development.
func (c Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if the environment is production.
func (c Config) IsProduction() bool {
	return c.Environment == "production"
}

// getEnv gets an environment variable or returns the default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets an environment variable as an integer or returns the default value.
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
