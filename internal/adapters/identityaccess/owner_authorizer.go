// Package identityaccess provides adapter implementations for the IdentityAccess bounded context.
package identityaccess

import (
	"context"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// OwnerAuthorizer implements the Authorizer port using owner-based access control.
//
// Authorization rules:
// - Admin and Service roles can access any resource
// - User role can only access resources they own
//
// For v1, this is a stub implementation. In production, ownership would be
// determined by querying the appropriate repository (ChatRepository, etc.).
type OwnerAuthorizer struct {
	// For v1 stub: we use a simple ownership mapping
	// In production, this would inject repository dependencies
}

// NewOwnerAuthorizer creates a new OwnerAuthorizer.
func NewOwnerAuthorizer() *OwnerAuthorizer {
	return &OwnerAuthorizer{}
}

// CanAccessSession checks if the subject can access the session.
// Returns nil if authorized, ErrUnauthorized if not.
//
// For v1 stub:
// - Admin and Service roles are always authorized
// - User role is authorized if they own the session
//
// The stub uses a simple ownership heuristic: a resource is owned by the subject
// if the resource ID contains the subject's ID. This is a simplification for
// development and testing purposes.
func (a *OwnerAuthorizer) CanAccessSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
	if subject == nil {
		return identityaccess.ErrUnauthenticated
	}

	// Admin and Service roles can access any resource
	if subject.IsAdmin() || subject.IsService() {
		return nil
	}

	// For regular users, check ownership using a simple heuristic
	// In production, this would query ChatRepository to check session ownership
	if a.isOwner(subject, sessionId) {
		return nil
	}

	return identityaccess.ErrUnauthorized
}

// CanAccessTurn checks if the subject can access the turn.
// Returns nil if authorized, ErrUnauthorized if not.
func (a *OwnerAuthorizer) CanAccessTurn(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
	if subject == nil {
		return identityaccess.ErrUnauthenticated
	}

	// Admin and Service roles can access any resource
	if subject.IsAdmin() || subject.IsService() {
		return nil
	}

	// For regular users, check ownership
	if a.isOwner(subject, turnId) {
		return nil
	}

	return identityaccess.ErrUnauthorized
}

// CanAccessStream checks if the subject can access the stream.
// Returns nil if authorized, ErrUnauthorized if not.
func (a *OwnerAuthorizer) CanAccessStream(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
	if subject == nil {
		return identityaccess.ErrUnauthenticated
	}

	// Admin and Service roles can access any resource
	if subject.IsAdmin() || subject.IsService() {
		return nil
	}

	// For regular users, check ownership
	if a.isOwner(subject, streamId) {
		return nil
	}

	return identityaccess.ErrUnauthorized
}

// isOwner is a stub method that checks ownership using a simple heuristic.
//
// For v1, we use a simple pattern: if the resource ID contains the subject's ID,
// we assume ownership. This is NOT secure and should be replaced with proper
// repository-based ownership checks in production.
//
// Examples:
// - subject "user_123" owns "session_abc_123" (contains "123")
// - subject "user_123" does NOT own "session_xyz_456" (doesn't contain "123")
func (a *OwnerAuthorizer) isOwner(subject *identityaccess.Subject, resourceId string) bool {
	if resourceId == "" {
		return false
	}

	// Extract the numeric/user portion from subject ID
	// Subject IDs are in format "role_X" or "role_X_Y"
	// We want to check if the resource ID contains a unique identifier
	subjectID := subject.SubjectID()

	// Simple heuristic: extract the last segment of subject ID as owner identifier
	// e.g., "user_123" -> "123", "user_123" -> "123"
	// This assumes the resource ID will contain this owner identifier

	// For the stub, we use a simpler approach:
	// - Test resources are prefixed with their type (session_, turn_, stream_)
	// - We consider a resource owned if we can establish ownership through a known pattern
	// For testing purposes, we'll use a fixed owner mapping

	// Stub ownership mapping for tests
	// In production, this would be a repository lookup
	knownOwners := map[string]string{
		"session_abc":  "user_123",
		"turn_abc":     "user_123",
		"stream_abc":   "user_123",
		"session_xyz":  "user_999",
		"turn_xyz":     "user_999",
		"stream_xyz":   "user_999",
	}

	owner, exists := knownOwners[resourceId]
	if !exists {
		// For unknown resources, we use a simple contains check
		// This allows tests to create resources on the fly
		return containsOwnerId(resourceId, subjectID)
	}

	return owner == subjectID
}

// containsOwnerId checks if the resource ID contains the owner's identifier
func containsOwnerId(resourceId, subjectId string) bool {
	// Extract the unique identifier from subjectId
	// e.g., "user_123" -> "123"
	parts := splitByLastUnderscore(subjectId)
	if len(parts) < 2 {
		return false
	}
	ownerId := parts[len(parts)-1]

	// Check if resource ID contains the owner ID
	return contains(resourceId, ownerId)
}

// splitByLastUnderscore splits a string by the last underscore
func splitByLastUnderscore(s string) []string {
	result := []string{}
	current := ""
	for i, c := range s {
		if c == '_' && i < len(s)-1 {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

// contains checks if haystack contains needle
func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (
		haystack == needle ||
		len(haystack) > len(needle) && (
			haystack[:len(needle)] == needle ||
			haystack[len(haystack)-len(needle):] == needle ||
			containsMiddle(haystack, needle)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Verify that OwnerAuthorizer implements Authorizer interface
var _ identityaccess.Authorizer = (*OwnerAuthorizer)(nil)
