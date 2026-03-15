// Package identityaccess provides adapter implementations for the IdentityAccess bounded context.
package identityaccess

import (
	"context"
	"strings"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// StubTokenVerifier is a stub implementation of TokenVerifier for testing and v1.
// It parses credential tokens in a simple format for development.
//
// Token format: "valid_{role}_{subjectId}" where role is one of: user, admin, service
//
// Examples:
//   - "valid_user_123" -> Subject{subjectId: "123", roles: [RoleUser]}
//   - "valid_admin_456" -> Subject{subjectId: "456", roles: [RoleAdmin]}
//   - "valid_service_789" -> Subject{subjectId: "789", roles: [RoleService]}
//
// Tokens with "Bearer " prefix are also supported (the prefix is stripped).
//
// Invalid tokens:
//   - Empty or whitespace-only -> ErrMissingCredentials
//   - "invalid_*" -> ErrInvalidCredentials
//   - "expired_*" -> ErrInvalidCredentials
//   - "bad_signature_*" -> ErrInvalidCredentials
type StubTokenVerifier struct {
	// No state needed for stub implementation
}

// NewStubTokenVerifier creates a new StubTokenVerifier.
func NewStubTokenVerifier() *StubTokenVerifier {
	return &StubTokenVerifier{}
}

// Verify validates the credential and returns the token claims.
//
// The stub implementation uses a simple format for development:
// - "valid_{role}_{subjectId}" returns a TokenClaims with the subjectId and role
// - Empty tokens return ErrMissingCredentials
// - Invalid format tokens return ErrInvalidCredentials
//
// The actual token format is subject to change and should not be relied upon
// for production. This is a placeholder for a real JWT verifier.
func (v *StubTokenVerifier) Verify(ctx context.Context, credential string) (*identityaccess.TokenClaims, error) {
	// Strip Bearer prefix if present
	credential = strings.TrimSpace(credential)
	credential = strings.TrimPrefix(credential, "Bearer ")
	credential = strings.TrimSpace(credential)

	// Check for missing credentials
	if credential == "" {
		return nil, identityaccess.ErrMissingCredentials
	}

	// Check for obviously invalid tokens
	if strings.HasPrefix(credential, "invalid_") ||
		strings.HasPrefix(credential, "expired_") ||
		strings.HasPrefix(credential, "bad_signature_") {
		return nil, identityaccess.ErrInvalidCredentials
	}

	// Parse valid token format: valid_{role}_{subjectId}
	if !strings.HasPrefix(credential, "valid_") {
		return nil, identityaccess.ErrInvalidCredentials
	}

	parts := strings.Split(credential, "_")
	if len(parts) < 3 {
		return nil, identityaccess.ErrInvalidCredentials
	}

	roleStr := parts[1]
	subjectId := strings.Join(parts[2:], "_") // Rejoin in case subjectId has underscores

	var role identityaccess.Role
	switch roleStr {
	case "user":
		role = identityaccess.RoleUser
	case "admin":
		role = identityaccess.RoleAdmin
	case "service":
		role = identityaccess.RoleService
	default:
		return nil, identityaccess.ErrInvalidCredentials
	}

	// Generate a display name based on subjectId
	// For the stub, just use the subjectId as display name
	displayName := subjectId
	if displayName == "" {
		displayName = "Unknown"
	}

	claims := identityaccess.NewTokenClaims(subjectId, displayName, []identityaccess.Role{role})
	return &claims, nil
}

// Verify that StubTokenVerifier implements TokenVerifier interface
var _ identityaccess.TokenVerifier = (*StubTokenVerifier)(nil)
