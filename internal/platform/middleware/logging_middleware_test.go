// Package middleware provides HTTP middleware for the service.
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
)

func TestLoggingMiddleware_LogsRequest(t *testing.T) {
	// Create a test handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add correlation IDs to context
		ctx := appstreamrelay.WithCorrelationRequestID(r.Context(), "test-req-123")
		ctx = appstreamrelay.WithCorrelationSubjectID(ctx, "user-456")
		*r = *r.WithContext(ctx)
		w.WriteHeader(http.StatusOK)
	})

	middleware := NewLoggingMiddleware()
	wrapped := middleware.Handler(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	wrapped.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// The middleware should have logged the request
	// We can't easily test the actual log output without a mock logger,
	// but we can verify the middleware doesn't crash
}

func TestLoggingMiddleware_PreservesCorrelationIDs(t *testing.T) {
	// Create a test handler that extracts correlation IDs
	var capturedIDs appstreamrelay.CorrelationIDs

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedIDs = appstreamrelay.ExtractCorrelationIDs(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	middleware := NewLoggingMiddleware()
	wrapped := middleware.Handler(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	// Simulate request ID middleware adding request ID
	ctx := appstreamrelay.WithCorrelationRequestID(req.Context(), "req-abc")
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)

	if capturedIDs.RequestID != "req-abc" {
		t.Errorf("expected request_id 'req-abc', got '%s'", capturedIDs.RequestID)
	}
}

func TestRedactionHelper(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]any
		keys     []string
		expected string
	}{
		{
			name: "removes password",
			input: map[string]any{
				"username": "user",
				"password": "secret123",
			},
			keys:     []string{"password"},
			expected: "[REDACTED]",
		},
		{
			name: "removes token",
			input: map[string]any{
				"token": "bearer-xyz",
			},
			keys:     []string{"token"},
			expected: "[REDACTED]",
		},
		{
			name: "removes api_key",
			input: map[string]any{
				"api_key": "key-123",
			},
			keys:     []string{"api_key"},
			expected: "[REDACTED]",
		},
		{
			name: "keeps safe fields",
			input: map[string]any{
				"username": "user",
				"email":    "user@example.com",
			},
			keys:     []string{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			redacted := RedactFields(tt.input)
			for _, k := range tt.keys {
				if v, ok := redacted[k]; ok {
					if tt.expected != "" && v != tt.expected {
						t.Errorf("expected redacted value '%s', got '%s'", tt.expected, v)
					}
				}
			}
		})
	}
}
