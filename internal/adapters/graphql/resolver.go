// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"

	appidentityaccess "github.com/anthropics/go-sse-example/internal/application/identityaccess"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// contextKey is the type for context keys used to store request-scoped values.
type contextKey string

const (
	// subjectKey is the context key for the authenticated subject.
	subjectKey contextKey = "subject"
)

// WithSubject returns a context with the given subject.
// This is used by the auth middleware to inject the authenticated subject into the request context.
func WithSubject(ctx context.Context, subject *identityaccess.Subject) context.Context {
	return context.WithValue(ctx, subjectKey, subject)
}

// SubjectFromContext extracts the authenticated subject from the context.
// Returns nil if no subject is present (unauthenticated request).
func SubjectFromContext(ctx context.Context) *identityaccess.Subject {
	if ctx == nil {
		return nil
	}
	subject, ok := ctx.Value(subjectKey).(*identityaccess.Subject)
	if !ok {
		return nil
	}
	return subject
}

// RequireSubject extracts the authenticated subject from the context.
// Returns an error if no subject is present (unauthenticated request).
func RequireSubject(ctx context.Context) (*identityaccess.Subject, error) {
	subject := SubjectFromContext(ctx)
	if subject == nil {
		return nil, identityaccess.ErrUnauthenticated
	}
	return subject, nil
}

// QueryResolver handles queries for the GraphQL API.
type QueryResolver struct {
	meService *appidentityaccess.MeQueryService
}

// NewQueryResolver creates a new QueryResolver.
func NewQueryResolver(meService *appidentityaccess.MeQueryService) *QueryResolver {
	return &QueryResolver{
		meService: meService,
	}
}

// Me returns the MeView for the authenticated user.
// Requires authentication - returns an error if no subject is present in the context.
func (r *QueryResolver) Me(ctx context.Context) (appidentityaccess.MeView, error) {
	subject, err := RequireSubject(ctx)
	if err != nil {
		return appidentityaccess.MeView{}, err
	}

	view, err := r.meService.GetMe(ctx, subject)
	if err != nil {
		return appidentityaccess.MeView{}, err
	}
	return view, nil
}
