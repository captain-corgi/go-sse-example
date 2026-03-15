// Package identityaccess implements use cases for the IdentityAccess bounded context.
//
// Responsibilities:
// - resolve request subject from credentials
// - run resource-level authorization checks before use case execution
// - provide a small query service for `me`
package identityaccess

import (
	"context"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// MeView represents the subject information returned by Query.me.
// This is a read model optimized for GraphQL response serialization.
type MeView struct {
	SubjectID   string
	DisplayName string
	Roles       []string
}

// MeQueryService provides the GetMe use case.
// It resolves and returns subject information for the authenticated user.
type MeQueryService struct {
	// No dependencies in v1 - subject is resolved by adapter layer
	// This service transforms the domain Subject into a read model
}

// NewMeQueryService creates a new MeQueryService.
func NewMeQueryService() *MeQueryService {
	return &MeQueryService{}
}

// GetMe returns the MeView for the given authenticated subject.
// The subject parameter is expected to be already authenticated and resolved
// by the adapter layer before calling this service.
func (s *MeQueryService) GetMe(ctx context.Context, subject *identityaccess.Subject) (MeView, error) {
	if subject == nil {
		return MeView{}, identityaccess.ErrUnauthenticated
	}

	// Convert domain roles to string slice for serialization
	roleStrings := make([]string, len(subject.Roles()))
	for i, r := range subject.Roles() {
		roleStrings[i] = r.String()
	}

	return MeView{
		SubjectID:   subject.SubjectID(),
		DisplayName: subject.DisplayName(),
		Roles:       roleStrings,
	}, nil
}

// AuthorizationService provides resource-level authorization checks.
// This orchestrator enforces owner-based access rules for sessions, turns, and streams.
type AuthorizationService struct {
	authorizer identityaccess.Authorizer
}

// NewAuthorizationService creates a new AuthorizationService.
func NewAuthorizationService(authorizer identityaccess.Authorizer) *AuthorizationService {
	return &AuthorizationService{
		authorizer: authorizer,
	}
}

// CanAccessSession checks if the subject can access the session.
// Returns nil if authorized, error if not.
func (s *AuthorizationService) CanAccessSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
	return s.authorizer.CanAccessSession(ctx, subject, sessionId)
}

// CanAccessTurn checks if the subject can access the turn.
// Returns nil if authorized, error if not.
func (s *AuthorizationService) CanAccessTurn(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
	return s.authorizer.CanAccessTurn(ctx, subject, turnId)
}

// CanAccessStream checks if the subject can access the stream.
// Returns nil if authorized, error if not.
func (s *AuthorizationService) CanAccessStream(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
	return s.authorizer.CanAccessStream(ctx, subject, streamId)
}
