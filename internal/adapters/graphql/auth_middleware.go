package graphql

import (
	"encoding/json"
	"net/http"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
	"github.com/anthropics/go-sse-example/internal/platform/logging"
)

// AuthMiddlewareConfig holds configuration for the auth middleware.
type AuthMiddlewareConfig struct {
	// Verifier is the token verifier used to validate credentials.
	Verifier identityaccess.TokenVerifier

	// AuthHeader is the HTTP header name for credentials (e.g., "Authorization").
	AuthHeader string

	// AuthTokenPrefix is the expected credential prefix (e.g., "Bearer ").
	AuthTokenPrefix string
}

// graphQLError represents a GraphQL error response.
type graphQLError struct {
	Message string `json:"message"`
}

// graphQLResponse represents a GraphQL error response envelope.
type graphQLResponse struct {
	Errors []graphQLError `json:"errors"`
}

// NewAuthMiddleware creates an HTTP middleware that extracts credentials,
// verifies them, and injects the authenticated Subject into the request context.
func NewAuthMiddleware(cfg AuthMiddlewareConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			credential := r.Header.Get(cfg.AuthHeader)

			claims, err := cfg.Verifier.Verify(r.Context(), credential)
			if err != nil {
				writeAuthError(w, err)
				return
			}

			subject, err := claims.ToSubject()
			if err != nil {
				writeAuthError(w, err)
				return
			}

			ctx := r.Context()
			ctx = WithSubject(ctx, subject)
			ctx = logging.WithSubjectID(ctx, subject.SubjectID())

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// writeAuthError writes a GraphQL-formatted error response for auth failures.
func writeAuthError(w http.ResponseWriter, err error) {
	code := mapAuthErrorCode(err)
	message := string(code)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	resp := graphQLResponse{
		Errors: []graphQLError{{Message: message}},
	}
	json.NewEncoder(w).Encode(resp)
}

// mapAuthErrorCode maps domain auth errors to GraphQL-safe error codes.
func mapAuthErrorCode(err error) identityaccess.AuthErrorCode {
	switch err {
	case identityaccess.ErrMissingCredentials:
		return identityaccess.AuthCodeUnauthenticated
	case identityaccess.ErrInvalidCredentials:
		return identityaccess.AuthCodeInvalidCredentials
	case identityaccess.ErrUnauthenticated:
		return identityaccess.AuthCodeUnauthenticated
	case identityaccess.ErrUnauthorized:
		return identityaccess.AuthCodeUnauthorized
	default:
		return identityaccess.AuthCodeUnauthenticated
	}
}
