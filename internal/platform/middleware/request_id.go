package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/anthropics/go-sse-example/internal/platform/logging"
)

const (
	// RequestIDHeader is the HTTP header name for the request ID.
	RequestIDHeader = "X-Request-ID"

	// RequestIDLength is the number of bytes used for the random request ID.
	RequestIDLength = 8
)

// NewRequestIDMiddleware creates an HTTP middleware that generates a unique
// request ID and injects it into the request context for logging.
// If a request ID already exists in the context, it is preserved.
func NewRequestIDMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// Check if request ID is already in context (e.g., set by load balancer)
			fields := logging.ContextFields(ctx)
			requestID := ""
			for _, f := range fields {
				if f.Key == "request_id" {
					requestID = f.Value.(string)
					break
				}
			}

			if requestID == "" {
				requestID = generateRequestID()
				ctx = logging.WithRequestID(ctx, requestID)
			}

			w.Header().Set(RequestIDHeader, requestID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// generateRequestID generates a random request ID using crypto/rand.
func generateRequestID() string {
	b := make([]byte, RequestIDLength)
	_, err := rand.Read(b)
	if err != nil {
		// Fallback should never happen with crypto/rand on modern systems
		return "fallback-req-id"
	}
	return hex.EncodeToString(b)
}
