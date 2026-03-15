package identityaccess

import "context"

// TokenVerifier verifies credentials and returns token claims.
//
// This interface is defined where consumed (in adapters that extract credentials)
// but implemented by adapters. The stub implementation can be replaced with a
// real IdP client without changing domain or application code.
type TokenVerifier interface {
	// Verify validates the credential and returns the claims.
	// Returns ErrMissingCredentials if credential is empty.
	// Returns ErrInvalidCredentials if credential is malformed or expired.
	Verify(ctx context.Context, credential string) (*TokenClaims, error)
}

// Authorizer enforces access rules for session, turn, and stream resources.
//
// This interface is defined where consumed (in application services and GraphQL resolvers)
// but implemented by adapters that perform ownership lookups against repositories.
type Authorizer interface {
	// CanAccessSession checks if the subject can access the session.
	// Returns nil if authorized, ErrUnauthorized if not.
	CanAccessSession(ctx context.Context, subject *Subject, sessionId string) error

	// CanAccessTurn checks if the subject can access the turn.
	// Returns nil if authorized, ErrUnauthorized if not.
	CanAccessTurn(ctx context.Context, subject *Subject, turnId string) error

	// CanAccessStream checks if the subject can access the stream.
	// Returns nil if authorized, ErrUnauthorized if not.
	CanAccessStream(ctx context.Context, subject *Subject, streamId string) error
}
