package streamrelay

import (
	"context"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// TestAuthorizer is an authorizer for testing that always authorizes.
// This allows tests to focus on the business logic without complex ownership setup.
type TestAuthorizer struct{}

// NewTestAuthorizer creates a new TestAuthorizer.
func NewTestAuthorizer() *TestAuthorizer {
	return &TestAuthorizer{}
}

// CanAccessSession always returns nil (authorized) for testing.
func (a *TestAuthorizer) CanAccessSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
	return nil
}

// CanAccessTurn always returns nil (authorized) for testing.
func (a *TestAuthorizer) CanAccessTurn(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
	return nil
}

// CanAccessStream always returns nil (authorized) for testing.
func (a *TestAuthorizer) CanAccessStream(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
	return nil
}

// Verify TestAuthorizer implements Authorizer
var _ identityaccess.Authorizer = (*TestAuthorizer)(nil)
