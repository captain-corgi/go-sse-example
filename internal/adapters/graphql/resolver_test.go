// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"
	"testing"

	appidentityaccess "github.com/anthropics/go-sse-example/internal/application/identityaccess"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

func TestQueryResolver_Me(t *testing.T) {
	tests := []struct {
		name    string
		subject *identityaccess.Subject
		wantErr error
		check   func(*testing.T, appidentityaccess.MeView, error)
	}{
		{
			name: "returns me view for authenticated user",
			subject: func() *identityaccess.Subject {
				s, _ := identityaccess.NewSubject("user_123", "Alice", []identityaccess.Role{identityaccess.RoleUser})
				return s
			}(),
			wantErr: nil,
			check: func(t *testing.T, view appidentityaccess.MeView, err error) {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if view.SubjectID != "user_123" {
					t.Errorf("expected subjectId user_123, got %s", view.SubjectID)
				}
				if view.DisplayName != "Alice" {
					t.Errorf("expected displayName Alice, got %s", view.DisplayName)
				}
				if len(view.Roles) != 1 || view.Roles[0] != "user" {
					t.Errorf("expected roles [user], got %v", view.Roles)
				}
			},
		},
		{
			name: "returns me view for admin user",
			subject: func() *identityaccess.Subject {
				s, _ := identityaccess.NewSubject("admin_1", "Admin User", []identityaccess.Role{identityaccess.RoleAdmin})
				return s
			}(),
			wantErr: nil,
			check: func(t *testing.T, view appidentityaccess.MeView, err error) {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if view.SubjectID != "admin_1" {
					t.Errorf("expected subjectId admin_1, got %s", view.SubjectID)
				}
				if len(view.Roles) != 1 || view.Roles[0] != "admin" {
					t.Errorf("expected roles [admin], got %v", view.Roles)
				}
			},
		},
		{
			name:    "returns error for unauthenticated request",
			subject: nil,
			wantErr: identityaccess.ErrUnauthenticated,
			check: func(t *testing.T, view appidentityaccess.MeView, err error) {
				if err != identityaccess.ErrUnauthenticated {
					t.Errorf("expected ErrUnauthenticated, got %v", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.subject != nil {
				ctx = WithSubject(ctx, tt.subject)
			}

			meService := appidentityaccess.NewMeQueryService()
			resolver := NewQueryResolver(meService)

			view, err := resolver.Me(ctx)
			if tt.check != nil {
				tt.check(t, view, err)
			}
		})
	}
}
