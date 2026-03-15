// Package middleware provides HTTP middleware for the service.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
)

// SensitiveFields is a list of field names that should be redacted from logs.
var SensitiveFields = map[string]bool{
	"password":     true,
	"token":        true,
	"api_key":      true,
	"apikey":       true,
	"secret":       true,
	"authorization": true,
	"auth_token":   true,
	"bearer":       true,
	"session_token": true,
}

// RedactFields returns a copy of the input map with sensitive field values redacted.
// Returns a new map with sensitive values replaced by "[REDACTED]".
func RedactFields(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}

	redacted := make(map[string]any, len(input))
	for k, v := range input {
		lowerKey := toLower(k)
		if SensitiveFields[lowerKey] {
			redacted[k] = "[REDACTED]"
		} else if nestedMap, ok := v.(map[string]any); ok {
			redacted[k] = RedactFields(nestedMap)
		} else {
			redacted[k] = v
		}
	}

	return redacted
}

// toLower converts a string to lowercase for case-insensitive comparison.
func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

// LoggingMiddleware is an HTTP middleware that adds structured logging.
// It logs request duration, status code, and correlation IDs.
type LoggingMiddleware struct {
	logger *slog.Logger
}

// NewLoggingMiddleware creates a new LoggingMiddleware.
func NewLoggingMiddleware() *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: slog.Default(),
	}
}

// WithLogger sets a custom logger for the middleware.
func (m *LoggingMiddleware) WithLogger(logger *slog.Logger) *LoggingMiddleware {
	m.logger = logger
	return m
}

// ServeHTTP implements the http.Handler interface.
func (m *LoggingMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
	start := time.Now()

	// Wrap response writer to capture status code
	rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

	// Call next handler
	next(rw, r)

	// Log after request completes
	duration := time.Since(start)
	m.logRequest(r, rw.status, duration)
}

// Handler returns a middleware handler function.
func (m *LoggingMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		// Call next handler
		next.ServeHTTP(rw, r)

		// Log after request completes
		duration := time.Since(start)
		m.logRequest(r, rw.status, duration)
	})
}

// logRequest logs the request with correlation IDs.
func (m *LoggingMiddleware) logRequest(r *http.Request, status int, duration time.Duration) {
	ids := appstreamrelay.ExtractCorrelationIDs(r.Context())

	// Build log attributes
	attrs := []any{
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
		"duration_ms", duration.Milliseconds(),
	}

	// Add correlation IDs if present
	if ids.RequestID != "" {
		attrs = append(attrs, "request_id", ids.RequestID)
	}
	if ids.SubjectID != "" {
		attrs = append(attrs, "subject_id", ids.SubjectID)
	}
	if ids.SessionID != "" {
		attrs = append(attrs, "session_id", ids.SessionID)
	}
	if ids.TurnID != "" {
		attrs = append(attrs, "turn_id", ids.TurnID)
	}
	if ids.StreamID != "" {
		attrs = append(attrs, "stream_id", ids.StreamID)
	}

	// Log at appropriate level based on status
	msg := "HTTP request"
	level := slog.LevelInfo
	if status >= 500 {
		msg = "HTTP request error"
		level = slog.LevelError
	} else if status >= 400 {
		msg = "HTTP request warning"
		level = slog.LevelWarn
	}

	m.logger.Log(context.Background(), level, msg, attrs...)
}

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	status int
	written bool
}

// WriteHeader captures the status code.
func (rw *responseWriter) WriteHeader(statusCode int) {
	if !rw.written {
		rw.status = statusCode
		rw.written = true
	}
	rw.ResponseWriter.WriteHeader(statusCode)
}

// Write marks that a response has been written.
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.status = http.StatusOK
		rw.written = true
	}
	return rw.ResponseWriter.Write(b)
}

// ErrorFromRequest extracts error information from request context for logging.
// This is a helper for adapters to log errors with proper context.
func ErrorFromRequest(r *http.Request, err error) slog.Attr {
	ids := appstreamrelay.ExtractCorrelationIDs(r.Context())

	attrs := make(map[string]any)
	if ids.RequestID != "" {
		attrs["request_id"] = ids.RequestID
	}
	if ids.SubjectID != "" {
		attrs["subject_id"] = ids.SubjectID
	}
	if ids.SessionID != "" {
		attrs["session_id"] = ids.SessionID
	}
	if ids.TurnID != "" {
		attrs["turn_id"] = ids.TurnID
	}
	if ids.StreamID != "" {
		attrs["stream_id"] = ids.StreamID
	}

	if err != nil {
		attrs["error"] = err.Error()
	}

	return slog.Any("context", RedactFields(attrs))
}
